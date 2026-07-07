package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Mapping defines how files/directories should be copied.
type Mapping struct {
	Source  string   `yaml:"source"`
	Dest    string   `yaml:"dest"`
	Exclude []string `yaml:"exclude,omitempty"`
}

// Config represents the tool configuration.
type Config struct {
	Mode            string    `yaml:"mode"` // "remote" (default) or "local"
	SourceRepo      string    `yaml:"source_repo"`
	SourceBranch    string    `yaml:"source_branch"`
	SourceDir       string    `yaml:"source_dir"`
	DestRepo        string    `yaml:"dest_repo"`
	DestBranch      string    `yaml:"dest_branch"`
	DestDir         string    `yaml:"dest_dir"`
	Mappings        []Mapping `yaml:"mappings"`
	Exclude         []string  `yaml:"exclude,omitempty"`
	CommitMessage   string    `yaml:"commit_message"`
	NonInteractive  bool      `yaml:"non_interactive"`
	OverwritePolicy string    `yaml:"overwrite_policy"` // "prompt", "overwrite", "skip"
	CleanPolicy     string    `yaml:"clean_policy"`     // "prompt", "clean", "keep"
	NoGpgSign       bool      `yaml:"no_gpg_sign"`
	DirectPush      bool      `yaml:"direct_push"`
}

// LoadConfig reads and parses a YAML configuration file.
func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	// Set default values before unmarshaling
	cfg.Mode = "remote"
	cfg.SourceBranch = "main"
	cfg.DestBranch = "main"
	cfg.OverwritePolicy = "prompt"
	cfg.CleanPolicy = "prompt"

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse yaml config: %w", err)
	}

	return &cfg, nil
}

// ParseMappings parses a comma-separated list of "source:dest" mappings.
func ParseMappings(rawMappings string) ([]Mapping, error) {
	if strings.TrimSpace(rawMappings) == "" {
		return nil, nil
	}

	var mappings []Mapping
	parts := strings.Split(rawMappings, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		subparts := strings.SplitN(part, ":", 2)
		if len(subparts) != 2 {
			return nil, fmt.Errorf("invalid mapping format %q; must be 'source_path:dest_path'", part)
		}
		src := strings.TrimSpace(subparts[0])
		dst := strings.TrimSpace(subparts[1])
		if src == "" || dst == "" {
			return nil, fmt.Errorf("invalid mapping format %q; source and destination cannot be empty", part)
		}
		mappings = append(mappings, Mapping{
			Source: src,
			Dest:   dst,
		})
	}
	return mappings, nil
}

// IsLocal reports whether the sync runs against local directories instead of git remotes.
func (c *Config) IsLocal() bool {
	return c.Mode == "local"
}

// ResolvePaths returns absolute source and destination roots for local mode.
func (c *Config) ResolvePaths() (sourceRoot, destRoot string, err error) {
	destDir := c.DestDir
	if destDir == "" {
		destDir = "."
	}

	sourceRoot, err = filepath.Abs(c.SourceDir)
	if err != nil {
		return "", "", fmt.Errorf("failed to resolve source_dir %q: %w", c.SourceDir, err)
	}

	destRoot, err = filepath.Abs(destDir)
	if err != nil {
		return "", "", fmt.Errorf("failed to resolve dest_dir %q: %w", destDir, err)
	}

	info, err := os.Stat(sourceRoot)
	if err != nil {
		return "", "", fmt.Errorf("source_dir %q is not accessible: %w", sourceRoot, err)
	}
	if !info.IsDir() {
		return "", "", fmt.Errorf("source_dir %q is not a directory", sourceRoot)
	}

	return sourceRoot, destRoot, nil
}

