package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const maxParallelUpdates = 8

type stageMsg struct {
	idx   int
	stage string
}

type repoDoneMsg struct {
	idx    int
	branch string
	ahead  int
	err    error
}

type allDoneMsg struct{}

type spinTickMsg struct{}

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

type updRow struct {
	repo   Repo
	stage  string
	done   bool
	branch string
	ahead  int
	err    error
}

type updaterModel struct {
	rows  []updRow
	ch    chan tea.Msg
	frame int
	width int
}

func newUpdater(repos []Repo) updaterModel {
	rows := make([]updRow, len(repos))
	for i, r := range repos {
		rows[i] = updRow{repo: r, stage: "queued"}
	}
	return updaterModel{
		rows:  rows,
		ch:    make(chan tea.Msg),
		width: 100,
	}
}

func (m updaterModel) failed() bool {
	for _, r := range m.rows {
		if r.err != nil {
			return true
		}
	}
	return false
}

func listen(ch chan tea.Msg) tea.Cmd {
	return func() tea.Msg { return <-ch }
}

func spinTick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		return spinTickMsg{}
	})
}

func (m updaterModel) Init() tea.Cmd {
	repos := make([]Repo, len(m.rows))
	for i, r := range m.rows {
		repos[i] = r.repo
	}
	go runUpdates(repos, m.ch)
	return tea.Batch(listen(m.ch), spinTick())
}

func (m updaterModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case spinTickMsg:
		m.frame++
		return m, spinTick()
	case stageMsg:
		m.rows[msg.idx].stage = msg.stage
		return m, listen(m.ch)
	case repoDoneMsg:
		row := &m.rows[msg.idx]
		row.done = true
		row.branch = msg.branch
		row.ahead = msg.ahead
		row.err = msg.err
		return m, listen(m.ch)
	case allDoneMsg:
		return m, tea.Quit
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

var (
	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	behindStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	dimStyle    = lipgloss.NewStyle().Faint(true)
)

func (m updaterModel) View() string {
	var b strings.Builder
	for _, r := range m.rows {
		var status string
		switch {
		case !r.done:
			status = dimStyle.Render(spinnerFrames[m.frame%len(spinnerFrames)] + " " + r.stage)
		case r.err != nil:
			status = errStyle.Render("✗ failed: " + r.err.Error())
		case r.ahead > 0:
			status = okStyle.Render(fmt.Sprintf("✓ %s (+%d commits)", r.branch, r.ahead))
		default:
			status = okStyle.Render(fmt.Sprintf("✓ %s (up to date)", r.branch))
		}
		line := fmt.Sprintf("%-35s %s", r.repo.Name, status)
		b.WriteString(ansi.Truncate(line, m.width-1, "") + "\n")
	}
	return b.String()
}

func plainUpdate(repos []Repo) bool {
	ch := make(chan tea.Msg, 64)
	go runUpdates(repos, ch)
	byIdx := make(map[int]Repo, len(repos))
	for i, r := range repos {
		byIdx[i] = r
	}
	ok := true
	for msg := range ch {
		switch m := msg.(type) {
		case repoDoneMsg:
			name := byIdx[m.idx].Name
			switch {
			case m.err != nil:
				ok = false
				fmt.Printf("%-35s ✗ failed: %s\n", name, m.err)
			case m.ahead > 0:
				fmt.Printf("%-35s ✓ %s (+%d commits)\n", name, m.branch, m.ahead)
			default:
				fmt.Printf("%-35s ✓ %s (up to date)\n", name, m.branch)
			}
		case allDoneMsg:
			return ok
		}
	}
	return ok
}

func runUpdates(repos []Repo, ch chan<- tea.Msg) {
	sem := make(chan struct{}, maxParallelUpdates)
	var wg sync.WaitGroup
	for i, r := range repos {
		wg.Add(1)
		go func(i int, r Repo) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			updateRepo(i, r, ch)
		}(i, r)
	}
	wg.Wait()
	ch <- allDoneMsg{}
}

func updateRepo(i int, r Repo, ch chan<- tea.Msg) {
	fail := func(out string, err error) {
		msg := firstLine(out)
		if msg == "" {
			msg = err.Error()
		}
		ch <- repoDoneMsg{idx: i, err: errors.New(msg)}
	}

	ch <- stageMsg{idx: i, stage: "⇣ fetching origin"}
	if out, err := git(r.Path, "fetch", "origin"); err != nil {
		fail(out, err)
		return
	}

	branch := defaultBranch(r.Path)
	ch <- stageMsg{idx: i, stage: "⎇ checking out " + branch}
	if out, err := git(r.Path, "checkout", branch); err != nil {
		fail(out, err)
		return
	}

	before, _ := git(r.Path, "rev-parse", "HEAD")
	ch <- stageMsg{idx: i, stage: "⇡ pulling"}
	if out, err := git(r.Path, "merge", "--ff-only", "origin/"+branch); err != nil {
		fail(out, err)
		return
	}
	after, _ := git(r.Path, "rev-parse", "HEAD")

	ahead := 0
	if before != after {
		if out, err := git(r.Path, "rev-list", "--count", before+".."+after); err == nil {
			ahead, _ = strconv.Atoi(out)
		}
	}
	ch <- repoDoneMsg{idx: i, branch: branch, ahead: ahead}
}
