# `repo-sync`

A Golang command-line tool to selectively sync/copy specific files and directories from a source Git repository to a destination Git repository.

It preserves file permissions, handles file conflict resolution (skip vs. overwrite) interactively or programmatically, and asks for deletion confirmations when files or directories are deleted from the source. It pushes changes to a new sync branch on the destination repo so you can easily review changes and open a Pull Request. Alternatively, you can configure it to push changes directly to the destination branch (e.g. main/master).

**Local mode** copies from filesystem paths into a local repo without clone, commit, or push — useful when a wrapper script handles follow-up steps (for example `yarn install`) before a single manual PR.

---

## Key Features

- **Standard Git Auth & Configurations:** Wraps your host's system `git` CLI, ensuring seamless, automatic support for SSH agent, `~/.ssh/config` keys, and HTTP credential helpers.
- **Flexible Setup:** Run using one-off command line flags, or specify mappings and repos in a reusable YAML config file.
- **Interactive Conflict Management:** Prompted choices (yes/no/all) when destination files exist with different contents.
- **Orphan File Handling:** Prompts to clean up/delete orphaned files/directories in destination if they were deleted/renamed in the source.
- **Automation Friendly:** A `--non-interactive` mode translates prompts to robust default choices suitable for CI/CD pipelines.
- **Local Mode:** Copy from local checkout directories without cloning or pushing. Skips `.git`, `node_modules`, `build`, `coverage`, `terraform`, and symlinks during directory walks.
- **File Exclusions:** Configure glob patterns to skip files during sync so destination overrides are preserved.

---

## Installation & Cross-Compilation

Ensure Go 1.21+ is installed. You can compile the binary for your current environment or cross-compile for other operating systems and CPU architectures using Go's build-time environment variables:

### Mac M-Series (Apple Silicon)

```bash
GOOS=darwin GOARCH=arm64 go build -o repo-sync ./cmd/repo-sync
```

### Mac Intel

```bash
GOOS=darwin GOARCH=amd64 go build -o repo-sync ./cmd/repo-sync
```

### Windows (64-bit)

```bash
GOOS=windows GOARCH=amd64 go build -o repo-sync.exe ./cmd/repo-sync
```

---

## Usage

You can run the tool in two modes: **Config file mode** (recommended for automation and repeated tasks) or **CLI flags mode** (useful for quick runs).

Remote mode (default) clones git repositories. Local mode copies from filesystem paths — set `mode: local` in YAML or pass `-local`.

### Mode 1: YAML Configuration File (Recommended)

#### Remote mode

1. Create a `sync.yaml` configuration file:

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

# List of file or folder mappings (source_path:dest_path)
mappings:
  - source: 'pkg/logger/'
    dest: 'internal/logger/'
  - source: 'configs/app-default.json'
    dest: 'config/app-default.json'

# Optional: skip files during sync to preserve destination overrides
exclude:
  - README.md
  - '*.env'
  - 'config/local.json'
```

2. Run the tool pointing to the configuration file:

```bash
./repo-sync -config sync.yaml
```

#### Local mode

Copy from a sibling checkout into the current repository. Run any follow-up steps (dependency install, cleanup) in a wrapper script after `repo-sync` exits.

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
    exclude:
      - package.json
  - source: shared/types/
    dest: shared/types/
```

```bash
cd ../downstream
../repo-sync/repo-sync -config scripts/sync/sync-local.yaml
```

Override the source checkout path without editing the config:

```bash
./repo-sync -config sync-local.yaml -source-dir ../other-checkout
```

Local mode does not commit or push. Review changes in the destination repository and create one PR manually.

### Mode 2: CLI Flags Mode

For quick runs without a config file, supply settings as command-line arguments:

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

Local mode via flags:

```bash
./repo-sync -local \
  -source-dir ../upstream \
  -dest-dir . \
  -mappings "shared/:vendor/shared/" \
  -overwrite-policy overwrite \
  -clean-policy clean \
  -non-interactive
```

---

## CLI Command Flags Reference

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
| `-exclude`           | string | Comma-separated glob patterns for files to skip during sync (preserves destination overrides).                                                                     |
| `-non-interactive`  | bool   | Bypasses all prompt inputs. Setting this to `true` automatically defaults conflict policy to `overwrite` and clean policy to `keep` (if they are set to `prompt`). |
| `-no-gpg-sign`      | bool   | Bypasses local GPG/SSH commit signing config by passing `--no-gpg-sign` to `git commit`.                                                                           |
| `-direct-push`      | bool   | Pushes changes directly to the destination branch instead of creating a PR branch (default: false).                                                                |

---

## File Exclusions

Use `exclude` patterns to skip files during sync. Excluded files are not copied from source, not deleted from destination, and ignored during pre-flight diff checks. This supports maintaining destination-specific overrides.

Patterns are relative to each mapping root and support `*` / `?` globs. A pattern without `/` matches by basename at any depth (e.g. `README.md` skips all `README.md` files under the mapping).

Global exclusions apply to all mappings. Per-mapping `exclude` entries extend the global list:

```yaml
exclude:
  - README.md
  - '*.env'

mappings:
  - source: shared/libs/
    dest: vendor/shared/
    exclude:
      - package.json
      - tsconfig.json
```

CLI equivalent:

```bash
./repo-sync -config sync.yaml -exclude "README.md,package.json"
```

Built-in directory skips (`.git`, `node_modules`, `build`, `coverage`, `terraform`) always apply and do not need to be configured.

---

## Interactive Decision Rules

- **Overwrite Conflicts:** If a file exists in destination but has different contents than the source, and the policy is `prompt`, you will be asked:
  `Overwrite? (y)es / (n)o / (a)ll`
  - Choosing `all` acts as a shortcut to change the session's policy to `overwrite`, bypassing further conflicts prompts.
- **Orphan Cleanups:** If a mapped file or folder exists in the destination but not the source, and policy is `prompt`, you will be asked:
  `Delete from destination? (y)es / (n)o`
  - The deletion walk is executed top-down alphabetically. If a parent folder was deleted from the source, the tool asks whether to delete that parent folder in destination first. Answering `yes` deletes the folder recursively and skips prompts for files inside it. Answering `no` keeps the folder, but may still prompt for specific sub-items.

---

## CI/CD Pipeline Automation

To run the sync tool inside automated scripts (e.g., GitHub Actions, GitLab CI), use the `-non-interactive` flag:

```bash
# In CI/CD scripts
./repo-sync -config sync.yaml -non-interactive
```

For local mode in CI, clone this repo at a pinned ref, build the binary, and pass `-source-dir` to a checked-out upstream repository.
