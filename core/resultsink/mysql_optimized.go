package resultsink

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	mysql "github.com/go-sql-driver/mysql"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"sort"
	"strings"
	"time"
)

const mysqlPolicyPrefix = "crawlablite_mysql_v1:"

func mysqlColumn(field string) string {
	h := sha256.Sum256([]byte(field))
	return "cl_f_" + hex.EncodeToString(h[:6])
}
func policyComment(p mysqlPolicy) string {
	raw, _ := json.Marshal(p)
	return mysqlPolicyPrefix + string(raw)
}
func readMySQLPolicy(ctx context.Context, db *sql.DB, ds *models.ResultDataSourceV2, table string) (*mysqlPolicy, error) {
	var comment string
	err := db.QueryRowContext(ctx, "SELECT table_comment FROM information_schema.tables WHERE table_schema=? AND table_name=?", ds.Database, table).Scan(&comment)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, PublicError(err)
	}
	if !strings.HasPrefix(comment, mysqlPolicyPrefix) {
		return nil, nil
	}
	var p mysqlPolicy
	if err = json.Unmarshal([]byte(strings.TrimPrefix(comment, mysqlPolicyPrefix)), &p); err != nil {
		return nil, errors.New("invalid managed MySQL table policy")
	}
	o := p.options()
	if err = o.Validate(); err != nil {
		return nil, err
	}
	if policyComment(o.policy()) != comment {
		return nil, errors.New("invalid managed MySQL table policy")
	}
	return &p, nil
}
func mysqlTableDDL(ds *models.ResultDataSourceV2, table string, o MySQLOptions) string {
	defs := []string{"_id CHAR(24) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY", "_tid CHAR(24) CHARACTER SET ascii COLLATE ascii_bin NOT NULL", "data JSON NOT NULL", "created_ts DATETIME(6) NOT NULL", "INDEX crawlablite_tid (_tid)"}
	for _, k := range o.IndexFields {
		path := "'$." + k + "'"
		raw := "JSON_EXTRACT(data," + path + ")"
		expr := "CASE WHEN JSON_TYPE(" + raw + ")='STRING' THEN JSON_UNQUOTE(" + raw + ") ELSE NULL END"
		typ := "VARCHAR(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_bin"
		if o.FieldTypes[k] == "number" {
			typ = "DOUBLE"
			expr = "CASE WHEN JSON_TYPE(" + raw + ") IN ('INTEGER','DOUBLE') THEN CAST(JSON_UNQUOTE(" + raw + ") AS DOUBLE) ELSE NULL END"
		}
		col := mysqlColumn(k)
		defs = append(defs, "`"+col+"` "+typ+" GENERATED ALWAYS AS ("+expr+") VIRTUAL", "INDEX `cl_ix_"+col[5:]+"` (`"+col+"`)")
	}
	keys := []string{}
	for k := range o.FieldTypes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for i, k := range keys {
		p := "JSON_EXTRACT(data,'$." + k + "')"
		t := "JSON_TYPE(" + p + ")"
		condition := t + "='STRING'"
		if o.FieldTypes[k] == "number" {
			condition = t + " IN ('INTEGER','DOUBLE')"
		}
		required := false
		for _, u := range o.UniqueBy {
			if u == k {
				required = true
			}
		}
		if required {
			condition = "COALESCE((" + condition + "),FALSE)"
			if o.FieldTypes[k] == "string" {
				condition += " AND CHAR_LENGTH(JSON_UNQUOTE(" + p + "))>0"
			}
		} else {
			condition = "(" + p + " IS NULL OR " + t + "='NULL' OR (" + condition + "))"
		}
		for _, idx := range o.IndexFields {
			if idx == k && o.FieldTypes[k] == "string" {
				condition += " AND (" + p + " IS NULL OR " + t + "='NULL' OR CHAR_LENGTH(JSON_UNQUOTE(" + p + "))<=191)"
			}
		}
		tableHash := sha256.Sum256([]byte(table))
		defs = append(defs, fmt.Sprintf("CONSTRAINT cl_ck_%x_%d CHECK (%s)", tableHash[:8], i, condition))
	}
	if len(o.UniqueBy) > 0 {
		parts := []string{}
		for _, k := range o.UniqueBy {
			expr := "JSON_EXTRACT(data,'$." + k + "')"
			if o.FieldTypes[k] == "number" {
				expr = "CAST(JSON_UNQUOTE(" + expr + ") AS DOUBLE)"
			}
			parts = append(parts, expr)
		}
		defs = append(defs, "cl_unique_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin GENERATED ALWAYS AS (SHA2(CAST(JSON_ARRAY("+strings.Join(parts, ",")+") AS CHAR CHARACTER SET utf8mb4),256)) VIRTUAL", "UNIQUE KEY cl_unique_v1 (_tid,cl_unique_hash)")
	}
	// Names/types are strictly validated ASCII enums, so this policy contains no SQL quote/backslash.
	return "CREATE TABLE IF NOT EXISTS " + qualified(ds, table) + " (" + strings.Join(defs, ",") + ") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='" + policyComment(o.policy()) + "'"
}
func ensureMySQLTable(ctx context.Context, db *sql.DB, ds *models.ResultDataSourceV2, table string, o MySQLOptions) error {
	exists, err := tableExists(ctx, db, ds, table)
	if err != nil {
		return err
	}
	if !exists {
		if !ds.AutoCreateTable {
			return errors.New("MySQL optimized result table is missing; enable automatic table creation")
		}
		if _, err = db.ExecContext(ctx, mysqlTableDDL(ds, table, o)); err != nil {
			return PublicError(err)
		}
	}
	return validateMySQLTable(ctx, db, ds, table, o)
}
func validateMySQLTable(ctx context.Context, db *sql.DB, ds *models.ResultDataSourceV2, table string, o MySQLOptions) error {
	p, err := readMySQLPolicy(ctx, db, ds, table)
	if err != nil {
		return err
	}
	if p == nil || policyComment(*p) != policyComment(o.policy()) {
		return errors.New("table policy mismatch: choose a new dedicated table; existing tables are never altered")
	}
	var columns int
	var engine string
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=? AND table_name=?", ds.Database, table).Scan(&columns); err != nil {
		return PublicError(err)
	}
	expected := 4 + len(o.IndexFields)
	if len(o.UniqueBy) > 0 {
		expected++
	}
	if err = db.QueryRowContext(ctx, "SELECT ENGINE FROM information_schema.tables WHERE table_schema=? AND table_name=?", ds.Database, table).Scan(&engine); err != nil {
		return PublicError(err)
	}
	if columns != expected || engine != "InnoDB" {
		return errors.New("managed MySQL table layout was changed")
	}
	// Validate the envelope and generated columns, not just the column count.
	metadata, e := db.QueryContext(ctx, "SELECT column_name,data_type,COALESCE(character_maximum_length,0),is_nullable,extra FROM information_schema.columns WHERE table_schema=? AND table_name=?", ds.Database, table)
	if e != nil {
		return PublicError(e)
	}
	type columnInfo struct {
		typ             string
		length          int64
		nullable, extra string
	}
	cols := map[string]columnInfo{}
	for metadata.Next() {
		var name string
		var c columnInfo
		if e = metadata.Scan(&name, &c.typ, &c.length, &c.nullable, &c.extra); e != nil {
			metadata.Close()
			return PublicError(e)
		}
		cols[name] = c
	}
	e = metadata.Err()
	metadata.Close()
	if e != nil {
		return PublicError(e)
	}
	for k, t := range map[string]string{"_id": "char", "_tid": "char", "data": "json", "created_ts": "datetime"} {
		c, ok := cols[k]
		if !ok || c.typ != t || c.nullable != "NO" || c.extra != "" {
			return errors.New("managed MySQL envelope columns were changed")
		}
	}
	if cols["_id"].length != 24 || cols["_tid"].length != 24 {
		return errors.New("managed MySQL task identifiers were changed")
	}
	for _, k := range o.IndexFields {
		c, ok := cols[mysqlColumn(k)]
		if !ok || c.extra != "VIRTUAL GENERATED" {
			return errors.New("managed MySQL generated column is missing")
		}
		if o.FieldTypes[k] == "string" {
			if c.typ != "varchar" || c.length != 191 {
				return errors.New("managed MySQL string column was changed")
			}
		} else if c.typ != "double" {
			return errors.New("managed MySQL number column was changed")
		}
	}
	if len(o.UniqueBy) > 0 {
		c, ok := cols["cl_unique_hash"]
		if !ok || c.typ != "char" || c.length != 64 || c.extra != "VIRTUAL GENERATED" {
			return errors.New("managed MySQL unique column was changed")
		}
	}
	// Reject altered/missing unique keys: skip must never suppress unrelated unique conflicts.
	rows, err := db.QueryContext(ctx, "SELECT index_name,column_name,non_unique FROM information_schema.statistics WHERE table_schema=? AND table_name=? ORDER BY index_name,seq_in_index", ds.Database, table)
	if err != nil {
		return PublicError(err)
	}
	defer rows.Close()
	actual := map[string]string{}
	for rows.Next() {
		var n, c string
		var non int
		if err = rows.Scan(&n, &c, &non); err != nil {
			return PublicError(err)
		}
		actual[n] += fmt.Sprintf("%s:%d;", c, non)
	}
	if err = rows.Err(); err != nil {
		return PublicError(err)
	}
	want := map[string]string{"PRIMARY": "_id:0;", "crawlablite_tid": "_tid:1;"}
	for _, k := range o.IndexFields {
		c := mysqlColumn(k)
		want["cl_ix_"+c[5:]] = c + ":1;"
	}
	if len(o.UniqueBy) > 0 {
		want["cl_unique_v1"] = "_tid:0;cl_unique_hash:0;"
	}
	if len(actual) != len(want) {
		return errors.New("managed MySQL indexes were changed")
	}
	for k, v := range want {
		if actual[k] != v {
			return errors.New("managed MySQL index is missing or incompatible")
		}
	}
	return nil
}
func InsertMySQL(ctx context.Context, sink *models.ResultSinkSnapshot, taskID primitive.ObjectID, records []map[string]interface{}, o MySQLOptions) (MySQLSaveResult, error) {
	zero := MySQLSaveResult{}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if taskID.IsZero() || sink == nil || sink.DataSourceId.IsZero() {
		return zero, errors.New("save_items_mysql requires a task bound to a MySQL data source")
	}
	if err := ValidateIdentifier(sink.ColName); err != nil {
		return zero, err
	}
	if err := o.Validate(); err != nil {
		return zero, err
	}
	if len(policyComment(o.policy())) > 1800 {
		return zero, errors.New("MySQL index policy is too large")
	}
	if len(records) == 0 || len(records) > 1000 {
		return zero, errors.New("MySQL batch must contain 1-1000 results")
	}
	if err := validateMySQLRecords(records, o); err != nil {
		return zero, err
	}
	ds, err := LoadDataSource(ctx, sink.DataSourceId)
	if err != nil {
		return zero, err
	}
	if ds.Type != "mysql" {
		return zero, errors.New("save_items_mysql cannot write MongoDB/PostgreSQL; select a MySQL data source")
	}
	payloads := make([][]byte, len(records))
	ids := make([]string, len(records))
	for i, r := range records {
		copy := map[string]interface{}{}
		for k, v := range r {
			if k != "_tid" {
				copy[k] = v
			}
		}
		payloads[i], err = json.Marshal(copy)
		if err != nil {
			return zero, errors.New("result must be JSON serializable")
		}
		ids[i] = primitive.NewObjectID().Hex()
	}
	db, err := pooledMySQL(ctx, ds)
	if err != nil {
		return zero, err
	}
	if err = ensureMySQLTable(ctx, db, ds, sink.ColName, o); err != nil {
		return zero, err
	}
	return insertMySQLBatch(ctx, db, ds, sink.ColName, taskID, payloads, ids, o)
}
func uniqueConflict(err error) bool {
	var e *mysql.MySQLError
	return errors.As(err, &e) && e.Number == 1062 && strings.Contains(e.Message, "cl_unique_v1")
}
func mysqlWriteError(err error) error {
	if uniqueConflict(err) {
		return errors.New("duplicate business key within this task; use on_conflict='skip' to skip duplicates")
	}
	return PublicError(err)
}
func mysqlInsertStatement(ds *models.ResultDataSourceV2, table string, taskID primitive.ObjectID, payloads [][]byte, ids []string, now time.Time) (string, []interface{}) {
	groups := make([]string, len(payloads))
	args := make([]interface{}, 0, len(payloads)*4)
	for i, p := range payloads {
		groups[i] = "(?,?,?,?)"
		args = append(args, ids[i], taskID.Hex(), string(p), now)
	}
	return "INSERT INTO " + qualified(ds, table) + " (_id,_tid,data,created_ts) VALUES " + strings.Join(groups, ","), args
}
func insertMySQLBatch(ctx context.Context, db *sql.DB, ds *models.ResultDataSourceV2, table string, taskID primitive.ObjectID, payloads [][]byte, ids []string, o MySQLOptions) (MySQLSaveResult, error) {
	zero := MySQLSaveResult{}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return zero, PublicError(err)
	}
	defer tx.Rollback()
	var packet int64
	if err = tx.QueryRowContext(ctx, "SELECT @@max_allowed_packet").Scan(&packet); err != nil {
		return zero, PublicError(err)
	}
	budget := packet - 65536
	if budget > 4*1024*1024 {
		budget = 4 * 1024 * 1024
	}
	if budget <= 0 {
		return zero, errors.New("MySQL max_allowed_packet is too small")
	}
	outcome := MySQLSaveResult{Version: 1, Submitted: len(payloads)}
	now := time.Now().UTC()
	for start := 0; start < len(payloads); {
		end, size := start, int64(0)
		for end < len(payloads) && end-start < 250 {
			next := int64(len(payloads[end]) + 512)
			if next > budget {
				return zero, errors.New("single result exceeds MySQL packet limit")
			}
			if size+next > budget {
				break
			}
			size += next
			end++
		}
		query, args := mysqlInsertStatement(ds, table, taskID, payloads[start:end], ids[start:end], now)
		_, err = tx.ExecContext(ctx, query, args...)
		if err == nil {
			outcome.Inserted += end - start
		} else if o.OnConflict == "skip" && uniqueConflict(err) {
			// InnoDB rolls back the failed multi-row statement, not prior successful chunks.
			// Retry only this chunk, accepting ONLY the managed unique-key conflict.
			for i := start; i < end; i++ {
				q, a := mysqlInsertStatement(ds, table, taskID, payloads[i:i+1], ids[i:i+1], now)
				_, e := tx.ExecContext(ctx, q, a...)
				if e == nil {
					outcome.Inserted++
				} else if uniqueConflict(e) {
					outcome.Skipped++
				} else {
					return zero, mysqlWriteError(e)
				}
			}
		} else {
			return zero, mysqlWriteError(err)
		}
		start = end
	}
	if err = tx.Commit(); err != nil {
		return zero, PublicError(err)
	}
	return outcome, nil
}
