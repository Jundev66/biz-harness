package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Jundev66/biz-harness/harness"
	"github.com/Jundev66/biz-harness/internal/applier"
	"github.com/Jundev66/biz-harness/internal/detector"
	"github.com/Jundev66/biz-harness/internal/manifest"
	"github.com/Jundev66/biz-harness/internal/tui"
	"github.com/Jundev66/biz-harness/internal/webui"
)

const version = "0.2.0"

func main() {
	if len(os.Args) < 2 {
		runInteractive(nil)
		return
	}

	cmd := os.Args[1]
	switch cmd {
	case "ui":
		runInteractive(os.Args[2:])
	case "web":
		runWeb(os.Args[2:])
	case "list":
		runList(os.Args[2:])
	case "detect":
		runDetect(os.Args[2:])
	case "apply":
		runApply(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("biz-harness %s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func loadCatalog(sourceDir string) *manifest.Catalog {
	var fsys fs.FS = harness.FS
	if sourceDir != "" {
		fsys = os.DirFS(sourceDir)
	}
	cat, err := manifest.LoadCatalog(fsys)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading harness catalog: %v\n", err)
		os.Exit(1)
	}
	return cat
}

func orderedStacks(cat *manifest.Catalog) []manifest.StackManifest {
	var all []manifest.StackManifest
	for _, name := range cat.Order {
		all = append(all, cat.Stacks[name])
	}
	return all
}

func runInteractive(args []string) {
	fsFlags := flag.NewFlagSet("ui", flag.ExitOnError)
	project := fsFlags.String("project", ".", "Target project directory")
	source := fsFlags.String("source", "", "Optional custom harness directory")
	_ = fsFlags.Parse(args)

	absProject, err := filepath.Abs(*project)
	if err != nil {
		absProject = *project
	}

	cat := loadCatalog(*source)
	allStacks := orderedStacks(cat)
	detected, err := detector.Detect(absProject, allStacks)
	if err != nil {
		fmt.Fprintf(os.Stderr, "detect error: %v\n", err)
		os.Exit(1)
	}

	sel, err := tui.Run(absProject, allStacks, detected)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ui error: %v\n", err)
		os.Exit(1)
	}
	if !sel.Confirmed {
		fmt.Println("Cancelled.")
		return
	}

	resolved, _, err := cat.Resolve(sel.Stacks, false)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve error: %v\n", err)
		os.Exit(1)
	}

	res, err := applier.Apply(cat, applier.Options{
		ProjectDir: absProject,
		Stacks:     resolved,
		Targets:    sel.Targets,
		ExcludeGit: sel.ExcludeGit,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "apply error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Applied %d agents, %d skills, %d rules (%d files) to %s\n",
		len(res.AgentsApplied), len(res.SkillsApplied), len(res.RulesApplied), len(res.FilesWritten), absProject)
	fmt.Printf("Subagents: %s\n", strings.Join(res.AgentsApplied, ", "))
}

func runWeb(args []string) {
	fsFlags := flag.NewFlagSet("web", flag.ExitOnError)
	project := fsFlags.String("project", ".", "Target project directory")
	port := fsFlags.Int("port", 7744, "Local HTTP port")
	source := fsFlags.String("source", "", "Optional custom harness directory")
	_ = fsFlags.Parse(args)

	cat := loadCatalog(*source)
	if err := webui.Serve(cat, *project, *port); err != nil {
		fmt.Fprintf(os.Stderr, "web error: %v\n", err)
		os.Exit(1)
	}
}

func runList(args []string) {
	fsFlags := flag.NewFlagSet("list", flag.ExitOnError)
	source := fsFlags.String("source", "", "Optional custom harness directory")
	_ = fsFlags.Parse(args)

	cat := loadCatalog(*source)
	fmt.Println("Available stacks:")
	for _, name := range cat.Order {
		s := cat.Stacks[name]
		rec := ""
		if len(s.Recommends) > 0 {
			rec = fmt.Sprintf(" (recommends: %s)", strings.Join(s.Recommends, ", "))
		}
		fmt.Printf("  %-14s [%-11s] %s%s\n", s.Name, s.Category, s.Description, rec)
	}
}

func runDetect(args []string) {
	fsFlags := flag.NewFlagSet("detect", flag.ExitOnError)
	project := fsFlags.String("project", ".", "Target project directory")
	source := fsFlags.String("source", "", "Optional custom harness directory")
	_ = fsFlags.Parse(args)

	cat := loadCatalog(*source)
	detected, err := detector.Detect(*project, orderedStacks(cat))
	if err != nil {
		fmt.Fprintf(os.Stderr, "detect error: %v\n", err)
		os.Exit(1)
	}

	if len(detected) == 0 {
		fmt.Println("No stacks auto-detected. Base harness still applies.")
		return
	}

	_, recs, _ := cat.Resolve(detected, false)
	fmt.Printf("Detected stacks: %s\n", strings.Join(detected, ", "))
	if len(recs) > 0 {
		fmt.Printf("Recommended companion stacks: %s\n", strings.Join(recs, ", "))
	}
}

func runApply(args []string) {
	fsFlags := flag.NewFlagSet("apply", flag.ExitOnError)
	project := fsFlags.String("project", ".", "Target project directory")
	stackFlag := fsFlags.String("stack", "", "Comma-separated stacks (auto-detects if omitted)")
	withRec := fsFlags.Bool("with-recommended", false, "Include recommended companion stacks")
	targetFlag := fsFlags.String("target", "all", "Target runtimes: antigravity, claude, opencode, all")
	dryRun := fsFlags.Bool("dry-run", false, "Preview changes without writing files")
	excludeGit := fsFlags.Bool("exclude-git", false, "Add harness directories to .git/info/exclude")
	interactive := fsFlags.Bool("i", false, "Launch interactive visual stack selector")
	source := fsFlags.String("source", "", "Optional custom harness directory")
	_ = fsFlags.Parse(args)

	if *interactive {
		runInteractive([]string{"--project", *project, "--source", *source})
		return
	}

	cat := loadCatalog(*source)
	targets, err := applier.ParseTargets(*targetFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid target: %v\n", err)
		os.Exit(1)
	}

	var requested []string
	if *stackFlag != "" {
		for _, p := range strings.Split(*stackFlag, ",") {
			trimmed := strings.TrimSpace(p)
			if trimmed != "" {
				requested = append(requested, trimmed)
			}
		}
	} else {
		detected, err := detector.Detect(*project, orderedStacks(cat))
		if err != nil {
			fmt.Fprintf(os.Stderr, "detect error: %v\n", err)
			os.Exit(1)
		}
		requested = detected
		if len(requested) > 0 {
			fmt.Printf("Auto-detected stacks: %s\n", strings.Join(requested, ", "))
		} else {
			fmt.Println("No stacks auto-detected; applying base harness.")
		}
	}

	resolved, missingRecs, err := cat.Resolve(requested, *withRec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve error: %v\n", err)
		os.Exit(1)
	}

	res, err := applier.Apply(cat, applier.Options{
		ProjectDir: *project,
		Stacks:     resolved,
		Targets:    targets,
		DryRun:     *dryRun,
		ExcludeGit: *excludeGit,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "apply error: %v\n", err)
		os.Exit(1)
	}

	mode := "Applied"
	if *dryRun {
		mode = "[DRY-RUN] Would apply"
	}
	fmt.Printf("%s %d agents, %d skills, %d rules (%d files).\n",
		mode, len(res.AgentsApplied), len(res.SkillsApplied), len(res.RulesApplied), len(res.FilesWritten))
	fmt.Printf("Subagents: %s\n", strings.Join(res.AgentsApplied, ", "))
	if len(missingRecs) > 0 {
		fmt.Printf("Tip â€” recommended companion stacks not included: %s (pass --with-recommended)\n",
			strings.Join(missingRecs, ", "))
	}
}

func printUsage() {
	fmt.Print(`biz-harness - Portable AI Engineering Harness CLI

Usage:
  biz-harness                   Launch interactive visual stack selector
  biz-harness ui [flags]        Launch interactive terminal stack selector
  biz-harness web [flags]       Launch visual browser stack selector (http://127.0.0.1:7744)
  biz-harness list              List available technology stacks
  biz-harness detect            Auto-detect stacks in a target project
  biz-harness apply [flags]     Sync base + stack agents, skills, rules, and dynamic orchestrator roster
  biz-harness version           Print CLI version
`)
}
