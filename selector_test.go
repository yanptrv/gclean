package main

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func makeRepos(n int) []Repo {
	repos := make([]Repo, n)
	for i := range repos {
		repos[i] = Repo{Name: fmt.Sprintf("repo-%d", i+1), Branch: "feature"}
	}
	return repos
}

func press(t *testing.T, m selectorModel, keys ...string) selectorModel {
	t.Helper()
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "up":
			msg = tea.KeyMsg{Type: tea.KeyUp}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEscape}
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "space":
			msg = tea.KeyMsg{Type: tea.KeySpace}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		next, _ := m.Update(msg)
		m = next.(selectorModel)
	}
	return m
}

func expire(t *testing.T, m selectorModel) selectorModel {
	t.Helper()
	next, _ := m.Update(numbufExpiredMsg{gen: m.numbufGen})
	return next.(selectorModel)
}

func TestDigitTogglesInstantlyWhenUnambiguous(t *testing.T) {
	m := press(t, newSelector(makeRepos(5)), "3")
	if !m.selected[2] {
		t.Fatal("expected repo 3 to be selected")
	}
	if m.cursor != 2 {
		t.Fatalf("expected cursor on row 3, got %d", m.cursor)
	}
	if m.numbuf != "" {
		t.Fatalf("expected empty numbuf, got %q", m.numbuf)
	}
}

func TestDigitWaitsWhenAmbiguous(t *testing.T) {
	m := press(t, newSelector(makeRepos(18)), "1")
	if m.numbuf != "1" {
		t.Fatalf("expected numbuf %q, got %q", "1", m.numbuf)
	}
	if m.selected[0] {
		t.Fatal("repo 1 should not be selected yet")
	}
}

func TestTwoDigitToggle(t *testing.T) {
	m := press(t, newSelector(makeRepos(18)), "1", "4")
	if !m.selected[13] {
		t.Fatal("expected repo 14 to be selected")
	}
	if m.selected[0] || m.selected[3] {
		t.Fatal("repos 1 and 4 should not be selected")
	}
}

func TestOverflowDigitSplitsIntoTwoToggles(t *testing.T) {
	m := press(t, newSelector(makeRepos(18)), "3", "5")
	if !m.selected[2] || !m.selected[4] {
		t.Fatal("expected repos 3 and 5 to both be selected")
	}
}

func TestNumbufExpiryAppliesToggle(t *testing.T) {
	m := press(t, newSelector(makeRepos(18)), "1")
	m = expire(t, m)
	if !m.selected[0] {
		t.Fatal("expected repo 1 to be selected after expiry")
	}
}

func TestStaleExpiryIsIgnored(t *testing.T) {
	m := press(t, newSelector(makeRepos(18)), "1")
	stale := numbufExpiredMsg{gen: m.numbufGen - 1}
	next, _ := m.Update(stale)
	m = next.(selectorModel)
	if m.numbuf != "1" {
		t.Fatalf("stale expiry should not clear numbuf, got %q", m.numbuf)
	}
}

func TestCursorWrapsAround(t *testing.T) {
	m := press(t, newSelector(makeRepos(3)), "up")
	if m.cursor != 2 {
		t.Fatalf("expected cursor to wrap to last row, got %d", m.cursor)
	}
	m = press(t, m, "down")
	if m.cursor != 0 {
		t.Fatalf("expected cursor to wrap to first row, got %d", m.cursor)
	}
}

func TestEscClearsSelection(t *testing.T) {
	m := press(t, newSelector(makeRepos(5)), "1", "2", "esc")
	for i, s := range m.selected {
		if s {
			t.Fatalf("expected row %d to be deselected", i+1)
		}
	}
}

func TestInvertAndToggleAll(t *testing.T) {
	m := press(t, newSelector(makeRepos(4)), "2", "i")
	want := []bool{true, false, true, true}
	for i := range want {
		if m.selected[i] != want[i] {
			t.Fatalf("after invert, row %d: want %v got %v", i+1, want[i], m.selected[i])
		}
	}
	m = press(t, m, "a")
	for i, s := range m.selected {
		if !s {
			t.Fatalf("after a with partial selection, row %d should be selected", i+1)
		}
	}
	m = press(t, m, "a")
	for i, s := range m.selected {
		if s {
			t.Fatalf("after a with full selection, row %d should be deselected", i+1)
		}
	}
}

func TestEnterConfirmsAndQuitDiscards(t *testing.T) {
	m := press(t, newSelector(makeRepos(5)), "2", "3", "enter")
	if got := len(m.chosen()); got != 2 {
		t.Fatalf("expected 2 chosen repos, got %d", got)
	}

	m = press(t, newSelector(makeRepos(5)), "2", "q")
	if got := len(m.chosen()); got != 0 {
		t.Fatalf("expected 0 chosen repos after quit, got %d", got)
	}
}

func TestPendingNumbufAppliedOnEnter(t *testing.T) {
	m := press(t, newSelector(makeRepos(18)), "1", "enter")
	if !m.selected[0] {
		t.Fatal("pending numbuf should be applied on enter")
	}
}
