# Errors

Every error is a JSON object with an error code, such as `{"error":"not_found"}`. Branch on the code, since several codes share a status.

## Error codes

| Status | `error` | When |
| --- | --- | --- |
| 400 | `invalid_key` | The entry key breaks the [naming rules](../entries/data.md#naming-keys) |
| 400 | `invalid_content_type` | `Content-Type` isn't a valid `type/subtype` |
| 400 | `invalid_json` | A JSON type was sent and the body doesn't parse |
| 400 | `invalid_upsert` | A `PATCH` body isn't a valid [array upsert](../entries/edit.md#array-upsert) |
| 400 | `invalid_if_match` | `If-Match` isn't an ETag like `"812-v3"` |
| 400 | `invalid_if_none_match` | `If-None-Match` on a `PUT` is anything but `*`, or was sent on a `PATCH` |
| 400, 415 | `bad_request` | The request couldn't be parsed, such as a malformed percent-encoding (400) or a `Content-Encoding` other than `gzip`, `deflate`, `br` or `zstd` (415) |
| 401 | `missing_token` | No bearer token |
| 401 | `invalid_token` | Unknown or revoked key |
| 403 | `insufficient_scope` | The key lacks the read or write permission; `required` names which |
| 404 | `not_found` | The entry doesn't exist, the key is for another project, or the path isn't an API route |
| 409 | `not_an_array` | A `PATCH` to an entry that isn't a JSON array |
| 412 | `precondition_failed` | `If-Match` or `If-None-Match: *` failed; `currentVersion` is the version there now, or `null` |
| 413 | `entry_too_large` | The body, or the array a `PATCH` would store, is over the [size limit](../entries/data.md#size-limit) |
| 415 | `json_required` | A `PATCH` without a JSON `Content-Type` |
| 415 | `unsupported_charset` | A `charset` other than UTF-8 |
| 415 | `invalid_utf8` | The body isn't valid UTF-8 |
| 429 | `rate_limited` | Too many requests from your address with a [missing or wrong key](../authentication.md#too-many-failed-requests). A working key still goes through; `Retry-After` has the seconds left |
| 500 | `internal_error` | A failure on the server. Reads are safe to retry; check an unguarded write with a read before retrying it |

## Health check

```endpoint
GET /health
```

```bash
curl https://contextyall.dev/health
```

It needs no key. It answers `{"status":"ok","db":"ok"}`, or `503` with `{"status":"degraded","db":"unreachable"}` when the app can't reach its database. Check it first when every request is failing.
