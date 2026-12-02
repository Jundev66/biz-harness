package applier

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Jundev66/biz-harness/internal/manifest"
)

type Target string

const (
	TargetAntigravity Target = "antigravity"
	TargetClaude      Target = "claude"
	TargetOpenCode    Target = "opencode"
	TargetAll         Target = "all"
)

type Options struct {
	ProjectDir string
	Stacks     []manifest.StackManifest
	Targets    []Target
	DryRun     bool
	ExcludeGit bool
}

type AgentInfo struct {
	Name        string
	Description string
	SourcePath  string
	Content     []byte
}

type Result struct {
	AgentsApplied []string
	SkillsApplied []string
	RulesApplied  []string
	FilesWritten  []string
}

const (
	blockStart = "<!-- biz-harness:start -->"
	blockEnd   = "<!-- biz-harness:end -->"
)

func ParseTargets(raw string) ([]Target, error) {
	if raw == "" || raw == "all" {
		return []Target{TargetAntigravity, TargetClaude, TargetOpenCode}, nil
	}
	parts := strings.Split(raw, ",")
	var targets []Target
	seen := make(map[Target]bool)
	for _, p := range parts {
		t := Target(strings.TrimSpace(strings.ToLower(p)))
		switch t {
		case TargetAntigravity, TargetClaude, TargetOpenCode:
			if !seen[t] {
				seen[t] = true
				targets = append(targets, t)
			}
		case TargetAll:
			return []Target{TargetAntigravity, TargetClaude, TargetOpenCode}, nil
		default:
			return nil, fmt.Errorf("unknown target %q (valid: antigravity, claude, opencode, all)", t)
		}
	}
	return targets, nil
}

func Apply(cat *manifest.Catalog, opts Options) (*Result, error) {
	agents := make(map[string]AgentInfo)
	rules := make(map[string][]byte)
	skills := make(map[string]string)

	roots := []string{"base"}
	for _, s := range opts.Stacks {
		roots = append(roots, path.Join("stacks", s.Name))
	}

	for _, root := range roots {
		if err := collectMarkdowns(cat.FS, path.Join(root, "agents"), func(name string, data []byte) {
			agents[name] = AgentInfo{
				Name:        strings.TrimSuffix(name, ".md"),
				Description: extractDescription(string(data)),
				SourcePath:  path.Join(root, "agents", name),
				Content:     data,
			}
		}); err != nil {
			return nil, err
		}

		if err := collectMarkdowns(cat.FS, path.Join(root, "rules"), func(name string, data []byte) {
			rules[name] = data
		}); err != nil {
			return nil, err
		}

		if err := collectSkillDirs(cat.FS, path.Join(root, "skills"), skills); err != nil {
			return nil, err
		}
	}

	res := &Result{}
	agentNames := sortedAgentKeys(agents)
	ruleNames := sortedMapKeys(rules)
	skillNames := sortedStringMapKeys(skills)

	for _, n := range agentNames {
		res.AgentsApplied = append(res.AgentsApplied, strings.TrimSuffix(n, ".md"))
	}
	res.RulesApplied = ruleNames
	res.SkillsApplied = skillNames

	roster := buildOrchestratorRoster(opts.Stacks, agents, agentNames, skillNames, ruleNames)

	wroteAgentsMD := false
	for _, target := range opts.Targets {
		switch target {
		case TargetAntigravity:
			if err := writeFilesForTarget(cat.FS, opts.ProjectDir, ".agents", "agents", agents, rules, skills, opts.DryRun, res); err != nil {
				return nil, err
			}
			if !wroteAgentsMD {
				p := filepath.Join(opts.ProjectDir, "AGENTS.md")
				if err := upsertBoundedBlock(p, roster, opts.DryRun); err != nil {
					return nil, err
				}
				res.FilesWritten = append(res.FilesWritten, p)
				wroteAgentsMD = true
			}

		case TargetClaude:
			if err := writeFilesForTarget(cat.FS, opts.ProjectDir, ".claude", "agents", agents, nil, skills, opts.DryRun, res); err != nil {
				return nil, err
			}
			p := filepath.Join(opts.ProjectDir, "CLAUDE.md")
			if err := upsertBoundedBlock(p, roster, opts.DryRun); err != nil {
				return nil, err
			}
			res.FilesWritten = append(res.FilesWritten, p)

		case TargetOpenCode:
			if err := writeFilesForTarget(cat.FS, opts.ProjectDir, ".opencode", "agent", agents, nil, skills, opts.DryRun, res); err != nil {
				return nil, err
			}
			if !wroteAgentsMD {
				p := filepath.Join(opts.ProjectDir, "AGENTS.md")
				if err := upsertBoundedBlock(p, roster, opts.DryRun); err != nil {
					return nil, err
				}
				res.FilesWritten = append(res.FilesWritten, p)
				wroteAgentsMD = true
			}
		}
	}

	if opts.ExcludeGit {
		if err := excludeFromGit(opts.ProjectDir, opts.Targets, opts.DryRun); err != nil {
			return nil, err
		}
	}

	return res, nil
}

