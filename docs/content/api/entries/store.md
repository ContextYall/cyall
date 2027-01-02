# Store an entry

`PUT` a body to an entry's URL to create it, or to replace it if it already exists.

## Create or replace

```endpoint
PUT /v1/projects/{project}/entries/{key}
```

```bash
# JSON
curl -X PUT "$BASE/entries/prs/42" \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  --data-binary '{"title":"Add checkout flow","status":"in review"}'

# Markdown from a file
curl -X PUT "$BASE/entries/roadmap" \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: text/markdown" \
  --data-binary @roadmap.md
```

The key needs write permission. Examples use `$BASE` and `$KEY` from [your first request](../index.md#first-request).

A new entry answers `201 Created`. An existing one is replaced and answers `200 OK`. The last write wins; to stop a `PUT` overwriting, see [Create only](#create-only) and [Edit an entry](edit.md).

> [!WARNING]
> Always send `Content-Type`. With `-d` and no type, curl sends `application/x-www-form-urlencoded`, and that is the type that gets stored. Use `--data-binary` rather than `-d` too: `-d @file` strips the file's newlines.

## The response

The response body is the entry's metadata. The same ETag is in the `ETag` header.

```json
{
  "id": "k3VbT9xQe7LmZ2Rd",
  "key": "prs/42",
  "contentType": "application/json",
  "version": 1,
  "etag": "\"812-v1\"",
  "createdAt": "2026-12-17T03:40:00.000Z",
  "updatedAt": "2026-12-17T03:40:00.000Z"
}
```

| Field | Meaning |
| --- | --- |
| `id` | The entry's public ID: 16 random letters and digits, also in the `X-Entry-Id` header. See [Read by ID](read.md#by-id) |
| `key` | The entry's key |
| `contentType` | The stored type, lowercased, without parameters |
| `version` | 1 on create, then one more on every write |
| `etag` | The value to send as `If-Match` to edit or delete this version safely |
| `createdAt`, `updatedAt` | When the entry was created and last written, to the second |

## Create only

Add `If-None-Match: *` when a write must never overwrite an existing entry, for example when two agents might record `decisions/0002-queue` at the same time:

```bash
curl -X PUT "$BASE/entries/decisions/0002-queue" \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: text/markdown" \
  -H "If-None-Match: *" \
  --data-binary @decision.md
```

If the key already exists, the request gets `412` and nothing changes:

```json
{"error":"precondition_failed","currentVersion":3}
```

The `412` response also carries the existing entry's `ETag` header. `*` is the only value accepted; any other `If-None-Match` gets `400 invalid_if_none_match`.
