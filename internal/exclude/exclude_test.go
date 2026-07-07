package exclude

import "testing"

func TestShouldSkipDefaultDirs(t *testing.T) {
	m := NewMatcher()

	skip, skipDir := m.ShouldSkip("node_modules", true)
	if !skip || !skipDir {
		t.Error("expected node_modules directory to be skipped")
	}

	skip, skipDir = m.ShouldSkip("src/index.ts", false)
	if skip || skipDir {
		t.Error("expected regular file not to be skipped")
	}
}

func TestShouldSkipPatterns(t *testing.T) {
	m := NewMatcher([]string{"README.md", "*.test.ts", "config/local.json", "overrides/**"})

	tests := []struct {
		relPath string
		isDir   bool
		want    bool
	}{
		{"README.md", false, true},
		{"docs/README.md", false, true},
		{"foo.test.ts", false, true},
		{"src/index.ts", false, false},
		{"config/local.json", false, true},
		{"config/other.json", false, false},
		{"overrides", true, true},
		{"overrides/custom.yml", false, true},
	}

	for _, tt := range tests {
		skip, _ := m.ShouldSkip(tt.relPath, tt.isDir)
		if skip != tt.want {
			t.Errorf("ShouldSkip(%q, %t) = %t, want %t", tt.relPath, tt.isDir, skip, tt.want)
		}
	}
}

func TestNewMatcherMergesLists(t *testing.T) {
	m := NewMatcher([]string{"a.txt"}, []string{"b.txt"})

	skip, _ := m.ShouldSkip("a.txt", false)
	if !skip {
		t.Error("expected a.txt to match first list")
	}
	skip, _ = m.ShouldSkip("b.txt", false)
	if !skip {
		t.Error("expected b.txt to match second list")
	}
}
