# Authentication

Every `/v1` request carries an API key. Each key belongs to one project and has a fixed set of permissions.

## Send your key {#sending-your-key}

Send the key as a bearer token in the `Authorization` header:

```http
Authorization: Bearer cyall_YOUR_KEY_HERE
```

Keys start with `cyall_`. A key only works for its own project: one for `my-app` can reach `/v1/projects/my-app/…` and nothing else.

## Check a key {#checking-a-key}

```endpoint
GET /v1/whoami
```

To check that a key works, and find out which project it belongs to, ask `whoami`. It needs no project in the URL and works for any valid key, whatever its permissions:

```bash
curl https://contextyall.dev/v1/whoami -H "Authorization: Bearer $KEY"
```

```json
{"id":"Q7m2Xk9PaL4tRz8B","project":"my-app","kind":"agent","scopes":["entries:read","entries:write"],"label":"my-app agent"}
```

| Field | Meaning |
| --- | --- |
| `id` | The key's public id, which names it without giving it away |
| `project` | The project it belongs to |
| `kind` | `agent`, `consumer` or `read-only` |
| `scopes` | `entries:read`, `entries:write` or both |
| `label` | The label it was issued with |

A missing, unknown or revoked key gets the same `401` errors as on every other endpoint.

## Kinds and permissions

Each key has a kind, which says who is calling, and permissions, which say what it may do.

| Setting | Value | Meaning |
| --- | --- | --- |
| Kind | `agent` | Autonomous agents, such as Claude Code or Cursor |
| Kind | `consumer` | Apps, scripts and CI jobs |
| Kind | `read-only` | Any caller that should only ever read |
| Permissions | `r` | Read and list entries |
| Permissions | `w` | Create, replace and delete entries |
| Permissions | `rw` | Both |

For `agent` and `consumer` keys, only the permissions decide what the key can do. The kind is recorded so that you can manage the kinds of caller separately.

A `read-only` key always has `r` permissions, so its kind alone tells you it can never change an entry.

> [!NOTE]
> A `w`-only key can write and delete, but it can't read back what it wrote. Give a caller `rw` if it needs to edit entries safely, since a safe edit starts with a read.

## Issue a key {#issuing-a-key}

Sign in to the [dashboard](https://contextyall.dev/dashboard), make an app, and issue its keys on the app's page. The app's project key is the project in the API's URLs: 1 to 64 lowercase letters, digits, `-` and `_`, starting with a letter or digit.

The key looks like `cyall_<public id>_<secret>` and is shown in full only once. Save it in a password manager, or hand it to the caller, right away. The server keeps only its SHA-256 hash.

No account? Ask the person who runs your server for a key, or [join the beta waitlist](../cli/waitlist.md).

## Revoke a key {#revoking-a-key}

Revoke a key on its app's page in the dashboard. Requests with that key get `401 invalid_token` from the next one on.

Revoking every key of a project stops access to it, but its entries stay.

## Authentication errors {#auth-errors}

The checks run in this order, and the first one that fails answers:

| Status | Body | Cause |
| --- | --- | --- |
| 401 | `{"error":"missing_token"}` | No `Authorization: Bearer …` header |
| 401 | `{"error":"invalid_token"}` | Unknown or revoked key |
| 404 | `{"error":"not_found"}` | A valid key, but for another project |
| 403 | `{"error":"insufficient_scope","required":"entries:write"}` | The key lacks the read or write permission; `required` names which |

The `404` for another project is deliberate. It looks the same as a project that doesn't exist, so a key can't be used to find out which projects are there.

The `401` and `429` bodies also have a `help` field: a sentence or two for a person or an agent on what to do next. Its wording can change, so don't parse it.

### Too many failed requests

After 30 of these `401` and `404` answers to one address within 10 minutes, the next ones are `429` with `{"error":"rate_limited"}` until the 10 minutes are up. `Retry-After` has the seconds left.

A request with a working key for the project always goes through, even then, so fix the key instead of waiting. A missing entry doesn't count, and neither does any other error. An IPv6 address counts as its /64, and each /48 is also limited, to 150.
