# Limits

These are the sizes and counts the API enforces.

| What | Limit | Over it |
| --- | --- | --- |
| Entry body | 1 MiB (1,048,576 bytes), unless a self-hosted server sets its own | `413 entry_too_large` |
| Entry key | 255 UTF-16 code units | `400 invalid_key` |
| Project key | 64 characters | Refused when you make the app |
| `Content-Type` | 127 characters | `400 invalid_content_type` |
| Entries per list page | 100 by default, 1000 at most | Capped at 1000 |
| Stored versions | 1, the current one | Older versions aren't kept |

Requests with a missing or wrong key are [limited too](../authentication.md#too-many-failed-requests).
