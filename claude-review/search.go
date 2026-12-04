package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type searchPlace struct {
	file int
	row  int
}

type searchView struct {
	mode        Mode
	focus       Focus
	fileIndex   int
	filesScroll int
	diffScroll  int
	cursor      int
	anchor      int
	hscroll     int
}

func compilePattern(pattern string) *regexp.Regexp {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return regexp.MustCompile(regexp.QuoteMeta(pattern))
	}
	return re
}

func (a *App) saveView() searchView {
	return searchView{a.mode, a.focus, a.fileIndex, a.filesScroll, a.diffScroll, a.cursor, a.anchor, a.hscroll}
}

func (a *App) restoreView(view searchView) {
	a.mode = view.mode
	a.focus = view.focus
	a.fileIndex = view.fileIndex
	a.filesScroll = view.filesScroll
	a.diffScroll = view.diffScroll
	a.cursor = view.cursor
	a.anchor = view.anchor
	a.hscroll = view.hscroll
}

func (a *App) startSearch() {
	a.searchFrom = a.saveView()
	a.searchInput = ""
	a.inputRe = nil
	a.historyIndex = len(a.searchHistory)
	a.mode = ModeSearch
}

func (a *App) searchKey(key string, msg tea.KeyPressMsg) {
	switch key {
	case "esc", "ctrl+c":
		a.cancelSearch()
		return
	case "enter":
		a.confirmSearch()
		return
	case "backspace", "ctrl+h":
		if a.searchInput == "" {
			a.cancelSearch()
			return
		}
		runes := []rune(a.searchInput)
		a.setSearchInput(string(runes[:len(runes)-1]))
	case "ctrl+u":
		a.setSearchInput("")
	case "ctrl+w":
		a.setSearchInput(deleteWord(a.searchInput))
	case "up":
		if a.historyIndex > 0 {
			a.historyIndex--
			a.setSearchInput(a.searchHistory[a.historyIndex])
		}
	case "down":
		if a.historyIndex < len(a.searchHistory) {
			a.historyIndex++
			text := ""
			if a.historyIndex < len(a.searchHistory) {
				text = a.searchHistory[a.historyIndex]
			}
			a.setSearchInput(text)
		}
	default:
		if msg.Text != "" && msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0 {
			a.setSearchInput(a.searchInput + msg.Text)
		}
	}
}

func (a *App) pasteSearch(text string) {
	line, _, _ := strings.Cut(text, "\n")
	a.setSearchInput(a.searchInput + strings.TrimRight(line, "\r"))
}

