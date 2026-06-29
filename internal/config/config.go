package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Mapping defines how files/directories should be copied.
type Mapping struct {
	Source string `yaml:"source"`
	Dest   string `yaml:"dest"`
}

// Config represents the tool configuration.
type Config struct {
	SourceRepo      string    `yaml:"source_repo"`
	SourceBranch    string    `yaml:"source_branch"`
	DestRepo        string    `yaml:"dest_repo"`
	DestBranch      string    `yaml:"dest_branch"`
	Mappings        []Mapping `yaml:"mappings"`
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

// MergeFlags applies CLI flags to the config, overriding file settings if provided.
func MergeFlags(cfg *Config, sourceRepo, sourceBranch, destRepo, destBranch, commitMsg, overwritePolicy, cleanPolicy string, nonInteractive, noGpgSign, directPush bool, rawMappings string) error {
	if sourceRepo != "" {
		cfg.SourceRepo = sourceRepo
	}
	if sourceBranch != "" {
		cfg.SourceBranch = sourceBranch
	}
	if destRepo != "" {
		cfg.DestRepo = destRepo
	}
	if destBranch != "" {
		cfg.DestBranch = destBranch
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
