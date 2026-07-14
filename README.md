# repo-sync

`repo-sync` is a command-line tool written in Go that selectively synchronizes specific files and directories from a source Git repository (or local directory) to a destination Git repository. It is designed to preserve file permissions, handle conflicts interactively or programmatically, manage orphan files, and automate pushes or pull request workflows. Use this tool when you need to vendor code or configurations from upstream repositories and automate downstream synchronization.

## Quick Start & Prerequisites

To build and run `repo-sync`, you need the following tools:
- **Go**: Version 1.26+ (as defined in [go.mod](go.mod))
- **Git CLI**: Installed on the host system (with authentication credentials configured)

### Building the Tool

Run from repository root:
```bash
go build -o repo-sync ./cmd/repo-sync
```

Verify that the build is successful by running the help command:
```bash
./repo-sync -help
```

### Cross-Compilation

To compile the binary for other target environments, set the `GOOS` and `GOARCH` environment variables:

- **macOS (Apple Silicon)**
  Run from repository root:
  ```bash
  GOOS=darwin GOARCH=arm64 go build -o repo-sync ./cmd/repo-sync
  ```

- **macOS (Intel)**
  Run from repository root:
  ```bash
  GOOS=darwin GOARCH=amd64 go build -o repo-sync ./cmd/repo-sync
  ```

- **Windows (64-bit)**
  Run from repository root:
  ```bash
  GOOS=windows GOARCH=amd64 go build -o repo-sync.exe ./cmd/repo-sync
  ```

### Usage Modes

You can run the tool in two modes: **Config file mode** (recommended for automation and repeated tasks) or **CLI flags mode** (useful for quick runs).

Remote mode (default) clones git repositories. Local mode copies from filesystem paths—set `mode: local` in YAML or pass `-local`.

#### Mode 1: YAML Configuration File (Recommended)

##### Remote Mode

1. Create a sample `sync.yaml` configuration file:
   ```yaml
   # sync.yaml
   source_repo: 'git@github.com:example/source-library.git'
   source_branch: 'main'

   dest_repo: 'git@github.com:example/dest-app.git'
   dest_branch: 'develop'

   # Custom message (defaults to: "sync: update files from source-repo@<commit-hash>")
   commit_message: 'chore: update shared tools from upstream library'

   # Overwrite policy: "prompt", "overwrite", or "skip"
   overwrite_policy: 'prompt'

   # Clean policy for orphaned files/folders: "prompt", "clean", or "keep"
   clean_policy: 'prompt'

   # Bypass GPG/SSH commit signing (default: false)
   no_gpg_sign: false

   # Push directly to the destination base branch instead of creating a PR branch (default: false)
   direct_push: false

   # List of file or folder mappings (source:dest)
   mappings:
     - source: 'pkg/logger/'
       dest: 'internal/logger/'
     - source: 'configs/app-default.json'
       dest: 'config/app-default.json'

   # List of path/file patterns to exclude (relative to destination)
   exclude:
     - 'internal/logger/local_config.go'
     - '**/local_override.*'
   ```

2. Run the tool pointing to the configuration file:
   Run from repository root:
   ```bash
   ./repo-sync -config sync.yaml
   ```

##### Local Mode

Copy from a sibling checkout into the current repository. Run any follow-up steps (dependency install, cleanup) in a wrapper script after `repo-sync` exits.

1. Create a `sync-local.yaml` configuration file:
   ```yaml
   # sync-local.yaml
   mode: local
   source_dir: ../upstream
   dest_dir: .
   overwrite_policy: overwrite
   clean_policy: clean
   non_interactive: true
   mappings:
     - source: shared/libs/
       dest: shared/libs/
     - source: shared/types/
       dest: shared/types/
   ```

2. Execute the sync tool:
   Run from the downstream repository root:
   ```bash
   ../repo-sync/repo-sync -config scripts/sync/sync-local.yaml
   ```

3. Override the source checkout path without editing the config file:
   Run from the downstream repository root:
   ```bash
   ../repo-sync/repo-sync -config sync-local.yaml -source-dir ../other-checkout
   ```

Local mode does not commit or push. Review changes in the destination repository and create one PR manually.

#### Mode 2: CLI Flags Mode

For quick runs without a config file, supply settings as command-line arguments.

##### Remote Mode Flags

Run from repository root:
```bash
./repo-sync \
  -source git@github.com:example/source.git \
  -source-branch main \
  -dest git@github.com:example/dest.git \
  -dest-branch develop \
  -mappings "pkg/logger:internal/logger,README.md:docs/README.md" \
  -overwrite-policy prompt \
  -clean-policy prompt
```

##### Local Mode Flags

Run from repository root:
```bash
./repo-sync -local \
  -source-dir ../upstream \
  -dest-dir . \
  -mappings "shared/:vendor/shared/" \
  -overwrite-policy overwrite \
  -clean-policy clean \
  -non-interactive
```

## Core Architecture & Catalog

This section details the internal module structure of `repo-sync` and describes how conflict resolution, orphan handling, and file exclusions are processed.

