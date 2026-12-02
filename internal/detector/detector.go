package detector

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Jundev66/biz-harness/internal/manifest"
)

type packageJSON struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

type composerJSON struct {
	Require    map[string]string `json:"require"`
	RequireDev map[string]string `json:"require-dev"`
}

func Detect(projectDir string, stacks []manifest.StackManifest) ([]string, error) {
	pkgDeps := readPackageDeps(filepath.Join(projectDir, "package.json"))
	compDeps := readComposerDeps(filepath.Join(projectDir, "composer.json"))
	composeText := readFirstExisting(projectDir, []string{
		"docker-compose.yml",
		"docker-compose.yaml",
		"compose.yml",
		"compose.yaml",
	})
	envText := readFirstExisting(projectDir, []string{".env", ".env.example"})

	var detected []string
	for _, s := range stacks {
		if matchesStack(projectDir, s.Detect, pkgDeps, compDeps, composeText, envText) {
			detected = append(detected, s.Name)
		}
	}

	sort.Strings(detected)
	return detected, nil
}

func matchesStack(
	projectDir string,
	rules manifest.DetectRules,
	pkgDeps map[string]bool,
	compDeps map[string]bool,
	composeText string,
	envText string,
) bool {
	if len(rules.PackageJSONDeps) > 0 {
		for _, dep := range rules.PackageJSONDeps {
			if pkgDeps[dep] {
				return true
			}
		}
	}

	if len(rules.ComposerDeps) > 0 {
		for _, dep := range rules.ComposerDeps {
			if compDeps[dep] {
				return true
			}
		}
	}

	if len(rules.PackageJSONDeps) == 0 && len(rules.ComposerDeps) == 0 {
		for _, f := range rules.Files {
			if fileExists(filepath.Join(projectDir, f)) {
				return true
			}
		}
	}

	if composeText != "" {
		lower := strings.ToLower(composeText)
		for _, img := range rules.ComposeImages {
			if strings.Contains(lower, strings.ToLower(img)) {
				return true
			}
		}
	}

	if envText != "" {
		lower := strings.ToLower(envText)
		for _, pat := range rules.EnvPatterns {
			if strings.Contains(lower, strings.ToLower(pat)) {
				return true
			}
		}
	}

	for _, glob := range rules.FileGlobs {
		matches, _ := filepath.Glob(filepath.Join(projectDir, glob))
		if len(matches) > 0 {
			return true
		}
	}

	return false
}

func readPackageDeps(path string) map[string]bool {
	deps := make(map[string]bool)
	raw, err := os.ReadFile(path)
	if err != nil {
		return deps
	}
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	var pkg packageJSON
	if err := json.Unmarshal(raw, &pkg); err != nil {
		return deps
	}
	for k := range pkg.Dependencies {
		deps[k] = true
	}
	for k := range pkg.DevDependencies {
		deps[k] = true
	}
	return deps
}

func readComposerDeps(path string) map[string]bool {
	deps := make(map[string]bool)
	raw, err := os.ReadFile(path)
	if err != nil {
		return deps
	}
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	var comp composerJSON
	if err := json.Unmarshal(raw, &comp); err != nil {
		return deps
	}
	for k := range comp.Require {
		deps[k] = true
	}
	for k := range comp.RequireDev {
		deps[k] = true
	}
	return deps
}

func readFirstExisting(dir string, names []string) string {
	var b strings.Builder
	for _, n := range names {
		raw, err := os.ReadFile(filepath.Join(dir, n))
		if err == nil {
			b.Write(raw)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
