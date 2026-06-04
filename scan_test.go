package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func gitEnv(extra ...string) []string {
	return append(append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@test",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@test",
	), extra...)
}

func rungit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = gitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func commit(t *testing.T, dir, msg string, dateEnv ...string) {
	t.Helper()
	cmd := exec.Command("git", "-C", dir, "commit", "-q", "--allow-empty", "-m", msg)
	cmd.Env = gitEnv(dateEnv...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
}

func initRepo(t *testing.T, parent, name, branch, commitDate string) string {
	t.Helper()
	dir := filepath.Join(parent, name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rungit(t, dir, "init", "-q", "-b", branch)
	commit(t, dir, "init", "GIT_AUTHOR_DATE="+commitDate, "GIT_COMMITTER_DATE="+commitDate)
	return dir
}

func TestScanDir(t *testing.T) {
	parent := t.TempDir()

	older := initRepo(t, parent, "older-on-feature", "master", "2024-01-01T10:00:00")
	rungit(t, older, "checkout", "-q", "-b", "feature-x")

	newer := initRepo(t, parent, "newer-dirty", "main", "2025-06-01T10:00:00")
	if err := os.WriteFile(filepath.Join(newer, "untracked.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.Mkdir(filepath.Join(parent, "not-a-repo"), 0o755); err != nil {
		t.Fatal(err)
	}

	repos, err := scanDir(parent, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 {
		t.Fatalf("expected 2 repos, got %d", len(repos))
	}

	if repos[0].Name != "newer-dirty" {
		t.Fatalf("expected newest repo first, got %q", repos[0].Name)
	}
	if !repos[0].Dirty || repos[0].Branch != "main" || repos[0].OffDefault() {
		t.Fatalf("newer-dirty scanned wrong: %+v", repos[0])
	}

	if repos[1].Name != "older-on-feature" {
		t.Fatalf("expected older repo second, got %q", repos[1].Name)
	}
	if repos[1].Dirty || repos[1].Branch != "feature-x" || !repos[1].OffDefault() {
		t.Fatalf("older-on-feature scanned wrong: %+v", repos[1])
	}
}

func TestDefaultBranch(t *testing.T) {
	parent := t.TempDir()
	master := initRepo(t, parent, "m", "master", "2025-01-01T10:00:00")
	if got := defaultBranch(master); got != "master" {
		t.Fatalf("expected master, got %q", got)
	}
	main := initRepo(t, parent, "n", "main", "2025-01-01T10:00:00")
	if got := defaultBranch(main); got != "main" {
		t.Fatalf("expected main, got %q", got)
	}
}

func collectUpdate(t *testing.T, r Repo) repoDoneMsg {
	t.Helper()
	msgs := make(chan tea.Msg, 32)
	go func() {
		updateRepo(0, r, msgs)
		close(msgs)
	}()
	for m := range msgs {
		if d, ok := m.(repoDoneMsg); ok {
			return d
		}
	}
	t.Fatal("no repoDoneMsg received")
	return repoDoneMsg{}
}

func TestUpdateRepoFastForwards(t *testing.T) {
	parent := t.TempDir()
	origin := initRepo(t, parent, "origin-repo", "master", "2025-01-01T10:00:00")

	clone := filepath.Join(parent, "clone-repo")
	rungit(t, parent, "clone", "-q", origin, clone)

	commit(t, origin, "newer")
	rungit(t, clone, "checkout", "-q", "-b", "feature")

	done := collectUpdate(t, scanRepo(clone))
	if done.err != nil {
		t.Fatalf("update failed: %v", done.err)
	}
	if done.branch != "master" {
		t.Fatalf("expected master, got %q", done.branch)
	}
	if done.ahead != 1 {
		t.Fatalf("expected 1 commit pulled, got %d", done.ahead)
	}

	branch, _ := currentBranch(clone)
	if branch != "master" {
		t.Fatalf("clone should be on master, is on %q", branch)
	}
}

func TestBehindCountsFetchedCommits(t *testing.T) {
	parent := t.TempDir()
	origin := initRepo(t, parent, "origin-b", "master", "2025-01-01T10:00:00")

	clone := filepath.Join(parent, "clone-b")
	rungit(t, parent, "clone", "-q", origin, clone)

	if got := scanRepo(clone).Behind; got != 0 {
		t.Fatalf("fresh clone should be 0 behind, got %d", got)
	}

	commit(t, origin, "one")
	commit(t, origin, "two")

	if got := scanRepo(clone).Behind; got != 0 {
		t.Fatalf("before fetch, local refs know nothing: want 0, got %d", got)
	}

	rungit(t, clone, "fetch", "-q", "origin")
	if got := scanRepo(clone).Behind; got != 2 {
		t.Fatalf("after fetch, want 2 behind, got %d", got)
	}
}

func TestUpdateRepoReportsFailure(t *testing.T) {
	parent := t.TempDir()
	repo := initRepo(t, parent, "no-remote", "master", "2025-01-01T10:00:00")

	done := collectUpdate(t, scanRepo(repo))
	if done.err == nil {
		t.Fatal("expected failure for repo without origin remote")
	}
}
