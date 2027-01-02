# Edit an entry

Read the entry, change it, and `PUT` the whole body back with the ETag you read, so you never overwrite someone else's change. To change one item of a JSON array, use `PATCH`.

## Edit safely {#if-match}

```endpoint
PUT /v1/projects/{project}/entries/{key}
```

1. Read the entry with `?meta=1` and keep its `etag`.
2. Make your change to the value.
3. `PUT` the new body with `If-Match` set to that ETag.

```bash
# 1. Read. The ETag includes its double quotes, like "812-v1".
# Stop if the read fails: an empty If-Match would make curl drop the
# header and send an unguarded PUT.
if META=$(curl -sf "$BASE/entries/prs/42?meta=1" \
     -H "Authorization: Bearer $KEY") &&
   ETAG=$(printf '%s' "$META" | jq -re .etag); then
  # 2 and 3. Write back only if nobody else has written since.
  curl -X PUT "$BASE/entries/prs/42" \
    -H "Authorization: Bearer $KEY" \
    -H "Content-Type: application/json" \
    -H "If-Match: $ETAG" \
    --data-binary '{"title":"Add checkout flow","status":"merged"}'
else
  echo "Read failed; not writing" >&2
fi
```

The key needs read and write permission. Examples use `$BASE` and `$KEY` from [your first request](../index.md#first-request).

If the entry has changed since you read it, the write is refused with `412` and nothing is stored. Without `If-Match`, a `PUT` overwrites whatever another caller wrote after you read.

An ETag is the entry's internal id and its version, as in `"812-v3"`. An entry that's deleted and created again starts over at version 1 with a new id, so an old ETag never matches it. Weak ETags such as `W/"812-v3"` are accepted too.

## Handle a 412 {#handling-412}

| Outcome | Status | Body |
| --- | --- | --- |
| The ETag matched | 200 | Metadata with the new version and ETag |
| Someone wrote first | 412 | `{"error":"precondition_failed","currentVersion":2}`, plus the current `ETag` header |
| The entry was deleted | 412 | `{"error":"precondition_failed","currentVersion":null}` |
| `If-Match` isn't an ETag | 400 | `{"error":"invalid_if_match"}` |

> [!WARNING]
> On a 412, read the entry again and redo your change on the fresh copy. Don't resend the same body with the new ETag: that overwrites the other caller's change, which is what `If-Match` is there to prevent.

## What a write changes {#replace-the-body}

A `PUT` always replaces the whole body. To change one field of a JSON object, read the entry, change the field, and write everything back. Every write adds 1 to `version` and gives a new ETag. You can change the `Content-Type` in the same write.

## Upsert an item in a JSON array {#array-upsert}

```endpoint
PATCH /v1/projects/{project}/entries/{key}
```

When an entry holds a JSON array of objects, `PATCH` adds one item, or updates the item that's already there, without reading or resending the rest:

```bash
curl -X PATCH "$BASE/entries/subscribers" \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  --data-binary '{
    "upsert": {
      "match": "email",
      "set": {"email": "ada@example.com", "name": "Ada"},
      "setOnInsert": {"joinedAt": "2026-12-24"}
    }
  }'
```

| Field | Meaning |
| --- | --- |
| `match` | The field that identifies an item |
| `set` | The fields to write. It must include the `match` field, as a non-empty string or an integer |
| `setOnInsert` | Optional. Fields written only when the item is new. `set` wins if both have the same field |

The first item with the same `match` value gets the fields of `set`, and its other fields stay. Without one, a new item goes at the end of the array. Values are compared exactly, so `Ada@example.com` and `ada@example.com` are different items: normalise them before you send them.

Simultaneous upserts take turns, so none is lost and you don't need `If-Match`, though it works here too. Sending the same upsert again doesn't add a second item, so it's safe to retry.

### What it answers

The response is the entry's metadata plus `inserted`, which is `true` when the item was new. The status is `201` when the entry itself was created, and `200` otherwise.

It never includes the stored array, so a key with only write access is enough. That key can still find out whether a value is in the array, since `inserted` says so: if a public form calls this, don't pass `inserted` or the status on to visitors.

An entry that isn't a JSON array gets `409 not_an_array`. The whole array counts toward the [size limit](data.md#size-limit): an upsert that would pass it gets `413 entry_too_large`, and nothing changes.
