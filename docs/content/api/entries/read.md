# Read an entry

`GET` an entry's URL for its body as stored, or add `?meta=1` for the body together with its version and timestamps.

## The body {#raw-body}

```endpoint
GET /v1/projects/{project}/entries/{key}
```

```bash
curl "$BASE/entries/prs/42" -H "Authorization: Bearer $KEY"
# {"title":"Add checkout flow","status":"in review"}
```

The key needs read permission. Examples use `$BASE` and `$KEY` from [your first request](../index.md#first-request).

You get exactly what was stored, with its original `Content-Type` plus `; charset=utf-8`. The `ETag` and `Last-Modified` headers carry its version and when it was last written; add `-i` to curl to see them. A key that doesn't exist gets `404 not_found`.

## With metadata

```endpoint
GET /v1/projects/{project}/entries/{key}?meta=1
```

Add `?meta=1` (or `?meta=true`) to get a JSON envelope: the same fields as a [write's response](store.md#the-response), plus `value`.

```bash
curl "$BASE/entries/prs/42?meta=1" -H "Authorization: Bearer $KEY"
```

```json
{
  "id": "k3VbT9xQe7LmZ2Rd",
  "key": "prs/42",
  "contentType": "application/json",
  "version": 1,
  "etag": "\"812-v1\"",
  "createdAt": "2026-12-17T03:40:00.000Z",
  "updatedAt": "2026-12-17T03:40:00.000Z",
  "value": {"title":"Add checkout flow","status":"in review"}
}
```

A JSON entry's `value` is the JSON itself, exactly as stored. Any other type's `value` is a string. Read this way when you plan to [edit](edit.md) the entry next, since you need its ETag.

## By ID

```endpoint
GET /v1/projects/{project}/entries-by-id/{id}
```

Every entry has a random public ID as well as its key. A key such as `security/2026-12-zap` says what the entry is about; the ID says nothing, so use it to refer to an entry somewhere public, like an issue or a log.

```bash
curl "$BASE/entries-by-id/k3VbT9xQe7LmZ2Rd?meta=1" -H "Authorization: Bearer $KEY"
```

The ID is the `id` field in metadata and the `X-Entry-Id` header on reads and writes. The answer is the same as reading the entry by key, with or without `?meta=1`.

The ID isn't a password: reading by ID needs an API key for the entry's project with read access. An ID that doesn't exist or belongs to another project gets `404 not_found`.

The ID stays the same however often the entry is written. An entry that's deleted and created again gets a new one. Edits and deletes use the key.

## Link to an entry {#link}

Every entry also has a link: the server's address, then the ID. A browser or a script that opens it gets instructions for reading the entry with an API key, never the entry itself:

```bash
curl https://contextyall.dev/k3VbT9xQe7LmZ2Rd
```

The answer is the same whether or not the entry exists, so it can't be used to find IDs.

To point agents and people from your code to an entry, follow [Link code to entries](../../cli/links.md). It has the tag to put in a comment or `AGENTS.md`.

## Check for changes

To check whether a copy you already hold is still current, send its ETag as `If-None-Match`:

```bash
curl -i "$BASE/entries/prs/42" \
  -H "Authorization: Bearer $KEY" \
  -H 'If-None-Match: "812-v1"'
# HTTP/1.1 304 Not Modified
```

An unchanged entry answers `304 Not Modified` with no body; a changed one answers `200` with the new body and ETag. Only the ETag decides this. `If-Modified-Since` is ignored, because `Last-Modified` is only precise to the second.
