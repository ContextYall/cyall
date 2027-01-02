# AGENTS.md

Agent-facing context for `cyall`: the command-line client for the ContextY'all `/v1` API, written in Go, and the GitHub actions that read entries in CI, in `actions/`.

## Layout

- `cmd/cyall/`: the entry point. Release builds set `main.version`, `main.commit` and `main.date` with `-ldflags`.
- `internal/api/`: the HTTP client for `/v1`. One method per endpoint, plus `ListAll`, which follows `next` pages.
- `internal/config/`: profiles (`config.toml`), the per-repository `.cyall.toml`, keys in the OS credential store, and `Resolve`, which decides which host, project and key a command uses.
- `internal/cli/`: the commands (cobra). `App` holds every outside dependency (stdio, TTY flags, HTTP client, editor), so tests run commands in-process.
- `internal/fakeserver/`: an in-memory stand-in for the API that tests run against. Keep its status codes, error codes, ETags and pagination in step with the server.
- `docs/`: the reference site, https://docs.contextyall.dev/. A separate Go module, so its Markdown library stays out of `cyall`. Pages are Markdown in `docs/content/`; `docs/build.go` holds the menu.
- `actions/`: GitHub composite actions that read entries in a workflow. They're bash, and don't use the Go code or need `cyall` installed.
  - `actions/get/action.yml`, `actions/list/action.yml`: each is one `run:` step that calls `actions/lib/ctx.sh` with its inputs passed as `CTX_*` environment variables.
  - `actions/lib/ctx.sh`: all the logic (requests, retries, masking, error messages, outputs). A composite action can load a file near it through `$GITHUB_ACTION_PATH`, so a caller's pinned SHA always runs the matching script.
  - `actions/test/run.sh` + `actions/test/mock-server.mjs`: script tests against a mock API.
  - `actions/README.md`: the public docs for callers. Keep it in step with the actions' inputs and outputs. `actions/CHANGELOG.md` is the actions' own changelog.
- `.github/workflows/actions-test.yml`: the actions' script tests on Linux and macOS, plus an integration job that boots a pinned ContextY'all release against a throwaway MySQL and runs the actions with `uses: ./actions/get`. ContextY'all's repo is private: the job checks it out with a read-only deploy key (the `CONTEXTYALL_DEPLOY_KEY` secret), skips runs that get no secrets (forks, Dependabot), and must never print the server's source, build output or logs, since this repo's logs are public.
- `.github/workflows/actions-lint.yml`: actionlint (with shellcheck over every `run:` block) over every workflow, and shellcheck over the actions' scripts.

## Pull requests

- **Run every PR into `main` through the review loop** (`.claude/skills/review-loop/SKILL.md`), including PRs you open yourself. Don't wait to be asked.
- **Merge when it passes.** Once every step of the skill has passed (the step 1 checks, a clean `code-review` round on the final head, the `security-review` pass for security-sensitive PRs, bringing the head up to date with `main`, and green CI on that head), squash-merge the PR into `main` without asking. Stop and ask Drew instead for anything the skill lists under "Stop and ask Drew", or if GitHub refuses the merge.
- Release PRs (a `release/x.y.z` branch in this repository, not a fork, that changes only `CHANGELOG.md`) skip the loop; see "Releasing". Any other PR goes through it, whatever its branch is called.

## Commands

- `go test ./...` runs everything. Tests use `keyring.MockInit()` and `CYALL_CONFIG_DIR`, so they never touch the real credential store or config.
- `go vet ./...` runs in CI on Linux, macOS and Windows, and `gofmt -l .` (must print nothing) on Linux.
- `cd docs && go test ./...` checks the docs site; `go run . -serve :8080` there previews it. The root `go test ./...` doesn't cover it.
- `go build -o cyall ./cmd/cyall` builds a local binary.
- `actions/test/run.sh` runs the actions' script tests (needs bash, curl, jq and Node).

## Rules

- **This repo is public.** Keep it generic: no keys, account details or notes about anyone's hosting setup, in code, docs, commits, PRs or issues. `https://contextyall.dev` as the default server is fine.
- **Help is part of the product.** Every command and subcommand needs a `Short`, a `Long` when there's more to say, and an `Example`; a test fails otherwise. `cyall help <cmd>`, `cyall <cmd> -h` and `cyall <group> help <sub>` must all work.
- **Keep the reference site up to date, in the same PR as the change.** https://docs.contextyall.dev/ is built from `docs/content/`, and merging to `main` publishes it. A PR that changes what users see (commands, flags, prompts, messages the docs quote, exit codes, `--json` output, configuration, installing) updates every page it affects; a new command gets its own page and a place in the menu in `docs/build.go`. The site goes live before the next release does, so a page for something unreleased says which version it needs. The README only covers installing and a first run. Use `<!-- usage cmd -->` and `<!-- flags cmd -->` rather than typing usage lines or flag tables, and link pages as `page.md#section`.
- **Exit codes and `--json` output are an interface.** Scripts and agents depend on them (see `internal/cli/exit.go` and `docs/content/exit-codes.md`). Changing one is a breaking change.
- **Never print a full API key**, in output, errors or `--verbose` logs. Show `config.KeyPrefix` instead. Keys go only in the OS credential store or `CYALL_KEY`; there is no plain-text fallback, by design.
- **No prompts without a terminal.** When stdin or stdout isn't a TTY, a command that would ask must fail with a message naming the flag that answers it.
- Pin third-party GitHub Actions by full commit SHA with the version in a comment.
- **Never write `${{ ... }}` inside a `run:` block**, in a workflow or an action, not even in a comment or an error message: GitHub substitutes it before the shell runs. Pass values in through `env:` and read them as shell variables.
- **The actions never print a response body or the API key.** Entry bodies are untrusted text; they go to step outputs or files only.
- **The actions' inputs and outputs are an interface.** Renaming or removing one, or changing a default's behaviour, is a breaking change for callers and needs a major version of the actions.
- Never rebase or force-push. Update a branch from `main` with `git merge --no-ff origin/main`.

## Releasing

- Use the `release` skill (`.claude/skills/release/SKILL.md`): it opens a `release/x.y.z` PR into `main` that adds the version's `CHANGELOG.md` section, with the release notes in its body. Squash-merging it runs `.github/workflows/release.yml`, which checks the CHANGELOG matches, runs the tests, tags the merge commit `vx.y.z` (Go modules need the `v`), and runs GoReleaser (`.goreleaser.yaml`): six targets, the GitHub release (archives, `checksums.txt`, `install.sh`) and, for stable versions, the cask in the Homebrew tap via the `HOMEBREW_TAP_TOKEN` secret. Don't merge a release PR unless the maintainer means to ship it.
- Pushing a `vx.y.z` tag on `main` by hand runs the same workflow, with notes generated from the commits. Don't push one unless the maintainer asks.
- `install.sh` relies on the archive names (`cyall_<version>_<os>_<arch>.tar.gz`) and `checksums.txt`; change them together.
- Run `goreleaser check` after editing `.goreleaser.yaml`; CI runs it too, plus `shellcheck install.sh`.
- The actions have their own version line, tagged `actions/vX.Y.Z`, with `1.0.0` released from their earlier repository. Releasing them from this repository isn't set up yet: don't tag or release the actions by hand, and a `release/x.y.z` PR releases the command line only.
