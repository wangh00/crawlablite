//go:build cgo && !windows

package log

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"testing"
)

func TestSQLiteCGOArtifact(t *testing.T) {
	db, e := sql.Open("sqlite3", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var n int
	if e = db.QueryRow("select 42").Scan(&n); e != nil || n != 42 {
		t.Fatal("CGO SQLite runtime unavailable", e, n)
	}
}