// Validate checks that the configuration is usable for the selected mode.
func (c *Config) Validate() error {
	if len(c.Mappings) == 0 {
		return fmt.Errorf("at least one mapping is required")
	}

	if c.OverwritePolicy != "prompt" && c.OverwritePolicy != "overwrite" && c.OverwritePolicy != "skip" {
		return fmt.Errorf("invalid overwrite_policy %q; must be 'prompt', 'overwrite', or 'skip'", c.OverwritePolicy)
	}
	if c.CleanPolicy != "prompt" && c.CleanPolicy != "clean" && c.CleanPolicy != "keep" {
		return fmt.Errorf("invalid clean_policy %q; must be 'prompt', 'clean', or 'keep'", c.CleanPolicy)
	}

	mode := c.Mode
	if mode == "" {
		mode = "remote"
		c.Mode = mode
	}
	if mode != "remote" && mode != "local" {
		return fmt.Errorf("invalid mode %q; must be 'remote' or 'local'", c.Mode)
	}

	if c.IsLocal() {
		if strings.TrimSpace(c.SourceDir) == "" {
			return fmt.Errorf("source_dir is required in local mode")
		}
		if c.DestDir == "" {
			c.DestDir = "."
		}
		return nil
	}

	if c.SourceRepo == "" {
		return fmt.Errorf("source_repo is required in remote mode")
	}
	if c.DestRepo == "" {
		return fmt.Errorf("dest_repo is required in remote mode")
	}

	return nil
}

// ParseExclude parses a comma-separated list of exclude patterns.
func ParseExclude(rawExclude string) []string {
	if strings.TrimSpace(rawExclude) == "" {
		return nil
	}
	var patterns []string
	for _, part := range strings.Split(rawExclude, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			patterns = append(patterns, part)
		}
	}
	return patterns
}

// MergeFlags applies CLI flags to the config, overriding file settings if provided.
func MergeFlags(
	cfg *Config,
	sourceRepo, sourceBranch, sourceDir, destRepo, destBranch, destDir, commitMsg, overwritePolicy, cleanPolicy, rawExclude string,
	localMode, nonInteractive, noGpgSign, directPush bool,
	rawMappings string,
) error {
	if localMode {
		cfg.Mode = "local"
	}
	if sourceRepo != "" {
		cfg.SourceRepo = sourceRepo
	}
	if sourceBranch != "" {
		cfg.SourceBranch = sourceBranch
	}
	if sourceDir != "" {
		cfg.SourceDir = sourceDir
	}
	if destRepo != "" {
		cfg.DestRepo = destRepo
	}
	if destBranch != "" {
		cfg.DestBranch = destBranch
	}
	if destDir != "" {
		cfg.DestDir = destDir
	}
	if commitMsg != "" {
		cfg.CommitMessage = commitMsg
	}
	if overwritePolicy != "" {
		if overwritePolicy != "prompt" && overwritePolicy != "overwrite" && overwritePolicy != "skip" {
			return fmt.Errorf("invalid overwrite-policy %q; must be 'prompt', 'overwrite', or 'skip'", overwritePolicy)
		}
		cfg.OverwritePolicy = overwritePolicy
	}
	if cleanPolicy != "" {
		if cleanPolicy != "prompt" && cleanPolicy != "clean" && cleanPolicy != "keep" {
			return fmt.Errorf("invalid clean-policy %q; must be 'prompt', 'clean', or 'keep'", cleanPolicy)
		}
		cfg.CleanPolicy = cleanPolicy
	}

	if noGpgSign {
		cfg.NoGpgSign = true
	}

	if directPush {
		cfg.DirectPush = true
	}

	// CLI flags can override or set non_interactive.
	// If non_interactive flag is passed, set policies to non-interactive defaults unless explicitly overridden.
	if nonInteractive {
		cfg.NonInteractive = true
		if cfg.OverwritePolicy == "prompt" {
			cfg.OverwritePolicy = "overwrite" // Default non-interactive policy
		}
		if cfg.CleanPolicy == "prompt" {
			cfg.CleanPolicy = "keep" // Default non-interactive policy
		}
	}

	if rawMappings != "" {
		cliMappings, err := ParseMappings(rawMappings)
		if err != nil {
			return err
		}
		cfg.Mappings = cliMappings
	}

	if rawExclude != "" {
		cfg.Exclude = ParseExclude(rawExclude)
	}

	// Validate policies post merge
	if cfg.NonInteractive {
		if cfg.OverwritePolicy == "prompt" {
			cfg.OverwritePolicy = "overwrite"
		}
		if cfg.CleanPolicy == "prompt" {
			cfg.CleanPolicy = "keep"
		}
	}

	return nil
}