func collectMarkdowns(fsys fs.FS, dir string, onFile func(name string, data []byte)) error {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		if os.IsNotExist(err) || strings.Contains(err.Error(), "file does not exist") {
			return nil
		}
		return fmt.Errorf("read %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := fs.ReadFile(fsys, path.Join(dir, e.Name()))
		if err != nil {
			return fmt.Errorf("read file %s: %w", path.Join(dir, e.Name()), err)
		}
		onFile(e.Name(), raw)
	}
	return nil
}

func collectSkillDirs(fsys fs.FS, dir string, skills map[string]string) error {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		if os.IsNotExist(err) || strings.Contains(err.Error(), "file does not exist") {
			return nil
		}
		return fmt.Errorf("read %s: %w", dir, err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		skills[e.Name()] = path.Join(dir, e.Name())
	}
	return nil
}

func writeFilesForTarget(
	fsys fs.FS,
	projectDir string,
	rootDirName string,
	agentDirName string,
	agents map[string]AgentInfo,
	rules map[string][]byte,
	skills map[string]string,
	dryRun bool,
	res *Result,
) error {
	baseTarget := filepath.Join(projectDir, rootDirName)

	for _, name := range sortedAgentKeys(agents) {
		dest := filepath.Join(baseTarget, agentDirName, name)
		if err := writeFileSafe(dest, agents[name].Content, dryRun); err != nil {
			return err
		}
		res.FilesWritten = append(res.FilesWritten, dest)
	}

	for _, name := range sortedMapKeys(rules) {
		dest := filepath.Join(baseTarget, "rules", name)
		if err := writeFileSafe(dest, rules[name], dryRun); err != nil {
			return err
		}
		res.FilesWritten = append(res.FilesWritten, dest)
	}

	for _, skillName := range sortedStringMapKeys(skills) {
		srcSkillDir := skills[skillName]
		destSkillDir := filepath.Join(baseTarget, "skills", skillName)
		if err := copyEmbedDir(fsys, srcSkillDir, destSkillDir, dryRun, res); err != nil {
			return err
		}
	}

	return nil
}

func copyEmbedDir(fsys fs.FS, srcDir, destDir string, dryRun bool, res *Result) error {
	return fs.WalkDir(fsys, srcDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(p, srcDir+"/")
		dest := filepath.Join(destDir, filepath.FromSlash(rel))
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		if err := writeFileSafe(dest, raw, dryRun); err != nil {
			return err
		}
		res.FilesWritten = append(res.FilesWritten, dest)
		return nil
	})
}

func writeFileSafe(dest string, data []byte, dryRun bool) error {
	if dryRun {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(dest), err)
	}
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", dest, err)
	}
	return nil
}

