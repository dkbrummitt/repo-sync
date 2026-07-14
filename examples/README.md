# Examples catalog

Index of configuration examples under `examples/`. Browse here to find a sample configuration for your use case, or link back to the parent onboarding doc at [../README.md](../README.md).

## Configuration Examples

| Configuration File                                             | Purpose                                                                         | Invoke Command                                                              | Docs |
| -------------------------------------------------------------- | ------------------------------------------------------------------------------- | --------------------------------------------------------------------------- | ---- |
| [interactive-remote-sync.yaml](interactive-remote-sync.yaml)   | Interactive sync with prompt confirmations, pushing to a PR branch.             | `repo-sync -config examples/interactive-remote-sync.yaml`                   | —    |
| [cicd-noninteractive-sync.yaml](cicd-noninteractive-sync.yaml) | Fully automated sync for CI/CD pipelines, bypassing prompts and direct-pushing. | `repo-sync -config examples/cicd-noninteractive-sync.yaml -non-interactive` | —    |
| [local-vendoring-sync.yaml](local-vendoring-sync.yaml)         | Direct filesystem-to-filesystem copy without clones, commits, or pushes.        | `repo-sync -config examples/local-vendoring-sync.yaml`                      | —    |
| [partial-monorepo-sync.yaml](partial-monorepo-sync.yaml)       | Partial sync of directories from a monorepo applying extensive path exclusions. | `repo-sync -config examples/partial-monorepo-sync.yaml`                     | —    |

## Project Scope Boundaries

**Out of scope for this catalog:**

- `cmd/` — contains the Go source code entry point for the CLI tool. Documented in parent [../README.md](../README.md).
- `internal/` — internal Go application submodules executing sync logic. Documented in parent [../README.md](../README.md).

## Adding a new configuration example

1. Add the configuration file under `examples/` directory using the `.yaml` extension.
2. Add **one row** to the Configuration Examples table above (name, purpose, and run command).
3. Do not duplicate full option references in this catalog; let the file comments explain specific flags.

## Related docs

- [Parent README](../README.md)
