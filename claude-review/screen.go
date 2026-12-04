package main

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const (
	reset      = "\x1b[0m"
	fgEnd      = "\x1b[22;23;39m"
	fgPlain    = ""
	fgDim      = "\x1b[90m"
	fgAdd      = "\x1b[32m"
	fgDel      = "\x1b[31m"
	fgHunk     = "\x1b[36m"
	fgMeta     = "\x1b[35m"
	fgComment  = "\x1b[33m"
	fgBold     = "\x1b[1m"
	fgTitle    = "\x1b[1;37m"
	fgKey      = "\x1b[1;36m"
	bgNone     = ""
	bgCursor   = "\x1b[48;5;238m"
	bgSelect   = "\x1b[48;5;24m"
	bgComment  = "\x1b[48;5;235m"
	bgBar      = "\x1b[48;5;236m"
	bgAdd      = "\x1b[48;2;24;52;30m"
	bgDel      = "\x1b[48;2;64;24;28m"
	bgMatch    = "\x1b[48;5;178m"
	bgPrompt   = "\x1b[48;5;250m"
	bgEnd      = "\x1b[49m"
	fgMatch    = "\x1b[30m"
	tabSpaces  = "    "
	ellipsisNo = ""
	ellipsis   = "…"
)

type Segment struct {
	Text string
	FG   string
	BG   string
}

func seg(text, fg string) Segment {
	return Segment{Text: text, FG: fg}
}

func clean(text string) string {
	text = strings.ReplaceAll(text, "\t", tabSpaces)
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, text)
}

func renderLine(segments []Segment, width int, bg string) string {
	var body strings.Builder
	for _, s := range segments {
		body.WriteString(s.BG)
		body.WriteString(s.FG)
		body.WriteString(clean(s.Text))
		body.WriteString(fgEnd)
		if s.BG != "" {
			body.WriteString(bgEnd + bg)
		}
	}
	content := ansi.Truncate(body.String(), width, ellipsis)
	used := ansi.StringWidth(content)
	return bg + content + bg + strings.Repeat(" ", max(width-used, 0)) + reset
}

func pad(text string, width int) string {
	return text + strings.Repeat(" ", max(width-ansi.StringWidth(text), 0))
}

func truncatePlain(text string, width int) string {
	return ansi.Truncate(clean(text), width, ellipsisNo)
}

func splice(line string, x int, insert string) string {
	insertWidth := ansi.StringWidth(insert)
	total := ansi.StringWidth(line)
	left := ansi.Truncate(line, x, ellipsisNo)
	leftWidth := ansi.StringWidth(left)
	result := left + reset + strings.Repeat(" ", max(x-leftWidth, 0)) + insert + reset
	if total > x+insertWidth {
		right := ansi.TruncateLeft(line, x+insertWidth, ellipsisNo)
		gap := total - x - insertWidth - ansi.StringWidth(right)
		result += strings.Repeat(" ", max(gap, 0)) + right
	}
	return result
}

func overlay(lines []string, box []string, x, y int) {
	for i, row := range box {
		target := y + i
		if target < 0 || target >= len(lines) {
			continue
		}
		lines[target] = splice(lines[target], x, row)
	}
}

func dropCells(segments []Segment, n int) []Segment {
	var out []Segment
	for _, s := range segments {
		text := clean(s.Text)
		if n <= 0 {
			out = append(out, Segment{Text: text, FG: s.FG, BG: s.BG})
			continue
		}
		if width := ansi.StringWidth(text); width <= n {
			n -= width
			continue
		}
		var kept strings.Builder
		for _, r := range text {
			if n > 0 {
				n -= ansi.StringWidth(string(r))
				continue
			}
			kept.WriteRune(r)
		}
		out = append(out, Segment{Text: kept.String(), FG: s.FG, BG: s.BG})
		n = 0
	}
	return out
}
