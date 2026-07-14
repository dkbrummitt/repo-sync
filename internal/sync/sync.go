package sync

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dkbrummitt/repo-sync/internal/config"
	"github.com/dkbrummitt/repo-sync/internal/git"
	"github.com/dkbrummitt/repo-sync/internal/prompt"
)

var skippedSyncDirNames = map[string]struct{}{
	".git":         {},
	"build":        {},
	"coverage":     {},
	"node_modules": {},
	"terraform":    {},
}

func skipSyncWalk(_ string, info os.FileInfo) (skip bool, skipDir bool) {
	if info.Mode()&os.ModeSymlink != 0 {
		return true, false
	}
	if info.IsDir() {
		if _, ok := skippedSyncDirNames[info.Name()]; ok {
			return true, true
		}
	}
	return false, false
}

func collectWalkFiles(root string, files map[string]os.FileInfo) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		skip, skipDir := skipSyncWalk(path, info)
		if skipDir {
			return filepath.SkipDir
		}
		if skip {
			return nil
		}
		files[rel] = info
		return nil
	})
}

// SyncManager coordinates the sync process.
type SyncManager struct {
	cfg              *config.Config
	gitClient        *git.Client
	prompter         *prompt.Prompter
	writer           io.Writer
	compiledExcludes []*regexp.Regexp
}

// NewSyncManager creates a SyncManager.
func NewSyncManager(cfg *config.Config, gitClient *git.Client, prompter *prompt.Prompter, writer io.Writer) *SyncManager {
	if writer == nil {
		writer = os.Stdout
	}

	var compiled []*regexp.Regexp
	for _, pattern := range cfg.Exclude {
		re, err := compileGlob(pattern)
		if err != nil {
			fmt.Fprintf(writer, "Warning: failed to compile exclude pattern %q: %v\n", pattern, err)
			continue
		}
		compiled = append(compiled, re)
	}

	return &SyncManager{
		cfg:              cfg,
		gitClient:        gitClient,
		prompter:         prompter,
		writer:           writer,
		compiledExcludes: compiled,
	}
}

func compileGlob(pattern string) (*regexp.Regexp, error) {
	// Normalize separators to / and clean path
	pattern = filepath.ToSlash(filepath.Clean(pattern))
	var buf strings.Builder
	buf.WriteString("^")
	i := 0
	n := len(pattern)
	for i < n {
		if i+2 < n && pattern[i:i+3] == "**/" {
			buf.WriteString("(?:.*/)?")
			i += 3
		} else if i+1 < n && pattern[i:i+2] == "**" {
			buf.WriteString(".*")
			i += 2
		} else if pattern[i] == '*' {
			buf.WriteString("[^/]*")
			i++
		} else if pattern[i] == '?' {
			buf.WriteString(".")
			i++
		} else if pattern[i] == '[' || pattern[i] == ']' || pattern[i] == '\\' || pattern[i] == '^' || pattern[i] == '$' || pattern[i] == '.' || pattern[i] == '+' || pattern[i] == '|' || pattern[i] == '(' || pattern[i] == ')' || pattern[i] == '{' || pattern[i] == '}' {
			buf.WriteByte('\\')
			buf.WriteByte(pattern[i])
			i++
		} else {
			buf.WriteByte(pattern[i])
			i++
		}
	}
	buf.WriteString("$")
	return regexp.Compile(buf.String())
}

