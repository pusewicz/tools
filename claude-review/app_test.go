package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/chroma/v2"
)

func chromaComment() chroma.TokenType {
	return chroma.Comment
}

func TestStartsOnFilesAndMovesBetweenFiles(t *testing.T) {
	h := newHarness(t, 100, 30)
	assertEqual(t, h.app.focus, FocusFiles)
	h.press("j")
	assertEqual(t, h.app.fileIndex, 1)
	h.press("G")
	assertEqual(t, h.app.fileIndex, 2)
	h.press("g", "g")
	assertEqual(t, h.app.fileIndex, 0)
}

func TestDiffNavigationSkipsHunkHeaders(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l")
	assertEqual(t, h.app.focus, FocusDiff)
	assertEqual(t, h.app.cursor, 1)
	h.press("j", "j", "j", "j", "j")
	assertEqual(t, h.app.cursor, 7)
	h.press("{")
	assertEqual(t, h.app.cursor, 1)
	h.press("}")
	assertEqual(t, h.app.cursor, 7)
	h.press("G")
	assertEqual(t, h.app.cursor, 10)
	h.press("g", "g")
	assertEqual(t, h.app.cursor, 1)
}

func TestVisualRangeCommentIsSavedAsDraft(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "v", "j", "j", "c")
	assertEqual(t, h.app.mode, ModeInsert)
	h.typeText("Why uppercase?")
	h.press("esc")
	assertEqual(t, h.app.mode, ModeNormal)
	comment := h.app.comments[0]
	assertEqual(t, comment.Label, "src/a.c:1-2")
	assertEqual(t, comment.Snippet, " one\n-two\n+TWO")
	assertEqual(t, comment.Text, "Why uppercase?")
	assertEqual(t, len(h.drafts.saved), 1)
	assertEqual(t, h.drafts.saved[0], comment)
}

func TestCOnCommentedLineEditsAndDDDeletes(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "j", "c")
	h.typeText("first")
	h.press("esc", "c")
	assertEqual(t, h.app.mode, ModeInsert)
	h.typeText(" more")
	h.press("esc")
	assertEqual(t, len(h.app.comments), 1)
	assertEqual(t, h.app.comments[0].Text, "first more")
	h.press("d", "d")
	assertEqual(t, len(h.app.comments), 0)
}

func TestCtrlCDiscardsAndEmptyCommentIsDropped(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "c")
	h.typeText("nope")
	h.press("ctrl+c")
	assertEqual(t, h.app.mode, ModeInsert)
	if !strings.Contains(strings.Join(h.plain(), "\n"), "Ctrl-C again discards") {
		t.Fatal("no discard warning")
	}
	h.press("ctrl+c")
	assertEqual(t, len(h.app.comments), 0)
	assertEqual(t, h.app.mode, ModeNormal)
	h.press("c", "ctrl+c")
	assertEqual(t, h.app.mode, ModeNormal)
	h.press("c", "esc")
	assertEqual(t, len(h.app.comments), 0)
}

func TestGeneralComment(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("C")
	h.typeText("Looks good")
	h.press("esc")
	assertEqual(t, h.app.comments[0].General(), true)
	assertEqual(t, h.app.comments[0].Text, "Looks good")
}

func TestSubmitSendsOneMessageAndClearsDrafts(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "c")
	h.typeText("one")
	h.press("esc", "S")
	assertEqual(t, h.app.mode, ModeConfirm)
	h.press("y")
	assertEqual(t, len(h.sent), 1)
	if !strings.Contains(h.sent[0], "## 1. src/a.c:1") {
		t.Fatal(h.sent[0])
	}
	assertEqual(t, h.app.sent, 1)
	assertEqual(t, len(h.drafts.saved), 0)
}

func TestSubmitRefusedKeepsComments(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "c")
	h.typeText("one")
	h.press("esc", "S", "n")
	assertEqual(t, len(h.sent), 0)
	assertEqual(t, len(h.app.comments), 1)
}

