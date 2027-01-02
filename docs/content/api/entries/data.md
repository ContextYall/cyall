# What you can store

An entry holds any UTF-8 text up to 1 MiB, stored exactly as sent and returned with the `Content-Type` you gave it.

## Text and JSON

Markdown, YAML, a log excerpt and JSON are all just text with a type. The type you send decides one thing: whether the body is checked as JSON.

| You send `Content-Type` | Stored as | Checked |
| --- | --- | --- |
| `application/json` or any `*+json` | JSON text, exactly as sent | Must parse, or `400 invalid_json` |
| Any other `type/subtype` | Text | Must be valid UTF-8 |
| No header | `text/plain` | Must be valid UTF-8 |

- JSON isn't re-serialised. Key order, spacing and large integers come back exactly as you wrote them.
- The type is stored lowercased, without parameters. A `charset` other than `utf-8`, `utf8` or `us-ascii` gets `415 unsupported_charset`.
- Bytes that aren't valid UTF-8 get `415 invalid_utf8`. You can't store binary files such as images, PDFs or zips directly; base64-encode them into a JSON field if you need to.
- There's no querying inside a body. You fetch an entry by its key, or [list keys by prefix](list.md).

## Size limit

A body can be at most 1 MiB (1,048,576 bytes). A larger body gets `413 entry_too_large` and nothing is stored. A self-hosted server can set its own limit.

The limit counts bytes, not characters. Accented letters take 2 bytes each and most emoji take 4.

## Name your keys {#naming-keys}

Keys work like file paths: use `/` to group related entries, then list a group by its prefix.

- Up to 255 characters, counted in UTF-16 code units: most emoji count as 2.
- Case-sensitive: `Roadmap` and `roadmap` are two different entries. Keys sort byte by byte.
- No empty path segments, so no leading or trailing `/` and no `//`.
- No control characters and no trailing space.

A key that breaks these rules gets `400 invalid_key`. Stick to letters, digits, `-`, `_`, `.` and `/`. Anything else, such as a space, `?`, `#` or `%`, has to be percent-encoded in the URL.

## A suggested layout {#suggested-layout}

Grouping by kind of context keeps each group one prefix away:

| Context | Example keys | Type |
| --- | --- | --- |
| Pull requests | `prs/42`, `prs/43` | JSON |
| Security tests | `security/2026-12-zap`, `security/2026-12-deps` | JSON or Markdown |
| Roadmap | `roadmap`, `roadmap/2027-q1` | Markdown |
| Conversations | `conversations/2026-12-16-deploy-fix` | Markdown |
| Decisions | `decisions/0001-use-mysql` | Markdown |

Dates written as `YYYY-MM-DD` sort in date order, since keys sort byte by byte.
