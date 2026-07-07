package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.yaml")

	yamlContent := `
source_repo: "git@github.com:foo/source.git"
source_branch: "develop"
dest_repo: "git@github.com:bar/dest.git"
dest_branch: "master"
commit_message: "sync content"
overwrite_policy: "skip"
clean_policy: "clean"
mappings:
  - source: "src/"
    dest: "imported-src/"
  - source: "README.md"
    dest: "docs/README.md"
`
	err := os.WriteFile(configPath, []byte(yamlContent), 0644)
	if err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if cfg.SourceRepo != "git@github.com:foo/source.git" {
		t.Errorf("expected source_repo to be git@github.com:foo/source.git, got %q", cfg.SourceRepo)
	}
	if cfg.SourceBranch != "develop" {
		t.Errorf("expected source_branch to be develop, got %q", cfg.SourceBranch)
	}
	if cfg.DestBranch != "master" {
		t.Errorf("expected dest_branch to be master, got %q", cfg.DestBranch)
	}
	if cfg.OverwritePolicy != "skip" {
		t.Errorf("expected overwrite_policy to be skip, got %q", cfg.OverwritePolicy)
	}
	if cfg.CleanPolicy != "clean" {
		t.Errorf("expected clean_policy to be clean, got %q", cfg.CleanPolicy)
	}
	if len(cfg.Mappings) != 2 {
		t.Errorf("expected 2 mappings, got %d", len(cfg.Mappings))
	}
	if cfg.Mappings[0].Source != "src/" || cfg.Mappings[0].Dest != "imported-src/" {
		t.Errorf("unexpected mapping at index 0: %+v", cfg.Mappings[0])
	}
}

