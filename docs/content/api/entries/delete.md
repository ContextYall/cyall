# Delete an entry

`DELETE` an entry's URL to remove it. Deletes are permanent.

## Delete

```endpoint
DELETE /v1/projects/{project}/entries/{key}
```

```bash
curl -X DELETE "$BASE/entries/prs/42" -H "Authorization: Bearer $KEY"
```

The key needs write permission. Examples use `$BASE` and `$KEY` from [your first request](../index.md#first-request).

A deleted entry answers `204 No Content`. A key that doesn't exist gets `404 not_found`.

> [!WARNING]
> There is no trash and no version history. Once deleted, an entry can't be restored.

## Delete only if unchanged {#delete-if-unchanged}

To delete only the version you looked at, send its ETag as `If-Match`:

```bash
curl -X DELETE "$BASE/entries/prs/42" \
  -H "Authorization: Bearer $KEY" \
  -H 'If-Match: "812-v3"'
```

If the entry changed since, the request gets `412 precondition_failed` with the current `ETag` header, and the entry stays.

## Clear a group of entries {#clear-a-group}

There's no bulk delete. To clear every entry under a prefix, list it and delete each key. The list changes as you delete, so this loop lists again from the start each round rather than paging:

```bash
while :; do
  LIST=$(curl -sf "$BASE/entries?prefix=scratch/&limit=1000" \
    -H "Authorization: Bearer $KEY") || { echo "List failed" >&2; break; }
  # Percent-encode each path segment, one key per line.
  KEYS=$(printf '%s' "$LIST" | jq -r '.entries[].key | split("/") | map(@uri) | join("/")')
  [ -z "$KEYS" ] && break
  deleted=0
  while IFS= read -r k; do
    curl -sf --path-as-is -o /dev/null -X DELETE "$BASE/entries/$k" \
      -H "Authorization: Bearer $KEY" && deleted=$((deleted + 1))
  done <<< "$KEYS"
  # Stop rather than retry forever if nothing could be deleted.
  [ "$deleted" -eq 0 ] && { echo "No deletes succeeded" >&2; break; }
done
```

The loop percent-encodes each segment of a key, so keys with spaces, `#` or `%` work too, and `--path-as-is` stops curl from resolving a `..` segment into another key. It stops when a round deletes nothing, rather than listing the same keys forever.
