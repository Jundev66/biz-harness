package applier_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Jundev66/biz-harness/harness"
	"github.com/Jundev66/biz-harness/internal/applier"
	"github.com/Jundev66/biz-harness/internal/manifest"
)

func TestApplyAllTargetsAndDynamicRoster(t *testing.T) {
	cat, err := manifest.LoadCatalog(harness.FS)
	if err != nil {
		t.Fatalf("LoadCatalog failed: %v", err)
	}

	resolved, _, err := cat.Resolve([]string{"node-express", "redis", "angular"}, false)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}

	tmp := t.TempDir()
	existingAgentsMD := "# My Project\n\nCustom project notes.\n"
	if err := os.WriteFile(filepath.Join(tmp, "AGENTS.md"), []byte(existingAgentsMD), 0o644); err != nil {
		t.Fatal(err)
	}

	targets, _ := applier.ParseTargets("all")
	res, err := applier.Apply(cat, applier.Options{
		ProjectDir: tmp,
		Stacks:     resolved,
		Targets:    targets,
	})
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}
	if len(res.AgentsApplied) == 0 || len(res.SkillsApplied) == 0 {
		t.Fatalf("expected agents and skills to be applied, got %+v", res)
	}

	expectedFiles := []string{
		filepath.Join(tmp, ".agents", "agents", "backend-worker-node.md"),
		filepath.Join(tmp, ".agents", "agents", "frontend-worker-angular.md"),
		filepath.Join(tmp, ".agents", "agents", "redis-specialist.md"),
		filepath.Join(tmp, ".agents", "skills", "codely-unit-testing", "SKILL.md"),
		filepath.Join(tmp, ".claude", "agents", "backend-worker-node.md"),
		filepath.Join(tmp, ".claude", "skills", "codely-unit-testing", "SKILL.md"),
		filepath.Join(tmp, ".opencode", "agent", "backend-worker-node.md"),
		filepath.Join(tmp, ".opencode", "skills", "codely-unit-testing", "SKILL.md"),
		filepath.Join(tmp, "CLAUDE.md"),
		filepath.Join(tmp, "AGENTS.md"),
	}
	for _, f := range expectedFiles {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("expected file %s to exist: %v", f, err)
		}
	}

	agentsMDBytes, err := os.ReadFile(filepath.Join(tmp, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	agentsMD := string(agentsMDBytes)
	if !strings.Contains(agentsMD, "Custom project notes.") {
		t.Errorf("existing AGENTS.md content was not preserved")
	}
	if !strings.Contains(agentsMD, "`backend-worker-node`") || !strings.Contains(agentsMD, "`redis-specialist`") {
		t.Errorf("dynamic orchestrator roster missing expected stack subagents:\n%s", agentsMD)
	}
	if strings.Contains(agentsMD, "`backend-worker`") {
		t.Errorf("laravel backend-worker should not be in node-express roster")
	}
}
