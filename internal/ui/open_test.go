package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Ctrl+O takes a path to a .rb file anywhere; a plain name is still a set.
func TestCtrlOOpensARbFileFromAnywhere(t *testing.T) {
	a := viewApp(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "tune.rb")
	if err := os.WriteFile(file, []byte("play 60\nsleep 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.loadSet(file)
	if !strings.Contains(a.ed.Text(), "play 60") {
		t.Fatalf("the file's code should be in the editor, got %q", a.ed.Text())
	}
	if a.setFile != file || a.setName != "tune" {
		t.Errorf("the open file is %q named %q", a.setFile, a.setName)
	}

	// a path with no folder is a set name, as before
	before := a.ed.Text()
	a.loadSet("no-such-set")
	if a.ed.Text() != before {
		t.Error("a missing set should leave the editor alone")
	}

	// only .rb files open by path
	txt := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(txt, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.loadSet(txt)
	if strings.Contains(a.ed.Text(), "hi") {
		t.Error("a .txt file should not open")
	}
	if !isPath("~/x.rb") || !isPath("./x.rb") || !isPath("a/b") || isPath("kit") || isPath("kit.rb") {
		t.Error("isPath should tell paths from set names")
	}
}
