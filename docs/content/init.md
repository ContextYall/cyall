# cyall init

Set up a repository to use ContextY'all: name its server and project, and tell coding agents how to read `cyall://` tags.

<!-- usage init -->

`init` needs `cyall` newer than 0.2.0.

## Examples

```bash
cyall init
cyall init --host https://context.example.com --project my-app
cyall init --profile my-app --no-agents
```

## Flags

<!-- flags init -->

## What it does

On a terminal, `init` asks for the server and the project. Press Enter to take the ones in brackets, which come from your current profile or the one saved for the repository's server. A profile's project is only suggested for that profile's own server. `--host` and `--project` answer the questions, and `--profile` takes both from a profile. Without a terminal, `init` uses the settings a command there would use, and needs `--project` if there's no project for that server among them.

Then it writes two files at the top of the repository. Commit both. Neither holds a key.

- **`.cyall.toml`** names the [server and project](profiles.md#name-a-repositorys-server-and-project). Settings that are already there stay as they are. To change one, edit the file, then run `init` again so that the part for agents matches. `init` stops if `--host`, `--project` or `--profile` is for a different one. If it names a `profile` you have for another server or project, `init` stops and asks you to remove that line.
- **`AGENTS.md`** gets a short part on what the [tags](links.md) mean and how to read one. If you have a `CLAUDE.md` and no `AGENTS.md`, it goes there instead. `--no-agents` leaves both alone.

The part for agents sits between two comment lines, `cyall:start` and `cyall:end`. Its `curl` line depends on the server and project, so run `init` again after you change either in `.cyall.toml`, and after you update `cyall`. If you move away from `https://contextyall.dev` and don't, that line can still send `CYALL_KEY` there. Anything you change between those lines is replaced, so put your own rules outside them. If the file already explains `CYALL:` tags in its own words, `init` doesn't touch it.

Last, `init` checks that the server is up and your key works, and tells you what to do next if not. A problem there doesn't change the exit code, because the files are already written. [`cyall status`](status.md) runs the same checks and does.
