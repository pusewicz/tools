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
	text := ReviewMessage(comments, Base{Ref: "HEAD", Label: "HEAD"}, nil)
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
	repo, err := OpenRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	files, err := repo.Files("HEAD")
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
	old, ok := repo.Source("HEAD", "a.txt", true)
	assertEqual(t, ok, true)
	assertEqual(t, old, "1\n2\n")
	current, ok := repo.Source("HEAD", "a.txt", false)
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
	h := NewHighlighter(func(_, _ string, old bool) (string, bool) { return cSource, !old })
	first := h.Segments("HEAD", "x.c", false, 1, "int main(void) {")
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
	third := h.Segments("HEAD", "x.c", false, 3, "     b */")
	if third == nil || third[len(third)-1].FG != tokenColors[chromaComment()] {
		t.Fatalf("comment continuation not coloured: %#v", third)
	}
}

func TestHighlighterFallsBack(t *testing.T) {
	h := NewHighlighter(func(_, _ string, old bool) (string, bool) { return cSource, !old })
	if h.Segments("HEAD", "x.c", false, 4, "  return 1;") != nil {
		t.Fatal("mismatched text should fall back")
	}
	if h.Segments("HEAD", "x.c", true, 1, "int main(void) {") != nil {
		t.Fatal("missing source should fall back")
	}
}

func TestParseArgs(t *testing.T) {
	parsed, err := parseArgs([]string{"main"})
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, parsed.ref, "main")
	parsed, _ = parseArgs(nil)
	assertEqual(t, parsed.ref, "HEAD")
	parsed, _ = parseArgs([]string{"-b"})
	assertEqual(t, parsed.branch, true)
	assertEqual(t, parsed.ref, "HEAD")
	if _, err := parseArgs([]string{"--branch", "main"}); err == nil {
		t.Fatal("REF and --branch accepted together")
	}
	parsed, err = parseArgs([]string{"--output", "out.md", "--target=block:1", "main"})
	if err == nil {
		t.Fatal("--output and --target accepted together")
	}
	parsed, err = parseArgs([]string{"--output", "out.md", "main"})
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, parsed.output, "out.md")
	assertEqual(t, parsed.ref, "main")
	parsed, _ = parseArgs([]string{"--target=block:1"})
	assertEqual(t, parsed.target, "block:1")
	for _, bad := range [][]string{{"--output"}, {"--target="}} {
		if _, err := parseArgs(bad); err == nil {
			t.Fatalf("%v accepted", bad)
		}
	}
	parsed, _ = parseArgs([]string{"--help"})
	assertEqual(t, parsed.help, true)
	if _, err := parseArgs([]string{"a", "b"}); err == nil {
		t.Fatal("two refs accepted")
	}
	if _, err := parseArgs([]string{"--at"}); err == nil {
		t.Fatal("unknown option accepted")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBranchBaseInALinkedWorktree(t *testing.T) {
	root := t.TempDir()
	origin := filepath.Join(root, "origin")
	work := filepath.Join(root, "work")
	tree := filepath.Join(root, "tree")
	git(t, root, "init", "-q", "-b", "main", origin)
	writeFile(t, filepath.Join(origin, "a.txt"), "1\n2\n")
	git(t, origin, "add", ".")
	git(t, origin, "commit", "-qm", "init")
	git(t, root, "clone", "-q", origin, work)
	git(t, work, "worktree", "add", "-q", "-b", "feature", tree)
	writeFile(t, filepath.Join(tree, "a.txt"), "1\nTWO\n")
	git(t, tree, "commit", "-qam", "change")
	writeFile(t, filepath.Join(tree, "c.txt"), "new\n")

	repo, err := OpenRepo(tree)
	if err != nil {
		t.Fatal(err)
	}
	branch, err := repo.DefaultBranch()
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, branch, "origin/main")
	base, err := repo.BranchBase("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(base.Label, "origin/main (merge base ") {
		t.Fatal(base.Label)
	}
	files, err := repo.Files(base.Ref)
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, len(files), 2)
	assertEqual(t, files[0].Path, "a.txt")
	assertEqual(t, files[0].Status, StatusModified)
	assertEqual(t, files[1].Path, "c.txt")
	assertEqual(t, files[1].Status, StatusUntracked)
	uncommitted, err := repo.Files("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, len(uncommitted), 1)
	old, ok := repo.Source(base.Ref, "a.txt", true)
	assertEqual(t, ok, true)
	assertEqual(t, old, "1\n2\n")
	gitDir, err := repo.GitDir()
	if err != nil {
		t.Fatal(err)
	}
	mainDir, err := (&Repo{Root: work}).GitDir()
	if err != nil {
		t.Fatal(err)
	}
	if gitDir == mainDir || !strings.Contains(gitDir, "worktrees") {
		t.Fatalf("worktree drafts would share %s with %s", gitDir, mainDir)
	}

	mainRepo, err := OpenRepo(work)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mainRepo.BranchBase("HEAD"); err == nil {
		t.Fatal("main checkout got a branch base equal to HEAD")
	}
}

func TestDefaultBranchFallsBackToLocalAndFails(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "master")
	writeFile(t, filepath.Join(dir, "a.txt"), "1\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "init")
	repo, err := OpenRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	branch, err := repo.DefaultBranch()
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, branch, "master")
	git(t, dir, "branch", "-qm", "trunk")
	if _, err := repo.DefaultBranch(); err == nil {
		t.Fatal("found a default branch in a repository without one")
	}
}

func TestWriteOutboxReplacesTheFileWhole(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "review.md")
	writeFile(t, path, "old review that is longer")
	if err := WriteOutbox(path, "new"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, string(data), "new")
	entries, _ := os.ReadDir(dir)
	assertEqual(t, len(entries), 1)
	if err := WriteOutbox(filepath.Join(dir, "missing", "r.md"), "x"); err == nil {
		t.Fatal("wrote into a missing folder")
	}
}
