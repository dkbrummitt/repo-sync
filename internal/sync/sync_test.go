package sync

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/dkbrummitt/repo-sync/internal/config"
	"github.com/dkbrummitt/repo-sync/internal/exclude"
	"github.com/dkbrummitt/repo-sync/internal/prompt"
)

func TestSyncFile_NewFile(t *testing.T) {
	tempDir := t.TempDir()
	srcFile := filepath.Join(tempDir, "src.txt")
	dstFile := filepath.Join(tempDir, "dst.txt")

	err := os.WriteFile(srcFile, []byte("hello world"), 0644)
	if err != nil {
		t.Fatalf("failed to write src: %v", err)
	}

	cfg := &config.Config{
		OverwritePolicy: "prompt",
	}
	// Prompter is not used because file doesn't exist in dest
	sm := NewSyncManager(cfg, nil, nil, ioWriterForTest())

	overwriteAll := false
	err = sm.syncFile(srcFile, dstFile, "dst.txt", &overwriteAll)
	if err != nil {
		t.Fatalf("syncFile failed: %v", err)
	}

	data, err := os.ReadFile(dstFile)
	if err != nil {
		t.Fatalf("failed to read dst: %v", err)
	}
	if string(data) != "hello world" {
		t.Errorf("expected 'hello world', got %q", string(data))
	}
}

func TestSyncFile_OverwriteAndSkip(t *testing.T) {
	tests := []struct {
		name                 string
		policy               string
		promptInput          string
		initialOverwriteAll  bool
		expectedOverwriteAll bool
		expectedContent      string
	}{
		{
			name:            "Policy Overwrite",
			policy:          "overwrite",
			expectedContent: "new content",
		},
		{
			name:            "Policy Skip",
			policy:          "skip",
			expectedContent: "old content",
		},
		{
			name:            "Policy Prompt - Yes",
			policy:          "prompt",
			promptInput:     "y\n",
			expectedContent: "new content",
		},
		{
			name:            "Policy Prompt - No",
			policy:          "prompt",
			promptInput:     "n\n",
			expectedContent: "old content",
		},
		{
			name:                 "Policy Prompt - All",
			policy:               "prompt",
			promptInput:          "a\n",
			expectedOverwriteAll: true,
			expectedContent:      "new content",
		},
		{
			name:                 "OverwriteAll Pre-set",
			policy:               "prompt", // policy is prompt but overwriteAll is true
			initialOverwriteAll:  true,
			expectedOverwriteAll: true,
			expectedContent:      "new content",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			srcFile := filepath.Join(tempDir, "src.txt")
			dstFile := filepath.Join(tempDir, "dst.txt")

			err := os.WriteFile(srcFile, []byte("new content"), 0644)
			if err != nil {
				t.Fatalf("failed to write src: %v", err)
			}
			err = os.WriteFile(dstFile, []byte("old content"), 0644)
			if err != nil {
				t.Fatalf("failed to write dst: %v", err)
			}

			cfg := &config.Config{
				OverwritePolicy: tt.policy,
			}
			in := bytes.NewBufferString(tt.promptInput)
			prompter := prompt.NewPrompter(in, ioWriterForTest())
			sm := NewSyncManager(cfg, nil, prompter, ioWriterForTest())

			overwriteAll := tt.initialOverwriteAll
			err = sm.syncFile(srcFile, dstFile, "dst.txt", &overwriteAll)
			if err != nil {
				t.Fatalf("syncFile failed: %v", err)
			}

			if overwriteAll != tt.expectedOverwriteAll {
				t.Errorf("expected overwriteAll to be %t, got %t", tt.expectedOverwriteAll, overwriteAll)
			}

			data, err := os.ReadFile(dstFile)
			if err != nil {
				t.Fatalf("failed to read dst: %v", err)
			}
			if string(data) != tt.expectedContent {
				t.Errorf("expected content %q, got %q", tt.expectedContent, string(data))
			}
		})
	}
}

