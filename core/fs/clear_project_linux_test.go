//go:build linux

package fs

import (
	"strings"
	"testing"
)

func TestProjectClearMountBoundaries(t *testing.T) {
	root := "/workspace/" + clearFixtureID
	row := func(target string) string { return "42 1 0:1 / " + target + " rw,relatime - ext4 /dev/fixture rw\n" }
	for _, target := range []string{root, root + "/nas", root + "/sub\\040folder/nas"} {
		if err := projectMountsFrom(root, strings.NewReader(row(target))); err == nil {
			t.Fatal("nested mount accepted", target)
		}
	}
	if err := projectMountsFrom(root, strings.NewReader(row("/workspace")+row(root+"-other/nas")+row("/mnt/storage/nas"))); err != nil {
		t.Fatal("unrelated/ancestor mount rejected", err)
	}
	if err := projectMountsFrom(root, strings.NewReader("invalid mountinfo")); err == nil {
		t.Fatal("invalid mount table accepted")
	}
}
