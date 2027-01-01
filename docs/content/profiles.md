# Profiles

A profile is a saved server, project and API key. Use one for each project you work with, and switch between them by name.

## Add a profile

[`cyall login`](login.md) creates a profile and names it after the key's project. Pass `--profile` to choose the name yourself:

```bash
cyall login --profile staging --host https://staging.example.com
```

The new profile becomes the current one. Add `--no-switch` to stay on the profile you have.

## Switch between profiles

```console
$ cyall profile ls
   PROFILE  PROJECT  HOST
*  my-app   my-app   https://contextyall.dev
   website  website  https://contextyall.dev
$ cyall profile use website
Now using profile website.
```

To use another profile for a single command, pass `-p`:

```bash
cyall get roadmap -p my-app
```

If `CYALL_PROJECT` or a `.cyall.toml` sets a project, that project still wins over the profile's, unless the `.cyall.toml` is for another server. Add `--project` to override it too.

## Name a repository's server and project

Commit a `.cyall.toml` file to a repository, and `cyall` uses its server and project anywhere inside it. [`cyall init`](init.md) writes one for you:

```toml
host = "https://contextyall.dev"
project = "my-app"
```

`cyall` then uses the profile you saved for that server and project, whatever you called it. If you have more than one, it uses the current profile if that's one of them, and otherwise asks you to choose with `--profile`.

`host` needs `cyall` newer than 0.2.0. Earlier versions refuse a file that has it, so wait until everyone who works in the repository has updated.

The file can hold three settings, all optional:

| Setting | What it does |
| --- | --- |
| `host` | The server. Without it, `cyall` uses your profile's server, or `https://contextyall.dev` if you have no profile. |
| `project` | The project. |
| `profile` | A profile to use by name. Everyone who works in the repository needs one with that name, so `host` and `project` are usually better. |

It can't hold a key. A `host` that isn't a valid address stops `cyall`, rather than sending your request to another server. An empty one counts as not set.

### Where cyall looks for it

`cyall` checks the current folder and then each folder above it. It stops at the top of the repository (the nearest folder with `.git`) or at your home folder. Outside both, it checks only the current folder.

On macOS and Linux, `cyall` ignores a `.cyall.toml` or `.git` that belongs to another user (other than root), and a `.cyall.toml` that anyone can write to. If that leaves it with no server to use, it stops and says so instead of using `https://contextyall.dev`. This can happen in a CI container where the checkout belongs to another user: set `CYALL_HOST` there.

If one folder holds several repositories, put a `.cyall.toml` in each of them. A single file above them has no effect.

## See which profile is in use

[`cyall profile show`](profile.md#show) prints each setting and where it came from:

```console
$ cyall profile show
Profile  my-app                    from /home/me/my-app/.cyall.toml
Host     https://contextyall.dev   from profile my-app
Project  my-app                    from profile my-app
Key      cyall_Ab12Cd34Ef56Gh78_…  from credential store
```

[Configuration](configuration.md#which-setting-wins) lists the full order.

## Keys stay with their server

Anyone who can change a repository can change its `.cyall.toml`, so the file can never send a key to a server you haven't set up or confirmed yourself:

- **A saved key is sent only to its own profile's server.** If `--host`, `CYALL_HOST` or a `.cyall.toml` points somewhere else, `cyall` won't send that key.
- **`CYALL_KEY` isn't tied to a server.** If a `.cyall.toml` is the only thing that names yours, set `CYALL_HOST` to the same address, or `cyall` won't send the key. You don't need to if your current profile is for that server, or if you have no profile and the server is `https://contextyall.dev`.
- **A `.cyall.toml` can name one of your own profiles.** `CYALL_KEY` then goes to that profile's server, or nowhere if the file has a `host` too, until you set `CYALL_HOST` as above. If the key is for another server, set `CYALL_HOST` to that one.
- **[`cyall login`](login.md#which-server-it-uses) asks first** when a repository names a server you've never logged in to.
