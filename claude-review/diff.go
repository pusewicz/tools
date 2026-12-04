package main

import (
	"regexp"
	"strconv"
	"strings"
)

type RowKind int

const (
	RowHunk RowKind = iota
	RowMeta
	RowContext
	RowAdd
	RowDel
)

type Key [2]int

type Row struct {
	Kind RowKind
	Old  int
	New  int
	Text string
}

func (r Row) Selectable() bool {
	return r.Kind == RowContext || r.Kind == RowAdd || r.Kind == RowDel
}

func (k Key) Old() int {
	return k[0]
}

func (k Key) New() int {
	return k[1]
}

func (r Row) Key() Key {
	return Key{r.Old, r.New}
}

type FileStatus string

const (
	StatusModified  FileStatus = "M"
	StatusAdded     FileStatus = "A"
	StatusDeleted   FileStatus = "D"
	StatusRenamed   FileStatus = "R"
	StatusUntracked FileStatus = "?"
)

type DiffFile struct {
	Path   string
	Status FileStatus
	Rows   []Row
}

var (
	gitHeader  = regexp.MustCompile(`^diff --git a/(.*) b/(.*)$`)
	hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@`)
)

func ParseDiff(text string) []DiffFile {
	var files []DiffFile
	oldNumber, newNumber := 0, 0
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		if m := gitHeader.FindStringSubmatch(line); m != nil {
			files = append(files, DiffFile{Path: m[2], Status: StatusModified})
			continue
		}
		if len(files) == 0 {
			continue
		}
		file := &files[len(files)-1]
		switch {
		case strings.HasPrefix(line, "new file mode"):
			file.Status = StatusAdded
		case strings.HasPrefix(line, "deleted file mode"):
			file.Status = StatusDeleted
		case strings.HasPrefix(line, "rename to "):
			file.Status = StatusRenamed
			file.Path = strings.TrimPrefix(line, "rename to ")
		case strings.HasPrefix(line, "+++ b/"):
			file.Path = strings.TrimPrefix(line, "+++ b/")
		case hasAnyPrefix(line, "--- ", "+++ ", "index ", "similarity ", "rename from ", "old mode ", "new mode "):
		case strings.HasPrefix(line, "Binary files "):
			file.Rows = append(file.Rows, Row{Kind: RowMeta, Text: "Binary file"})
		case hunkHeader.MatchString(line):
			m := hunkHeader.FindStringSubmatch(line)
			oldNumber, _ = strconv.Atoi(m[1])
			newNumber, _ = strconv.Atoi(m[2])
			file.Rows = append(file.Rows, Row{Kind: RowHunk, Text: line})
		case strings.HasPrefix(line, "+"):
			file.Rows = append(file.Rows, Row{Kind: RowAdd, New: newNumber, Text: line[1:]})
			newNumber++
		case strings.HasPrefix(line, "-"):
			file.Rows = append(file.Rows, Row{Kind: RowDel, Old: oldNumber, Text: line[1:]})
			oldNumber++
		case strings.HasPrefix(line, " "):
			file.Rows = append(file.Rows, Row{Kind: RowContext, Old: oldNumber, New: newNumber, Text: line[1:]})
			oldNumber++
			newNumber++
		}
	}
	return files
}

func UntrackedFile(path string, content []byte) DiffFile {
	file := DiffFile{Path: path, Status: StatusUntracked}
	if strings.ContainsRune(string(content), 0) {
		file.Rows = []Row{{Kind: RowMeta, Text: "Binary file"}}
		return file
	}
	text := strings.ToValidUTF8(string(content), "�")
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if text == "" {
		lines = nil
	}
	file.Rows = append(file.Rows, Row{Kind: RowHunk, Text: "@@ -0,0 +1," + strconv.Itoa(len(lines)) + " @@"})
	for i, line := range lines {
		file.Rows = append(file.Rows, Row{Kind: RowAdd, New: i + 1, Text: line})
	}
	return file
}

func hasAnyPrefix(s string, prefixes ...string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}
