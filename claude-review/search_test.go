package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func (h *harness) place() [2]int {
	return [2]int{h.app.fileIndex, h.app.cursor}
}

func TestSearchJumpsToTheFirstMatchFromTheFilesList(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("/")
	h.typeText("two")
	if !strings.Contains(h.plain()[29], "/two") {
		t.Fatalf("prompt not shown: %q", h.plain()[29])
	}
	h.press("enter")
	assertEqual(t, h.place(), [2]int{0, 2})
	assertEqual(t, h.app.focus, FocusDiff)
	assertEqual(t, h.app.mode, ModeNormal)
	assertEqual(t, h.app.status, "/two [1/1]")
}

func TestSearchPatternTakesSpacesAndCommandKeys(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("/")
	h.typeText("ten and")
	assertEqual(t, h.place(), [2]int{0, 8})
	for _, key := range []string{"q", "?", "S", "c"} {
		_, cmd := h.app.Update(keyMsg(key))
		if cmd != nil {
			t.Fatalf("%s ran a command in the search prompt", key)
		}
	}
	assertEqual(t, h.app.mode, ModeSearch)
	assertEqual(t, h.app.searchInput, "ten andq?Sc")
}

func TestNAndShiftNWrapAcrossFiles(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("/", "e", "enter")
	assertEqual(t, h.place(), [2]int{0, 1})
	assertEqual(t, h.app.status, "/e [1/7]")
	h.press("N")
	assertEqual(t, h.place(), [2]int{1, 1})
	assertEqual(t, h.app.status, "search hit TOP, continuing at BOTTOM [7/7]")
	h.press("n")
	assertEqual(t, h.place(), [2]int{0, 1})
	assertEqual(t, h.app.status, "search hit BOTTOM, continuing at TOP [1/7]")
	h.press("n")
	assertEqual(t, h.place(), [2]int{0, 4})
	assertEqual(t, h.app.status, "/e [2/7]")
	h.press("N")
	assertEqual(t, h.place(), [2]int{0, 1})
	assertEqual(t, h.app.status, "?e [1/7]")
}

func TestSearchIsCaseSensitive(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("/")
	h.typeText("TWO")
	h.press("enter")
	assertEqual(t, h.place(), [2]int{0, 3})
}

func TestPatternNotFoundKeepsThePlace(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "j")
	h.press("/")
	h.typeText("zzz")
	h.press("enter")
	assertEqual(t, h.place(), [2]int{0, 2})
	assertEqual(t, h.app.status, "Pattern not found: zzz")
}

func TestNWithoutAPatternSaysSo(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("n")
	assertEqual(t, h.app.status, "No previous regular expression")
	h.press("/", "enter")
	assertEqual(t, h.app.status, "No previous regular expression")
}

func TestIncrementalSearchMovesAndEscRestores(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "j", "j", "j")
	start := h.place()
	h.press("/", "w", "o")
	assertEqual(t, h.place(), [2]int{1, 2})
	h.press("backspace", "backspace")
	assertEqual(t, h.place(), start)
	assertEqual(t, h.app.mode, ModeSearch)
	h.press("w", "o", "esc")
	assertEqual(t, h.place(), start)
	assertEqual(t, h.app.mode, ModeNormal)
	assertEqual(t, h.app.focus, FocusDiff)
}

func TestBackspaceOnAnEmptyPromptCancels(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("/", "backspace")
	assertEqual(t, h.app.mode, ModeNormal)
}

func TestSearchFromVisualModeKeepsTheSelection(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("l", "v", "j")
	h.press("/", "x", "esc")
	assertEqual(t, h.app.mode, ModeVisual)
	assertEqual(t, h.selection(), [2]int{1, 2})
	h.press("/")
	h.typeText("ten")
	h.press("enter")
	assertEqual(t, h.app.mode, ModeVisual)
	assertEqual(t, h.selection(), [2]int{1, 7})
}

func TestEmptyPatternRepeatsAndHistoryRecalls(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("/")
	h.typeText("ten")
	h.press("enter", "/", "enter")
	assertEqual(t, h.place(), [2]int{0, 8})
	h.press("/", "up")
	assertEqual(t, h.app.searchInput, "ten")
	h.press("down")
	assertEqual(t, h.app.searchInput, "")
	h.press("esc")
}

func TestPromptEditingKeys(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("/")
	h.typeText("ten and")
	h.press("ctrl+w")
	assertEqual(t, h.app.searchInput, "ten ")
	h.press("ctrl+u")
	assertEqual(t, h.app.searchInput, "")
	h.app.Update(tea.PasteMsg{Content: "hello\nworld"})
	assertEqual(t, h.app.searchInput, "hello")
}

func TestMatchesAreHighlightedUntilEsc(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.press("/")
	h.typeText("three")
	marked := bgMatch + fgMatch + "three"
	if !strings.Contains(strings.Join(h.screen(), "\n"), marked) {
		t.Fatal("match not highlighted while typing")
	}
	h.press("enter")
	if !strings.Contains(strings.Join(h.screen(), "\n"), marked) {
		t.Fatal("match not highlighted after the search")
	}
	h.press("esc")
	if strings.Contains(strings.Join(h.screen(), "\n"), bgMatch) {
		t.Fatal("Esc did not hide the matches")
	}
	h.press("n")
	if !strings.Contains(strings.Join(h.screen(), "\n"), bgMatch) {
		t.Fatal("n did not show the matches again")
	}
	h.assertFits(100, 30)
}

func TestSearchScrollsSidewaysToTheMatch(t *testing.T) {
	h := longLineHarness(t, 120)
	h.press("/")
	h.typeText("END")
	h.press("enter")
	assertEqual(t, h.app.hscroll > 0, true)
	if lineWith(h.plain(), "END") == "" {
		t.Fatalf("match not in view: %q", h.plain())
	}
	h.press("/", "a", "enter")
	assertEqual(t, h.app.hscroll, 0)
}

func TestInvalidRegexpMatchesLiterally(t *testing.T) {
	assertEqual(t, compilePattern("main(").MatchString("int main(void)"), true)
	assertEqual(t, compilePattern("t.o").MatchString("two"), true)
}

func TestHighlightMatchesSplitsSegments(t *testing.T) {
	got := highlightMatches([]Segment{seg("int ", "k"), seg("main", "f")}, "int main", compilePattern("t ma"))
	want := []Segment{seg("in", "k"), {Text: "t ", FG: fgMatch, BG: bgMatch}, {Text: "ma", FG: fgMatch, BG: bgMatch}, seg("in", "f")}
	assertEqual(t, len(got), len(want))
	for i := range want {
		assertEqual(t, got[i], want[i])
	}
}

func TestDeleteWord(t *testing.T) {
	assertEqual(t, deleteWord("foo bar"), "foo ")
	assertEqual(t, deleteWord("foo bar  "), "foo ")
	assertEqual(t, deleteWord("foo.("), "foo")
	assertEqual(t, deleteWord("x"), "")
}
