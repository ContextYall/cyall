# cyall ls

List entries, sorted by key.

<!-- usage ls -->

## Examples

```bash
cyall ls
cyall ls prs/
cyall ls notes/ --json
```

## Flags

<!-- flags ls -->

## What it prints

On a terminal, a table:

```console
$ cyall ls notes/
KEY          TYPE           SIZE    VERSION  UPDATED   ID
notes/hello  text/plain     16 B    v1       just now  k3VbT9xQe7LmZ2Rd
notes/today  text/markdown  1.2 KB  v4       3h ago    Wq8ZrN4sYc1HtU6J
```

`ID` is the entry's [public ID](get.md#read-by-id). It needs `cyall` newer than 0.1.0 and a ContextY'all server 1.5.0 or later.

When piped, one key per line. With `--json`, an `entries` list with each entry's metadata, but not its body.

`ls` fetches every page of results. Use `--max` to stop early.
