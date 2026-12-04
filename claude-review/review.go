package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Comment struct {
	Path    string `json:"path"`
	Base    string `json:"base,omitempty"`
	From    Key    `json:"from"`
	To      Key    `json:"to"`
	Label   string `json:"label"`
	Snippet string `json:"snippet"`
	Text    string `json:"text"`
}

func (c *Comment) General() bool {
	return c.Path == ""
}

func Label(path string, rows []Row) string {
	var news, olds []int
	for _, row := range rows {
		if row.New > 0 {
			news = append(news, row.New)
		}
		if row.Old > 0 {
			olds = append(olds, row.Old)
		}
	}
	switch {
	case len(news) > 0:
		return path + ":" + span(news)
	case len(olds) > 0:
		return path + " (deleted, old " + span(olds) + ")"
	default:
		return path
	}
}

func span(numbers []int) string {
	first, last := numbers[0], numbers[len(numbers)-1]
	if first == last {
		return strconv.Itoa(first)
	}
	return strconv.Itoa(first) + "-" + strconv.Itoa(last)
}

func Snippet(rows []Row) string {
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		sign := " "
		switch row.Kind {
		case RowAdd:
			sign = "+"
		case RowDel:
			sign = "-"
		}
		lines = append(lines, sign+row.Text)
	}
	return strings.Join(lines, "\n")
}

func ReviewMessage(comments []*Comment, current Base, bases []Base) string {
	noun := "comments"
	if len(comments) == 1 {
		noun = "comment"
	}
	parts := []string{fmt.Sprintf("Code review of the changes against %s: %d %s. Address each one.", current.Label, len(comments), noun)}
	for i, comment := range comments {
		if comment.General() {
			parts = append(parts, fmt.Sprintf("## %d. General\n%s", i+1, comment.Text))
		} else {
			parts = append(parts, fmt.Sprintf("## %d. %s%s\n```diff\n%s\n```\n%s", i+1, comment.Label, otherBase(comment, current, bases), comment.Snippet, comment.Text))
		}
	}
	return strings.Join(parts, "\n\n")
}

type Drafts interface {
	Load() ([]*Comment, error)
	Save(comments []*Comment) error
}

type FileDrafts struct {
	Path string
}

type draftFile struct {
	Comments []*Comment `json:"comments"`
}

func (d FileDrafts) Load() ([]*Comment, error) {
	data, err := os.ReadFile(d.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var file draftFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", d.Path, err)
	}
	return file.Comments, nil
}

func (d FileDrafts) Save(comments []*Comment) error {
	if len(comments) == 0 {
		err := os.Remove(d.Path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	data, err := json.MarshalIndent(draftFile{Comments: comments}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(d.Path, append(data, '\n'), 0o644)
}

func otherBase(comment *Comment, current Base, bases []Base) string {
	if comment.Base == "" || comment.Base == current.Ref {
		return ""
	}
	for _, base := range bases {
		if base.Ref == comment.Base {
			return " (against " + base.Label + ")"
		}
	}
	return " (against " + comment.Base + ")"
}

func WriteOutbox(path, text string) error {
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err := temp.WriteString(text); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
