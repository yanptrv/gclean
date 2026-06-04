package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const numbufTimeout = 200 * time.Millisecond

type numbufExpiredMsg struct{ gen int }

type selectorModel struct {
	repos     []Repo
	selected  []bool
	cursor    int
	numbuf    string
	numbufGen int
	width     int
	confirmed bool
}

func newSelector(repos []Repo) selectorModel {
	return selectorModel{
		repos:    repos,
		selected: make([]bool, len(repos)),
		width:    100,
	}
}

func (m selectorModel) Init() tea.Cmd { return nil }

func (m selectorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case numbufExpiredMsg:
		if msg.gen == m.numbufGen {
			m.applyNumbuf()
		}
	case tea.KeyMsg:
		key := msg.String()
		if len(key) == 1 && key >= "0" && key <= "9" {
			return m.handleDigit(key)
		}
		switch key {
		case "up", "k":
			m.numbuf = ""
			m.cursor = (m.cursor - 1 + len(m.repos)) % len(m.repos)
		case "down", "j":
			m.numbuf = ""
			m.cursor = (m.cursor + 1) % len(m.repos)
		case " ", "space":
			m.numbuf = ""
			m.selected[m.cursor] = !m.selected[m.cursor]
		case "a":
			m.numbuf = ""
			all := true
			for _, s := range m.selected {
				if !s {
					all = false
					break
				}
			}
			for i := range m.selected {
				m.selected[i] = !all
			}
		case "i":
			m.numbuf = ""
			for i := range m.selected {
				m.selected[i] = !m.selected[i]
			}
		case "esc":
			m.numbuf = ""
			for i := range m.selected {
				m.selected[i] = false
			}
		case "q", "ctrl+c":
			m.confirmed = false
			return m, tea.Quit
		case "enter":
			m.applyNumbuf()
			m.confirmed = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m selectorModel) handleDigit(d string) (tea.Model, tea.Cmd) {
	count := len(m.repos)
	cand := m.numbuf + d
	if n, err := strconv.Atoi(cand); err == nil && n >= 1 && n <= count {
		m.numbuf = cand
	} else {
		m.applyNumbuf()
		if n, err := strconv.Atoi(d); err == nil && n >= 1 && n <= count {
			m.numbuf = d
		}
	}
	if m.numbuf == "" {
		return m, nil
	}
	if n, _ := strconv.Atoi(m.numbuf); n*10 > count {
		m.applyNumbuf()
		return m, nil
	}
	m.numbufGen++
	gen := m.numbufGen
	return m, tea.Tick(numbufTimeout, func(time.Time) tea.Msg {
		return numbufExpiredMsg{gen: gen}
	})
}

func (m *selectorModel) applyNumbuf() {
	if m.numbuf == "" {
		return
	}
	n, err := strconv.Atoi(m.numbuf)
	m.numbuf = ""
	if err != nil || n < 1 || n > len(m.repos) {
		return
	}
	m.cursor = n - 1
	m.selected[m.cursor] = !m.selected[m.cursor]
}

func (m selectorModel) chosen() []Repo {
	if !m.confirmed {
		return nil
	}
	var out []Repo
	for i, r := range m.repos {
		if m.selected[i] {
			out = append(out, r)
		}
	}
	return out
}

var (
	cursorStyle = lipgloss.NewStyle().Reverse(true)
	helpStyle   = lipgloss.NewStyle().Faint(true)
)

func (m selectorModel) View() string {
	var b strings.Builder
	b.WriteString(helpStyle.Render(fmt.Sprintf(
		"↑/↓ move · 1-%d toggle by number · space toggle · a all · i invert · esc clear · enter confirm · q quit",
		len(m.repos))))
	b.WriteString("\n\n")
	for i, r := range m.repos {
		box := "[ ]"
		if m.selected[i] {
			box = "[x]"
		}
		line := fmt.Sprintf(" %2d %s %-35s %s", i+1, box, r.Name, r.Branch)
		if r.Behind > 0 {
			line += fmt.Sprintf(" ↓%d", r.Behind)
		}
		line = ansi.Truncate(line, m.width-2, "")
		if i == m.cursor {
			b.WriteString(cursorStyle.Render(">" + line))
		} else {
			b.WriteString(" " + line)
		}
		b.WriteString("\n")
	}
	if m.numbuf != "" {
		b.WriteString(helpStyle.Render("  #" + m.numbuf))
	}
	b.WriteString("\n")
	return b.String()
}
