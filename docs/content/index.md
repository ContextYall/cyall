# ContextY'all docs

[ContextY'all](https://contextyall.dev) keeps your project's context, such as PR notes, roadmaps, test results and decisions, where people, scripts and agents can all read and write it. Use it from a terminal or over HTTP.

## Command line

`cyall` is a single binary for macOS, Linux and Windows.

```bash
brew install drewapicture/tap/cyall
```

- [Overview](cli/index.md)
- [Install it](cli/install.md) another way
- [Add your API key](cli/api-key.md)
- [Link code to entries](cli/links.md)
- [Use it in scripts and agents](cli/scripts.md)

## HTTP API

Anything that can send an HTTPS request can use the API.

```bash
curl https://contextyall.dev/health
```

- [Overview](api/index.md)
- [Authentication](api/authentication.md)
- [Store](api/entries/store.md) and [read](api/entries/read.md) entries
- [Edit without overwriting others](api/entries/edit.md)
- [Error codes](api/reference/errors.md)
