package manifest

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
)

type DetectRules struct {
	Files           []string `json:"files,omitempty"`
	PackageJSONDeps []string `json:"package_json_deps,omitempty"`
	ComposerDeps    []string `json:"composer_deps,omitempty"`
	ComposeImages   []string `json:"compose_images,omitempty"`
	EnvPatterns     []string `json:"env_patterns,omitempty"`
	FileGlobs       []string `json:"file_globs,omitempty"`
}

type StackManifest struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Category    string      `json:"category"`
	Detect      DetectRules `json:"detect"`
	Recommends  []string    `json:"recommends,omitempty"`
}

type Catalog struct {
	FS     fs.FS
	Stacks map[string]StackManifest
	Order  []string
}

func LoadCatalog(fsys fs.FS) (*Catalog, error) {
	entries, err := fs.ReadDir(fsys, "stacks")
	if err != nil {
		return nil, fmt.Errorf("read stacks directory: %w", err)
	}

	cat := &Catalog{
		FS:     fsys,
		Stacks: make(map[string]StackManifest),
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		manifestPath := path.Join("stacks", entry.Name(), "stack.json")
		raw, err := fs.ReadFile(fsys, manifestPath)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", manifestPath, err)
		}
		var m StackManifest
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("parse %s: %w", manifestPath, err)
		}
		if m.Name == "" {
			m.Name = entry.Name()
		}
		cat.Stacks[m.Name] = m
		cat.Order = append(cat.Order, m.Name)
	}

	sort.Strings(cat.Order)
	return cat, nil
}

func (c *Catalog) Resolve(names []string, includeRecommended bool) ([]StackManifest, []string, error) {
	seen := make(map[string]bool)
	var resolved []StackManifest
	var recommended []string

	queue := append([]string(nil), names...)
	for i := 0; i < len(queue); i++ {
		name := queue[i]
		if seen[name] {
			continue
		}
		m, ok := c.Stacks[name]
		if !ok {
			return nil, nil, fmt.Errorf("unknown stack %q", name)
		}
		seen[name] = true
		resolved = append(resolved, m)

		for _, rec := range m.Recommends {
			if !seen[rec] {
				recommended = append(recommended, rec)
				if includeRecommended {
					queue = append(queue, rec)
				}
			}
		}
	}

	var missingRecs []string
	recSeen := make(map[string]bool)
	for _, r := range recommended {
		if !seen[r] && !recSeen[r] {
			recSeen[r] = true
			missingRecs = append(missingRecs, r)
		}
	}
	sort.Strings(missingRecs)

	return resolved, missingRecs, nil
}
