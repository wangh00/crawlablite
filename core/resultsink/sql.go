package resultsink

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	mysql "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"hash/crc32"
	"net/url"
	"strconv"
	"time"
)

func Open(ctx context.Context, ds *models.ResultDataSourceV2) (*sql.DB, error) {
	if err := ValidateConfig(ds); err != nil {
		return nil, err
	}
	var driver, dsn string
	if ds.Type == "mysql" {
		driver = "mysql"
		cfg := mysql.NewConfig()
		cfg.User = ds.Username
		cfg.Passwd = ds.Password
		cfg.Net = "tcp"
		cfg.Addr = Address(ds)
		cfg.DBName = ds.Database
		cfg.Timeout = 5 * time.Second
		cfg.ReadTimeout = 20 * time.Second
		cfg.WriteTimeout = 20 * time.Second
		cfg.Params = map[string]string{"charset": "utf8mb4"}
		if ds.TLSMode == "verify-full" {
			cfg.TLSConfig = "true"
		}
		dsn = cfg.FormatDSN()
	} else {
		driver = "postgres"
		u := url.URL{Scheme: "postgres", Host: Address(ds), Path: "/" + ds.Database, User: url.UserPassword(ds.Username, ds.Password)}
		q := url.Values{"sslmode": {ds.TLSMode}, "connect_timeout": {"5"}, "application_name": {"crawlablite"}}
		u.RawQuery = q.Encode()
		dsn = u.String()
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, PublicError(err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		if me, ok := err.(*mysql.MySQLError); ok {
			switch me.Number {
			case 1045:
				return nil, errors.New("MySQL 1045: authentication denied; verify password and account host grants for the Master server")
			case 1049:
				return nil, errors.New("MySQL 1049: target database does not exist")
			}
		}
		return nil, PublicError(err)
	}
	return db, nil
}
func TestConnection(ctx context.Context, ds *models.ResultDataSourceV2) error {
	db, err := Open(ctx, ds)
	if err != nil {
		return err
	}
	defer db.Close()
	return nil
}
func quote(ds *models.ResultDataSourceV2, name string) string {
	if ds.Type == "mysql" {
		return "`" + name + "`"
	}
	return `"` + name + `"`
}
func qualified(ds *models.ResultDataSourceV2, table string) string {
	if ds.Type == "mysql" {
		return quote(ds, table)
	}
	return quote(ds, ds.Schema) + "." + quote(ds, table)
}
func placeholder(ds *models.ResultDataSourceV2, n int) string {
	if ds.Type == "mysql" {
		return "?"
	}
	return "$" + strconv.Itoa(n)
}

// Never ALTER/DROP user tables. Accept only the dedicated four-column envelope layout.
func tableExists(ctx context.Context, db *sql.DB, ds *models.ResultDataSourceV2, table string) (bool, error) {
	var count int
	schema := ds.Database
	if ds.Type == "postgresql" {
		schema = ds.Schema
	}
	q := "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=" + placeholder(ds, 1) + " AND table_name=" + placeholder(ds, 2) + " AND table_type='BASE TABLE'"
	err := db.QueryRowContext(ctx, q, schema, table).Scan(&count)
	return count > 0, PublicError(err)
}
func ensureTable(ctx context.Context, db *sql.DB, ds *models.ResultDataSourceV2, table string) error {
	if err := ValidateIdentifier(table); err != nil {
		return err
	}
	exists, err := tableExists(ctx, db, ds, table)
	if err != nil {
		return err
	}
	if !exists {
		if !ds.AutoCreateTable {
			return errors.New("result table does not exist; create the documented envelope table or enable automatic table creation")
		}
		var ddl string
		if ds.Type == "mysql" {
			ddl = "CREATE TABLE IF NOT EXISTS " + qualified(ds, table) + " (_id CHAR(24) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY, _tid CHAR(24) CHARACTER SET ascii COLLATE ascii_bin NOT NULL, data JSON NOT NULL, created_ts DATETIME(6) NOT NULL, INDEX crawlablite_tid (_tid)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4"
		} else {
			ddl = "CREATE TABLE IF NOT EXISTS " + qualified(ds, table) + " (_id CHAR(24) PRIMARY KEY, _tid CHAR(24) NOT NULL, data JSONB NOT NULL, created_ts TIMESTAMPTZ NOT NULL)"
		}
		if _, err = db.ExecContext(ctx, ddl); err != nil {
			return PublicError(err)
		}
	}
	// Require transactional writes and the JSON envelope. Incompatible existing tables are rejected unchanged.
	schema := ds.Database
	if ds.Type == "postgresql" {
		schema = ds.Schema
	}
	rows, err := db.QueryContext(ctx, "SELECT column_name, data_type, COALESCE(character_maximum_length,0), is_nullable FROM information_schema.columns WHERE table_schema="+placeholder(ds, 1)+" AND table_name="+placeholder(ds, 2), schema, table)
	if err != nil {
		return PublicError(err)
	}
	cols := map[string]string{}
	lengths := map[string]int64{}
	nullable := map[string]string{}
	for rows.Next() {
		var k, v, n string
		var length int64
		if err = rows.Scan(&k, &v, &length, &n); err != nil {
			rows.Close()
			return PublicError(err)
		}
		cols[k] = v
		lengths[k] = length
		nullable[k] = n
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return PublicError(err)
	}
	valid := len(cols) == 4 && lengths["_id"] == 24 && lengths["_tid"] == 24
	for _, k := range []string{"_id", "_tid", "data", "created_ts"} {
		valid = valid && nullable[k] == "NO"
	}
	if ds.Type == "mysql" {
		valid = valid && cols["_id"] == "char" && cols["_tid"] == "char" && cols["data"] == "json" && cols["created_ts"] == "datetime"
		var engine string
		err = db.QueryRowContext(ctx, "SELECT ENGINE FROM information_schema.tables WHERE table_schema=? AND table_name=?", schema, table).Scan(&engine)
		if err != nil {
			return PublicError(err)
		}
		valid = valid && engine == "InnoDB"
	} else {
		valid = valid && cols["_id"] == "character" && cols["_tid"] == "character" && cols["data"] == "jsonb" && cols["created_ts"] == "timestamp with time zone"
	}
	var primaryCount, primaryIDCount int
	primaryQuery := "SELECT COUNT(*), COALESCE(SUM(CASE WHEN k.column_name='_id' THEN 1 ELSE 0 END),0) FROM information_schema.table_constraints t JOIN information_schema.key_column_usage k ON t.constraint_catalog=k.constraint_catalog AND t.constraint_schema=k.constraint_schema AND t.constraint_name=k.constraint_name AND t.table_schema=k.table_schema AND t.table_name=k.table_name WHERE t.table_schema=" + placeholder(ds, 1) + " AND t.table_name=" + placeholder(ds, 2) + " AND t.constraint_type='PRIMARY KEY'"
	if err = db.QueryRowContext(ctx, primaryQuery, schema, table).Scan(&primaryCount, &primaryIDCount); err != nil {
		return PublicError(err)
	}
	valid = valid && primaryCount == 1 && primaryIDCount == 1
	if !valid {
		return errors.New("existing table is incompatible; choose a new dedicated result table (no business table was modified)")
	}
	if ds.Type == "postgresql" && !exists {
		// Index name is bounded independently of user table length.
		indexName := fmt.Sprintf("cl_tid_%08x", crc32.ChecksumIEEE([]byte(table)))
		if _, err = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS "+quote(ds, indexName)+" ON "+qualified(ds, table)+" (_tid)"); err != nil {
			return PublicError(err)
		}
	}
	return nil
}