func buildOrchestratorRoster(
	stacks []manifest.StackManifest,
	agents map[string]AgentInfo,
	agentNames []string,
	skillNames []string,
	ruleNames []string,
) string {
	var b strings.Builder
	b.WriteString(blockStart)
	b.WriteString("\n## Biz-Harness Dynamic Orchestrator Roster\n\n")

	var stackNames []string
	for _, s := range stacks {
		stackNames = append(stackNames, s.Name)
	}
	if len(stackNames) == 0 {
		b.WriteString("**Active Stacks:** `base` only\n\n")
	} else {
		b.WriteString(fmt.Sprintf("**Active Stacks:** `%s`\n\n", strings.Join(stackNames, "`, `")))
	}

	b.WriteString("### Delegable Subagents for This Project\n")
	b.WriteString("Route implementation, architecture, security, and QA tasks to the matching specialized subagent below:\n\n")
	for _, fileName := range agentNames {
		a := agents[fileName]
		desc := a.Description
		if desc == "" {
			desc = "Specialized subagent"
		}
		b.WriteString(fmt.Sprintf("- **`%s`**: %s\n", a.Name, desc))
	}

	if len(skillNames) > 0 {
		b.WriteString(fmt.Sprintf("\n### Active Skills\n`%s`\n", strings.Join(skillNames, "`, `")))
	}
	if len(ruleNames) > 0 {
		b.WriteString(fmt.Sprintf("\n### Active Rules\n`%s`\n", strings.Join(ruleNames, "`, `")))
	}
	b.WriteString(blockEnd)
	return b.String()
}

func upsertBoundedBlock(filePath, block string, dryRun bool) error {
	if dryRun {
		return nil
	}
	existingBytes, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return writeFileSafe(filePath, []byte(block+"\n"), false)
		}
		return fmt.Errorf("read %s: %w", filePath, err)
	}

	content := string(existingBytes)
	startIdx := strings.Index(content, blockStart)
	endIdx := strings.Index(content, blockEnd)

	var updated string
	if startIdx != -1 && endIdx != -1 && endIdx > startIdx {
		updated = content[:startIdx] + block + content[endIdx+len(blockEnd):]
	} else {
		trimmed := strings.TrimRight(content, "\r\n")
		if trimmed == "" {
			updated = block + "\n"
		} else {
			updated = trimmed + "\n\n" + block + "\n"
		}
	}

	return writeFileSafe(filePath, []byte(updated), false)
}

func excludeFromGit(projectDir string, targets []Target, dryRun bool) error {
	gitInfoDir := filepath.Join(projectDir, ".git", "info")
	if _, err := os.Stat(gitInfoDir); err != nil {
		return nil
	}
	excludePath := filepath.Join(gitInfoDir, "exclude")
	existing, _ := os.ReadFile(excludePath)
	content := string(existing)

	var additions []string
	checkAdd := func(entry string) {
		if !strings.Contains(content, entry) {
			additions = append(additions, entry)
		}
	}

	for _, t := range targets {
		switch t {
		case TargetAntigravity:
			checkAdd(".agents/")
			checkAdd("AGENTS.md")
		case TargetClaude:
			checkAdd(".claude/")
			checkAdd("CLAUDE.md")
		case TargetOpenCode:
			checkAdd(".opencode/")
			checkAdd("AGENTS.md")
		}
	}

	if len(additions) == 0 || dryRun {
		return nil
	}

	var b strings.Builder
	if content != "" && !strings.HasSuffix(content, "\n") {
		b.WriteByte('\n')
	}
	b.WriteString(content)
	for _, a := range additions {
		b.WriteString(a)
		b.WriteByte('\n')
	}
	return os.WriteFile(excludePath, []byte(b.String()), 0o644)
}

func extractDescription(md string) string {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "---" {
			break
		}
		if strings.HasPrefix(line, "description:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "description:"))
			return strings.Trim(val, `"'`)
		}
	}
	return ""
}

func sortedAgentKeys(m map[string]AgentInfo) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedMapKeys(m map[string][]byte) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedStringMapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
