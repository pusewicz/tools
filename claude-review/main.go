package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type options struct {
	ref  string
	at   *Location
	url  string
	help bool
}

var locationPattern = regexp.MustCompile(`^(.*?)(?::(\d*))?$`)

func parseArgs(args []string) (options, error) {
	parsed := options{ref: "HEAD"}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--at":
			if i+1 >= len(args) {
				return parsed, fmt.Errorf("--at needs PATH:LINE")
			}
			i++
			m := locationPattern.FindStringSubmatch(args[i])
			line := 1
			if m[2] != "" {
				line, _ = strconv.Atoi(m[2])
			}
			parsed.at = &Location{Path: m[1], Line: line}
		case "--url":
			if i+1 >= len(args) {
				return parsed, fmt.Errorf("--url needs a claude-review:// link")
			}
			i++
			parsed.url = args[i]
		case "-h", "--help":
			parsed.help = true
		default:
			parsed.ref = args[i]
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
		fmt.Println("usage: claude-review [REF] [--at PATH:LINE]")
		fmt.Println("       claude-review --url claude-review://PATH:LINE")
		return nil
	}
	if parsed.url != "" {
		return openURL(parsed.url)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	repo, err := OpenRepo(cwd, parsed.ref)
	if err != nil {
		return err
	}
	if parsed.at != nil {
		absolute, err := filepath.Abs(parsed.at.Path)
		if err == nil {
			parsed.at.Path = strings.TrimPrefix(absolute, repo.Root+string(filepath.Separator))
		}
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
		At:          parsed.at,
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
