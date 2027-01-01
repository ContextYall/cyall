# Configuration

Every setting can come from a flag, an environment variable, a repository file or a saved profile.

## Which setting wins

`cyall` uses the first of these that has a value:

1. A flag: `--profile`, `--host` or `--project`.
2. An environment variable: `CYALL_PROFILE`, `CYALL_HOST`, `CYALL_PROJECT` or `CYALL_KEY`.
3. The nearest [`.cyall.toml`](profiles.md#name-a-repositorys-server-and-project), for the server, project or profile.
4. The profile's own settings and its saved key.
5. For the profile itself, the current profile.
6. For the server, `https://contextyall.dev`.

There's one exception: a profile you name with `--profile` or `CYALL_PROFILE` brings its own server, whatever `.cyall.toml` says. If that isn't the server the file names, the profile brings its own project too.

A server in `.cyall.toml`, and falling back to `https://contextyall.dev`, need `cyall` newer than 0.2.0.

Run [`cyall profile show`](profile.md#show) to see what won.

There's no flag for the API key, because a key in a command would end up in your shell history.

## Environment variables

| Variable | What it does |
| --- | --- |
| `CYALL_PROFILE` | The profile to use. |
| `CYALL_HOST` | The server's address, such as `https://context.example.com`. Without one from anywhere, it's `https://contextyall.dev`. |
| `CYALL_PROJECT` | The project key. |
| `CYALL_KEY` | The API key. Used in place of a saved key. [Set `CYALL_HOST` too](profiles.md#keys-stay-with-their-server) if only a `.cyall.toml` names your server. |
| `VISUAL`, `EDITOR` | The editor for `cyall edit`. |
| `NO_COLOR` | Turns off colour when set to anything. |

## Global flags

These work with every command.

<!-- global-flags -->

## Files

Each profile's server and project are saved in `config.toml`. Keys are never in it; they're in your system's [credential store](api-key.md#where-your-key-is-kept).

| System | Folder |
| --- | --- |
| macOS | `~/Library/Application Support/cyall/` |
| Linux | `~/.config/cyall/` |
| Windows | `%AppData%\cyall\` |

If `XDG_CONFIG_HOME` is set, `cyall` uses `$XDG_CONFIG_HOME/cyall/` instead.
