package resultsink

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/db/mongo"
	"database/sql"
	"errors"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongo2 "go.mongodb.org/mongo-driver/mongo"
	"strings"
)

// Validate with read-only metadata queries; maintenance must never CREATE or ALTER.
func maintenanceSQL(ctx context.Context, ds *models.ResultDataSourceV2, table string) (*sql.DB, bool, error) {
	if e := ValidateIdentifier(table); e != nil {
		return nil, false, e
	}
	db, e := pooledSQL(ctx, ds)
	if e != nil {
		return nil, false, e
	}
	exists, e := tableExists(ctx, db, ds, table)
	if e != nil || !exists {
		return db, exists, e
	}
	if ds.Type == "mysql" {
		policy, e := readMySQLPolicy(ctx, db, ds, table)
		if e != nil {
			return nil, false, e
		}
		if policy != nil {
			if e = validateMySQLTable(ctx, db, ds, table, policy.options()); e != nil {
				return nil, false, e
			}
			return db, true, nil
		}
	}
	schema := ds.Database
	if ds.Type == "postgresql" {
		schema = ds.Schema
	}
	rows, e := db.QueryContext(ctx, "SELECT column_name,data_type,COALESCE(character_maximum_length,0),is_nullable FROM information_schema.columns WHERE table_schema="+placeholder(ds, 1)+" AND table_name="+placeholder(ds, 2), schema, table)
	if e != nil {
		return nil, false, PublicError(e)
	}
	cols := map[string]string{}
	lengths := map[string]int64{}
	nullable := map[string]string{}
	for rows.Next() {
		var k, v, n string
		var l int64
		if e = rows.Scan(&k, &v, &l, &n); e != nil {
			rows.Close()
			return nil, false, PublicError(e)
		}
		cols[k] = v
		lengths[k] = l
		nullable[k] = n
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, false, PublicError(e)
	}
	valid := len(cols) == 4 && lengths["_id"] == 24 && lengths["_tid"] == 24
	for _, k := range []string{"_id", "_tid", "data", "created_ts"} {
		valid = valid && nullable[k] == "NO"
	}
	if ds.Type == "mysql" {
		valid = valid && cols["_id"] == "char" && cols["_tid"] == "char" && cols["data"] == "json" && cols["created_ts"] == "datetime"
	} else {
		valid = valid && cols["_id"] == "character" && cols["_tid"] == "character" && cols["data"] == "jsonb" && cols["created_ts"] == "timestamp with time zone"
	}
	var count, idCount int
	q := "SELECT COUNT(*),COALESCE(SUM(CASE WHEN k.column_name='_id' THEN 1 ELSE 0 END),0) FROM information_schema.table_constraints t JOIN information_schema.key_column_usage k ON t.constraint_catalog=k.constraint_catalog AND t.constraint_schema=k.constraint_schema AND t.constraint_name=k.constraint_name AND t.table_schema=k.table_schema AND t.table_name=k.table_name WHERE t.table_schema=" + placeholder(ds, 1) + " AND t.table_name=" + placeholder(ds, 2) + " AND t.constraint_type='PRIMARY KEY'"
	if e = db.QueryRowContext(ctx, q, schema, table).Scan(&count, &idCount); e != nil {
		return nil, false, PublicError(e)
	}
	valid = valid && count == 1 && idCount == 1
	if ds.Type == "mysql" {
		var engine string
		if e = db.QueryRowContext(ctx, "SELECT ENGINE FROM information_schema.tables WHERE table_schema=? AND table_name=?", schema, table).Scan(&engine); e != nil {
			return nil, false, PublicError(e)
		}
		valid = valid && engine == "InnoDB"
	}
	if !valid {
		return nil, false, errors.New("拒绝删除：目标不是兼容的 SDK 结果表，不会修改普通业务表")
	}
	return db, true, nil
}
func CountResults(ctx context.Context, s *models.ResultSinkSnapshot, tid primitive.ObjectID) (int64, error) {
	if e := ValidateSnapshot(ctx, s); e != nil {
		return 0, e
	}
	if s.DataSourceId.IsZero() {
		q := bson.M{}
		if !tid.IsZero() {
			q["_tid"] = tid
		}
		return mongo.GetMongoCol(s.ColName).GetCollection().CountDocuments(ctx, q)
	}
	ds, e := LoadDataSource(ctx, s.DataSourceId)
	if e != nil {
		return 0, e
	}
	db, e := pooledSQL(ctx, ds)
	if e != nil {
		return 0, e
	}
	exists, e := tableExists(ctx, db, ds, s.ColName)
	if e != nil {
		return 0, e
	}
	if !exists {
		return 0, nil
	}
	return CountSQL(ctx, ds, s.ColName, tid)
}
func validateItemIDs(ids []string) ([]primitive.ObjectID, error) {
	if len(ids) > 500 {
		return nil, errors.New("最多删除 500 条选中记录")
	}
	out := []primitive.ObjectID{}
	seen := map[primitive.ObjectID]bool{}
	for _, v := range ids {
		id, e := primitive.ObjectIDFromHex(v)
		if e != nil || id.IsZero() || seen[id] {
			return nil, errors.New("记录 ID 无效或重复")
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, nil
}

// tids=nil means the explicitly authorized whole table. Empty non-nil tids is no rows.
func DeleteResults(ctx context.Context, s *models.ResultSinkSnapshot, tids []primitive.ObjectID, ids []string) (int64, error) {
	itemIDs, e := validateItemIDs(ids)
	if e != nil {
		return 0, e
	}
	if e = ValidateSnapshot(ctx, s); e != nil {
		return 0, e
	}
	if tids != nil && len(tids) == 0 {
		return 0, nil
	}
	q := bson.M{}
	if tids != nil {
		q["_tid"] = bson.M{"$in": tids}
	}
	if len(itemIDs) > 0 {
		q["_id"] = bson.M{"$in": itemIDs}
	}
	if s.DataSourceId.IsZero() {
		col := mongo.GetMongoCol(s.ColName).GetCollection()
		if len(itemIDs) > 0 {
			n, e := col.CountDocuments(ctx, q)
			if e != nil {
				return 0, e
			}
			if n != int64(len(itemIDs)) {
				return 0, errors.New("选中记录已变化或不属于当前爬虫/任务，请刷新后重选")
			}
		}
		r, e := col.DeleteMany(ctx, q)
		if e != nil {
			return 0, e
		}
		return r.DeletedCount, nil
	}
	ds, e := LoadDataSource(ctx, s.DataSourceId)
	if e != nil {
		return 0, e
	}
	db, exists, e := maintenanceSQL(ctx, ds, s.ColName)
	if e != nil || !exists {
		return 0, e
	}
	if len(tids) > 10000 {
		return 0, errors.New("涉及任务过多，请按任务分批删除")
	}
	args := []interface{}{}
	conditions := []string{}
	bindIDs := func(name string, values []primitive.ObjectID) {
		parts := []string{}
		for _, v := range values {
			args = append(args, v.Hex())
			parts = append(parts, placeholder(ds, len(args)))
		}
		conditions = append(conditions, name+" IN ("+strings.Join(parts, ",")+")")
	}
	if tids != nil {
		bindIDs("_tid", tids)
	}
	if len(itemIDs) > 0 {
		bindIDs("_id", itemIDs)
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return 0, PublicError(e)
	}
	defer tx.Rollback()
	r, e := tx.ExecContext(ctx, "DELETE FROM "+qualified(ds, s.ColName)+where, args...)
	if e != nil {
		return 0, PublicError(e)
	}
	n, e := r.RowsAffected()
	if e != nil {
		return 0, PublicError(e)
	}
	if len(itemIDs) > 0 && n != int64(len(itemIDs)) {
		return 0, errors.New("选中记录已变化或不属于当前爬虫/任务，整批已回滚")
	}
	if e = tx.Commit(); e != nil {
		return 0, PublicError(e)
	}
	return n, nil
}
func UnownedResults(ctx context.Context, s *models.ResultSinkSnapshot, tids []primitive.ObjectID) (int64, error) {
	if e := ValidateSnapshot(ctx, s); e != nil {
		return 0, e
	}
	if s.DataSourceId.IsZero() {
		return mongo.GetMongoCol(s.ColName).GetCollection().CountDocuments(ctx, bson.M{"_tid": bson.M{"$nin": tids}})
	}
	ds, e := LoadDataSource(ctx, s.DataSourceId)
	if e != nil {
		return 0, e
	}
	db, exists, e := maintenanceSQL(ctx, ds, s.ColName)
	if e != nil || !exists {
		return 0, e
	}
	args := []interface{}{}
	places := ""
	for i, id := range tids {
		if i > 0 {
			places += ","
		}
		places += placeholder(ds, i+1)
		args = append(args, id.Hex())
	}
	where := ""
	if len(tids) > 0 {
		where = " WHERE _tid IS NULL OR _tid NOT IN (" + places + ")"
	}
	var n int64
	e = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+qualified(ds, s.ColName)+where, args...).Scan(&n)
	return n, PublicError(e)
}
func DropResultTable(ctx context.Context, s *models.ResultSinkSnapshot) (int64, error) {
	if e := ValidateSnapshot(ctx, s); e != nil {
		return 0, e
	}
	n, e := CountResults(ctx, s, primitive.NilObjectID)
	if e != nil {
		return 0, e
	}
	if s.DataSourceId.IsZero() {
		e = mongo.GetMongoCol(s.ColName).GetCollection().Drop(ctx)
		var cmd mongo2.CommandError
		if errors.As(e, &cmd) && cmd.Code == 26 {
			e = nil
		}
		if e == nil {
			mongoIndexCache.Lock()
			delete(mongoIndexCache.names, s.ColName)
			mongoIndexCache.Unlock()
		}
		return n, e
	}
	ds, e := LoadDataSource(ctx, s.DataSourceId)
	if e != nil {
		return 0, e
	}
	db, exists, e := maintenanceSQL(ctx, ds, s.ColName)
	if e != nil || !exists {
		return 0, e
	}
	_, e = db.ExecContext(ctx, "DROP TABLE "+qualified(ds, s.ColName))
	if e != nil {
		return 0, fmt.Errorf("删除结果表失败：%w", PublicError(e))
	}
	return n, nil
}
