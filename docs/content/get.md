# cyall get

Print an entry.

<!-- usage get -->

## Examples

```bash
cyall get prs/42
cyall get prs/42 --meta
cyall get roadmap -o roadmap.md
cyall get config | jq .owner
cyall get --id k3VbT9xQe7LmZ2Rd
cyall get https://cyall.dev/k3VbT9xQe7LmZ2Rd
```

## Flags

<!-- flags get -->

## What it prints

When piped, or written to a file with `-o`, the body is the exact stored bytes.

On a terminal, `get` makes three changes so the body is safe and easy to read:

- JSON is pretty-printed.
- A final newline is added if the body has none.
- Control characters that could take over your terminal are shown as text, such as `^[`.

`--raw` turns off the last one.

`--meta` or `--json` prints a JSON document with the ID, key, body, version, ETag, content type and timestamps.

## Read by ID

Every entry has a random public ID as well as its key. A key such as `security/2026-12-zap` says what the entry is about. The ID says nothing, so use it to mention an entry somewhere public, such as an issue or a log.

Find an entry's ID with `--meta`, or in the table [`cyall ls`](ls.md) prints:

```console
$ cyall get security/2026-12-zap --meta | jq -r .id
k3VbT9xQe7LmZ2Rd
$ cyall get --id k3VbT9xQe7LmZ2Rd --meta | jq -r .key
security/2026-12-zap
```

The ID isn't a password: reading by ID needs an API key for the entry's project. It stays the same when the entry changes. An entry that's deleted and created again gets a new one.

`put`, `edit`, `upsert` and `rm` take a key, not an ID. `--id` needs `cyall` newer than 0.1.0 and a ContextY'all server 1.5.0 or later.

## Read a link

A link to an entry is the server's address and the entry's ID. Put one in a code comment or an `AGENTS.md` file to point agents and people at context that isn't in the repository:

```js
// Read before changing this limit: https://cyall.dev/k3VbT9xQe7LmZ2Rd
```

Pass the whole link to `get`, in quotes if your shell needs them:

```bash
cyall get https://cyall.dev/k3VbT9xQe7LmZ2Rd
```

`https://cyall.dev/<id>` and `https://contextyall.dev/<id>` are the same link. For another ContextY'all server, use its own address.

`cyall` only takes the ID from the link. A link can't change which server `cyall` uses: requests and your API key go to the one you're logged in to and nowhere else. If the link is for a different server, `get` stops with exit code 2 and sends nothing.

In a public repository, the words around the link are public too. Say when to read the entry, not what's in it.

Links need `cyall` newer than 0.2.0 and a ContextY'all server 1.5.0 or later.
