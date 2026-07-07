package exclude

import (
	"path/filepath"
	"strings"
)

var defaultSkippedDirNames = map[string]struct{}{
	".git":         {},
	"build":        {},
	"coverage":     {},
	"node_modules": {},
	"terraform":    {},
}

// Matcher decides whether paths under a mapping root should be skipped during sync.
type Matcher struct {
	patterns []string
}

// NewMatcher builds a matcher from one or more pattern lists. Later lists extend earlier ones.
func NewMatcher(patternLists ...[]string) *Matcher {
	var patterns []string
	for _, list := range patternLists {
		for _, p := range list {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			patterns = append(patterns, filepath.ToSlash(p))
		}
	}
	return &Matcher{patterns: patterns}
}

// ShouldSkip reports whether a path relative to a mapping root should be skipped.
// relPath uses OS-specific separators; isDir reflects whether the path is a directory.
func (m *Matcher) ShouldSkip(relPath string, isDir bool) (skip bool, skipDir bool) {
	norm := filepath.ToSlash(relPath)

	if isDir {
		if _, ok := defaultSkippedDirNames[filepath.Base(norm)]; ok {
			return true, true
		}
	}

	for _, pattern := range m.patterns {
		if matchPattern(pattern, norm, isDir) {
			if isDir {
				return true, true
			}
			return true, false
		}
	}

	return false, false
}

func matchPattern(pattern, relPath string, isDir bool) bool {
	pattern = strings.TrimSuffix(pattern, "/")

	if pattern == "**" {
		return true
	}

	if strings.Contains(pattern, "**") {
		return matchDoubleStar(pattern, relPath, isDir)
	}

	if matched, err := filepath.Match(pattern, relPath); err == nil && matched {
		return true
	}

	base := filepath.Base(relPath)
	if matched, err := filepath.Match(pattern, base); err == nil && matched {
		return true
	}

	if !strings.Contains(pattern, "/") && !strings.Contains(pattern, "*") && !strings.Contains(pattern, "?") {
		return pattern == relPath || pattern == base
	}

	if isDir && pattern == relPath {
		return true
	}

	return false
}

func matchDoubleStar(pattern, relPath string, isDir bool) bool {
	if pattern == "**" {
		return true
	}

	prefix, suffix, hasSuffix := strings.Cut(pattern, "**")
	prefix = strings.TrimSuffix(prefix, "/")
	suffix = strings.TrimPrefix(suffix, "/")

	if prefix != "" {
		if !strings.HasPrefix(relPath, prefix) {
			if !strings.HasPrefix(relPath, prefix+"/") {
				return false
			}
		}
		relPath = strings.TrimPrefix(relPath, prefix)
		relPath = strings.TrimPrefix(relPath, "/")
	}

	if !hasSuffix || suffix == "" {
		return true
	}

	if suffix == "*" {
		return true
	}

	if strings.HasPrefix(suffix, "/") {
		suffix = strings.TrimPrefix(suffix, "/")
	}

	if matched, err := filepath.Match(suffix, relPath); err == nil && matched {
		return true
	}

	if isDir {
		if matched, err := filepath.Match(suffix, filepath.Base(relPath)); err == nil && matched {
			return true
		}
	}

	parts := strings.Split(relPath, "/")
	for _, part := range parts {
		if matched, err := filepath.Match(suffix, part); err == nil && matched {
			return true
		}
	}

	return false
}
