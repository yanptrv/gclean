package main

import (
	"os"
	"path/filepath"
	"sort"
	"sync"
)

type Repo struct {
	Path       string
	Name       string
	Branch     string
	Dirty      bool
	LastCommit int64
	Behind     int
}

func (r Repo) OffDefault() bool {
	return !isDefaultBranchName(r.Branch)
}

func scanRepo(path string) Repo {
	branch, _ := currentBranch(path)
	dirty, _ := isDirty(path)
	return Repo{
		Path:       path,
		Name:       filepath.Base(path),
		Branch:     branch,
		Dirty:      dirty,
		LastCommit: lastCommitUnix(path),
		Behind:     behindDefault(path),
	}
}

func scanDir(root string, maxConcurrent int) ([]Repo, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	var candidates []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		path := filepath.Join(root, e.Name())
		if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
			candidates = append(candidates, path)
		}
	}

	repos := make([]Repo, len(candidates))
	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	for i, path := range candidates {
		wg.Add(1)
		go func(i int, path string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			repos[i] = scanRepo(path)
		}(i, path)
	}
	wg.Wait()

	sort.SliceStable(repos, func(a, b int) bool {
		return repos[a].LastCommit > repos[b].LastCommit
	})
	return repos, nil
}