func TestBracketCJumpsBetweenCommentsAcrossFiles(t *testing.T) {
	h := newHarness(t, 100, 30,
		&Comment{Path: "new.txt", From: Key{0, 2}, To: Key{0, 2}, Label: "new.txt:2", Snippet: "+world", Text: "x"},
		&Comment{Path: "src/a.c", From: Key{0, 11}, To: Key{0, 11}, Label: "src/a.c:11", Snippet: "+t", Text: "y"},
	)
	h.press("]", "c")
	assertEqual(t, [2]int{h.app.fileIndex, h.app.cursor}, [2]int{0, 8})
	h.press("]", "c")
	assertEqual(t, [2]int{h.app.fileIndex, h.app.cursor}, [2]int{1, 2})
	h.press("[", "c")
	assertEqual(t, [2]int{h.app.fileIndex, h.app.cursor}, [2]int{0, 8})
}

func TestViewFillsTheScreen(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.assertFits(100, 30)
	h.press("l", "c")
	h.typeText("draft")
	h.assertFits(100, 30)
}

func TestViewShowsCommentUnderItsLine(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "c")
	h.typeText("note")
	h.press("esc")
	text := strings.Join(h.plain(), "\n")
	if !strings.Contains(text, "one") || !strings.Contains(text, "┌ src/a.c:1") || !strings.Contains(text, "│ note") {
		t.Fatal(text)
	}
	lines := h.plain()
	for i, line := range lines {
		if strings.Contains(line, " one") {
			if !strings.Contains(lines[i+1], "┌ src/a.c:1") || !strings.Contains(lines[i+2], "│ note") {
				t.Fatal(strings.Join(lines, "\n"))
			}
			return
		}
	}
	t.Fatal("line one not shown")
}

func TestCommentPopupOverlaysTheDiff(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "v", "j", "c")
	h.typeText("hello")
	h.assertFits(100, 30)
	lines := h.plain()
	top := -1
	for i, line := range lines {
		if strings.Contains(line, "╭─ src/a.c:1 ") {
			top = i
		}
	}
	if top < 0 {
		t.Fatal(strings.Join(lines, "\n"))
	}
	assertEqual(t, strings.Contains(lines[top+1], "one"), true)
	assertEqual(t, strings.Index(lines[top], "╭"), 4)
	text := strings.Join(lines, "\n")
	if !strings.Contains(text, "hello") || !strings.Contains(text, "Esc save") {
		t.Fatal(text)
	}
}

func TestNarrowStacksFilesAboveDiff(t *testing.T) {
	h := newHarness(t, 60, 30)
	h.assertFits(60, 30)
	lines := h.plain()
	assertEqual(t, strings.TrimRight(lines[1], " "), " M src/a.c")
	assertEqual(t, strings.TrimRight(lines[2], " "), " A new.txt")
	assertEqual(t, strings.TrimRight(lines[3], " "), " M img.png")
	assertEqual(t, strings.Trim(lines[4], "─"), "")
	assertEqual(t, strings.Contains(lines[5], "@@ -1,4 +1,4 @@"), true)
}

func TestWidePutsFilesBesideDiff(t *testing.T) {
	h := newHarness(t, 120, 30)
	line := h.plain()[1]
	if !strings.HasPrefix(line, " M src/a.c") || !strings.Contains(line, "│ @@ -1,4 +1,4 @@") {
		t.Fatal(line)
	}
}

func TestNarrowPopupFits(t *testing.T) {
	h := newHarness(t, 40, 20)
	h.press("l", "c")
	h.typeText("x")
	h.assertFits(40, 20)
}

func TestClickSelectsFileAndDiffRow(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.click(3, 2, 0)
	assertEqual(t, h.app.fileIndex, 1)
	assertEqual(t, h.app.focus, FocusFiles)
	h.click(3, 1, 0)
	h.click(40, 3, 0)
	assertEqual(t, h.app.fileIndex, 0)
	assertEqual(t, h.app.focus, FocusDiff)
	assertEqual(t, h.app.cursor, 2)
}

