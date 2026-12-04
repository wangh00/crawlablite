package resultsink

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"encoding/json"
	"errors"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrResultNotFound = errors.New("result not found in this scope")

func ReadResult(ctx context.Context, sink *models.ResultSinkSnapshot, tid primitive.ObjectID, item string) (bson.M, error) {
	id, e := primitive.ObjectIDFromHex(item)
	if e != nil || id.IsZero() {
		return nil, errors.New("invalid result id")
	}
	out, e := QueryCursor(ctx, sink, tid, bson.M{"_id": id}, "", 1)
	if e != nil {
		return nil, e
	}
	if len(out.Data) == 0 {
		return nil, ErrResultNotFound
	}
	return out.Data[0], nil
}

// Summaries limit response/display size, not stored data or the SQL row read size.
// Metadata lives beside rows: business keys can never collide with preview markers.
func SummarizeRows(rows []bson.M, limit int) ([]bson.M, map[string][]string) {
	out := make([]bson.M, 0, len(rows))
	fields := map[string][]string{}
	for _, row := range rows {
		copy := bson.M{}
		keys := []string{}
		for k, v := range row {
			if k == "_id" || k == "_tid" || k == "_h" {
				copy[k] = v
				continue
			}
			text, isText := v.(string)
			if !isText && v != nil {
				switch v.(type) {
				case bson.M, map[string]interface{}, bson.D, bson.A, []interface{}:
					raw, _ := json.Marshal(v)
					text = string(raw)
					isText = true
					keys = append(keys, k)
				}
			}
			if isText {
				runes := []rune(text)
				if len(runes) > limit {
					text = string(runes[:limit]) + "…"
					if _, ok := v.(string); ok {
						keys = append(keys, k)
					}
				}
				v = text
			}
			copy[k] = v
		}
		if len(keys) > 0 {
			id := fmt.Sprint(row["_id"])
			if oid, ok := row["_id"].(primitive.ObjectID); ok {
				id = oid.Hex()
			}
			fields[id] = keys
		}
		out = append(out, copy)
	}
	return out, fields
}
