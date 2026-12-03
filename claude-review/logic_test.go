package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestParseDiff(t *testing.T) {
	files := ParseDiff(sampleDiff)
	var paths []string
	var statuses []FileStatus
	for _, f := range files {
		paths = append(paths, f.Path)
		statuses = append(statuses, f.Status)
	}
	if !reflect.DeepEqual(paths, []string{"src/a.c", "new.txt", "img.png"}) {
		t.Fatal(paths)
	}
	if !reflect.DeepEqual(statuses, []FileStatus{StatusModified, StatusAdded, StatusModified}) {
		t.Fatal(statuses)
	}
	rows := files[0].Rows
	var kinds []RowKind
	for _, r := range rows {
		kinds = append(kinds, r.Kind)
	}
	want := []RowKind{RowHunk, RowContext, RowDel, RowAdd, RowContext, RowContext, RowHunk, RowContext, RowAdd, RowContext, RowContext}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatal(kinds)
	}
	assertEqual(t, rows[2].Key(), Key{2, 0})
	assertEqual(t, rows[3].Key(), Key{0, 2})
	assertEqual(t, rows[4].Key(), Key{3, 3})
	assertEqual(t, rows[8].Key(), Key{0, 11})
	assertEqual(t, rows[8].Text, "ten and a half")
	assertEqual(t, files[2].Rows[0].Kind, RowMeta)
}

func TestUntrackedFile(t *testing.T) {
	file := UntrackedFile("x.rb", []byte("a\nb\n"))
	assertEqual(t, file.Status, StatusUntracked)
	var keys []Key
	for _, r := range file.Rows {
		if r.Selectable() {
			keys = append(keys, r.Key())
		}
	}
	if !reflect.DeepEqual(keys, []Key{{0, 1}, {0, 2}}) {
		t.Fatal(keys)
	}
	binary := UntrackedFile("x.bin", []byte("a\x00b"))
	assertEqual(t, len(binary.Rows), 1)
	assertEqual(t, binary.Rows[0].Kind, RowMeta)
}

func TestLabelAndSnippet(t *testing.T) {
	rows := ParseDiff(sampleDiff)[0].Rows
	assertEqual(t, Label("src/a.c", rows[1:4]), "src/a.c:1-2")
	assertEqual(t, Label("src/a.c", rows[8:9]), "src/a.c:11")
	assertEqual(t, Label("src/a.c", rows[2:3]), "src/a.c (deleted, old 2)")
	assertEqual(t, Snippet(rows[1:4]), " one\n-two\n+TWO")
}

func TestReviewMessage(t *testing.T) {
	comments := []*Comment{
		{Path: "a.c", From: Key{1, 1}, To: Key{1, 1}, Label: "a.c:1", Snippet: " one", Text: "Rename"},
		{Label: "General", Text: "Add tests"},
	}
	text := ReviewMessage(comments, "HEAD")
	for _, want := range []string{"2 comments", "## 1. a.c:1\n```diff\n one\n```\nRename", "## 2. General\nAdd tests"} {
		if !strings.Contains(text, want) {
			t.Fatalf("message lacks %q:\n%s", want, text)
		}
	}
}

func TestFileDraftsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "d.json")
	drafts := FileDrafts{Path: path}
	comment := &Comment{Path: "a", From: Key{1, 1}, To: Key{2, 2}, Label: "a:1-2", Snippet: " x", Text: "t"}
	if err := drafts.Save([]*Comment{comment}); err != nil {
		t.Fatal(err)
	}
	loaded, err := drafts.Load()
	if err != nil || len(loaded) != 1 || *loaded[0] != *comment {
		t.Fatalf("%v %v", loaded, err)
	}
	if err := drafts.Save(nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("draft file not removed")
	}
	loaded, err = drafts.Load()
	if err != nil || len(loaded) != 0 {
		t.Fatalf("%v %v", loaded, err)
	}
}

func TestFileDraftsReadsRubyFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "d.json")
	ruby := `{"comments":[{"path":"f.txt","from":[15,null],"to":[null,15],"label":"f.txt:15","snippet":"-15\n+x","text":"Why?"},{"path":null,"from":null,"to":null,"label":"General","snippet":null,"text":"Hi"}]}`
	if err := os.WriteFile(path, []byte(ruby), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := FileDrafts{Path: path}.Load()
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, loaded[0].From, Key{15, 0})
	assertEqual(t, loaded[0].To, Key{0, 15})
	assertEqual(t, loaded[1].General(), true)
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	command.Env = cleanGitEnv()
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func cleanGitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			env = append(env, kv)
		}
	}
	return env
}