func TestClickOnHunkHeaderLandsOnNextLine(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.click(40, 1, 0)
	assertEqual(t, h.app.cursor, 1)
}

func TestDragSelectsARangeForAComment(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.mouse(tea.MouseClickMsg{X: 40, Y: 2, Button: tea.MouseLeft})
	h.mouse(tea.MouseMotionMsg{X: 40, Y: 4, Button: tea.MouseLeft})
	h.mouse(tea.MouseReleaseMsg{X: 40, Y: 4, Button: tea.MouseLeft})
	assertEqual(t, h.app.mode, ModeVisual)
	assertEqual(t, h.selection(), [2]int{1, 3})
	h.press("c")
	h.typeText("range")
	h.press("esc")
	assertEqual(t, h.app.comments[0].Label, "src/a.c:1-2")
}

func TestShiftClickExtendsSelection(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.click(40, 2, 0)
	h.clock.t = h.clock.t.Add(time.Second)
	h.click(40, 5, tea.ModShift)
	assertEqual(t, h.app.mode, ModeVisual)
	assertEqual(t, h.selection(), [2]int{1, 4})
}

func TestDoubleClickOpensCommentPopup(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.click(40, 3, 0)
	h.clock.t = h.clock.t.Add(100 * time.Millisecond)
	h.click(40, 3, 0)
	assertEqual(t, h.app.mode, ModeInsert)
	h.typeText("dbl")
	h.press("esc")
	assertEqual(t, h.app.comments[0].Label, "src/a.c (deleted, old 2)")
}

func TestSlowSecondClickIsNotADoubleClick(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.click(40, 3, 0)
	h.clock.t = h.clock.t.Add(time.Second)
	h.click(40, 3, 0)
	assertEqual(t, h.app.mode, ModeNormal)
}

func TestClickOnCommentBoxSelectsItsLine(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "c")
	h.typeText("note")
	h.press("esc", "G")
	h.click(40, 3, 0)
	assertEqual(t, h.app.cursor, 1)
}

func TestWheelMovesDiffCursorAndFiles(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.click(40, 2, 0)
	h.mouse(tea.MouseWheelMsg{X: 40, Y: 10, Button: tea.MouseWheelDown})
	assertEqual(t, h.app.cursor, 4)
	h.mouse(tea.MouseWheelMsg{X: 40, Y: 10, Button: tea.MouseWheelUp})
	assertEqual(t, h.app.cursor, 1)
	h.mouse(tea.MouseWheelMsg{X: 3, Y: 2, Button: tea.MouseWheelDown})
	assertEqual(t, h.app.fileIndex, 1)
}

func TestStackedLayoutHitTesting(t *testing.T) {
	h := newHarness(t, 60, 30)
	h.click(5, 3, 0)
	assertEqual(t, h.app.fileIndex, 2)
	h.click(5, 1, 0)
	h.click(10, 6, 0)
	assertEqual(t, h.app.focus, FocusDiff)
	assertEqual(t, h.app.cursor, 1)
}

func TestMouseIgnoredWhileTyping(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "c")
	h.click(3, 2, 0)
	assertEqual(t, h.app.mode, ModeInsert)
	assertEqual(t, h.app.fileIndex, 0)
}