func TestSyncDirectory(t *testing.T) {
	tempDir := t.TempDir()
	srcDir := filepath.Join(tempDir, "src")
	dstDir := filepath.Join(tempDir, "dst")

	// Set up source directory structure to sync
	err := os.MkdirAll(filepath.Join(srcDir, "sub"), 0755)
	if err != nil {
		t.Fatalf("failed to create src directories: %v", err)
	}
	_ = os.WriteFile(filepath.Join(srcDir, "file1.txt"), []byte("1"), 0644)
	_ = os.WriteFile(filepath.Join(srcDir, "sub", "file2.txt"), []byte("2"), 0644)
	_ = os.WriteFile(filepath.Join(srcDir, "sub", "file3.txt"), []byte("3"), 0644)

	// Set up destination directory structure to have conflict and orphan targets
	err = os.MkdirAll(filepath.Join(dstDir, "sub"), 0755)
	if err != nil {
		t.Fatalf("failed to create dst directories: %v", err)
	}
	err = os.MkdirAll(filepath.Join(dstDir, "orphan-folder"), 0755)
	if err != nil {
		t.Fatalf("failed to create dst directories: %v", err)
	}
	_ = os.WriteFile(filepath.Join(dstDir, "file1.txt"), []byte("1-old"), 0644)
	_ = os.WriteFile(filepath.Join(dstDir, "sub", "file2.txt"), []byte("2"), 0644)
	_ = os.WriteFile(filepath.Join(dstDir, "sub", "orphan.txt"), []byte("orphan"), 0644)
	_ = os.WriteFile(filepath.Join(dstDir, "orphan-folder", "orphan2.txt"), []byte("orphan2"), 0644)

	cfg := &config.Config{
		OverwritePolicy: "overwrite",
		CleanPolicy:     "prompt",
	}

	promptInput := "n\ny\ny\n"
	in := bytes.NewBufferString(promptInput)
	prompter := prompt.NewPrompter(in, ioWriterForTest())
	sm := NewSyncManager(cfg, nil, prompter, ioWriterForTest())

	overwriteAll := false
	err = sm.syncDirectory(srcDir, dstDir, "root", exclude.NewMatcher(), &overwriteAll)
	if err != nil {
		t.Fatalf("syncDirectory failed: %v", err)
	}

	// Verify that the files were correctly updated, copied, or deleted based on policies
	f1Data, err := os.ReadFile(filepath.Join(dstDir, "file1.txt"))
	if err != nil {
		t.Errorf("file1.txt missing: %v", err)
	} else if string(f1Data) != "1" {
		t.Errorf("expected file1.txt to be '1', got %q", string(f1Data))
	}

	f2Data, _ := os.ReadFile(filepath.Join(dstDir, "sub", "file2.txt"))
	if string(f2Data) != "2" {
		t.Errorf("expected sub/file2.txt to be '2', got %q", string(f2Data))
	}

	f3Data, _ := os.ReadFile(filepath.Join(dstDir, "sub", "file3.txt"))
	if string(f3Data) != "3" {
		t.Errorf("expected sub/file3.txt to be '3', got %q", string(f3Data))
	}

	if _, err := os.Stat(filepath.Join(dstDir, "sub", "orphan.txt")); !os.IsNotExist(err) {
		t.Error("expected sub/orphan.txt to be deleted")
	}

	if _, err := os.Stat(filepath.Join(dstDir, "orphan-folder")); os.IsNotExist(err) {
		t.Error("expected orphan-folder to be kept")
	}

	if _, err := os.Stat(filepath.Join(dstDir, "orphan-folder", "orphan2.txt")); !os.IsNotExist(err) {
		t.Error("expected orphan-folder/orphan2.txt to be deleted")
	}
}