func TestRepoFiles(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\n2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "init")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\nTWO\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := OpenRepo(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	files, err := repo.Files()
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, len(files), 2)
	assertEqual(t, files[0].Path, "a.txt")
	assertEqual(t, files[0].Status, StatusModified)
	assertEqual(t, files[1].Path, "b.txt")
	assertEqual(t, files[1].Status, StatusUntracked)
	gitDir, err := repo.GitDir()
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(gitDir); err != nil || !info.IsDir() {
		t.Fatal(gitDir)
	}
	old, ok := repo.Source("a.txt", true)
	assertEqual(t, ok, true)
	assertEqual(t, old, "1\n2\n")
	current, ok := repo.Source("a.txt", false)
	assertEqual(t, ok, true)
	assertEqual(t, current, "1\nTWO\n")
}

func TestSpliceReplacesColumnsAndKeepsStyle(t *testing.T) {
	base := renderLine([]Segment{seg("abcdefghij", fgAdd)}, 10, bgCursor)
	out := splice(base, 2, "XYZ")
	assertEqual(t, ansi.Strip(out), "abXYZfghij")
	after := out[strings.Index(out, "XYZ"):]
	if !strings.Contains(after, bgCursor) {
		t.Fatalf("background lost after the insert: %q", after)
	}
}

func TestSpliceOverWideCharacter(t *testing.T) {
	out := splice("ab界cd", 3, "X")
	assertEqual(t, ansi.StringWidth(ansi.Strip(out)), 6)
	assertEqual(t, strings.Contains(ansi.Strip(out), "X"), true)
}

const cSource = "int main(void) {\n  /* a\n     b */\n  return 0;\n}\n"

func TestHighlighterColorsKeywordsAndMultilineComments(t *testing.T) {
	h := NewHighlighter(func(_ string, old bool) (string, bool) { return cSource, !old })
	first := h.Segments("x.c", false, 1, "int main(void) {")
	if first == nil {
		t.Fatal("no segments for line 1")
	}
	var keyword bool
	for _, s := range first {
		if s.Text == "int" && s.FG != fgPlain {
			keyword = true
		}
	}
	assertEqual(t, keyword, true)
	third := h.Segments("x.c", false, 3, "     b */")
	if third == nil || third[len(third)-1].FG != tokenColors[chromaComment()] {
		t.Fatalf("comment continuation not coloured: %#v", third)
	}
}

func TestHighlighterFallsBack(t *testing.T) {
	h := NewHighlighter(func(_ string, old bool) (string, bool) { return cSource, !old })
	if h.Segments("x.c", false, 4, "  return 1;") != nil {
		t.Fatal("mismatched text should fall back")
	}
	if h.Segments("x.c", true, 1, "int main(void) {") != nil {
		t.Fatal("missing source should fall back")
	}
}

func TestParseArgs(t *testing.T) {
	parsed, err := parseArgs([]string{"main", "--at", "src/a.c:12"})
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, parsed.ref, "main")
	assertEqual(t, *parsed.at, Location{Path: "src/a.c", Line: 12})
	parsed, _ = parseArgs([]string{"--at", "x"})
	assertEqual(t, parsed.ref, "HEAD")
	assertEqual(t, *parsed.at, Location{Path: "x", Line: 1})
}

func TestParseReviewURL(t *testing.T) {
	location, err := ParseReviewURL("claude-review:///Users/me/My%20Repo/src/a.c:42")
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, location, Location{Path: "/Users/me/My Repo/src/a.c", Line: 42})
	location, err = ParseReviewURL("claude-review:///tmp/x.go:")
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, location, Location{Path: "/tmp/x.go", Line: 1})
	if _, err := ParseReviewURL("claude-comment:///tmp/x.go:1"); err == nil {
		t.Fatal("wrong scheme accepted")
	}
	if _, err := ParseReviewURL("claude-review://relative/x.go:1"); err == nil {
		t.Fatal("relative path accepted")
	}
}

func TestParseArgsURL(t *testing.T) {
	parsed, err := parseArgs([]string{"--url", "claude-review:///a:1"})
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, parsed.url, "claude-review:///a:1")
}
