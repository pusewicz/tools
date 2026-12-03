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
	assertEqual(t, len(h.app.comments), 0)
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

func TestAtJumpsToFileAndLine(t *testing.T) {
	app, err := NewApp(AppOptions{Files: ParseDiff(sampleDiff), Ref: "HEAD", Drafts: &memoryDrafts{}, At: &Location{Path: "src/a.c", Line: 11}})
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, app.focus, FocusDiff)
	assertEqual(t, app.fileIndex, 0)
	assertEqual(t, app.cursor, 8)
}

func TestNJumpsBetweenCommentsAcrossFiles(t *testing.T) {
	h := newHarness(t, 100, 30,
		&Comment{Path: "new.txt", From: Key{0, 2}, To: Key{0, 2}, Label: "new.txt:2", Snippet: "+world", Text: "x"},
		&Comment{Path: "src/a.c", From: Key{0, 11}, To: Key{0, 11}, Label: "src/a.c:11", Snippet: "+t", Text: "y"},
	)
	h.press("n")
	assertEqual(t, [2]int{h.app.fileIndex, h.app.cursor}, [2]int{0, 8})
	h.press("n")
	assertEqual(t, [2]int{h.app.fileIndex, h.app.cursor}, [2]int{1, 2})
	h.press("N")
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