func TestHelpOpensInTwoColumnsAndAnyKeyCloses(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.press("?")
	assertEqual(t, h.app.mode, ModeHelp)
	h.assertFits(120, 40)
	lines := h.plain()
	text := strings.Join(lines, "\n")
	assertEqual(t, strings.Contains(text, "╭─ Keys "), true)
	for _, section := range helpSections {
		if !strings.Contains(text, section.name) {
			t.Fatalf("help lacks %q", section.name)
		}
		for _, entry := range section.entries {
			if !strings.Contains(text, entry.description) {
				t.Fatalf("help lacks %q:\n%s", entry.description, text)
			}
		}
	}
	twoColumns := false
	for _, line := range lines {
		if strings.Contains(line, "Files list") && strings.Contains(line, "Comments") {
			twoColumns = true
		}
	}
	assertEqual(t, twoColumns, true)
	h.press("q")
	assertEqual(t, h.app.mode, ModeNormal)
	assertEqual(t, h.app.sent, 0)
}

func TestHelpReturnsToVisualMode(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.press("l", "v", "j", "?", "x")
	assertEqual(t, h.app.mode, ModeVisual)
	assertEqual(t, h.selection(), [2]int{1, 2})
}

func TestSmallScreenScrollsHelp(t *testing.T) {
	h := newHarness(t, 50, 20)
	h.press("?")
	first := strings.Join(h.plain(), "\n")
	assertEqual(t, strings.Contains(first, "j/k scroll"), true)
	h.press("j", "j", "j")
	if strings.Join(h.plain(), "\n") == first {
		t.Fatal("help did not scroll")
	}
	assertEqual(t, h.app.mode, ModeHelp)
	h.assertFits(50, 20)
	h.press("esc")
	assertEqual(t, h.app.mode, ModeNormal)
}

func TestClickClosesHelp(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.press("?")
	h.click(1, 1, 0)
	assertEqual(t, h.app.mode, ModeNormal)
}

func TestQuitSavesDrafts(t *testing.T) {
	h := newHarness(t, 100, 30)
	_, cmd := h.app.Update(keyMsg("q"))
	if cmd == nil {
		t.Fatal("q should quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q should send QuitMsg")
	}
	assertEqual(t, h.drafts.saves, 1)
}

func TestTypingAfterFirstCtrlCKeepsEditing(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "c")
	h.typeText("keep")
	h.press("ctrl+c")
	h.typeText(" me")
	h.press("ctrl+c")
	assertEqual(t, h.app.mode, ModeInsert)
	h.press("esc")
	assertEqual(t, h.app.comments[0].Text, "keep me")
}

func TestDiscardingAnEditKeepsTheSavedText(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "c")
	h.typeText("original")
	h.press("esc", "c")
	h.typeText(" changed")
	h.press("ctrl+c", "ctrl+c")
	assertEqual(t, h.app.mode, ModeNormal)
	assertEqual(t, h.app.comments[0].Text, "original")
	assertEqual(t, h.app.status, "Changes discarded")
}

func TestUndoRestoresADeletedComment(t *testing.T) {
	h := newHarness(t, 100, 30,
		&Comment{Path: "src/a.c", From: Key{1, 1}, To: Key{1, 1}, Label: "src/a.c:1", Snippet: " one", Text: "first"},
		&Comment{Path: "src/a.c", From: Key{0, 11}, To: Key{0, 11}, Label: "src/a.c:11", Snippet: "+t", Text: "second"},
	)
	h.press("l", "d", "d")
	assertEqual(t, len(h.app.comments), 1)
	if !strings.Contains(h.app.status, "u undo") {
		t.Fatal(h.app.status)
	}
	h.press("u")
	assertEqual(t, len(h.app.comments), 2)
	assertEqual(t, h.app.comments[0].Text, "first")
	assertEqual(t, len(h.drafts.saved), 2)
	h.press("u")
	assertEqual(t, h.app.status, "Nothing to undo")
}

func TestUndoRestoresACommentEmptiedInThePopup(t *testing.T) {
	h := newHarness(t, 100, 30,
		&Comment{Path: "src/a.c", From: Key{1, 1}, To: Key{1, 1}, Label: "src/a.c:1", Snippet: " one", Text: "keep"},
	)
	h.press("l", "c")
	for range 4 {
		h.press("ctrl+h")
	}
	h.press("esc")
	assertEqual(t, len(h.app.comments), 0)
	h.press("u")
	assertEqual(t, len(h.app.comments), 1)
	assertEqual(t, h.app.comments[0].Text, "keep")
}