func (s *SyncManager) shouldExclude(relPath string) bool {
	if len(s.compiledExcludes) == 0 {
		return false
	}

	// Normalize path
	relPath = filepath.ToSlash(filepath.Clean(relPath))

	current := relPath
	for current != "." && current != "/" && current != "" {
		for _, re := range s.compiledExcludes {
			if re.MatchString(current) {
				return true
			}
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	return false
}

// Run executes the synchronization process.
func (s *SyncManager) Run() error {
	if s.cfg.IsLocal() {
		return s.runLocal()
	}
	return s.runRemote()
}

func (s *SyncManager) runLocal() error {
	sourceRoot, destRoot, err := s.cfg.ResolvePaths()
	if err != nil {
		return err
	}

	fmt.Fprintf(s.writer, "Local sync from %q to %q...\n", sourceRoot, destRoot)

	hasDiff, err := s.HasChangesToSync(sourceRoot, destRoot)
	if err != nil {
		return fmt.Errorf("failed to perform diff pre-flight check: %w", err)
	}
	if !hasDiff {
		fmt.Fprintln(s.writer, "No file differences detected.")
		fmt.Fprintln(s.writer, "Destination is already up to date.")
		return nil
	}

	if s.gitClient != nil {
		if hash, hashErr := s.gitClient.GetLatestCommitHash(sourceRoot); hashErr == nil {
			shortHash := hash
			if len(shortHash) > 8 {
				shortHash = shortHash[:8]
			}
			fmt.Fprintf(s.writer, "Source directory at commit %s\n", shortHash)
		}
	}

	overwriteAll := false
	if err := s.syncMappings(sourceRoot, destRoot, &overwriteAll); err != nil {
		return err
	}

	s.printLocalSuccess()
	return nil
}

func (s *SyncManager) printLocalSuccess() {
	fmt.Fprintln(s.writer, "\n============================================================")
	fmt.Fprintln(s.writer, "Local sync completed successfully!")
	fmt.Fprintln(s.writer, "Review changes and commit in the destination repository.")
	fmt.Fprintln(s.writer, "============================================================")
}

func (s *SyncManager) runRemote() error {
	workspaceDir, err := os.MkdirTemp("", "repo-sync-*")
	if err != nil {
		return fmt.Errorf("failed to create temporary workspace: %w", err)
	}
	defer func() {
		// Clean up workspace on exit
		_ = os.RemoveAll(workspaceDir)
	}()

	sourceClonePath := filepath.Join(workspaceDir, "source")
	destClonePath := filepath.Join(workspaceDir, "dest")

	fmt.Fprintf(s.writer, "Cloning source repository (%s, branch: %s)...\n", s.cfg.SourceRepo, s.cfg.SourceBranch)
	err = s.gitClient.Clone(s.cfg.SourceRepo, s.cfg.SourceBranch, sourceClonePath, true)
	if err != nil {
		return fmt.Errorf("failed to clone source repository: %w", err)
	}

	fmt.Fprintf(s.writer, "Cloning destination repository (%s, branch: %s)...\n", s.cfg.DestRepo, s.cfg.DestBranch)
	err = s.gitClient.Clone(s.cfg.DestRepo, s.cfg.DestBranch, destClonePath, false)
	if err != nil {
		return fmt.Errorf("failed to clone destination repository: %w", err)
	}

	// Pre-flight check: exit early if there are no differences to synchronize
	hasDiff, err := s.HasChangesToSync(sourceClonePath, destClonePath)
	if err != nil {
		return fmt.Errorf("failed to perform diff pre-flight check: %w", err)
	}
	if !hasDiff {
		fmt.Fprintln(s.writer, "No differences detected. Destination repository is already up to date. Skipping sync branch creation.")
		return nil
	}

	// Retrieve source commit hash for logs/default messages
	sourceCommitHash, err := s.gitClient.GetLatestCommitHash(sourceClonePath)
	if err != nil {
		return fmt.Errorf("failed to read source commit hash: %w", err)
	}
	shortHash := sourceCommitHash
	if len(shortHash) > 8 {
		shortHash = shortHash[:8]
	}

	targetBranch := s.cfg.DestBranch

	if !s.cfg.DirectPush {
		timestamp := time.Now().Format("20060102-150405")
		safeSrcBranch := sanitizeBranchName(s.cfg.SourceBranch)
		safeDstBranch := sanitizeBranchName(s.cfg.DestBranch)
		syncBranchName := fmt.Sprintf("sync/%s-to-%s-%s", safeSrcBranch, safeDstBranch, timestamp)

		fmt.Fprintf(s.writer, "Creating sync branch %q in destination repository...\n", syncBranchName)
		err = s.gitClient.CreateAndCheckoutBranch(destClonePath, syncBranchName)
		if err != nil {
			return fmt.Errorf("failed to create branch %q: %w", syncBranchName, err)
		}
		targetBranch = syncBranchName
	}

	overwriteAll := false
	if err := s.syncMappings(sourceClonePath, destClonePath, &overwriteAll); err != nil {
		return err
	}

	hasChanges, err := s.gitClient.HasChanges(destClonePath)
	if err != nil {
		return fmt.Errorf("failed to check destination repository status: %w", err)
	}

	if !hasChanges {
		fmt.Fprintln(s.writer, "No changes detected. Destination repository is already up to date.")
		return nil
	}

	commitMsg := s.cfg.CommitMessage
	if commitMsg == "" {
		commitMsg = fmt.Sprintf("sync: update files from source-repo@%s", shortHash)
	}

	fmt.Fprintf(s.writer, "Committing changes with message: %q\n", commitMsg)
	err = s.gitClient.AddAll(destClonePath)
	if err != nil {
		return fmt.Errorf("failed to stage changes: %w", err)
	}

	// Set author name/email from environment variables or empty (default git settings)
	err = s.gitClient.Commit(destClonePath, commitMsg, os.Getenv("GIT_AUTHOR_NAME"), os.Getenv("GIT_AUTHOR_EMAIL"), s.cfg.NoGpgSign)
	if err != nil {
		return fmt.Errorf("failed to commit changes: %w", err)
	}

	fmt.Fprintf(s.writer, "Pushing changes to branch %q on destination remote...\n", targetBranch)
	err = s.gitClient.Push(destClonePath, targetBranch)
	if err != nil {
		return fmt.Errorf("failed to push changes to remote: %w", err)
	}

	fmt.Fprintln(s.writer, "\n============================================================")
	fmt.Fprintln(s.writer, "Sync completed successfully!")
	if s.cfg.DirectPush {
		fmt.Fprintf(s.writer, "Changes pushed directly to destination branch: %s\n", targetBranch)
	} else {
		fmt.Fprintf(s.writer, "Changes pushed to branch: %s\n", targetBranch)
		fmt.Fprintln(s.writer, "To merge the changes, open a Pull Request/Merge Request:")
		fmt.Fprintf(s.writer, "  Source branch:      %s\n", targetBranch)
		fmt.Fprintf(s.writer, "  Target/Base branch: %s\n", s.cfg.DestBranch)
	}
	fmt.Fprintln(s.writer, "============================================================")

	return nil
}

func (s *SyncManager) syncMappings(sourceRoot, destRoot string, overwriteAll *bool) error {
	for _, m := range s.cfg.Mappings {
		if s.shouldExclude(m.Dest) {
			continue
		}
		srcPath := filepath.Join(sourceRoot, m.Source)
		dstPath := filepath.Join(destRoot, m.Dest)

		srcInfo, err := os.Stat(srcPath)
		if err != nil {
			if os.IsNotExist(err) {
				dstInfo, dstErr := os.Stat(dstPath)
				if dstErr == nil {
					shouldDelete := false
					policy := s.cfg.CleanPolicy
					switch policy {
					case "clean":
						shouldDelete = true
					case "keep":
						shouldDelete = false
					case "prompt":
						confirm, pErr := s.prompter.AskDelete(m.Dest, dstInfo.IsDir())
						if pErr != nil {
							return pErr
						}
						shouldDelete = confirm
					}

					if shouldDelete {
						fmt.Fprintf(s.writer, "Deleting %s %q (deleted in source)\n", getFileTypeLabel(dstInfo.IsDir()), m.Dest)
						err = os.RemoveAll(dstPath)
						if err != nil {
							return fmt.Errorf("failed to delete orphaned destination %q: %w", dstPath, err)
						}
					} else {
						fmt.Fprintf(s.writer, "Keeping %s %q (deleted in source)\n", getFileTypeLabel(dstInfo.IsDir()), m.Dest)
					}
				}
				continue
			}
			return fmt.Errorf("failed to stat source path %q: %w", m.Source, err)
		}

		if srcInfo.IsDir() {
			err = s.syncDirectory(srcPath, dstPath, m.Dest, overwriteAll)
		} else {
			err = s.syncFile(srcPath, dstPath, m.Dest, overwriteAll)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// syncFile syncs a single file.
func (s *SyncManager) syncFile(src, dst, relDest string, overwriteAll *bool) error {
	if s.shouldExclude(relDest) {
		return nil
	}
	srcInfo, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if srcInfo.Mode()&os.ModeSymlink != 0 {
		return nil
	}

	dstInfo, err := os.Stat(dst)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		return s.copyAndWriteFile(src, dst)
	}

	if dstInfo.IsDir() {
		return fmt.Errorf("mapping collision: target path %q is a directory but source is a file", relDest)
	}

	equal, err := filesAreEqual(src, dst)
	if err != nil {
		return err
	}
	if equal {
		return nil
	}

	shouldOverwrite := false
	policy := s.cfg.OverwritePolicy
	if *overwriteAll {
		policy = "overwrite"
	}

	switch policy {
	case "overwrite":
		shouldOverwrite = true
	case "skip":
		shouldOverwrite = false
	case "prompt":
		decision, err := s.prompter.AskOverwrite(relDest)
		if err != nil {
			return err
		}
		switch decision {
		case prompt.OverwriteYes:
			shouldOverwrite = true
		case prompt.OverwriteNo:
			shouldOverwrite = false
		case prompt.OverwriteAll:
			*overwriteAll = true
			shouldOverwrite = true
		}
	}

	if shouldOverwrite {
		fmt.Fprintf(s.writer, "Overwriting file %q\n", relDest)
		return s.copyAndWriteFile(src, dst)
	}

	fmt.Fprintf(s.writer, "Skipping file %q\n", relDest)
	return nil
}

// syncDirectory recursively syncs a directory from source to destination.
func (s *SyncManager) syncDirectory(srcDir, dstDir, relDest string, overwriteAll *bool) error {
	err := os.MkdirAll(dstDir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	srcFiles := make(map[string]os.FileInfo)
	err = collectWalkFiles(srcDir, srcFiles)
	if err != nil {
		return fmt.Errorf("failed to walk source directory: %w", err)
	}

	dstFiles := make(map[string]os.FileInfo)
	if _, err := os.Stat(dstDir); err == nil {
		err = collectWalkFiles(dstDir, dstFiles)
		if err != nil {
			return fmt.Errorf("failed to walk destination directory: %w", err)
		}
	}

	// Sort keys to process in deterministic order
	var srcKeys []string
	for k := range srcFiles {
		srcKeys = append(srcKeys, k)
	}
	sort.Strings(srcKeys)

	for _, rel := range srcKeys {
		info := srcFiles[rel]
		srcPath := filepath.Join(srcDir, rel)
		dstPath := filepath.Join(dstDir, rel)
		mappingRelDest := filepath.Join(relDest, rel)

		if s.shouldExclude(mappingRelDest) {
			continue
		}

		if info.IsDir() {
			err = os.MkdirAll(dstPath, 0755)
			if err != nil {
				return err
			}
		} else {
			err = s.syncFile(srcPath, dstPath, mappingRelDest, overwriteAll)
			if err != nil {
				return err
			}
		}
	}

	var dstKeys []string
	for k := range dstFiles {
		dstKeys = append(dstKeys, k)
	}
	// Sort alphabetically so parent directories come before child files.
	// This lets us prompt to delete a directory first, which is cleaner.
	sort.Strings(dstKeys)

	deletedPaths := make(map[string]bool)

	for _, rel := range dstKeys {
		parentDeleted := false
		for delPath := range deletedPaths {
			if strings.HasPrefix(rel, delPath+string(filepath.Separator)) {
				parentDeleted = true
				break
			}
		}
		if parentDeleted {
			continue
		}

		mappingRelDest := filepath.Join(relDest, rel)
		if s.shouldExclude(mappingRelDest) {
			continue
		}

		if _, exists := srcFiles[rel]; !exists {
			info := dstFiles[rel]
			dstPath := filepath.Join(dstDir, rel)

			shouldDelete := false
			policy := s.cfg.CleanPolicy

			switch policy {
			case "clean":
				shouldDelete = true
			case "keep":
				shouldDelete = false
			case "prompt":
				confirm, err := s.prompter.AskDelete(mappingRelDest, info.IsDir())
				if err != nil {
					return err
				}
				shouldDelete = confirm
			}

			if shouldDelete {
				fmt.Fprintf(s.writer, "Deleting %s %q\n", getFileTypeLabel(info.IsDir()), mappingRelDest)
				err = os.RemoveAll(dstPath)
				if err != nil {
					return fmt.Errorf("failed to delete %q: %w", dstPath, err)
				}
				deletedPaths[rel] = true
			} else {
				fmt.Fprintf(s.writer, "Keeping %s %q\n", getFileTypeLabel(info.IsDir()), mappingRelDest)
			}
		}
	}

	return nil
}

// copyAndWriteFile copies a file from src to dst, preserving permissions.
func (s *SyncManager) copyAndWriteFile(src, dst string) error {
	err := os.MkdirAll(filepath.Dir(dst), 0755)
	if err != nil {
		return err
	}

	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	srcInfo, err := srcFile.Stat()
	if err != nil {
		return err
	}

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, srcInfo.Mode())
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

// filesAreEqual compares files by size and sha256 checksum.
func filesAreEqual(p1, p2 string) (bool, error) {
	s1, err := os.Stat(p1)
	if err != nil {
		return false, err
	}
	s2, err := os.Stat(p2)
	if err != nil {
		return false, err
	}

	if s1.Size() != s2.Size() {
		return false, nil
	}

	h1, err := fileHash(p1)
	if err != nil {
		return false, err
	}
	h2, err := fileHash(p2)
	if err != nil {
		return false, err
	}

	return h1 == h2, nil
}

func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func sanitizeBranchName(name string) string {
	badChars := []string{" ", "@", ":", "~", "^", "*", "?", "[", "\\", ".."}
	res := name
	for _, char := range badChars {
		res = strings.ReplaceAll(res, char, "-")
	}
	return res
}

func getFileTypeLabel(isDir bool) string {
	if isDir {
		return "directory"
	}
	return "file"
}

// HasChangesToSync checks if there are any differences between the source and destination repositories according to mappings.
func (s *SyncManager) HasChangesToSync(sourceDir, destDir string) (bool, error) {
	for _, m := range s.cfg.Mappings {
		if s.shouldExclude(m.Dest) {
			continue
		}
		srcPath := filepath.Join(sourceDir, m.Source)
		dstPath := filepath.Join(destDir, m.Dest)

		srcInfo, err := os.Stat(srcPath)
		if err != nil {
			if os.IsNotExist(err) {
				_, dstErr := os.Stat(dstPath)
				if dstErr == nil {
					return true, nil
				}
				continue
			}
			return false, err
		}

		if srcInfo.IsDir() {
			srcFiles := make(map[string]os.FileInfo)
			err = collectWalkFiles(srcPath, srcFiles)
			if err != nil {
				return false, err
			}

			dstFiles := make(map[string]os.FileInfo)
			if _, err := os.Stat(dstPath); err == nil {
				err = collectWalkFiles(dstPath, dstFiles)
				if err != nil {
					return false, err
				}
			}

			for rel, info := range srcFiles {
				if info.IsDir() {
					continue
				}
				mappingRelDest := filepath.Join(m.Dest, rel)
				if s.shouldExclude(mappingRelDest) {
					continue
				}
				dstFilePath := filepath.Join(dstPath, rel)
				_, err := os.Stat(dstFilePath)
				if err != nil {
					if os.IsNotExist(err) {
						return true, nil
					}
					return false, err
				}
				equal, err := filesAreEqual(filepath.Join(srcPath, rel), dstFilePath)
				if err != nil {
					return false, err
				}
				if !equal {
					return true, nil
				}
			}

			for rel := range dstFiles {
				mappingRelDest := filepath.Join(m.Dest, rel)
				if s.shouldExclude(mappingRelDest) {
					continue
				}
				if _, exists := srcFiles[rel]; !exists {
					return true, nil
				}
			}

		} else {
			dstInfo, err := os.Stat(dstPath)
			if err != nil {
				if os.IsNotExist(err) {
					return true, nil
				}
				return false, err
			}
			if dstInfo.IsDir() {
				return true, nil
			}
			equal, err := filesAreEqual(srcPath, dstPath)
			if err != nil {
				return false, err
			}
			if !equal {
				return true, nil
			}
		}
	}

	return false, nil
}
