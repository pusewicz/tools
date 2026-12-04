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
}

type Base struct {
	Ref   string
	Label string
}

func OpenRepo(dir string) (*Repo, error) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("%s is not in a git repository", dir)
	}
	return &Repo{Root: strings.TrimSpace(string(out))}, nil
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

func (r *Repo) Files(ref string) ([]DiffFile, error) {
	diff, err := r.git("diff", ref, "--no-color", "--no-ext-diff", "-U3")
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

func (r *Repo) Source(ref, path string, old bool) (string, bool) {
	if old {
		out, err := r.git("show", ref+":"+path)
		return out, err == nil
	}
	content, err := os.ReadFile(filepath.Join(r.Root, path))
	return string(content), err == nil
}

func (r *Repo) commit(ref string) (string, bool) {
	out, err := r.git("rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(out), true
}

func (r *Repo) DefaultBranch() (string, error) {
	fallbacks := []string{"origin/main", "origin/master", "main", "master"}
	candidates := fallbacks
	if out, err := r.git("symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); err == nil {
		candidates = append([]string{strings.TrimSpace(out)}, fallbacks...)
	}
	for _, candidate := range candidates {
		if _, ok := r.commit(candidate); ok {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("no default branch found: tried origin/HEAD, %s", strings.Join(fallbacks, ", "))
}

type NoBranchChangesError struct {
	From   string
	Branch string
}

func (e NoBranchChangesError) Error() string {
	return fmt.Sprintf("%s is the merge base with %s, so the branch has no other changes", e.From, e.Branch)
}

func (r *Repo) BranchBase(from string) (Base, error) {
	branch, err := r.DefaultBranch()
	if err != nil {
		return Base{}, err
	}
	out, err := r.git("merge-base", "HEAD", branch)
	if err != nil {
		return Base{}, fmt.Errorf("HEAD and %s have no common commit", branch)
	}
	base := strings.TrimSpace(out)
	if current, ok := r.commit(from); ok && current == base {
		return Base{}, NoBranchChangesError{From: from, Branch: branch}
	}
	return Base{Ref: base, Label: fmt.Sprintf("%s (merge base %s)", branch, base[:min(len(base), 7)])}, nil
}