func longLineHarness(t *testing.T, width int) *harness {
	t.Helper()
	long := strings.Repeat("abcdefghij", 20) + "END"
	diff := "diff --git a/l.txt b/l.txt\n--- a/l.txt\n+++ b/l.txt\n@@ -1 +1 @@\n-x\n+" + long + "\n"
	h := &harness{t: t, drafts: &memoryDrafts{}, clock: &fakeClock{t: time.Unix(0, 0)}}
	app, err := NewApp(AppOptions{Bases: headOnly, Load: staticLoad(diff), Drafts: h.drafts, Now: h.clock.now})
	if err != nil {
		t.Fatal(err)
	}
	h.app = app
	h.resize(width, 20)
	return h
}

func lineWith(lines []string, part string) string {
	for _, line := range lines {
		if strings.Contains(line, part) {
			return line
		}
	}
	return ""
}

func TestLongLinesShowAnEllipsisAndScrollSideways(t *testing.T) {
	h := longLineHarness(t, 120)
	h.press("l")
	row := lineWith(h.plain(), "+abcdefghij")
	if !strings.HasSuffix(strings.TrimRight(row, " "), "…") {
		t.Fatalf("no ellipsis at the cut: %q", row)
	}
	h.press("z", "l")
	assertEqual(t, h.app.hscroll, sideStep)
	row = lineWith(h.plain(), "    1 +")
	if !strings.Contains(row, "+…") || strings.Contains(row, "+abcdefghij") {
		t.Fatalf("not scrolled: %q", row)
	}
	h.press("z", "L", "z", "L", "z", "L", "z", "L")
	if !strings.Contains(strings.Join(h.plain(), "\n"), "END") {
		t.Fatal("end of the line never shown")
	}
	h.press("z", "H", "z", "H", "z", "H", "z", "H", "z", "H", "z", "h")
	assertEqual(t, h.app.hscroll, 0)
	h.assertFits(120, 20)
}

func TestSidewaysWheelScrolls(t *testing.T) {
	h := longLineHarness(t, 120)
	h.mouse(tea.MouseWheelMsg{X: 60, Y: 3, Button: tea.MouseWheelRight})
	assertEqual(t, h.app.hscroll, sideStep)
	h.mouse(tea.MouseWheelMsg{X: 60, Y: 3, Button: tea.MouseWheelLeft})
	assertEqual(t, h.app.hscroll, 0)
}

func TestChangingFileResetsSidewaysScroll(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "z", "l")
	assertEqual(t, h.app.hscroll > 0, true)
	h.press("]", "f")
	assertEqual(t, h.app.hscroll, 0)
}

func TestSubmitAndQuitHintsSurviveANarrowScreen(t *testing.T) {
	h := newHarness(t, 89, 30)
	for _, keys := range [][]string{nil, {"l"}} {
		h.press(keys...)
		status := h.plain()[29]
		if !strings.Contains(status, "S submit") || !strings.Contains(status, "q quit") {
			t.Fatalf("hints lost: %q", status)
		}
	}
}

func TestPendingKeyIsShownAndAnUnknownSequenceRunsTheKey(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("d")
	if !strings.Contains(h.plain()[29], "d…") {
		t.Fatalf("pending key not shown: %q", h.plain()[29])
	}
	_, cmd := h.app.Update(keyMsg("q"))
	if cmd == nil {
		t.Fatal("q after d should still quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q after d should send QuitMsg")
	}
	h.press("g", "j")
	assertEqual(t, h.app.fileIndex, 1)
	assertEqual(t, h.app.pending, "")
}