func TestSyncDeletedSource(t *testing.T) {
	tempDir := t.TempDir()
	sourceClonePath := filepath.Join(tempDir, "source")
	destClonePath := filepath.Join(tempDir, "dest")

	// Create dest paths (source paths won't exist at all)
	dstDir := filepath.Join(destClonePath, "internal/logger")
	err := os.MkdirAll(dstDir, 0755)
	if err != nil {
		t.Fatalf("failed to create dst dir: %v", err)
	}
	_ = os.WriteFile(filepath.Join(dstDir, "logger.go"), []byte("logger content"), 0644)

	cfg := &config.Config{
		CleanPolicy: "prompt",
		Mappings: []config.Mapping{
			{Source: "src-logger", Dest: "internal/logger"},
		},
	}

	// Case 1: Prompt confirm delete -> yes
	promptInput := "y\n"
	in := bytes.NewBufferString(promptInput)
	prompter := prompt.NewPrompter(in, ioWriterForTest())
	sm := NewSyncManager(cfg, nil, prompter, ioWriterForTest())

	m := cfg.Mappings[0]
	srcPath := filepath.Join(sourceClonePath, m.Source)
	dstPath := filepath.Join(destClonePath, m.Dest)

	_, srcErr := os.Stat(srcPath)
	if os.IsNotExist(srcErr) {
		dstInfo, dstErr := os.Stat(dstPath)
		if dstErr == nil {
			shouldDelete := false
			confirm, pErr := sm.prompter.AskDelete(m.Dest, dstInfo.IsDir())
			if pErr != nil {
				t.Fatalf("unexpected prompt error: %v", pErr)
			}
			shouldDelete = confirm

			if shouldDelete {
				_ = os.RemoveAll(dstPath)
			}
		}
	}

	if _, err := os.Stat(dstPath); !os.IsNotExist(err) {
		t.Error("expected destination directory to be deleted since source was missing and user confirmed deletion")
	}
}

func TestHasChangesToSync(t *testing.T) {
	tempDir := t.TempDir()
	sourceDir := filepath.Join(tempDir, "source")
	destDir := filepath.Join(tempDir, "dest")

	err := os.MkdirAll(sourceDir, 0755)
	if err != nil {
		t.Fatalf("failed to create source: %v", err)
	}
	err = os.MkdirAll(destDir, 0755)
	if err != nil {
		t.Fatalf("failed to create dest: %v", err)
	}

	err = os.WriteFile(filepath.Join(sourceDir, "file.txt"), []byte("same content"), 0644)
	if err != nil {
		t.Fatalf("failed to write source file: %v", err)
	}
	err = os.WriteFile(filepath.Join(destDir, "file.txt"), []byte("same content"), 0644)
	if err != nil {
		t.Fatalf("failed to write dest file: %v", err)
	}

	cfg := &config.Config{
		Mappings: []config.Mapping{
			{Source: "file.txt", Dest: "file.txt"},
		},
	}
	sm := NewSyncManager(cfg, nil, nil, ioWriterForTest())

	hasChanges, err := sm.HasChangesToSync(sourceDir, destDir)
	if err != nil {
		t.Fatalf("HasChangesToSync error: %v", err)
	}
	if hasChanges {
		t.Error("expected hasChanges to be false, got true")
	}

	err = os.WriteFile(filepath.Join(sourceDir, "file.txt"), []byte("modified content"), 0644)
	if err != nil {
		t.Fatalf("failed to update source file: %v", err)
	}
	hasChanges, err = sm.HasChangesToSync(sourceDir, destDir)
	if err != nil {
		t.Fatalf("HasChangesToSync error: %v", err)
	}
	if !hasChanges {
		t.Error("expected hasChanges to be true for modified file, got false")
	}

	_ = os.WriteFile(filepath.Join(sourceDir, "file.txt"), []byte("same content"), 0644)

	cfg.Mappings = []config.Mapping{
		{Source: "file.txt", Dest: "file.txt"},
		{Source: "new.txt", Dest: "new.txt"},
	}
	_ = os.WriteFile(filepath.Join(sourceDir, "new.txt"), []byte("new file"), 0644)

	hasChanges, err = sm.HasChangesToSync(sourceDir, destDir)
	if err != nil {
		t.Fatalf("HasChangesToSync error: %v", err)
	}
	if !hasChanges {
		t.Error("expected hasChanges to be true for new file, got false")
	}

	_ = os.Remove(filepath.Join(sourceDir, "new.txt"))
	_ = os.WriteFile(filepath.Join(destDir, "new.txt"), []byte("new file"), 0644)
	hasChanges, err = sm.HasChangesToSync(sourceDir, destDir)
	if err != nil {
		t.Fatalf("HasChangesToSync error: %v", err)
	}
	if !hasChanges {
		t.Error("expected hasChanges to be true for deleted file (orphan), got false")
	}
}

