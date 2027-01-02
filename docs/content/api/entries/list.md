# List entries

List a project's entries, or one group of them by key prefix, sorted by key. Lists return metadata only.

## Filter by prefix

```endpoint
GET /v1/projects/{project}/entries?prefix=&limit=&after=
```

```bash
curl "$BASE/entries?prefix=prs/&limit=50" -H "Authorization: Bearer $KEY"
```

The key needs read permission. Examples use `$BASE` and `$KEY` from [your first request](../index.md#first-request).

| Parameter | What it does |
| --- | --- |
| `prefix` | Lists only keys that start with this. Leave it out to list every entry |
| `limit` | How many entries a page holds: 100 by default, at most 1000 |
| `after` | Starts after this key, to get [the next page](#pagination) |

`prefix` is a plain "starts with" match: `prs/` matches `prs/42` but not `prs-old`. There are no wildcards, so `%` and `_` match only themselves.

## The response {#response}

```json
{
  "entries": [
    {
      "id": "k3VbT9xQe7LmZ2Rd",
      "key": "prs/42",
      "contentType": "application/json",
      "version": 1,
      "etag": "\"812-v1\"",
      "createdAt": "2026-12-17T03:40:00.000Z",
      "updatedAt": "2026-12-17T03:40:00.000Z",
      "size": 52
    }
  ],
  "next": null
}
```

Each entry has the same metadata as a [write's response](store.md#the-response), plus `size`, the body's length in bytes. Bodies are never included; [read](read.md) the ones you need by key.

## Get the next page {#pagination}

When there are more entries than `limit`, `next` holds the last key on the page. Pass it as `after` to get the following page, and stop when `next` is `null`:

```bash
curl "$BASE/entries?prefix=prs/&after=prs/42" -H "Authorization: Bearer $KEY"
```

Because pages are cut by key, not by position, entries added or deleted while you page don't shift later pages: an entry that exists the whole time is never skipped or listed twice.
