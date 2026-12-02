package manifest_test

import (
	"testing"

	"github.com/Jundev66/biz-harness/harness"
	"github.com/Jundev66/biz-harness/internal/manifest"
)

func TestLoadCatalogAndResolve(t *testing.T) {
	cat, err := manifest.LoadCatalog(harness.FS)
	if err != nil {
		t.Fatalf("LoadCatalog failed: %v", err)
	}

	expectedStacks := []string{
		"angular", "erp-fiscal", "go", "laravel-php",
		"mysql", "nextjs-react", "node-express", "postgres",
		"python", "redis", "soap",
	}
	for _, name := range expectedStacks {
		if _, ok := cat.Stacks[name]; !ok {
			t.Errorf("expected stack %q in catalog", name)
		}
	}

	resolved, recs, err := cat.Resolve([]string{"node-express"}, false)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if len(resolved) != 1 || resolved[0].Name != "node-express" {
		t.Fatalf("unexpected resolved stacks: %+v", resolved)
	}
	if len(recs) != 2 {
		t.Fatalf("expected 2 recommended stacks (postgres, redis), got %v", recs)
	}

	resolvedWithRecs, missing, err := cat.Resolve([]string{"node-express"}, true)
	if err != nil {
		t.Fatalf("Resolve with recommended failed: %v", err)
	}
	if len(resolvedWithRecs) != 3 || len(missing) != 0 {
		t.Fatalf("expected 3 resolved and 0 missing, got %d resolved, %v missing", len(resolvedWithRecs), missing)
	}
}