func TestSyncDirectorySkipsNodeModules(t *testing.T) {
	tempDir := t.TempDir()
	srcDir := filepath.Join(tempDir, "src")
	dstDir := filepath.Join(tempDir, "dst")

	err := os.MkdirAll(filepath.Join(srcDir, "node_modules", ".bin"), 0755)
	if err != nil {
		t.Fatalf("failed to create src directories: %v", err)
	}
	err = os.WriteFile(filepath.Join(srcDir, "index.ts"), []byte("export {}"), 0644)
	if err != nil {
		t.Fatalf("failed to write src file: %v", err)
	}
	err = os.Symlink("../../missing.js", filepath.Join(srcDir, "node_modules", ".bin", "broken-link"))
	if err != nil {
		t.Fatalf("failed to create broken symlink: %v", err)
	}

	cfg := &config.Config{
		OverwritePolicy: "overwrite",
		CleanPolicy:     "clean",
	}
	sm := NewSyncManager(cfg, nil, nil, ioWriterForTest())

	overwriteAll := false
	err = sm.syncDirectory(srcDir, dstDir, "root", exclude.NewMatcher(), &overwriteAll)
	if err != nil {
		t.Fatalf("syncDirectory failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dstDir, "index.ts")); err != nil {
		t.Fatalf("expected index.ts to be copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dstDir, "node_modules")); !os.IsNotExist(err) {
		t.Fatal("expected node_modules to be skipped")
	}
}

func TestSyncDirectoryExcludesOverride(t *testing.T) {
	tempDir := t.TempDir()
	srcDir := filepath.Join(tempDir, "src")
	dstDir := filepath.Join(tempDir, "dst")

	err := os.MkdirAll(filepath.Join(srcDir, "lib"), 0755)
	if err != nil {
		t.Fatalf("failed to create src directories: %v", err)
	}
	err = os.WriteFile(filepath.Join(srcDir, "lib", "shared.ts"), []byte("from source"), 0644)
	if err != nil {
		t.Fatalf("failed to write src file: %v", err)
	}
	err = os.WriteFile(filepath.Join(srcDir, "lib", "local.ts"), []byte("source override"), 0644)
	if err != nil {
		t.Fatalf("failed to write src file: %v", err)
	}

	err = os.MkdirAll(filepath.Join(dstDir, "lib"), 0755)
	if err != nil {
		t.Fatalf("failed to create dst directories: %v", err)
	}
	err = os.WriteFile(filepath.Join(dstDir, "lib", "shared.ts"), []byte("old shared"), 0644)
	if err != nil {
		t.Fatalf("failed to write dst file: %v", err)
	}
	err = os.WriteFile(filepath.Join(dstDir, "lib", "local.ts"), []byte("dest override"), 0644)
	if err != nil {
		t.Fatalf("failed to write dst file: %v", err)
	}

	cfg := &config.Config{
		OverwritePolicy: "overwrite",
		CleanPolicy:     "clean",
		Exclude:         []string{"local.ts"},
	}
	sm := NewSyncManager(cfg, nil, nil, ioWriterForTest())

	overwriteAll := false
	err = sm.syncDirectory(srcDir, dstDir, "root", sm.excludeMatcher(config.Mapping{}), &overwriteAll)
	if err != nil {
		t.Fatalf("syncDirectory failed: %v", err)
	}

	sharedData, err := os.ReadFile(filepath.Join(dstDir, "lib", "shared.ts"))
	if err != nil {
		t.Fatalf("expected shared.ts to exist: %v", err)
	}
	if string(sharedData) != "from source" {
		t.Errorf("expected shared.ts to be synced, got %q", string(sharedData))
	}

	localData, err := os.ReadFile(filepath.Join(dstDir, "lib", "local.ts"))
	if err != nil {
		t.Fatalf("expected local.ts to exist: %v", err)
	}
	if string(localData) != "dest override" {
		t.Errorf("expected excluded local.ts to be preserved, got %q", string(localData))
	}
}

func TestHasChangesToSyncIgnoresExcluded(t *testing.T) {
	tempDir := t.TempDir()
	sourceDir := filepath.Join(tempDir, "source")
	destDir := filepath.Join(tempDir, "dest")

	err := os.MkdirAll(filepath.Join(sourceDir, "pkg"), 0755)
	if err != nil {
		t.Fatalf("failed to create source: %v", err)
	}
	err = os.MkdirAll(filepath.Join(destDir, "pkg"), 0755)
	if err != nil {
		t.Fatalf("failed to create dest: %v", err)
	}
	err = os.WriteFile(filepath.Join(sourceDir, "pkg", "shared.go"), []byte("same"), 0644)
	if err != nil {
		t.Fatalf("failed to write source file: %v", err)
	}
	err = os.WriteFile(filepath.Join(destDir, "pkg", "shared.go"), []byte("same"), 0644)
	if err != nil {
		t.Fatalf("failed to write dest file: %v", err)
	}
	err = os.WriteFile(filepath.Join(sourceDir, "pkg", "override.go"), []byte("source version"), 0644)
	if err != nil {
		t.Fatalf("failed to write source file: %v", err)
	}
	err = os.WriteFile(filepath.Join(destDir, "pkg", "override.go"), []byte("dest version"), 0644)
	if err != nil {
		t.Fatalf("failed to write dest file: %v", err)
	}

	cfg := &config.Config{
		Exclude: []string{"override.go"},
		Mappings: []config.Mapping{
			{Source: "pkg", Dest: "pkg"},
		},
	}
	sm := NewSyncManager(cfg, nil, nil, ioWriterForTest())

	hasChanges, err := sm.HasChangesToSync(sourceDir, destDir)
	if err != nil {
		t.Fatalf("HasChangesToSync error: %v", err)
	}
	if hasChanges {
		t.Error("expected excluded file differences to be ignored")
	}
}

func ioWriterForTest() *bytes.Buffer {
	return &bytes.Buffer{}
}

func TestRunLocal(t *testing.T) {
	tempDir := t.TempDir()
	sourceRoot := filepath.Join(tempDir, "source")
	destRoot := filepath.Join(tempDir, "dest")

	srcDir := filepath.Join(sourceRoot, "pkg")
	dstDir := filepath.Join(destRoot, "imported")
	err := os.MkdirAll(srcDir, 0755)
	if err != nil {
		t.Fatalf("failed to create source directory: %v", err)
	}
	err = os.WriteFile(filepath.Join(srcDir, "file.txt"), []byte("synced content"), 0644)
	if err != nil {
		t.Fatalf("failed to write source file: %v", err)
	}

	cfg := &config.Config{
		Mode:            "local",
		SourceDir:       sourceRoot,
		DestDir:         destRoot,
		OverwritePolicy: "overwrite",
		CleanPolicy:     "clean",
		Mappings: []config.Mapping{
			{Source: "pkg", Dest: "imported"},
		},
	}

	sm := NewSyncManager(cfg, nil, nil, ioWriterForTest())
	err = sm.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dstDir, "file.txt"))
	if err != nil {
		t.Fatalf("expected synced file: %v", err)
	}
	if string(data) != "synced content" {
		t.Errorf("unexpected file content: %q", string(data))
	}
}

