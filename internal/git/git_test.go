package git

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGitClient(t *testing.T) {
	// Create a temporary directory for our test repositories
	tempDir := t.TempDir()

	sourceRepoPath := filepath.Join(tempDir, "source-repo")
	err := os.Mkdir(sourceRepoPath, 0755)
	if err != nil {
		t.Fatalf("failed to create source repo dir: %v", err)
	}

	client := NewClient()

	// 1. Initialize source repo
	_, err = client.runCmd(sourceRepoPath, "init", "-b", "main")
	if err != nil {
		t.Fatalf("failed to init git: %v", err)
	}

	// Git requires email and name for commits. Configure locally for this test repo.
	_, err = client.runCmd(sourceRepoPath, "config", "user.email", "test@example.com")
	if err != nil {
		t.Fatalf("failed to config user.email: %v", err)
	}
	_, err = client.runCmd(sourceRepoPath, "config", "user.name", "Test User")
	if err != nil {
		t.Fatalf("failed to config user.name: %v", err)
	}

	// 2. Add a file and check changes
	testFilePath := filepath.Join(sourceRepoPath, "hello.txt")
	err = os.WriteFile(testFilePath, []byte("hello world"), 0644)
	if err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	hasChanges, err := client.HasChanges(sourceRepoPath)
	if err != nil {
		t.Fatalf("failed to check changes: %v", err)
	}
	if !hasChanges {
		t.Error("expected changes, got none")
	}

	// 3. Add all and commit
	err = client.AddAll(sourceRepoPath)
	if err != nil {
		t.Fatalf("failed to add all: %v", err)
	}

	err = client.Commit(sourceRepoPath, "initial commit", "", "", false)
	if err != nil {
		t.Fatalf("failed to commit: %v", err)
	}

	hasChanges, err = client.HasChanges(sourceRepoPath)
	if err != nil {
		t.Fatalf("failed to check changes: %v", err)
	}
	if hasChanges {
		t.Error("expected no changes after commit, but got changes")
	}

	// 4. Retrieve commit info
	hash, err := client.GetLatestCommitHash(sourceRepoPath)
	if err != nil {
		t.Fatalf("failed to get hash: %v", err)
	}
	if len(hash) != 40 {
		t.Errorf("expected 40-char commit hash, got %q", hash)
	}

	msg, err := client.GetLatestCommitMessage(sourceRepoPath)
	if err != nil {
		t.Fatalf("failed to get commit message: %v", err)
	}
	if msg != "initial commit" {
		t.Errorf("expected commit message 'initial commit', got %q", msg)
	}

	// 5. Clone the source repo
	cloneRepoPath := filepath.Join(tempDir, "clone-repo")
	err = client.Clone(sourceRepoPath, "main", cloneRepoPath, false)
	if err != nil {
		t.Fatalf("failed to clone repo: %v", err)
	}

	// Confirm clone works
	cloneHash, err := client.GetLatestCommitHash(cloneRepoPath)
	if err != nil {
		t.Fatalf("failed to get clone hash: %v", err)
	}
	if cloneHash != hash {
		t.Errorf("expected clone hash %q to match source hash %q", cloneHash, hash)
	}

	// 6. Create and checkout branch in clone
	newBranch := "feature-test"
	err = client.CreateAndCheckoutBranch(cloneRepoPath, newBranch)
	if err != nil {
		t.Fatalf("failed to create/checkout branch: %v", err)
	}

	// Write another file in the clone
	err = os.WriteFile(filepath.Join(cloneRepoPath, "feature.txt"), []byte("feature work"), 0644)
	if err != nil {
		t.Fatalf("failed to write feature file: %v", err)
	}

	err = client.AddAll(cloneRepoPath)
	if err != nil {
		t.Fatalf("failed to add: %v", err)
	}

	err = client.Commit(cloneRepoPath, "feature commit", "Collaborator", "collab@example.com", false)
	if err != nil {
		t.Fatalf("failed to commit branch: %v", err)
	}

	// Let's configure the clone repo's remote destination to be pushable.
	// Since sourceRepoPath is a non-bare repo, by default git will reject pushing to the active branch.
	// We can configure the source repo to allow pushing to the checked-out branch, or just skip testing pushing
	// since we verified git operations, or push to a bare repo. Let's create a bare repo to test pushing.
	bareRepoPath := filepath.Join(tempDir, "bare-repo.git")
	_, err = client.runCmd("", "init", "--bare", bareRepoPath)
	if err != nil {
		t.Fatalf("failed to init bare repo: %v", err)
	}

	// Add remote to clone repo pointing to bare repo
	_, err = client.runCmd(cloneRepoPath, "remote", "set-url", "origin", bareRepoPath)
	if err != nil {
		t.Fatalf("failed to set remote URL: %v", err)
	}

	// Push feature-test branch
	err = client.Push(cloneRepoPath, newBranch)
	if err != nil {
		t.Fatalf("failed to push: %v", err)
	}
}