### Codebase Catalog

| Component       | Path                                                   | Purpose                                                                                                            |
| --------------- | ------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ |
| CLI Entry Point | [cmd/repo-sync/main.go](cmd/repo-sync/main.go)         | Entry point that parses CLI flags, merges them with config files, and launches the sync process.                   |
| Configuration   | [internal/config/config.go](internal/config/config.go) | Defines the `Config` struct, default settings, YAML parser, CLI flag overriding, and validation logic.             |
| Git Client      | [internal/git/git.go](internal/git/git.go)             | Executes Git commands via the host CLI to clone repositories, check out branches, commit changes, and push.        |
| User Prompts    | [internal/prompt/prompt.go](internal/prompt/prompt.go) | Handles interactive terminal prompts for conflict resolution (overwrite vs. skip) and orphan file deletions.       |
| Sync Engine     | [internal/sync/sync.go](internal/sync/sync.go)         | Core engine executing directory traversal, copy operations (preserving file permissions), and exclusion filtering. |
| Examples        | [examples/](examples/)                                 | Directory containing configuration examples for common synchronization workflows (CI/CD, local, partial sync).     |
| Contribution Guide | [CONTRIBUTING.md](CONTRIBUTING.md)                     | Guidelines for setting up a local environment, running unit tests, and opening Pull Requests.                     |

### CLI Command Flags Reference

| Flag                | Type   | Description                                                                                                                                                        |
| ------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `-config`           | string | Path to the YAML configuration file.                                                                                                                               |
| `-local`            | bool   | Enable local filesystem mode instead of cloning git repositories.                                                                                                  |
| `-source`           | string | Source Git repository URL (SSH or HTTP, remote mode).                                                                                                              |
| `-source-branch`    | string | Source repository branch to clone (defaults to `main`, remote mode).                                                                                               |
| `-source-dir`       | string | Local source repository root (local mode).                                                                                                                         |
| `-dest`             | string | Destination Git repository URL (SSH or HTTP, remote mode).                                                                                                         |
| `-dest-branch`      | string | Target branch to sync changes onto (defaults to `main`, remote mode).                                                                                              |
| `-dest-dir`         | string | Local destination repository root (local mode, defaults to current directory).                                                                                     |
| `-mappings`         | string | Comma-separated list of `source:dest` path mappings (e.g. `src:dest,README.md:docs/README.md`).                                                                    |
| `-message`          | string | Custom commit message for the sync branch commit.                                                                                                                  |
| `-overwrite-policy` | string | Actions on conflicts: `prompt` (default), `overwrite` (always overwrite), `skip` (always skip).                                                                    |
| `-clean-policy`     | string | Actions on orphaned dest items: `prompt` (default), `clean` (delete from dest), `keep` (retain in dest).                                                           |
| `-non-interactive`  | bool   | Bypasses all prompt inputs. Setting this to `true` automatically defaults conflict policy to `overwrite` and clean policy to `keep` (if they are set to `prompt`). |
| `-no-gpg-sign`      | bool   | Bypasses local GPG/SSH commit signing config by passing `--no-gpg-sign` to `git commit`.                                                                           |
| `-direct-push`      | bool   | Pushes changes directly to the destination branch instead of creating a PR branch (default: false).                                                                |
| `-exclude`          | string | Comma-separated list of destination-relative path patterns to exclude (e.g. `config/*.json,**/*.log`).                                                             |

### Interactive Decision Rules

- **Overwrite Conflicts:** If a file exists in the destination but has different contents than the source, and the policy is `prompt`, you will be asked:
  `Overwrite? (y)es / (n)o / (a)ll`
  - Choosing `all` acts as a shortcut to change the session's policy to `overwrite`, bypassing further conflict prompts.
- **Orphan Cleanups:** If a mapped file or folder exists in the destination but not in the source, and the policy is `prompt`, you will be asked:
  `Delete from destination? (y)es / (n)o`
  - The deletion walk is executed top-down alphabetically. If a parent folder was deleted from the source, the tool asks whether to delete that parent folder in the destination first. Answering `yes` deletes the folder recursively and skips prompts for files inside it. Answering `no` keeps the folder, but may still prompt for specific sub-items.

### Path/File Exclusion Rules

