# Your project's context, over HTTP

The ContextY'all API stores and returns your project's entries: PR notes, roadmaps, test results, conversation summaries, or any other text or JSON. If a tool can send an HTTPS request, it can use it.

## Make your first request {#first-request}

You need an [API key](authentication.md) for your project. Every example in these docs reads the base URL and the key from two shell variables, so set them first. The project here is `my-app`; use your own.

```bash
BASE=https://contextyall.dev/v1/projects/my-app
KEY=cyall_YOUR_KEY_HERE
```

Store an entry, read it back, and list what's there:

```bash
curl -X PUT "$BASE/entries/notes/hello" \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: text/markdown" \
  --data-binary '# Hello from my-app'

curl "$BASE/entries/notes/hello" -H "Authorization: Bearer $KEY"

curl "$BASE/entries?prefix=notes/" -H "Authorization: Bearer $KEY"
```

If you host your own server, use its address in place of `https://contextyall.dev`.

> [!NOTE]
> The keys in these docs are placeholders. Never put a real key in a document, a commit or a shared script.

## How it works

Each app is a **project**, named by a short project key such as `my-app` that appears in every URL. A project holds **entries**. An entry is a key like `prs/42`, a body of text or JSON, the body's `Content-Type`, and a version number that goes up by one on every write.

A `PUT` replaces the whole body. The only partial update is an [upsert of one item in a JSON array](entries/edit.md#array-upsert). There is no history of old versions and no trash: the API keeps exactly one current copy of each entry.

You don't create projects through the API. Make an app in the dashboard, and [issue a key](authentication.md#issuing-a-key) for it.

## Endpoints

| Method | Path | Does | Permission |
| --- | --- | --- | --- |
| `PUT` | `/v1/projects/{project}/entries/{key}` | [Creates or replaces](entries/store.md) an entry | write |
| `PATCH` | `/v1/projects/{project}/entries/{key}` | [Upserts an item](entries/edit.md#array-upsert) in a JSON array | write |
| `GET` | `/v1/projects/{project}/entries/{key}` | [Reads](entries/read.md) one entry | read |
| `GET` | `/v1/projects/{project}/entries-by-id/{id}` | [Reads](entries/read.md#by-id) one entry by its public ID | read |
| `GET` | `/v1/projects/{project}/entries` | [Lists](entries/list.md) entries, metadata only | read |
| `DELETE` | `/v1/projects/{project}/entries/{key}` | [Deletes](entries/delete.md) an entry | write |
| `GET` | `/v1/whoami` | [Describes your key](authentication.md#checking-a-key) | any |
| `GET` | `/health` | [App and database status](reference/errors.md#health-check) | none |

## Conventions

- All API paths start with `/v1`.
- Bodies are stored and returned as UTF-8 text.
- Every error is a JSON object with an `error` code, such as `{"error":"not_found"}`. Branch on the code, not on the status alone. See [Errors](reference/errors.md).
- Timestamps are ISO 8601 in UTC.

## Where to go next

- [Authentication](authentication.md): send, check, issue and revoke keys.
- [What you can store](entries/data.md): types, sizes and how to name keys.
- [Edit an entry](entries/edit.md): make sure two writers never lose each other's work.
- [The `cyall` command line](../cli/index.md): the same API from a terminal, with nothing to write yourself.
