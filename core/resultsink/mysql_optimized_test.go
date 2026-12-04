package resultsink

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	mysql "github.com/go-sql-driver/mysql"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"io"
	"strings"
	"testing"
)

func TestMySQLPolicyValidationAndDDL(t *testing.T) {
	o, e := DecodeMySQLOptions([]byte(`{"unique_by":["sku"],"index_fields":["price"],"field_types":{"price":"number"},"on_conflict":"skip"}`))
	if e != nil {
		t.Fatal(e)
	}
	ddl := mysqlTableDDL(configFixture(), "dedicated", o)
	for _, s := range []string{"cl_unique_v1 (_tid,cl_unique_hash)", "GENERATED ALWAYS", "CAST(JSON_UNQUOTE", mysqlPolicyPrefix, "CHECK"} {
		if !strings.Contains(ddl, s) {
			t.Fatal("missing schema invariant", s)
		}
	}
	if strings.Contains(ddl, "ALTER") || strings.Contains(ddl, "IGNORE") {
		t.Fatal("unsafe schema/write strategy")
	}
	for _, raw := range []string{`null`, `{}`, `{"unique_scope":"table"}`, `{"on_conflict":"skip"}`, `{"index_fields":["x.y"]}`, `{"unique_by":["sku","sku"]}`, `{"unexpected":1}`, `{"unique_by":["_tid"]}`, `{"field_types":{"x":"string"}}`} {
		_, err := DecodeMySQLOptions([]byte(raw))
		if raw == `{}` {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil {
			t.Fatal("accepted invalid policy", raw)
		}
	}
}
func TestMySQLRecordValidationAndParameterizedIndexes(t *testing.T) {
	o := MySQLOptions{UniqueBy: []string{"sku"}, IndexFields: []string{"price", "title"}, FieldTypes: map[string]string{"price": "number"}}
	if e := o.Validate(); e != nil {
		t.Fatal(e)
	}
	for _, r := range []map[string]interface{}{{"sku": nil}, {"sku": ""}, {"sku": "a", "price": true}, {"sku": "a", "title": strings.Repeat("中", 192)}} {
		if validateMySQLRecords([]map[string]interface{}{r}, o) == nil {
			t.Fatal("accepted invalid record")
		}
	}
	p := o.policy()
	task := primitive.NewObjectID()
	q, args, e := compileFilterWithPolicy(configFixture(), bson.M{"price": bson.M{"$gte": 2.5}, "title": "x' OR 1=1"}, task, &p)
	if e != nil || strings.Contains(q, "x' OR") || !strings.Contains(q, mysqlColumn("price")) || args[0] != task.Hex() {
		t.Fatal("unsafe/unindexed/taskless query", q, args, e)
	}
	q, _, e = compileFilterWithPolicy(configFixture(), bson.M{"title": nil, "price": "2.5"}, task, &p)
	if e != nil || !strings.Contains(q, "JSON_EXTRACT") {
		t.Fatal("null/type mismatch must keep JSON semantics", q, e)
	}
}

type optState struct {
	exec, commit, rollback int
	duplicateAt            int
	otherAt                int
	commitErr              bool
	packet                 int64
	queries                []string
}
type optDriver struct{ s *optState }
type optConn struct{ s *optState }
type optTx struct{ s *optState }
type optRows struct {
	value int64
	done  bool
}

func (d optDriver) Open(string) (driver.Conn, error)   { return &optConn{d.s}, nil }
func (c *optConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *optConn) Close() error                        { return nil }
func (c *optConn) Begin() (driver.Tx, error)           { return optTx{c.s}, nil }
func (c *optConn) ExecContext(_ context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	c.s.exec++
	c.s.queries = append(c.s.queries, q)
	if c.s.exec == c.s.otherAt {
		return nil, &mysql.MySQLError{Number: 1406, Message: "sensitive driver error"}
	}
	if c.s.exec == c.s.duplicateAt || (c.s.duplicateAt == 1 && c.s.exec == 3 && c.s.otherAt == -1) {
		return nil, &mysql.MySQLError{Number: 1062, Message: "Duplicate key cl_unique_v1"}
	}
	return driver.RowsAffected(len(args) / 4), nil
}
func (c *optConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return &optRows{value: c.s.packet}, nil
}
func (t optTx) Commit() error {
	if t.s.commitErr {
		return errors.New("sensitive driver error")
	}
	t.s.commit++
	return nil
}
func (t optTx) Rollback() error      { t.s.rollback++; return nil }
func (r *optRows) Columns() []string { return []string{"packet"} }
func (r *optRows) Close() error      { return nil }
func (r *optRows) Next(v []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	v[0] = r.value
	return nil
}
func optDB(t *testing.T, s *optState) *sql.DB {
	mockMu.Lock()
	mockN++
	name := "opt" + strings.Repeat("x", mockN)
	sql.Register(name, optDriver{s})
	mockMu.Unlock()
	db, e := sql.Open(name, "")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
func TestMySQLBulkSkipRollbackAndAcknowledgement(t *testing.T) {
	for _, mode := range []string{"bulk", "skip", "error", "other-error", "commit-error", "packet"} {
		t.Run(mode, func(t *testing.T) {
			s := &optState{packet: 64 * 1024 * 1024}
			o := MySQLOptions{OnConflict: "error"}
			switch mode {
			case "skip":
				o.OnConflict = "skip"
				s.duplicateAt = 1
				s.otherAt = -1
			case "error":
				s.duplicateAt = 1
			case "other-error":
				o.OnConflict = "skip"
				s.otherAt = 1
			case "commit-error":
				s.commitErr = true
			case "packet":
				s.packet = 65536
			}
			rows := [][]byte{[]byte(`{"sku":"a"}`), []byte(`{"sku":"b"}`)}
			out, e := insertMySQLBatch(context.Background(), optDB(t, s), configFixture(), "test", primitive.NewObjectID(), rows, []string{"a", "b"}, o)
			if mode == "bulk" || mode == "skip" {
				want := 2
				if mode == "skip" {
					want = 1
					if out.Skipped != 1 {
						t.Fatal("skip count lost", out)
					}
				}
				if e != nil || out.Inserted != want || s.commit != 1 {
					t.Fatal(out, e)
				}
				if mode == "bulk" && (s.exec != 1 || !strings.Contains(s.queries[0], "(?,?,?,?),(?,?,?,?)")) {
					t.Fatal("not a multi-row insert")
				}
			} else {
				if e == nil || out.Inserted != 0 || s.commit != 0 || (mode != "commit-error" && s.rollback != 1) || strings.Contains(e.Error(), "sensitive") {
					t.Fatal("false acknowledgement/rollback/secret leak", out, e)
				}
			}
		})
	}
}

func TestCheckConstraintNamesAreSchemaUnique(t *testing.T) {
	o := MySQLOptions{UniqueBy: []string{"sku"}, IndexFields: []string{"price"}, FieldTypes: map[string]string{"price": "number"}}
	if e := o.Validate(); e != nil {
		t.Fatal(e)
	}
	a := mysqlTableDDL(configFixture(), "table_a", o)
	b := mysqlTableDDL(configFixture(), "table_b", o)
	// MySQL CHECK names are schema-wide, unlike per-table index names.
	names := func(ddl string) []string {
		out := []string{}
		parts := strings.Split(ddl, "CONSTRAINT ")
		for _, part := range parts[1:] {
			name := strings.Split(part, " ")[0]
			if len(name) > 64 {
				t.Fatal("constraint name too long")
			}
			out = append(out, name)
		}
		return out
	}
	x, y := names(a), names(b)
	if len(x) == 0 || len(x) != len(y) {
		t.Fatal("missing constraints")
	}
	for _, one := range x {
		for _, two := range y {
			if one == two {
				t.Fatal("different result tables share CHECK name")
			}
		}
	}
}
