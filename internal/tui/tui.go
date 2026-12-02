package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Jundev66/biz-harness/internal/applier"
	"github.com/Jundev66/biz-harness/internal/manifest"
)

type section int

const (
	sectionStacks section = iota
	sectionOptions
)

type Selection struct {
	Confirmed  bool
	Stacks     []string
	Targets    []applier.Target
	ExcludeGit bool
}

type optionItem struct {
	label   string
	target  applier.Target
	isGit   bool
	checked bool
}

type Model struct {
	projectDir   string
	stacks       []manifest.StackManifest
	detected     map[string]bool
	selected     map[string]bool
	options      []optionItem
	focusSection section
	stackCursor  int
	optCursor    int
	result       Selection
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	dimStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	selStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	detBadge   = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	recBadge   = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	catStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("75"))
	boxStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Padding(0, 1)
)

func NewModel(projectDir string, stacks []manifest.StackManifest, detected []string) Model {
	detMap := make(map[string]bool, len(detected))
	selMap := make(map[string]bool, len(detected))
	for _, d := range detected {
		detMap[d] = true
		selMap[d] = true
	}

	opts := []optionItem{
		{label: "Antigravity (.agents/ + AGENTS.md)", target: applier.TargetAntigravity, checked: true},
		{label: "Claude Code (.claude/ + CLAUDE.md)", target: applier.TargetClaude, checked: true},
		{label: "OpenCode (.opencode/ + AGENTS.md)", target: applier.TargetOpenCode, checked: true},
		{label: "Exclude from .git/info/exclude", isGit: true, checked: false},
	}

	return Model{
		projectDir: projectDir,
		stacks:     stacks,
		detected:   detMap,
		selected:   selMap,
		options:    opts,
	}
}

func Run(projectDir string, stacks []manifest.StackManifest, detected []string) (Selection, error) {
	m := NewModel(projectDir, stacks, detected)
	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return Selection{}, err
	}
	resModel, ok := finalModel.(Model)
	if !ok {
		return Selection{}, fmt.Errorf("unexpected model type")
	}
	return resModel.result, nil
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.result.Confirmed = false
			return m, tea.Quit

		case "tab":
			if m.focusSection == sectionStacks {
				m.focusSection = sectionOptions
			} else {
				m.focusSection = sectionStacks
			}

		case "up", "k":
			if m.focusSection == sectionStacks && m.stackCursor > 0 {
				m.stackCursor--
			} else if m.focusSection == sectionOptions && m.optCursor > 0 {
				m.optCursor--
			}

		case "down", "j":
			if m.focusSection == sectionStacks && m.stackCursor < len(m.stacks)-1 {
				m.stackCursor++
			} else if m.focusSection == sectionOptions && m.optCursor < len(m.options)-1 {
				m.optCursor++
			}

		case " ":
			if m.focusSection == sectionStacks && len(m.stacks) > 0 {
				name := m.stacks[m.stackCursor].Name
				m.selected[name] = !m.selected[name]
			} else if m.focusSection == sectionOptions && len(m.options) > 0 {
				m.options[m.optCursor].checked = !m.options[m.optCursor].checked
			}

		case "r":
			for name := range m.recommendedMap() {
				m.selected[name] = true
			}

		case "enter":
			m.result = m.buildSelection()
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) View() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("biz-harness â€” Interactive Stack Selector"))
	b.WriteString("\n")
	b.WriteString(dimStyle.Render("Project: " + m.projectDir))
	b.WriteString("\n\n")

	recMap := m.recommendedMap()

	var stacksView strings.Builder
	stacksHeader := "1. Stacks (base is always included)"
	if m.focusSection == sectionStacks {
		stacksHeader = selStyle.Render("â–¸ " + stacksHeader)
	} else {
		stacksHeader = dimStyle.Render("  " + stacksHeader)
	}
	stacksView.WriteString(stacksHeader + "\n")

	for i, s := range m.stacks {
		cursor := "  "
		if m.focusSection == sectionStacks && i == m.stackCursor {
			cursor = selStyle.Render("â€º ")
		}
		box := "[ ]"
		if m.selected[s.Name] {
			box = selStyle.Render("[x]")
		}

		badges := ""
		if m.detected[s.Name] {
			badges += " " + detBadge.Render("DETECTED")
		}
		if recMap[s.Name] && !m.selected[s.Name] {
			badges += " " + recBadge.Render("RECOMMENDED")
		}

		line := fmt.Sprintf("%s%s %-14s %s %s%s",
			cursor,
			box,
			s.Name,
			catStyle.Render(fmt.Sprintf("[%-11s]", s.Category)),
			dimStyle.Render(s.Description),
			badges,
		)
		stacksView.WriteString(line + "\n")
	}

	b.WriteString(boxStyle.Render(strings.TrimRight(stacksView.String(), "\n")))
	b.WriteString("\n\n")

	var optsView strings.Builder
	optsHeader := "2. Targets & Git Options"
	if m.focusSection == sectionOptions {
		optsHeader = selStyle.Render("â–¸ " + optsHeader)
	} else {
		optsHeader = dimStyle.Render("  " + optsHeader)
	}
	optsView.WriteString(optsHeader + "\n")

	for i, o := range m.options {
		cursor := "  "
		if m.focusSection == sectionOptions && i == m.optCursor {
			cursor = selStyle.Render("â€º ")
		}
		box := "[ ]"
		if o.checked {
			box = selStyle.Render("[x]")
		}
		optsView.WriteString(fmt.Sprintf("%s%s %s\n", cursor, box, o.label))
	}

	b.WriteString(boxStyle.Render(strings.TrimRight(optsView.String(), "\n")))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("â†‘/â†“: move â€¢ Space: toggle â€¢ Tab: switch section â€¢ r: add recommended â€¢ Enter: apply â€¢ q: cancel"))
	b.WriteString("\n")

	return b.String()
}

func (m Model) recommendedMap() map[string]bool {
	rec := make(map[string]bool)
	for _, s := range m.stacks {
		if m.selected[s.Name] {
			for _, r := range s.Recommends {
				rec[r] = true
			}
		}
	}
	return rec
}

func (m Model) buildSelection() Selection {
	var selectedStacks []string
	for _, s := range m.stacks {
		if m.selected[s.Name] {
			selectedStacks = append(selectedStacks, s.Name)
		}
	}

	var targets []applier.Target
	excludeGit := false
	for _, o := range m.options {
		if !o.checked {
			continue
		}
		if o.isGit {
			excludeGit = true
		} else {
			targets = append(targets, o.target)
		}
	}
	if len(targets) == 0 {
		targets = []applier.Target{applier.TargetAntigravity, applier.TargetClaude, applier.TargetOpenCode}
	}

	return Selection{
		Confirmed:  true,
		Stacks:     selectedStacks,
		Targets:    targets,
		ExcludeGit: excludeGit,
	}
}