func InsertSQL(ctx context.Context, ds *models.ResultDataSourceV2, table string, taskID primitive.ObjectID, records []map[string]interface{}) error {
	if len(records) == 0 {
		return nil
	}
	if taskID.IsZero() {
		return errors.New("task id is required")
	}
	if err := ValidateIdentifier(table); err != nil {
		return err
	}
	// Validate all records before DDL/transaction and do not mutate caller's dictionaries.
	payloads := make([][]byte, len(records))
	ids := make([]string, len(records))
	for i, record := range records {
		if record == nil {
			return errors.New("result records must be objects")
		}
		if _, ok := record["_id"]; ok {
			return errors.New("_id is reserved")
		}
		copy := map[string]interface{}{}
		for k, v := range record {
			if k != "_tid" {
				copy[k] = v
			}
		}
		var err error
		payloads[i], err = json.Marshal(copy)
		if err != nil {
			return errors.New("result must be JSON serializable")
		}
		ids[i] = primitive.NewObjectID().Hex()
	}
	db, err := pooledSQL(ctx, ds)
	if err != nil {
		return err
	}
	if err = ensureTable(ctx, db, ds, table); err != nil {
		return err
	}
	return insertBatch(ctx, db, ds, table, taskID, payloads, ids)
}
func insertBatch(ctx context.Context, db *sql.DB, ds *models.ResultDataSourceV2, table string, taskID primitive.ObjectID, payloads [][]byte, ids []string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return PublicError(err)
	}
	defer tx.Rollback()
	query := "INSERT INTO " + qualified(ds, table) + " (_id,_tid,data,created_ts) VALUES (" + placeholder(ds, 1) + "," + placeholder(ds, 2) + "," + placeholder(ds, 3) + "," + placeholder(ds, 4) + ")"
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return PublicError(err)
	}
	defer stmt.Close()
	now := time.Now().UTC()
	for i, payload := range payloads {
		if _, err = stmt.ExecContext(ctx, ids[i], taskID.Hex(), string(payload), now); err != nil {
			return PublicError(err)
		}
	}
	return PublicError(tx.Commit()) // Acknowledgement only after the whole batch is committed.
}
func QuerySQL(ctx context.Context, ds *models.ResultDataSourceV2, table string, taskID primitive.ObjectID, query bson.M, page, size int) ([]bson.M, int, error) {
	if err := ValidateIdentifier(table); err != nil {
		return nil, 0, err
	}
	where, args, err := CompileFilter(ds, query, taskID)
	if err != nil {
		return nil, 0, err
	}
	db, err := pooledSQL(ctx, ds)
	if err != nil {
		return nil, 0, err
	}
	exists, err := tableExists(ctx, db, ds, table)
	if err != nil {
		return nil, 0, err
	}
	if exists && ds.Type == "mysql" {
		policy, e := readMySQLPolicy(ctx, db, ds, table)
		if e != nil {
			return nil, 0, e
		}
		if policy != nil {
			where, args, err = compileFilterWithPolicy(ds, query, taskID, policy)
			if err != nil {
				return nil, 0, err
			}
		}
	}
	if !exists {
		return []bson.M{}, 0, nil
	}
	// Keep count and page consistent without creating any tables on a GET request.
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, 0, PublicError(err)
	}
	defer tx.Rollback()
	var total int
	if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+qualified(ds, table)+where, args...).Scan(&total); err != nil {
		return nil, 0, PublicError(err)
	}
	q := "SELECT _id,_tid,data FROM " + qualified(ds, table) + where + " ORDER BY _id DESC LIMIT " + placeholder(ds, len(args)+1) + " OFFSET " + placeholder(ds, len(args)+2)
	args = append(args, size, int64(page-1)*int64(size))
	rows, err := tx.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, PublicError(err)
	}
	data := []bson.M{}
	for rows.Next() {
		var id, tid string
		var raw []byte
		if err = rows.Scan(&id, &tid, &raw); err != nil {
			rows.Close()
			return nil, 0, PublicError(err)
		}
		item := bson.M{}
		if err = json.Unmarshal(raw, &item); err != nil {
			rows.Close()
			return nil, 0, errors.New("invalid stored result JSON")
		}
		item["_id"] = id
		item["_tid"] = tid
		data = append(data, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, 0, PublicError(err)
	}
	if err = tx.Commit(); err != nil {
		return nil, 0, PublicError(err)
	}
	return data, total, nil
}
