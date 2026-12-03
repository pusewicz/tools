package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type rexBlock struct {
	BlockID  string `json:"block_id"`
	WindowID string `json:"window_id"`
}

func rexJSON(target any, args ...string) error {
	command := exec.Command("rex", append(args, "--json")...)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	out, err := command.Output()
	if err != nil {
		return fmt.Errorf("rex %s: %s", strings.Join(args, " "), strings.TrimSpace(stderr.String()))
	}
	return json.Unmarshal(out, target)
}

func rexRun(args ...string) error {
	command := exec.Command("rex", args...)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("rex %s: %s", args[0], strings.TrimSpace(stderr.String()))
	}
	return nil
}

func TargetBlock(env func(string) string) (string, error) {
	if block := env("CLAUDE_REX_BLOCK"); block != "" {
		return block, nil
	}
	me := env("REX_BLOCK")
	if me == "" {
		return "", fmt.Errorf("REX_BLOCK not set: run inside Rex or set CLAUDE_REX_BLOCK")
	}
	origin := env("CLAUDE_REVIEW_ORIGIN")
	if origin == "" {
		origin = me
	}
	var inspected struct {
		Block rexBlock `json:"block"`
	}
	if err := rexJSON(&inspected, "block", "inspect", origin); err != nil {
		return "", err
	}
	var listed struct {
		Blocks []rexBlock `json:"blocks"`
	}
	if err := rexJSON(&listed, "block", "ls"); err != nil {
		return "", err
	}
	var others, siblings []rexBlock
	for _, block := range listed.Blocks {
		if block.BlockID == me || block.BlockID == origin {
			continue
		}
		others = append(others, block)
		if block.WindowID == inspected.Block.WindowID {
			siblings = append(siblings, block)
		}
	}
	candidates := siblings
	if len(candidates) == 0 {
		candidates = others
	}
	if len(candidates) != 1 {
		return "", fmt.Errorf("cannot pick the Claude pane (%d candidates): set CLAUDE_REX_BLOCK", len(candidates))
	}
	return candidates[0].BlockID, nil
}

func Paste(block, text string) error {
	if err := rexRun("send", "-b", block, "\x1b[200~"+text+"\x1b[201~"); err != nil {
		return err
	}
	return rexRun("send-key", "-b", block, "enter")
}
