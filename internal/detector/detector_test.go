package detector_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Jundev66/biz-harness/harness"
	"github.com/Jundev66/biz-harness/internal/detector"
	"github.com/Jundev66/biz-harness/internal/manifest"
)

func TestDetectStacks(t *testing.T) {
	cat, err := manifest.LoadCatalog(harness.FS)
	if err != nil {
		t.Fatalf("LoadCatalog failed: %v", err)
	}
	var all []manifest.StackManifest
	for _, name := range cat.Order {
		all = append(all, cat.Stacks[name])
	}

	tmp := t.TempDir()
	pkg := `{"dependencies":{"express":"^4.19.0","ioredis":"^5.4.0","pg":"^8.12.0"}}`
	if err := os.WriteFile(filepath.Join(tmp, "package.json"), []byte(pkg), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := detector.Detect(tmp, all)
	if err != nil {
		t.Fatalf("Detect failed: %v", err)
	}

	want := []string{"node-express", "postgres", "redis"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Detect() = %v, want %v", got, want)
	}
}
