package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type options struct {
	ref    string
	branch bool
	help   bool
	output string
	target string
}

func parseArgs(args []string) (options, error) {
	parsed := options{ref: "HEAD"}
	refs := 0
	for i := 0; i < len(args); i++ {
		arg := args[i]
		name, value, hasValue := strings.Cut(arg, "=")
		switch {
		case arg == "-h" || arg == "--help":
			parsed.help = true
		case arg == "-b" || arg == "--branch":
			parsed.branch = true
		case name == "--output" || name == "--target":
			if !hasValue {
				if i+1 >= len(args) {
					return parsed, fmt.Errorf("%s needs a value", name)
				}
				i++
				value = args[i]
			}
			if value == "" {
				return parsed, fmt.Errorf("%s needs a value", name)
			}
			if name == "--output" {
				parsed.output = value
			} else {
				parsed.target = value
			}
		case strings.HasPrefix(arg, "-"):
			return parsed, fmt.Errorf("unknown option %s", arg)
		default:
			refs++
			if refs > 1 {
				return parsed, fmt.Errorf("give one REF at most")
			}
			parsed.ref = arg
		}
	}
	if parsed.branch && refs > 0 {
		return parsed, fmt.Errorf("give REF or --branch, not both")
	}
	if parsed.output != "" && parsed.target != "" {
		return parsed, fmt.Errorf("give --output or --target, not both")
	}
	return parsed, nil
}

func sender(parsed options) func(string) error {
	if parsed.output != "" {
		return func(text string) error {
			return WriteOutbox(parsed.output, text)
		}
	}
	return func(text string) error {
		block, err := TargetBlock(os.Getenv, parsed.target)
		if err != nil {
			return err
		}
		return Paste(block, text)
	}
}

func run(args []string) error {
	parsed, err := parseArgs(args)
	if err != nil {
		return err
	}
	if parsed.help {
		fmt.Println("usage: claude-review [-b | --branch] [--output FILE | --target BLOCK] [REF]")
		return nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	repo, err := OpenRepo(cwd)
	if err != nil {
		return err
	}
	bases := []Base{{Ref: parsed.ref, Label: parsed.ref}}
	baseNote, status := "", ""
	start := 0
	branch, err := repo.BranchBase(parsed.ref)
	var noChanges NoBranchChangesError
	switch {
	case err == nil:
		bases = append(bases, branch)
		if parsed.branch {
			start = 1
		}
	case parsed.branch && !errors.As(err, &noChanges):
		return err
	default:
		baseNote = err.Error()
		if parsed.branch {
			status = baseNote
		}
	}
	gitDir, err := repo.GitDir()
	if err != nil {
		return err
	}
	app, err := NewApp(AppOptions{
		Bases:       bases,
		Start:       start,
		BaseNote:    baseNote,
		Load:        repo.Files,
		Status:      status,
		Output:      parsed.output,
		Drafts:      FileDrafts{Path: filepath.Join(gitDir, "claude-review.json")},
		Highlighter: NewHighlighter(repo.Source),
		Send:        sender(parsed),
	})
	if err != nil {
		return err
	}
	if _, err := tea.NewProgram(app).Run(); err != nil {
		return err
	}
	switch {
	case app.sent > 0:
		fmt.Printf("Sent %d %s to Claude.\n", app.sent, plural(app.sent, "comment"))
	case len(app.comments) > 0:
		fmt.Printf("%d draft %s kept for next time.\n", len(app.comments), plural(len(app.comments), "comment"))
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "claude-review:", err)
		os.Exit(1)
	}
}
