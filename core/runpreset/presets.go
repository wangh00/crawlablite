package runpreset

import (
	"crawlablite.local/core/sys_exec"
	"encoding/json"
	"errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"strings"
	"unicode/utf8"
)

// Parameter presets never override the command, node selection, priority or result sink.
type Preset struct {
	ID             string   `json:"id" bson:"id"`
	Name           string   `json:"name" bson:"name"`
	Param          string   `json:"param" bson:"param"`
	UseArgs        bool     `json:"use_args" bson:"use_args"`
	Args           []string `json:"args" bson:"args"`
	TimeoutSeconds int      `json:"timeout_seconds" bson:"timeout_seconds"`
}
type State struct {
	Presets  []Preset `json:"presets" bson:"run_presets"`
	Revision int64    `json:"revision" bson:"run_preset_revision"`
}

func Normalize(input []Preset) ([]Preset, error) {
	if len(input) > 20 {
		return nil, errors.New("at most 20 presets per spider")
	}
	out := make([]Preset, 0, len(input))
	names := map[string]bool{}
	ids := map[string]bool{}
	for _, p := range input {
		p.Name = strings.TrimSpace(p.Name)
		if p.Name == "" || utf8.RuneCountInString(p.Name) > 60 || strings.ContainsAny(p.Name, "\x00\r\n") {
			return nil, errors.New("preset name must contain 1..60 characters, without control line breaks")
		}
		key := strings.ToLower(p.Name)
		if names[key] {
			return nil, errors.New("preset names must be unique")
		}
		names[key] = true
		if p.ID == "" {
			p.ID = primitive.NewObjectID().Hex()
		}
		id, err := primitive.ObjectIDFromHex(p.ID)
		if err != nil || id.IsZero() {
			return nil, errors.New("invalid preset id")
		}
		p.ID = id.Hex()
		if ids[p.ID] {
			return nil, errors.New("duplicate preset id")
		}
		ids[p.ID] = true
		if p.TimeoutSeconds < 0 || p.TimeoutSeconds > 604800 {
			return nil, errors.New("timeout must be 0..604800 seconds")
		}
		if len(p.Param) > 65536 || strings.ContainsRune(p.Param, 0) {
			return nil, errors.New("invalid or oversized parameter text")
		}
		if p.UseArgs {
			if err = sys_exec.ValidateArguments(p.Args); err != nil {
				return nil, err
			}
			p.Args = append([]string{}, p.Args...)
			p.Param = ""
		} else {
			if strings.TrimSpace(p.Param) != "" {
				args, e := sys_exec.SplitCommand("preset " + p.Param)
				if e != nil {
					return nil, e
				}
				if e = sys_exec.ValidateArguments(args[1:]); e != nil {
					return nil, e
				}
			}
			p.Args = []string{}
		}
		out = append(out, p)
	}
	raw, _ := json.Marshal(out)
	if len(raw) > 240*1024 {
		return nil, errors.New("presets exceed 240 KiB")
	}
	return out, nil
}
func RevisionQuery(id primitive.ObjectID, revision int64) bson.M {
	q := bson.M{"_id": id, "run_preset_revision": revision}
	if revision == 0 {
		delete(q, "run_preset_revision")
		q["$or"] = []bson.M{{"run_preset_revision": 0}, {"run_preset_revision": bson.M{"$exists": false}}}
	}
	return q
}
