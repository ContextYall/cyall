# Changelog

Notable changes to `cyall`, newest first. Each release adds a section headed `## [x.y.z] - YYYY-MM-DD`; the release workflow checks that the top section matches the version it ships.

## [0.2.0] - 2026-12-31

- `cyall waitlist` joins the ContextY'all beta waitlist. It doesn't need an account or an API key.
- `cyall upsert` adds one item to an entry that holds a JSON array, or updates the item that matches it. It needs a ContextY'all server 1.3.0 or later.
- `cyall get --id` reads an entry by its public ID. `ls` shows the ID, and `--json` and `--meta` include it. These need a ContextY'all server 1.5.0 or later.
- **Changed:** `put` and `rm` refuse an empty `--if-match` with exit code 2 and change nothing. Before, they ignored it and skipped the version check.
- `cyall login` asks again, up to three times, when the pasted key is empty or isn't a valid key.
- An API key given as a server address is refused before any request, and error messages and `--verbose` logs hide keys given in the wrong place.
- A reference site: https://drewapicture.github.io/cyall-cli/

## [0.1.0] - 2026-12-23

- First release of `cyall`, the command-line client for the ContextY'all `/v1` API.
- `get`, `put`, `edit`, `rm` and `ls` for entries, with ETag-based conflict checks on `put` and `edit`.
- `login`, `logout`, `profile` and `status`; keys live in the OS credential store, or `CYALL_KEY` on machines without one.
- Per-repository `.cyall.toml` to pick a profile or project.
- Stable exit codes and `--json` output for scripts and agents.
- Install with Homebrew (`brew install drewapicture/tap/cyall`), the install script, a release archive or `go install`.