func deleteWord(text string) string {
	runes := []rune(strings.TrimRightFunc(text, unicode.IsSpace))
	if len(runes) == 0 {
		return ""
	}
	word := isWordRune(runes[len(runes)-1])
	end := len(runes)
	for end > 0 && !unicode.IsSpace(runes[end-1]) && isWordRune(runes[end-1]) == word {
		end--
	}
	return string(runes[:end])
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func (a *App) setSearchInput(text string) {
	a.searchInput = text
	a.inputRe = nil
	a.restoreView(a.searchFrom)
	a.mode = ModeSearch
	if text == "" {
		return
	}
	a.inputRe = compilePattern(text)
	if target, _, _, _, ok := a.findMatch(a.inputRe, true, a.searchStart(true)); ok {
		a.jumpToMatch(target, a.inputRe)
	}
}

func (a *App) cancelSearch() {
	a.restoreView(a.searchFrom)
	a.searchInput = ""
	a.inputRe = nil
}

func (a *App) confirmSearch() {
	pattern := a.searchInput
	a.cancelSearch()
	if pattern == "" {
		if a.lastRe == nil {
			a.status = "No previous regular expression"
			return
		}
	} else {
		a.lastPattern = pattern
		a.lastRe = compilePattern(pattern)
		a.searchHistory = append(slices.DeleteFunc(a.searchHistory, func(p string) bool { return p == pattern }), pattern)
	}
	a.repeatSearch(true)
}

func (a *App) repeatSearch(forward bool) {
	if a.lastRe == nil {
		a.status = "No previous regular expression"
		return
	}
	a.highlight = true
	target, wrapped, index, total, ok := a.findMatch(a.lastRe, forward, a.searchStart(forward))
	if !ok {
		a.status = "Pattern not found: " + a.lastPattern
		return
	}
	a.jumpToMatch(target, a.lastRe)
	lead := "/" + a.lastPattern
	if !forward {
		lead = "?" + a.lastPattern
	}
	switch {
	case wrapped && forward:
		lead = "search hit BOTTOM, continuing at TOP"
	case wrapped:
		lead = "search hit TOP, continuing at BOTTOM"
	}
	a.status = fmt.Sprintf("%s [%d/%d]", lead, index+1, total)
}

func (a *App) searchStart(forward bool) searchPlace {
	if a.focus == FocusFiles {
		if forward {
			return searchPlace{a.fileIndex, -1}
		}
		return searchPlace{a.fileIndex, len(a.rows())}
	}
	return searchPlace{a.fileIndex, a.cursor}
}

func (a *App) findMatch(re *regexp.Regexp, forward bool, here searchPlace) (searchPlace, bool, int, int, bool) {
	var places []searchPlace
	for fi := range a.files {
		for ri, row := range a.files[fi].Rows {
			if row.Selectable() && re.MatchString(row.Text) {
				places = append(places, searchPlace{fi, ri})
			}
		}
	}
	if len(places) == 0 {
		return searchPlace{}, false, 0, 0, false
	}
	less := func(p, q searchPlace) bool { return p.file < q.file || (p.file == q.file && p.row < q.row) }
	if forward {
		for i, p := range places {
			if less(here, p) {
				return p, false, i, len(places), true
			}
		}
		return places[0], true, 0, len(places), true
	}
	for i := len(places) - 1; i >= 0; i-- {
		if less(places[i], here) {
			return places[i], false, i, len(places), true
		}
	}
	return places[len(places)-1], true, len(places) - 1, len(places), true
}

func (a *App) jumpToMatch(target searchPlace, re *regexp.Regexp) {
	a.selectFile(target.file, false)
	a.focus = FocusDiff
	a.cursor = target.row
	text := a.rows()[target.row].Text
	loc := re.FindStringIndex(text)
	column := ansi.StringWidth(clean(text[:loc[0]]))
	width := max(ansi.StringWidth(clean(text[loc[0]:loc[1]])), 1)
	visible := a.codeWidth()
	switch {
	case column+width <= visible && (a.hscroll == 0 || column <= a.hscroll):
		a.hscroll = 0
	case column > a.hscroll && column+width <= a.hscroll+visible:
	default:
		a.hscroll = max(column-sideStep, 0)
	}
}

func (a *App) visualActive() bool {
	if a.mode == ModeSearch {
		return a.searchFrom.mode == ModeVisual && a.anchor != noRow
	}
	return a.mode == ModeVisual
}

func (a *App) matchPattern() *regexp.Regexp {
	if a.mode == ModeSearch {
		return a.inputRe
	}
	if a.highlight {
		return a.lastRe
	}
	return nil
}

func highlightMatches(segments []Segment, text string, re *regexp.Regexp) []Segment {
	var ranges [][]int
	for _, loc := range re.FindAllStringIndex(text, -1) {
		if loc[1] > loc[0] {
			ranges = append(ranges, loc)
		}
	}
	if len(ranges) == 0 {
		return segments
	}
	var out []Segment
	offset := 0
	for _, s := range segments {
		start, end := offset, offset+len(s.Text)
		offset = end
		cut := start
		for _, r := range ranges {
			from, to := max(r[0], start), min(r[1], end)
			if from >= to {
				continue
			}
			if from > cut {
				out = append(out, Segment{Text: s.Text[cut-start : from-start], FG: s.FG, BG: s.BG})
			}
			out = append(out, Segment{Text: s.Text[from-start : to-start], FG: fgMatch, BG: bgMatch})
			cut = to
		}
		if cut < end {
			out = append(out, Segment{Text: s.Text[cut-start:], FG: s.FG, BG: s.BG})
		}
	}
	return out
}
