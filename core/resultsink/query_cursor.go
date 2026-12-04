package resultsink

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/db/mongo"
	"encoding/json"
	"errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"strings"
	"time"
)

// CursorList never COUNTs or OFFSETs. _id is a stable ordering key, not event time.
// before_id is the last returned _id; new records above it do not shift later pages.
type CursorList struct {
	Data       []bson.M `json:"data"`
	HasMore    bool     `json:"has_more"`
	NextCursor string   `json:"next_cursor"`
}

func CursorFilter(filter bson.M, before string) (bson.M, error) {
	if before == "" {
		return filter, nil
	}
	id, err := primitive.ObjectIDFromHex(before)
	if err != nil {
		return nil, errors.New("before_id must be a 24-character ObjectID")
	}
	return bson.M{"$and": []bson.M{filter, {"_id": bson.M{"$lt": id}}}}, nil
}
func QueryCursor(ctx context.Context, sink *models.ResultSinkSnapshot, tid primitive.ObjectID, filter bson.M, before string, size int) (CursorList, error) {
	out := CursorList{Data: []bson.M{}}
	if size < 1 || size > 1000 {
		return out, errors.New("cursor size must be 1..1000")
	}
	q, err := CursorFilter(filter, before)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if err = ValidateSnapshot(ctx, sink); err != nil {
		return out, err
	}
	if sink.DataSourceId.IsZero() {
		if !tid.IsZero() {
			q = bson.M{"$and": []bson.M{{"_tid": tid}, q}}
		}
		col := mongo.GetMongoCol(sink.ColName).GetCollection()
		cur, e := col.Find(ctx, q, options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(int64(size+1)))
		if e != nil {
			return out, e
		}
		defer cur.Close(ctx)
		if e = cur.All(ctx, &out.Data); e != nil {
			return out, e
		}
	} else {
		ds, e := LoadDataSource(ctx, sink.DataSourceId)
		if e != nil {
			return out, e
		}
		db, e := pooledSQL(ctx, ds)
		if e != nil {
			return out, e
		}
		exists, e := tableExists(ctx, db, ds, sink.ColName)
		if e != nil {
			return out, e
		}
		if !exists {
			return out, nil
		}
		var policy *mysqlPolicy
		if ds.Type == "mysql" {
			policy, e = readMySQLPolicy(ctx, db, ds, sink.ColName)
			if e != nil {
				return out, e
			}
		}
		where, args, e := compileFilterWithPolicy(ds, q, tid, policy)
		if e != nil {
			return out, e
		}
		rows, e := db.QueryContext(ctx, "SELECT _id,_tid,data FROM "+qualified(ds, sink.ColName)+where+" ORDER BY _id DESC LIMIT "+placeholder(ds, len(args)+1), append(args, size+1)...)
		if e != nil {
			return out, PublicError(e)
		}
		defer rows.Close()
		for rows.Next() {
			var id, task string
			var raw []byte
			if e = rows.Scan(&id, &task, &raw); e != nil {
				return out, PublicError(e)
			}
			item := bson.M{}
			if e = json.Unmarshal(raw, &item); e != nil {
				return out, errors.New("invalid stored result JSON")
			}
			item["_id"] = id
			item["_tid"] = task
			out.Data = append(out.Data, item)
		}
		if e = rows.Err(); e != nil {
			return out, PublicError(e)
		}
	}
	out.HasMore = len(out.Data) > size
	if out.HasMore {
		out.Data = out.Data[:size]
	}
	if out.HasMore && len(out.Data) > 0 {
		value := out.Data[len(out.Data)-1]["_id"]
		if id, ok := value.(primitive.ObjectID); ok {
			out.NextCursor = id.Hex()
		} else {
			out.NextCursor, _ = value.(string)
		}
	}
	return out, nil
}

// CountSQL is used by reconciliation; a missing table is not silently interpreted as data loss.
func CountSQL(ctx context.Context, ds *models.ResultDataSourceV2, table string, tid primitive.ObjectID) (int64, error) {
	if err := ValidateIdentifier(table); err != nil {
		return 0, err
	}
	db, err := pooledSQL(ctx, ds)
	if err != nil {
		return 0, err
	}
	exists, err := tableExists(ctx, db, ds, table)
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, errors.New("result table is missing; statistics were not reset")
	}
	where, args, err := CompileFilter(ds, bson.M{}, tid)
	if err != nil {
		return 0, err
	}
	var n int64
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+qualified(ds, table)+where, args...).Scan(&n)
	return n, PublicError(err)
}

// Read-only schema information; no credentials or arbitrary database/table override.
func Policy(ctx context.Context, sink *models.ResultSinkSnapshot) (map[string]interface{}, error) {
	if err := ValidateSnapshot(ctx, sink); err != nil {
		return nil, err
	}
	out := map[string]interface{}{"type": "mongo", "table": sink.ColName, "managed": false}
	if sink.DataSourceId.IsZero() {
		return out, nil
	}
	ds, err := LoadDataSource(ctx, sink.DataSourceId)
	if err != nil {
		return nil, err
	}
	out["type"] = ds.Type
	if ds.Type != "mysql" {
		return out, nil
	}
	db, err := pooledSQL(ctx, ds)
	if err != nil {
		return nil, err
	}
	exists, err := tableExists(ctx, db, ds, sink.ColName)
	if err != nil {
		return nil, err
	}
	if !exists {
		return out, nil
	}
	p, err := readMySQLPolicy(ctx, db, ds, sink.ColName)
	if err != nil {
		return nil, err
	}
	if p != nil {
		out["managed"] = true
		out["policy"] = p
	}
	return out, nil
}

// Text is included only as an explicit preview; stored payloads are never truncated.
func PreviewRows(rows []bson.M, limit int) []bson.M {
	out := make([]bson.M, len(rows))
	for i, row := range rows {
		copy := bson.M{}
		for key, value := range row {
			if text, ok := value.(string); ok && len([]rune(text)) > limit && !strings.HasPrefix(key, "_") {
				value = string([]rune(text)[:limit]) + "…"
			}
			copy[key] = value
		}
		out[i] = copy
	}
	return out
}
