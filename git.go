package main

import (
	"bytes"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_SSH_COMMAND=ssh -oBatchMode=yes -oStrictHostKeyChecking=accept-new",
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return strings.TrimSpace(out.String()), err
}

func isWorkTree(dir string) bool {
	out, err := git(dir, "rev-parse", "--is-inside-work-tree")
	return err == nil && out == "true"
}

func workTreeRoot(dir string) (string, error) {
	return git(dir, "rev-parse", "--show-toplevel")
}

func currentBranch(dir string) (string, error) {
	return git(dir, "branch", "--show-current")
}

func isDirty(dir string) (bool, error) {
	out, err := git(dir, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return out != "", nil
}

func lastCommitUnix(dir string) int64 {
	out, err := git(dir, "log", "-1", "--format=%ct")
	if err != nil {
		return 0
	}
	ts, err := strconv.ParseInt(out, 10, 64)
	if err != nil {
		return 0
	}
	return ts
}

func defaultBranch(dir string) string {
	if out, err := git(dir, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
		if _, branch, ok := strings.Cut(out, "/"); ok && branch != "" {
			return branch
		}
	}
	if _, err := git(dir, "show-ref", "--verify", "--quiet", "refs/heads/master"); err == nil {
		return "master"
	}
	return "main"
}

func behindDefault(dir string) int {
	branch := defaultBranch(dir)
	out, err := git(dir, "rev-list", "--count", branch+"..origin/"+branch)
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(out)
	if err != nil {
		return 0
	}
	return n
}

func isDefaultBranchName(branch string) bool {
	return branch == "master" || branch == "main"
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
