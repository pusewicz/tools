package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type options struct {
	ref  string
	help bool
}

func parseArgs(args []string) (options, error) {
	parsed := options{ref: "HEAD"}
	refs := 0
	for _, arg := range args {
		switch {
		case arg == "-h" || arg == "--help":
			parsed.help = true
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
	return parsed, nil
}

func run(args []string) error {
	parsed, err := parseArgs(args)
	if err != nil {
		return err
	}
	if parsed.help {
		fmt.Println("usage: claude-review [REF]")
		return nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	repo, err := OpenRepo(cwd, parsed.ref)
	if err != nil {
		return err
	}
	files, err := repo.Files()
	if err != nil {
		return err
	}
	gitDir, err := repo.GitDir()
	if err != nil {
		return err
	}
	app, err := NewApp(AppOptions{
		Files:       files,
		Ref:         parsed.ref,
		Drafts:      FileDrafts{Path: filepath.Join(gitDir, "claude-review.json")},
		Highlighter: NewHighlighter(repo.Source),
		Send: func(text string) error {
			block, err := TargetBlock(os.Getenv)
			if err != nil {
				return err
			}
			return Paste(block, text)
		},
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
