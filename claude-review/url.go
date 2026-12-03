package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const urlScheme = "claude-review://"

func ParseReviewURL(raw string) (Location, error) {
	rest, ok := strings.CutPrefix(raw, urlScheme)
	if !ok {
		return Location{}, fmt.Errorf("%s is not a %s link", raw, urlScheme)
	}
	decoded, err := url.PathUnescape(rest)
	if err != nil {
		return Location{}, err
	}
	m := locationPattern.FindStringSubmatch(decoded)
	line := 1
	if m[2] != "" {
		line, _ = strconv.Atoi(m[2])
	}
	if !filepath.IsAbs(m[1]) {
		return Location{}, fmt.Errorf("%s does not name an absolute path", raw)
	}
	return Location{Path: m[1], Line: line}, nil
}

func openURL(raw string) error {
	location, err := ParseReviewURL(raw)
	if err != nil {
		return err
	}
	repo, err := OpenRepo(filepath.Dir(location.Path), "HEAD")
	if err != nil {
		return err
	}
	var session struct {
		ActiveWindowID string `json:"active_window_id"`
		Windows        []struct {
			WindowID       string `json:"window_id"`
			FocusedBlockID string `json:"focused_block_id"`
		} `json:"windows"`
	}
	if err := rexJSON(&session, "session", "inspect"); err != nil {
		return err
	}
	origin := ""
	for _, window := range session.Windows {
		if window.WindowID == session.ActiveWindowID {
			origin = window.FocusedBlockID
		}
	}
	if origin == "" {
		return fmt.Errorf("no focused Rex pane")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	relative := strings.TrimPrefix(location.Path, repo.Root+string(filepath.Separator))
	command := exec.Command("rex", "split", "-b", origin, "--split=below", "--ratio", "50", "-c", repo.Root,
		"--env", "CLAUDE_REVIEW_ORIGIN="+origin,
		"--", self, "--at", relative+":"+strconv.Itoa(location.Line))
	if out, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("rex split: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