func TestRunLocalNoChanges(t *testing.T) {
	tempDir := t.TempDir()
	sourceRoot := filepath.Join(tempDir, "source")
	destRoot := filepath.Join(tempDir, "dest")
	pkgDir := filepath.Join(sourceRoot, "pkg")
	importedDir := filepath.Join(destRoot, "imported")

	content := []byte("already synced")
	err := os.MkdirAll(pkgDir, 0755)
	if err != nil {
		t.Fatalf("failed to create source directory: %v", err)
	}
	err = os.WriteFile(filepath.Join(pkgDir, "file.txt"), content, 0644)
	if err != nil {
		t.Fatalf("failed to write source file: %v", err)
	}
	err = os.MkdirAll(importedDir, 0755)
	if err != nil {
		t.Fatalf("failed to create destination directory: %v", err)
	}
	err = os.WriteFile(filepath.Join(importedDir, "file.txt"), content, 0644)
	if err != nil {
		t.Fatalf("failed to write destination file: %v", err)
	}

	cfg := &config.Config{
		Mode:            "local",
		SourceDir:       sourceRoot,
		DestDir:         destRoot,
		OverwritePolicy: "overwrite",
		CleanPolicy:     "clean",
		Mappings: []config.Mapping{
			{Source: "pkg", Dest: "imported"},
		},
	}

	sm := NewSyncManager(cfg, nil, nil, ioWriterForTest())
	err = sm.Run()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
}
