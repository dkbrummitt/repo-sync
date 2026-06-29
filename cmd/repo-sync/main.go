package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/dkbrummitt/repo-sync/internal/config"
	"github.com/dkbrummitt/repo-sync/internal/git"
	"github.com/dkbrummitt/repo-sync/internal/prompt"
	"github.com/dkbrummitt/repo-sync/internal/sync"
)

func main() {
	// Define CLI flags
	configPath := flag.String("config", "", "Path to YAML configuration file")
	sourceRepo := flag.String("source", "", "Source Git repository URL")
	sourceBranch := flag.String("source-branch", "", "Source branch (defaults to 'main')")
	destRepo := flag.String("dest", "", "Destination Git repository URL")
	destBranch := flag.String("dest-branch", "", "Destination branch (defaults to 'main')")
	commitMsg := flag.String("message", "", "Custom commit message for destination repository")
	rawMappings := flag.String("mappings", "", "Comma-separated source:dest path mappings (e.g. 'src:dest,docs/README.md:imported-docs/README.md')")
	overwritePolicy := flag.String("overwrite-policy", "", "Action on conflicts: 'prompt', 'overwrite', 'skip'")
	cleanPolicy := flag.String("clean-policy", "", "Action on orphans: 'prompt', 'clean', 'keep'")
	nonInteractive := flag.Bool("non-interactive", false, "Disable prompts and use non-interactive defaults")
	noGpgSign := flag.Bool("no-gpg-sign", false, "Bypass GPG/SSH commit signing by passing --no-gpg-sign to git commit")
	directPush := flag.Bool("direct-push", false, "Push changes directly to the destination branch instead of creating a PR branch")

	flag.Parse()

	var cfg *config.Config
	var err error

	// Load base configuration if path is specified
	if *configPath != "" {
		cfg, err = config.LoadConfig(*configPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Initialize empty config with defaults
		cfg = &config.Config{
			SourceBranch:    "main",
			DestBranch:      "main",
			OverwritePolicy: "prompt",
			CleanPolicy:     "prompt",
		}
	}

	// Merge command line flags
	err = config.MergeFlags(
		cfg,
		*sourceRepo,
		*sourceBranch,
		*destRepo,
		*destBranch,
		*commitMsg,
		*overwritePolicy,
		*cleanPolicy,
		*nonInteractive,
		*noGpgSign,
		*directPush,
		*rawMappings,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing arguments: %v\n", err)
		os.Exit(1)
	}

	// Validate configuration
	if cfg.SourceRepo == "" {
		fmt.Fprintln(os.Stderr, "Error: Source repository (-source) is required")
		flag.Usage()
		os.Exit(1)
	}
	if cfg.DestRepo == "" {
		fmt.Fprintln(os.Stderr, "Error: Destination repository (-dest) is required")
		flag.Usage()
		os.Exit(1)
	}
	if len(cfg.Mappings) == 0 {
		fmt.Fprintln(os.Stderr, "Error: At least one mapping (-mappings or configured in file) is required")
		flag.Usage()
		os.Exit(1)
	}

	// Print config overview for user awareness
	fmt.Printf("Starting repo-sync with settings:\n")
	fmt.Printf("  Source Repo:      %s (branch: %s)\n", cfg.SourceRepo, cfg.SourceBranch)
	fmt.Printf("  Destination Repo: %s (branch: %s)\n", cfg.DestRepo, cfg.DestBranch)
	fmt.Printf("  Mappings:         %d mappings defined\n", len(cfg.Mappings))
	fmt.Printf("  Overwrite Policy: %s\n", cfg.OverwritePolicy)
	fmt.Printf("  Clean Policy:     %s\n", cfg.CleanPolicy)
	fmt.Printf("  Interactive Mode: %t\n", !cfg.NonInteractive)
	fmt.Printf("  GPG Sign Bypass:  %t\n", cfg.NoGpgSign)
	pushMode := "Create branch for PR"
	if cfg.DirectPush {
		pushMode = fmt.Sprintf("Direct to %s", cfg.DestBranch)
	}
	fmt.Printf("  Push Mode:        %s\n\n", pushMode)

	// Set up dependencies
	gitClient := git.NewClient()
	prompter := prompt.NewPrompter(os.Stdin, os.Stdout)
	manager := sync.NewSyncManager(cfg, gitClient, prompter, os.Stdout)

	// Run sync process
	err = manager.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Sync failed: %v\n", err)
		os.Exit(1)
	}
}
