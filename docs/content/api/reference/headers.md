# Headers

These are the request headers the API reads and the response headers it sets.

## Request headers

| Header | On | Meaning |
| --- | --- | --- |
| `Authorization` | All `/v1` requests | `Bearer <key>`. See [Authentication](../authentication.md) |
| `Content-Type` | `PUT` | The body's type, stored with it. Defaults to `text/plain` |
| `Content-Type` | `PATCH` | Must be a JSON type, such as `application/json` |
| `If-Match` | `PUT`, `PATCH`, `DELETE` | Only write or delete if the entry is still at this ETag |
| `If-None-Match` | `PUT` | `*` only: create, never replace |
| `If-None-Match` | `GET` | An ETag: answer `304` if the entry is unchanged |

## Response headers

| Header | On | Meaning |
| --- | --- | --- |
| `ETag` | Reads, writes, and `412` responses | The entry's id and version, such as `"812-v3"` |
| `X-Entry-Id` | Reads of one entry, and writes | The entry's [public ID](../entries/read.md#by-id) |
| `Last-Modified` | Reads of one entry | When it was last written, to the second |
| `Content-Type` | Reads of one entry | The stored type with `; charset=utf-8` added; `application/json; charset=utf-8` with `?meta=1` |
| `WWW-Authenticate` | `401` responses | `Bearer`, with `error="invalid_token"` for a bad key |
| `Retry-After` | `429` responses | The seconds until failed requests from your address are counted from zero again |