You can exclude specific files or directories from being synchronized. Excluded items are:
- **Never copied** from the source repository/directory.
- **Never overwritten** if they exist in the destination.
- **Never deleted** from the destination (kept as orphans) if they do not exist in the source.
- **Ignored** during pre-flight change checks (so diverged excluded files don't prevent early exit).

#### Exclusion Pattern Syntax

Exclusion patterns are evaluated relative to the destination directory/repository root. Standard glob wildcards are supported:
- `config/database.yml`: Excludes an exact file.
- `internal/logger/`: Excludes the entire directory and all files/subdirectories inside it.
- `*.log`: Excludes any log files at the root level.
- `**/temp_*`: Excludes any file or directory starting with `temp_` anywhere in the directory tree.
- `web/**/*.js`: Excludes any JavaScript files inside the `web` directory or any of its nested subdirectories.

## Project Scope Boundaries

**Out of scope / descoped:**

- **Post-sync command execution** — executing secondary tasks like package installation (e.g. `npm install`, `go mod tidy`), compilation, or test suites is excluded from `repo-sync`. This is kept out of scope to avoid dependencies on specific language runtimes; callers should run follow-up steps using a separate wrapper script.
- **Interactive three-way merging** — resolution of complex, line-level code conflicts is not handled by this tool. The overwrite policy applies at the file level (`overwrite` or `skip`). Complex line-by-line merges must be handled using standard Git merging and conflict resolution tools in the destination repository.
- **Bi-directional synchronization** — synchronizing changes back from the destination repository to the source repository is unsupported. `repo-sync` is strictly a one-way synchronization tool to prevent circular dependency conflicts.
- **Automatic remote branch merging** — automatic merging of the created sync branch into the destination base branch is excluded. By default, the tool pushes changes to a distinct branch on the remote destination repository to ensure human code review and pull request gates are respected.

## Sequenced Maintenance Guides

### Adding a Sync Mapping Configuration

To configure a new repository or files for synchronization:

1. Create or open your synchronization configuration file (e.g., `sync.yaml`).
2. Specify the source and destination repository configuration (or directories if using local mode).
3. Add a new mapping entry under the `mappings` key with the source and destination paths:
   ```yaml
   mappings:
     - source: 'path/to/source'
       dest: 'path/to/destination'
   ```
4. Define path/file patterns to exclude under the `exclude` key if certain files should be ignored.
5. Perform a dry-run check of the configuration by running the tool in interactive mode to confirm the mappings align as expected.

Verification checklist:
- [ ] Run the tool interactively to preview the proposed changes.
- [ ] Confirm no unwanted files are staged in the destination clone.

### Running in a CI/CD Pipeline

To automate the synchronization process in GitHub Actions, GitLab CI, or other CI environments:

1. Clone or download `repo-sync` and build the binary in your pipeline workflow.
2. Define your repository configuration in a YAML file.
3. Configure the destination repository credentials (such as an SSH private key or GitHub Token) in the CI environment.
4. Execute the binary using the `-non-interactive` flag to bypass CLI prompts and ensure default actions (overwrite conflicts and keep orphans) are used:
   ```bash
   ./repo-sync -config sync.yaml -non-interactive
   ```

Verification checklist:
- [ ] Verify that target credentials have write permissions to the destination repository.
- [ ] Verify that the pipeline executes successfully without waiting for user input.

### Publishing a Release

The project uses GoReleaser and GitHub Actions to automate cross-compiling, packaging, and publishing binaries directly to GitHub Releases. To release a new version:

1. Ensure all changes are committed and pushed to the `main` branch.
2. Create a new annotated Git tag with a semantic version number:
   Run from repository root:
   ```bash
   git tag -a v1.0.0 -m "Release version v1.0.0"
   ```
3. Push the tag to GitHub:
   Run from repository root:
   ```bash
   git push origin v1.0.0
   ```
4. The [release.yml](.github/workflows/release.yml) GitHub Actions workflow will automatically trigger, build the matrix of platforms via GoReleaser (configured in [.goreleaser.yaml](.goreleaser.yaml)), compile checksums, and publish the release.

Verification checklist:
- [ ] Monitor the GitHub Actions run to ensure the workflow finishes successfully.
- [ ] Navigate to the repository's Releases page on GitHub and verify that the assets (tarballs, zip files, and `checksums.txt`) are attached.

## Common Troubleshooting Paths

| Symptom                                       | Cause                                                                                                               | Fix                                                                                                                          | Where to Look Next                                                                             |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| Commit signing fails with GPG errors          | Local Git configuration requires GPG/SSH signature verification, but the private key is not configured or unlocked. | Bypass GPG signing by setting the `-no-gpg-sign` CLI flag to `true` or adding `no_gpg_sign: true` to the configuration file. | Inspect destination repository local git configuration (`git config commit.gpgsign`).          |
| Git clone/push authentication fails           | The pipeline or local host cannot authenticate with the Git provider (GitHub, GitLab, etc.).                        | Verify that SSH keys are loaded into the SSH agent (`ssh-add -l`) or check HTTP credentials.                                 | Test connection manually using `ssh -T git@github.com` or verify remote repository URLs.       |
| Tool halts expecting user input in automation | The tool is running in a non-interactive CI/CD environment but the `-non-interactive` flag was omitted.             | Pass the `-non-interactive` flag to automatically apply default policies (overwrite conflicts and keep orphans).             | Check pipeline stdout log to see if it is blocked on `Overwrite?` or `Delete?` prompts.        |
| Diverged or locked repository state errors    | An aborted run left a lock file in the temporary workspace, or files have local unstaged changes.                   | Remove any `.git/index.lock` files from the destination directory, or perform a clean checkout.                              | Check for the existence of `index.lock` in the `.git` directory of the destination repository. |
