package main

import (
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

const sampleDiff = `diff --git a/src/a.c b/src/a.c
index 1111111..2222222 100644
--- a/src/a.c
+++ b/src/a.c
@@ -1,4 +1,4 @@
 one
-two
+TWO
 three
 four
@@ -10,3 +10,4 @@ int main(void) {
 ten
+ten and a half
 eleven
 twelve
diff --git a/new.txt b/new.txt
new file mode 100644
index 0000000..3333333
--- /dev/null
+++ b/new.txt
@@ -0,0 +1,2 @@
+hello
+world
diff --git a/img.png b/img.png
index 4444444..5555555 100644
Binary files a/img.png and b/img.png differ
`

var headOnly = []Base{{Ref: "HEAD", Label: "HEAD"}}

func staticLoad(diff string) func(string) ([]DiffFile, error) {
	return func(string) ([]DiffFile, error) { return ParseDiff(diff), nil }
}

type memoryDrafts struct {
	comments []*Comment
	saved    []*Comment
	saves    int
}

func (m *memoryDrafts) Load() ([]*Comment, error) {
	return m.comments, nil
}

func (m *memoryDrafts) Save(comments []*Comment) error {
	m.saved = append([]*Comment(nil), comments...)
	m.saves++
	return nil
}

type fakeClock struct {
	t time.Time
}

func (c *fakeClock) now() time.Time {
	return c.t
}

type harness struct {
	t      *testing.T
	app    *App
	drafts *memoryDrafts
	sent   []string
	clock  *fakeClock
}

func newHarness(t *testing.T, width, height int, comments ...*Comment) *harness {
	t.Helper()
	h := &harness{t: t, drafts: &memoryDrafts{comments: comments}, clock: &fakeClock{t: time.Unix(1_000_000, 0)}}
	app, err := NewApp(AppOptions{
		Bases:  headOnly,
		Load:   staticLoad(sampleDiff),
		Drafts: h.drafts,
		Send: func(text string) error {
			h.sent = append(h.sent, text)
			return nil
		},
		Now: h.clock.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	h.app = app
	h.resize(width, height)
	return h
}

func (h *harness) resize(width, height int) {
	h.app.Update(tea.WindowSizeMsg{Width: width, Height: height})
	h.app.Render()
}

func keyMsg(name string) tea.KeyPressMsg {
	switch name {
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	}
	if rest, ok := strings.CutPrefix(name, "ctrl+"); ok {
		return tea.KeyPressMsg{Code: rune(rest[0]), Mod: tea.ModCtrl}
	}
	r := []rune(name)[0]
	return tea.KeyPressMsg{Code: r, Text: name}
}

func (h *harness) press(names ...string) {
	for _, name := range names {
		h.app.Update(keyMsg(name))
		h.app.Render()
	}
}

func (h *harness) typeText(text string) {
	for _, r := range text {
		h.press(string(r))
	}
}

func (h *harness) mouse(msg tea.MouseMsg) {
	h.app.Update(msg)
	h.app.Render()
}

func (h *harness) click(x, y int, mod tea.KeyMod) {
	h.mouse(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft, Mod: mod})
	h.mouse(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
}

func (h *harness) screen() []string {
	return strings.Split(h.app.Render(), "\n")
}

var csi = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)

func (h *harness) plain() []string {
	lines := h.screen()
	for i, line := range lines {
		lines[i] = csi.ReplaceAllString(line, "")
	}
	return lines
}

func (h *harness) assertFits(width, height int) {
	h.t.Helper()
	lines := h.screen()
	if len(lines) != height {
		h.t.Fatalf("screen has %d lines, want %d", len(lines), height)
	}
	for i, line := range lines {
		if w := ansi.StringWidth(line); w > width {
			h.t.Fatalf("line %d is %d wide, want at most %d: %q", i, w, width, csi.ReplaceAllString(line, ""))
		}
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func (h *harness) selection() [2]int {
	first, last := h.app.Selection()
	return [2]int{first, last}
}