func TestParseMappings(t *testing.T) {
	tests := []struct {
		input    string
		expected []Mapping
		wantErr  bool
	}{
		{
			input: "src:dest,docs/README.md:imported-docs/README.md",
			expected: []Mapping{
				{Source: "src", Dest: "dest"},
				{Source: "docs/README.md", Dest: "imported-docs/README.md"},
			},
			wantErr: false,
		},
		{
			input:    "  ",
			expected: nil,
			wantErr:  false,
		},
		{
			input:    "invalid-format",
			expected: nil,
			wantErr:  true,
		},
		{
			input:    "a:b,c:",
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		res, err := ParseMappings(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseMappings(%q) error = %v, wantErr = %v", tt.input, err, tt.wantErr)
			continue
		}
		if !tt.wantErr {
			if len(res) != len(tt.expected) {
				t.Errorf("ParseMappings(%q) length mismatch: expected %d, got %d", tt.input, len(tt.expected), len(res))
				continue
			}
			for i := range res {
				if res[i].Source != tt.expected[i].Source || res[i].Dest != tt.expected[i].Dest {
					t.Errorf("ParseMappings(%q) mismatch at index %d: expected %+v, got %+v", tt.input, i, tt.expected[i], res[i])
				}
			}
		}
	}
}

func TestMergeFlags(t *testing.T) {
	cfg := &Config{
		SourceRepo:      "git@github.com:foo/source.git",
		SourceBranch:    "develop",
		DestRepo:        "git@github.com:bar/dest.git",
		DestBranch:      "master",
		OverwritePolicy: "prompt",
		CleanPolicy:     "prompt",
	}

	err := MergeFlags(cfg, "", "main", "", "git@github.com:new/dest.git", "", "", "custom sync", "skip", "clean", "", false, false, true, true, "a:b")
	if err != nil {
		t.Fatalf("failed to merge flags: %v", err)
	}

	if !cfg.NoGpgSign {
		t.Error("expected NoGpgSign to be true")
	}

	if !cfg.DirectPush {
		t.Error("expected DirectPush to be true")
	}

	if cfg.SourceBranch != "main" {
		t.Errorf("expected source_branch to be overridden to main, got %q", cfg.SourceBranch)
	}
	if cfg.DestRepo != "git@github.com:new/dest.git" {
		t.Errorf("expected dest_repo to be overridden, got %q", cfg.DestRepo)
	}
	if cfg.CommitMessage != "custom sync" {
		t.Errorf("expected commit message to be set, got %q", cfg.CommitMessage)
	}
	if cfg.OverwritePolicy != "skip" {
		t.Errorf("expected overwrite_policy to be skip, got %q", cfg.OverwritePolicy)
	}
	if cfg.CleanPolicy != "clean" {
		t.Errorf("expected clean_policy to be clean, got %q", cfg.CleanPolicy)
	}
	if len(cfg.Mappings) != 1 || cfg.Mappings[0].Source != "a" || cfg.Mappings[0].Dest != "b" {
		t.Errorf("expected mappings to be overridden, got %+v", cfg.Mappings)
	}

	// Test NonInteractive defaults conversion
	cfg2 := &Config{
		OverwritePolicy: "prompt",
		CleanPolicy:     "prompt",
	}
	err = MergeFlags(cfg2, "", "", "", "", "", "", "", "", "", "", false, true, false, false, "")
	if err != nil {
		t.Fatalf("failed to merge: %v", err)
	}
	if !cfg2.NonInteractive {
		t.Error("expected non_interactive to be true")
	}
	if cfg2.OverwritePolicy != "overwrite" {
		t.Errorf("expected non-interactive overwrite policy to default to overwrite, got %q", cfg2.OverwritePolicy)
	}
	if cfg2.CleanPolicy != "keep" {
		t.Errorf("expected non-interactive clean policy to default to keep, got %q", cfg2.CleanPolicy)
	}
}

func TestParseExclude(t *testing.T) {
	patterns := ParseExclude(" README.md, *.test.ts ,,")
	if len(patterns) != 2 {
		t.Fatalf("expected 2 patterns, got %d", len(patterns))
	}
	if patterns[0] != "README.md" || patterns[1] != "*.test.ts" {
		t.Errorf("unexpected patterns: %+v", patterns)
	}
}

func TestLoadConfigExclude(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.yaml")

	yamlContent := `
source_repo: "git@github.com:foo/source.git"
dest_repo: "git@github.com:bar/dest.git"
exclude:
  - README.md
  - "*.env"
mappings:
  - source: "src/"
    dest: "imported-src/"
    exclude:
      - local.json
`
	err := os.WriteFile(configPath, []byte(yamlContent), 0644)
	if err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if len(cfg.Exclude) != 2 {
		t.Fatalf("expected 2 global exclude patterns, got %d", len(cfg.Exclude))
	}
	if len(cfg.Mappings[0].Exclude) != 1 || cfg.Mappings[0].Exclude[0] != "local.json" {
		t.Errorf("unexpected mapping exclude: %+v", cfg.Mappings[0].Exclude)
	}
}

func TestMergeFlagsExclude(t *testing.T) {
	cfg := &Config{
		SourceRepo: "git@github.com:foo/source.git",
		DestRepo:   "git@github.com:bar/dest.git",
		Mappings: []Mapping{
			{Source: "src/", Dest: "dest/"},
		},
	}

	err := MergeFlags(cfg, "", "", "", "", "", "", "", "", "", "README.md,*.lock", false, false, false, false, "")
	if err != nil {
		t.Fatalf("failed to merge flags: %v", err)
	}
	if len(cfg.Exclude) != 2 {
		t.Fatalf("expected 2 exclude patterns from CLI, got %d", len(cfg.Exclude))
	}
}

func TestValidateLocal(t *testing.T) {
	cfg := &Config{
		Mode:            "local",
		OverwritePolicy: "overwrite",
		CleanPolicy:     "clean",
		Mappings: []Mapping{
			{Source: "src/", Dest: "dest/"},
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error when source_dir is missing")
	}

	cfg.SourceDir = t.TempDir()
	err = cfg.Validate()
	if err != nil {
		t.Fatalf("expected valid local config, got %v", err)
	}
	if cfg.DestDir != "." {
		t.Errorf("expected dest_dir to default to '.', got %q", cfg.DestDir)
	}
}

func TestValidateRemote(t *testing.T) {
	cfg := &Config{
		Mode:            "remote",
		OverwritePolicy: "prompt",
		CleanPolicy:     "prompt",
		Mappings: []Mapping{
			{Source: "src/", Dest: "dest/"},
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error when repos are missing")
	}

	cfg.SourceRepo = "git@github.com:foo/source.git"
	cfg.DestRepo = "git@github.com:bar/dest.git"
	err = cfg.Validate()
	if err != nil {
		t.Fatalf("expected valid remote config, got %v", err)
	}
}

func TestLoadConfigLocalMode(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.yaml")

	yamlContent := `
mode: local
source_dir: "../source-repo"
dest_dir: "."
overwrite_policy: overwrite
clean_policy: clean
non_interactive: true
mappings:
  - source: "shared/"
    dest: "vendor/shared/"
`
	err := os.WriteFile(configPath, []byte(yamlContent), 0644)
	if err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if !cfg.IsLocal() {
		t.Errorf("expected local mode, got %q", cfg.Mode)
	}
	if cfg.SourceDir != "../source-repo" {
		t.Errorf("unexpected source_dir: %q", cfg.SourceDir)
	}
	if !cfg.NonInteractive {
		t.Error("expected non_interactive to be true")
	}
}

func TestValidateInvalidMode(t *testing.T) {
	cfg := &Config{
		Mode:            "hybrid",
		OverwritePolicy: "overwrite",
		CleanPolicy:     "clean",
		Mappings: []Mapping{
			{Source: "src/", Dest: "dest/"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for invalid mode")
	}
}
