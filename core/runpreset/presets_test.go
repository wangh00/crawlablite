package runpreset

import (
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"strings"
	"testing"
)

func TestPresetNormalizationAndBoundaries(t *testing.T) {
	p := Preset{Name: "  增量测试  ", UseArgs: true, Args: []string{"--label", "中文 空格", ""}, TimeoutSeconds: 60}
	out, e := Normalize([]Preset{p})
	if e != nil {
		t.Fatal(e)
	}
	if out[0].Name != "增量测试" || out[0].ID == "" || out[0].Args[1] != "中文 空格" || out[0].Args[2] != "" {
		t.Fatal(out)
	}
	out[0].Args[0] = "changed"
	if p.Args[0] != "--label" {
		t.Fatal("input mutated")
	}
	bad := []Preset{{Name: ""}, {Name: "x", ID: "bad"}, {Name: "x", TimeoutSeconds: -1}, {Name: "x", TimeoutSeconds: 604801}, {Name: "x", UseArgs: true, Args: []string{"a\x00b"}}, {Name: "x", Param: `--name "unclosed`}, {Name: strings.Repeat("中", 61)}, {Name: "line\nbreak"}, {Name: "x", Param: strings.Repeat("a", 65537)}}
	for _, b := range bad {
		if _, e := Normalize([]Preset{b}); e == nil {
			t.Fatalf("invalid preset accepted: %#v", b)
		}
	}
	if _, e := Normalize(make([]Preset, 21)); e == nil {
		t.Fatal("too many presets")
	}
	if _, e := Normalize([]Preset{{Name: "same"}, {Name: " SAME "}}); e == nil {
		t.Fatal("duplicate names")
	}
	id := primitive.NewObjectID().Hex()
	if _, e := Normalize([]Preset{{ID: id, Name: "a"}, {ID: id, Name: "b"}}); e == nil {
		t.Fatal("duplicate ids")
	}
	if out, e := Normalize(nil); e != nil || out == nil {
		t.Fatal("nil list must be []")
	}
}
func TestPresetTextDoesNotExecuteAndUnusedArgsAreRemoved(t *testing.T) {
	out, e := Normalize([]Preset{{Name: "文本", Param: `--name "中文 空格" --empty "" ; echo not-executed`, Args: []string{"ignored"}}})
	if e != nil {
		t.Fatal(e)
	}
	if len(out[0].Args) != 0 || !strings.Contains(out[0].Param, "echo not-executed") {
		t.Fatal("unexpected text mutation")
	}
}
func TestPresetRevisionQuery(t *testing.T) {
	id := primitive.NewObjectID()
	q := RevisionQuery(id, 0)
	if q["_id"] != id || len(q["$or"].([]bson.M)) != 2 {
		t.Fatal("missing initial CAS")
	}
	q = RevisionQuery(id, 3)
	if q["run_preset_revision"] != int64(3) || q["$or"] != nil {
		t.Fatal("missing revision CAS")
	}
}
