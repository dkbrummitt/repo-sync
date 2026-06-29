package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Client handles executing git commands.
type Client struct {
	// Path to git binary, defaults to "git"
	GitPath string
}

// NewClient creates a new Git client.
func NewClient() *Client {
	return &Client{GitPath: "git"}
}

// runCmd executes a git command in the specified directory.
func (c *Client) runCmd(dir string, args ...string) (string, error) {
	cmd := exec.Command(c.GitPath, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("git %s failed in directory %q: %w\nstderr: %s", 
			strings.Join(args, " "), dir, err, stderr.String())
	}
	return strings.TrimSpace(stdout.String()), nil
}

// Clone clones a repository to a target directory.
func (c *Client) Clone(url, branch, dir string, shallow bool) error {
	args := []string{"clone"}
	if branch != "" {
		args = append(args, "-b", branch)
	}
	if shallow {
		args = append(args, "--depth", "1")
	}
	args = append(args, url, dir)

	_, err := c.runCmd("", args...)
	return err
}

// CreateAndCheckoutBranch creates a new branch and checks it out.
func (c *Client) CreateAndCheckoutBranch(dir, branchName string) error {
	_, err := c.runCmd(dir, "checkout", "-b", branchName)
	return err
}

// AddAll stages all changes in the directory (git add -A).
func (c *Client) AddAll(dir string) error {
	_, err := c.runCmd(dir, "add", "-A")
	return err
}

// Commit creates a commit with the specified message.
// If authorName or authorEmail is provided, they will be set for the commit.
func (c *Client) Commit(dir, message string, authorName, authorEmail string, noGpgSign bool) error {
	args := []string{"commit"}
	if authorName != "" && authorEmail != "" {
		args = append(args, "--author", fmt.Sprintf("%s <%s>", authorName, authorEmail))
	}
	if noGpgSign {
		args = append(args, "--no-gpg-sign")
	}
	args = append(args, "-m", message)

	_, err := c.runCmd(dir, args...)
	return err
}

// Push pushes the specified branch to origin remote.
func (c *Client) Push(dir, branchName string) error {
	_, err := c.runCmd(dir, "push", "origin", branchName)
	return err
}

// GetLatestCommitHash returns the SHA1 hash of the latest commit.
func (c *Client) GetLatestCommitHash(dir string) (string, error) {
	return c.runCmd(dir, "log", "-n", "1", "--format=%H")
}

// GetLatestCommitMessage returns the commit subject line.
func (c *Client) GetLatestCommitMessage(dir string) (string, error) {
	return c.runCmd(dir, "log", "-n", "1", "--format=%s")
}

// HasChanges checks if there are any untracked or modified files in the repository.
func (c *Client) HasChanges(dir string) (bool, error) {
	out, err := c.runCmd(dir, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return len(out) > 0, nil
}