const branchDiff = `diff --git a/other.go b/other.go
new file mode 100644
--- /dev/null
+++ b/other.go
@@ -0,0 +1 @@
+package other
diff --git a/src/a.c b/src/a.c
--- a/src/a.c
+++ b/src/a.c
@@ -1,3 +1,4 @@
 one
+TWO
 three
 four
`

func branchHarness(t *testing.T, bases []Base, comments ...*Comment) *harness {
	t.Helper()
	h := &harness{t: t, drafts: &memoryDrafts{comments: comments}, clock: &fakeClock{t: time.Unix(0, 0)}}
	diffs := map[string]string{"HEAD": sampleDiff, "abc1234": branchDiff}
	app, err := NewApp(AppOptions{
		Bases:    bases,
		BaseNote: "no default branch found",
		Load:     func(ref string) ([]DiffFile, error) { return ParseDiff(diffs[ref]), nil },
		Drafts:   h.drafts,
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
	h.resize(100, 30)
	return h
}

var twoBases = []Base{{Ref: "HEAD", Label: "HEAD"}, {Ref: "abc1234", Label: "origin/main (merge base abc1234)"}}

func TestBSwitchesBaseAndKeepsTheSelectedFile(t *testing.T) {
	h := branchHarness(t, twoBases)
	assertEqual(t, strings.Contains(h.plain()[0], "3 files changed against HEAD"), true)
	h.press("b")
	assertEqual(t, len(h.app.files), 2)
	assertEqual(t, h.app.currentFile().Path, "src/a.c")
	assertEqual(t, strings.Contains(h.plain()[0], "2 files changed against origin/main (merge base abc1234)"), true)
	h.press("b")
	assertEqual(t, len(h.app.files), 3)
	assertEqual(t, h.app.currentFile().Path, "src/a.c")
}

func TestBWithOneBaseExplainsWhy(t *testing.T) {
	h := branchHarness(t, twoBases[:1])
	h.press("b")
	assertEqual(t, h.app.status, "No other base: no default branch found")
	assertEqual(t, len(h.app.files), 3)
}

func TestCommentsFollowNewLinesAcrossBases(t *testing.T) {
	h := branchHarness(t, twoBases)
	h.press("l", "j", "c")
	h.typeText("deleted")
	h.press("esc", "j", "c")
	h.typeText("added")
	h.press("esc")
	assertEqual(t, h.app.comments[0].Base, "HEAD")
	assertEqual(t, h.app.comments[0].From, Key{2, 0})
	assertEqual(t, h.app.comments[1].From, Key{0, 2})
	h.press("b")
	screen := strings.Join(h.plain(), "\n")
	if !strings.Contains(screen, "src/a.c (deleted, old 2) (lines no longer in the diff)") {
		t.Fatalf("deleted-line comment from the other base is not detached:\n%s", screen)
	}
	assertEqual(t, h.app.commentAt(2), h.app.comments[1])
	h.press("b")
	assertEqual(t, h.app.commentAt(2), h.app.comments[0])
	assertEqual(t, h.app.commentAt(3), h.app.comments[1])
}

func TestStartOnBranchBaseAndSendNamesIt(t *testing.T) {
	h := &harness{t: t, drafts: &memoryDrafts{comments: []*Comment{{Label: "General", Text: "hi"}}}, clock: &fakeClock{}}
	app, err := NewApp(AppOptions{
		Bases:  twoBases,
		Start:  1,
		Load:   func(string) ([]DiffFile, error) { return ParseDiff(branchDiff), nil },
		Drafts: h.drafts,
		Send: func(text string) error {
			h.sent = append(h.sent, text)
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	h.app = app
	h.resize(100, 30)
	h.press("S", "y")
	if len(h.sent) != 1 || !strings.Contains(h.sent[0], "against origin/main (merge base abc1234)") {
		t.Fatalf("sent %q", h.sent)
	}
}

func TestSwitchToABaseWithNoChanges(t *testing.T) {
	bases := []Base{{Ref: "HEAD", Label: "HEAD"}, {Ref: "empty", Label: "origin/main (merge base empty)"}}
	h := branchHarness(t, bases)
	h.press("l", "v", "j", "c")
	h.typeText("keep")
	h.press("esc", "v", "j")
	assertEqual(t, h.app.mode, ModeVisual)
	h.press("b")
	assertEqual(t, len(h.app.files), 0)
	assertEqual(t, h.app.mode, ModeNormal)
	assertEqual(t, h.app.anchor, noRow)
	assertEqual(t, h.app.cursor, 0)
	assertEqual(t, h.app.focus, FocusFiles)
	h.assertFits(100, 30)
	h.press("j", "l", "c", "v", "G", "n", "}")
	h.assertFits(100, 30)
	h.press("b")
	assertEqual(t, len(h.app.files), 3)
	assertEqual(t, h.app.currentFile().Path, "src/a.c")
	h.assertFits(100, 30)
}

func TestSendLabelsCommentsFromTheOtherBase(t *testing.T) {
	h := branchHarness(t, twoBases)
	h.press("l", "j", "c")
	h.typeText("old")
	h.press("esc", "b", "l", "j", "c")
	h.typeText("new")
	h.press("esc", "S", "y")
	assertEqual(t, len(h.sent), 1)
	for _, want := range []string{
		"against origin/main (merge base abc1234): 2 comments",
		"## 1. src/a.c (deleted, old 2) (against HEAD)\n",
		"## 2. src/a.c:2\n",
	} {
		if !strings.Contains(h.sent[0], want) {
			t.Fatalf("message lacks %q:\n%s", want, h.sent[0])
		}
	}
}

func outputHarness(t *testing.T, width int) *harness {
	t.Helper()
	h := &harness{t: t, drafts: &memoryDrafts{}, clock: &fakeClock{}}
	app, err := NewApp(AppOptions{
		Bases:  headOnly,
		Load:   staticLoad(sampleDiff),
		Drafts: h.drafts,
		Output: "/data/diff-review/0b6f0c2e-7d1a-4c55-9e3b-12ab34cd5678.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	h.app = app
	h.resize(width, 20)
	return h
}

func TestHeaderShowsTheOutputIDAndHoverShowsThePath(t *testing.T) {
	h := outputHarness(t, 120)
	header := h.plain()[0]
	if !strings.HasPrefix(header, " claude-review  3 files changed against HEAD  0 draft comments  ") || !strings.HasSuffix(header, " → 4cd5678 ") {
		t.Fatalf("header lacks the output id: %q", header)
	}
	h.assertFits(120, 20)
	h.mouse(tea.MouseMotionMsg{X: 115, Y: 0})
	line := h.plain()[1]
	if !strings.HasSuffix(line, " /data/diff-review/0b6f0c2e-7d1a-4c55-9e3b-12ab34cd5678.md ") {
		t.Fatalf("tooltip missing: %q", line)
	}
	h.assertFits(120, 20)
	h.mouse(tea.MouseMotionMsg{X: 10, Y: 0})
	assertEqual(t, strings.Contains(h.plain()[1], "/data/diff-review"), false)
}

func TestOutputTooltipFitsANarrowScreen(t *testing.T) {
	h := outputHarness(t, 40)
	h.mouse(tea.MouseMotionMsg{X: 35, Y: 0})
	assertEqual(t, strings.Contains(h.plain()[1], "/data/"), true)
	h.assertFits(40, 20)
	h = outputHarness(t, 25)
	assertEqual(t, strings.Contains(h.plain()[0], "→"), false)
	h.assertFits(25, 20)
}

func TestNoOutputNoBadge(t *testing.T) {
	h := newHarness(t, 120, 20)
	assertEqual(t, strings.Contains(h.plain()[0], "→"), false)
	h.mouse(tea.MouseMotionMsg{X: 119, Y: 0})
	assertEqual(t, h.app.hovered, false)
}
