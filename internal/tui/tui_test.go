package tui_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Jundev66/biz-harness/internal/manifest"
	"github.com/Jundev66/biz-harness/internal/tui"
)

func TestModelNavigationSelectionAndConfirm(t *testing.T) {
	stacks := []manifest.StackManifest{
		{Name: "angular", Category: "frontend", Description: "Angular"},
		{Name: "node-express", Category: "backend", Description: "Node", Recommends: []string{"redis"}},
		{Name: "redis", Category: "infra", Description: "Redis"},
	}

	m := tui.NewModel("/tmp/demo", stacks, []string{"node-express"})

	view := m.View()
	if !strings.Contains(view, "DETECTED") || !strings.Contains(view, "RECOMMENDED") {
		t.Fatalf("expected DETECTED and RECOMMENDED badges in initial view:\n%s", view)
	}

	var model tea.Model = m
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeySpace})
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})

	finalView := model.View()
	if !strings.Contains(finalView, "[x] angular") {
		t.Errorf("expected angular to be checked after Space:\n%s", finalView)
	}
	if !strings.Contains(finalView, "[x] redis") {
		t.Errorf("expected redis to be checked after 'r' (add recommended):\n%s", finalView)
	}
}
