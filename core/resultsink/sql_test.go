package resultsink

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"io"
	"strings"
	"sync"
	"testing"
)

type mockState struct {
	executed, committed, rolledBack int
	failAt                          int
	commitErr                       bool
	queries                         []string
}
type mockDriver struct{ state *mockState }
type mockConn struct{ state *mockState }
type mockTx struct{ state *mockState }
type mockStmt struct{ state *mockState }

func (d mockDriver) Open(string) (driver.Conn, error) { return mockConn{d.state}, nil }
func (c mockConn) Prepare(q string) (driver.Stmt, error) {
	c.state.queries = append(c.state.queries, q)
	return mockStmt{c.state}, nil
}
func (c mockConn) Close() error              { return nil }
func (c mockConn) Begin() (driver.Tx, error) { return mockTx{c.state}, nil }
func (t mockTx) Commit() error {
	if t.state.commitErr {
		return errors.New("untrusted driver secret")
	}
	t.state.committed++
	return nil
}
func (t mockTx) Rollback() error { t.state.rolledBack++; return nil }
func (s mockStmt) Close() error  { return nil }
func (s mockStmt) NumInput() int { return 4 }
func (s mockStmt) Exec(v []driver.Value) (driver.Result, error) {
	s.state.executed++
	if s.state.failAt == s.state.executed {
		return nil, errors.New("untrusted driver secret")
	}
	return driver.RowsAffected(1), nil
}
func (s mockStmt) Query([]driver.Value) (driver.Rows, error) { return nil, io.EOF }

var mockMu sync.Mutex
var mockN int

func mockDatabase(t *testing.T, state *mockState) *sql.DB {
	t.Helper()
	mockMu.Lock()
	mockN++
	name := strings.Repeat("x", mockN)
	sql.Register(name, mockDriver{state})
	mockMu.Unlock()
	db, e := sql.Open(name, "")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
func TestSQLBatchAcknowledgesOnlyFullCommit(t *testing.T) {
	for _, typ := range []string{"mysql", "postgresql"} {
		for _, failure := range []string{"", "second-row", "commit"} {
			state := &mockState{}
			if failure == "second-row" {
				state.failAt = 2
			}
			if failure == "commit" {
				state.commitErr = true
			}
			ds := configFixture()
			ds.Type = typ
			ds.Schema = "public"
			e := insertBatch(context.Background(), mockDatabase(t, state), ds, "fixture", primitive.NewObjectID(), [][]byte{[]byte(`{"v":1}`), []byte(`{"v":2}`)}, []string{primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex()})
			if failure == "" {
				if e != nil || state.committed != 1 {
					t.Fatal("not committed", e)
				}
			} else {
				if e == nil || state.committed != 0 || strings.Contains(e.Error(), "untrusted driver secret") {
					t.Fatal("false ACK/secret leak")
				}
				if failure == "second-row" && state.rolledBack != 1 {
					t.Fatal("failed batch not rolled back")
				}
			}
		}
	}
}
