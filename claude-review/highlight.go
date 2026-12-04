package main

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

const maxHighlightBytes = 2_000_000

var tokenColors = map[chroma.TokenType]string{
	chroma.CommentPreproc:    "\x1b[38;5;176m",
	chroma.Comment:           "\x1b[3;38;5;245m",
	chroma.KeywordType:       "\x1b[38;5;180m",
	chroma.KeywordConstant:   "\x1b[38;5;173m",
	chroma.Keyword:           "\x1b[38;5;170m",
	chroma.NameFunction:      "\x1b[38;5;75m",
	chroma.NameClass:         "\x1b[38;5;180m",
	chroma.NameBuiltin:       "\x1b[38;5;180m",
	chroma.NameConstant:      "\x1b[38;5;173m",
	chroma.NameNamespace:     "\x1b[38;5;180m",
	chroma.NameTag:           "\x1b[38;5;204m",
	chroma.NameAttribute:     "\x1b[38;5;180m",
	chroma.NameVariable:      "\x1b[38;5;204m",
	chroma.NameLabel:         "\x1b[38;5;204m",
	chroma.LiteralString:     "\x1b[38;5;114m",
	chroma.LiteralNumber:     "\x1b[38;5;173m",
	chroma.GenericHeading:    "\x1b[1;38;5;75m",
	chroma.GenericSubheading: "\x1b[1;38;5;75m",
	chroma.GenericEmph:       "\x1b[3m",
	chroma.GenericStrong:     "\x1b[1m",
}

type Source func(ref, path string, old bool) (string, bool)

type highlightKey struct {
	ref  string
	path string
	old  bool
}

type Highlighter struct {
	source Source
	cache  map[highlightKey][][]Segment
}

func NewHighlighter(source Source) *Highlighter {
	return &Highlighter{source: source, cache: map[highlightKey][][]Segment{}}
}

func (h *Highlighter) Reset() {
	clear(h.cache)
}

func (h *Highlighter) Segments(ref, path string, old bool, number int, text string) []Segment {
	if number <= 0 {
		return nil
	}
	if !old {
		ref = ""
	}
	key := highlightKey{ref, path, old}
	lines, ok := h.cache[key]
	if !ok {
		content, found := h.source(ref, path, old)
		if found {
			lines = lexLines(path, content)
		}
		h.cache[key] = lines
	}
	if number > len(lines) {
		return nil
	}
	found := lines[number-1]
	var joined strings.Builder
	for _, s := range found {
		joined.WriteString(s.Text)
	}
	if joined.String() != text {
		return nil
	}
	return found
}

func lexLines(path, content string) [][]Segment {
	if len(content) > maxHighlightBytes || strings.ContainsRune(content, 0) {
		return nil
	}
	content = strings.ToValidUTF8(content, "�")
	lexer := lexers.Match(path)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	iterator, err := chroma.Coalesce(lexer).Tokenise(nil, content)
	if err != nil {
		return nil
	}
	lines := [][]Segment{{}}
	for _, token := range iterator.Tokens() {
		color := tokenColor(token.Type)
		for i, part := range strings.Split(token.Value, "\n") {
			if i > 0 {
				lines = append(lines, []Segment{})
			}
			if part != "" {
				lines[len(lines)-1] = append(lines[len(lines)-1], seg(part, color))
			}
		}
	}
	return lines
}

func tokenColor(t chroma.TokenType) string {
	for _, candidate := range []chroma.TokenType{t, t.SubCategory(), t.Category()} {
		if color, ok := tokenColors[candidate]; ok {
			return color
		}
	}
	return fgPlain
}
