package resultsink

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"errors"
	"strings"
	"time"
)

func SamePhysicalSQLTarget(ctx context.Context, a, b *models.ResultSinkSnapshot) (bool, error) {
	x, e := LoadDataSource(ctx, a.DataSourceId)
	if e != nil {
		return false, e
	}
	y, e := LoadDataSource(ctx, b.DataSourceId)
	if e != nil {
		return false, e
	}
	if x.Type != y.Type || !strings.EqualFold(a.ColName, b.ColName) || !strings.EqualFold(x.Database, y.Database) || x.Type == "postgresql" && x.Schema != y.Schema {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	identity := func(ds *models.ResultDataSourceV2) (string, error) {
		db, e := pooledSQL(ctx, ds)
		if e != nil {
			return "", e
		}
		q := "SELECT @@server_uuid"
		if ds.Type == "postgresql" {
			q = "SELECT system_identifier::text FROM pg_control_system()"
		}
		var id string
		if e = db.QueryRowContext(ctx, q).Scan(&id); e != nil {
			return "", errors.New("无法验证数据库物理身份，不能确认跨数据源的结果表归属；请检查连接与元数据读取权限")
		}
		if id == "" {
			return "", errors.New("database identity is empty")
		}
		database, table := ds.Database, a.ColName
		if ds == y {
			table = b.ColName
		}
		if ds.Type == "mysql" {
			var fold int
			if e = db.QueryRowContext(ctx, "SELECT @@lower_case_table_names").Scan(&fold); e != nil {
				return "", PublicError(e)
			}
			if fold != 0 {
				database = strings.ToLower(database)
				table = strings.ToLower(table)
			}
		}
		schema := ds.Schema
		if ds.Type == "mysql" {
			schema = ""
		}
		return id + "|" + database + "|" + schema + "|" + table, nil
	}
	xid, e := identity(x)
	if e != nil {
		return false, e
	}
	yid, e := identity(y)
	if e != nil {
		return false, e
	}
	return xid == yid, nil
}
