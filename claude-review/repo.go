package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type Repo struct {
	Root string
	Ref  string
}

func OpenRepo(dir, ref string) (*Repo, error) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("%s is not in a git repository", dir)
	}
	return &Repo{Root: strings.TrimSpace(string(out)), Ref: ref}, nil
}

func (r *Repo) git(args ...string) (string, error) {
	command := exec.Command("git", append([]string{"-C", r.Root, "-c", "core.quotePath=false"}, args...)...)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	out, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

func (r *Repo) GitDir() (string, error) {
	out, err := r.git("rev-parse", "--git-dir")
	if err != nil {
		return "", err
	}
	dir := strings.TrimSpace(out)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(r.Root, dir)
	}
	return dir, nil
}

func (r *Repo) Files() ([]DiffFile, error) {
	diff, err := r.git("diff", r.Ref, "--no-color", "--no-ext-diff", "-U3")
	if err != nil {
		return nil, err
	}
	files := ParseDiff(diff)
	listing, err := r.git("ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	for _, path := range strings.Split(listing, "\x00") {
		if path == "" {
			continue
		}
		content, err := os.ReadFile(filepath.Join(r.Root, path))
		if err != nil {
			continue
		}
		files = append(files, UntrackedFile(path, content))
	}
	sort.SliceStable(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

func (r *Repo) Source(path string, old bool) (string, bool) {
	if old {
		out, err := r.git("show", r.Ref+":"+path)
		return out, err == nil
	}
	content, err := os.ReadFile(filepath.Join(r.Root, path))
	return string(content), err == nil
}
