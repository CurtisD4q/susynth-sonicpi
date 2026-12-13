package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isolate gives a test its own sets folder and home folder.
func isolate(t *testing.T) (home string) {
	t.Helper()
	t.Setenv("SUSYNTH_SONICPI_DATA", t.TempDir())
	t.Setenv("SUSYNTH_SONICPI_CONFIG", t.TempDir())
	home = t.TempDir()
	t.Setenv("HOME", home)
	return home
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// ^O opens a .rb file anywhere, by any way of writing its path.
func TestOpenASetFromAnywhere(t *testing.T) {
	home := isolate(t)
	song := filepath.Join(home, "music", "dark trap.rb")
	write(t, song, "play 60\nsleep 1\n")
	wd, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(wd) })
	if err := os.Chdir(filepath.Join(home, "music")); err != nil {
		t.Fatal(err)
	}
	for _, typed := range []string{song, "~/music/dark trap.rb", "~/music/dark trap", "./dark trap.rb", "$HOME/music/dark trap.rb"} {
		a := testApp()
		a.loadSet(typed)
		if a.ed.Text() != "play 60\nsleep 1\n" || a.setFile != song || a.setName != "dark trap" || a.statusErr {
			t.Fatalf("%q: file %q name %q text %q status %q", typed, a.setFile, a.setName, a.ed.Text(), a.status)
		}
		if !strings.Contains(a.status, "from ~/music") {
			t.Errorf("%q: status %q does not say where it came from", typed, a.status)
		}
	}
}

// What cannot be a set is refused with why, and the editor keeps its code.
func TestOpenRefusesWhatIsNotASet(t *testing.T) {
	home := isolate(t)
	write(t, filepath.Join(home, "bin.rb"), "play\x00\xff")
	big := filepath.Join(home, "big.rb")
	write(t, big, strings.Repeat("# x\n", maxSetBytes/4+1))
	os.MkdirAll(filepath.Join(home, "songs"), 0o755)
	for typed, why := range map[string]string{
		"~/songs":  "is a folder",
		"~/bin.rb": "not a text file",
		"~/big.rb": "too big",
		"~/nosuch": "no such file",
	} {
		a := testApp()
		before := a.ed.Text()
		a.loadSet(typed)
		if !a.statusErr || !strings.Contains(a.status, why) || a.ed.Text() != before {
			t.Errorf("%q: status %q, want %q, and the code kept", typed, a.status, why)
		}
	}
}

// A name with no / is still a saved set's.
func TestOpenBySetNameStillWorks(t *testing.T) {
	isolate(t)
	a := testApp()
	a.ed = newEditor("play 50\n")
	a.saveSet("groove")
	b := testApp()
	b.loadSet("groove")
	if b.ed.Text() != "play 50\n" || !inSetsFolder(b.setFile) || strings.Contains(b.status, "from ") {
		t.Fatalf("file %q status %q", b.setFile, b.status)
	}
}

// A set opened from elsewhere is saved back there: ^S offers its path. A
// path typed at ^S saves there, with .rb added.
func TestSaveGoesBackWhereTheSetCameFrom(t *testing.T) {
	home := isolate(t)
	song := filepath.Join(home, "music", "song.rb")
	write(t, song, "play 62\n")
	a := testApp()
	a.loadSet(song)
	a.ed = newEditor("play 64\n")
	a.handleKey(key{kind: kCtrl, r: 's'})
	if a.prompt == nil || string(a.prompt.buf) != "~/music/song.rb" {
		t.Fatalf("^S offers %v", a.prompt)
	}
	a.promptKey(key{kind: kEnter})
	if b, _ := os.ReadFile(song); string(b) != "play 64\n" || a.statusErr {
		t.Fatalf("saved %q, status %q", b, a.status)
	}
	a.saveSet("~/music/copy")
	if b, err := os.ReadFile(filepath.Join(home, "music", "copy.rb")); err != nil || string(b) != "play 64\n" {
		t.Fatalf("copy: %q %v", b, err)
	}
	a.saveSet("~/nowhere/song.rb")
	if !a.statusErr || !strings.Contains(a.status, "no folder") {
		t.Fatalf("into a missing folder: %q", a.status)
	}
	if _, err := os.Stat(filepath.Join(home, "nowhere")); err == nil {
		t.Fatal("a missing folder was made")
	}
}

// Tab completes paths to folders and .rb files, and saved sets' names.
func TestTabCompletes(t *testing.T) {
	home := isolate(t)
	write(t, filepath.Join(home, "songs", "dark trap.rb"), "")
	write(t, filepath.Join(home, "songs", "dawn.rb"), "")
	write(t, filepath.Join(home, "songs", "notes.txt"), "")
	write(t, filepath.Join(home, "songs", ".hidden.rb"), "")
	os.MkdirAll(filepath.Join(home, "songs", "drafts"), 0o755)
	write(t, filepath.Join(home, "songs", "drafts", "one.rb"), "")
	for _, c := range []struct {
		typed, want string
		fits        []string
	}{
		{"~/so", "~/songs/", nil},
		{"~/songs/d", "~/songs/d", []string{"dark trap.rb", "dawn.rb", "drafts/"}},
		{"~/songs/da", "~/songs/da", []string{"dark trap.rb", "dawn.rb"}},
		{"~/songs/dar", "~/songs/dark trap.rb", nil},
		{"~/songs/dr", "~/songs/drafts/", nil},
		{"~/songs/drafts/", "~/songs/drafts/one.rb", nil},
		{"~/songs/n", "~/songs/n", nil}, // notes.txt is not a set
		{"~/songs/.h", "~/songs/.hidden.rb", nil},
		{"~/nosuch/x", "~/nosuch/x", nil},
	} {
		got, fits := complete(c.typed)
		if got != c.want || strings.Join(fits, "|") != strings.Join(c.fits, "|") {
			t.Errorf("%q: %q %q, want %q %q", c.typed, got, fits, c.want, c.fits)
		}
	}
	a := testApp()
	a.ed = newEditor("play 1\n")
	a.saveSet("groove")
	a.saveSet("grime")
	if got, fits := complete("gr"); got != "gr" || len(fits) != 2 {
		t.Errorf("set names: %q %q", got, fits)
	}
	if got, _ := complete("groo"); got != "groove" {
		t.Errorf("set name: %q", got)
	}
	// in the ^O question, Tab fills it in
	a.handleKey(key{kind: kCtrl, r: 'o'})
	for _, r := range "~/songs/dar" {
		a.promptKey(key{kind: kRune, r: r})
	}
	a.promptKey(key{kind: kTab})
	a.promptKey(key{kind: kEnter})
	if a.setFile != filepath.Join(home, "songs", "dark trap.rb") {
		t.Fatalf("^O, Tab, Enter opened %q (%s)", a.setFile, a.status)
	}
}

// Only a set in the sets folder is opened again at the next start.
func TestOnlyASavedSetIsReopened(t *testing.T) {
	home := isolate(t)
	song := filepath.Join(home, "song.rb")
	write(t, song, "play 1\n")
	if inSetsFolder(song) {
		t.Fatal("a file in the home folder is not a saved set")
	}
	p, _ := setPath("groove")
	if !inSetsFolder(p) {
		t.Fatal("a saved set is")
	}
}
