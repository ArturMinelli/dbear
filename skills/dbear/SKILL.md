---
name: dbear
description: How to use dbear, the user's Go CLI that stores registered database connections (PostgreSQL, MySQL, SQLite), to list them, inspect schemas, run queries, dump or transfer them without ever exposing credentials. Use this skill whenever the user mentions dbear, "my registered databases/connections", wants to query, inspect, explore the schema of, dump, or transfer one of their saved databases, or asks which DBs are available, even if they don't say "dbear". Also use before ever touching ~/.config/dbear/config.json.
---

# dbear

dbear keeps named DB connections in `~/.config/dbear/config.json` (override with `--config`). That file holds **plaintext passwords**. Anything you print ends up in the conversation context, so never let a password reach your output. dbear has a non-interactive JSON mode for agents; it never prints passwords.

## Hard rules (secrets)

- Never `cat`, `Read`, `grep`, `jq`, `head` or otherwise display `~/.config/dbear/config.json` (or any `--config` file, or a `.env` with DB creds).
- Never run `dbear connections list|create|import` or `dbear connect`: interactive TUIs for humans (an agent can't drive them), and `connect` builds a DSN with the password. If the user needs them, tell them to run it, e.g. `! dbear connections create`.
- Never build a DSN or `PGPASSWORD=...` yourself, and never echo env vars or `ps` output.
- If the user pastes credentials, don't repeat them back.
- Don't select columns that look like secrets (password hashes, tokens, API keys) unless the user needs them.

## Commands

```bash
dbear ls                                   # JSON [{name,type,host,port,database,username}], no passwords
dbear resolve <name>                       # the single matching connection (no password); exit 3 none, 4 ambiguous
dbear schema <conn> [--table T]            # JSON tables/columns, or one table's columns
dbear query <conn> "<sql>" [--write] [--limit N] [--timeout SECS]   # read-only by default
dbear dump <conn> -o FILE [-s schemas] --yes
dbear transfer <src> <dst> [-s schemas] --yes
dbear help agent                           # the full contract
```

Output is JSON on stdout; parse with `jq`. `<conn>` is a connection name (fuzzy match; exact name wins).

## Workflow

1. Name unknown? `dbear ls`. Known? `dbear resolve <name>` to confirm.
2. Explore with `dbear schema <conn>` (then `--table T`) before writing SQL.
3. `dbear query <conn> "SELECT ..." --limit 100 --timeout 30`. Result sets land in your context, so always bound them.
4. Writes: `--write` only after the user explicitly asked for that change on that specific connection; confirm first if the name looks like production.
5. `dump`: writes a file (pg/mysql need Docker, sqlite needs sqlite3; `-s` schemas are PostgreSQL only). Pick a path that does not overwrite anything important.
6. `transfer <src> <dst>` is **destructive on the destination**. Never run it without explicit user approval naming both source and destination; state which is which and pass `--yes` only after approval. Same DB type only.

## Errors and exit codes

Errors are one JSON line on stderr: `{"error","message","candidates"?}`.

| Code | Meaning |
| --- | --- |
| 0 | ok |
| 1 | generic error |
| 2 | usage error |
| 3 | connection not found: check `dbear ls` |
| 4 | ambiguous: show `candidates` to the user and ask; don't guess |
| 5 | connection/auth failure: report it, don't retry with credentials |
| 6 | refused (e.g. write statement without `--write`, missing `--yes`): don't work around it, ask the user |

## Config shape (for reasoning only, don't read the real file)

`{"connections":[{"name","type":"mysql|postgresql|sqlite","host","port","database","username","password"}]}`
