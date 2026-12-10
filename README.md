# dbear

A small CLI/TUI to keep named database connections (PostgreSQL, MySQL, SQLite), connect to them, dump them and copy one database into another.

## Features

- Interactive TUI to list, create and import connections (`.env` with Laravel `DB_*` keys or a URL)
- `connect` opens a session with your registered connection
- `dump` and `transfer` between connections (pg/mysql use Docker, sqlite uses sqlite3; schema filter is PostgreSQL only)
- Non-interactive JSON mode for scripts and coding agents

## Install

```sh
go install .   # from a checkout; installs to ~/go/bin
```

## TUI usage (humans)

```sh
dbear connections create          # form
dbear connections import env .env
dbear connections list            # picker
dbear connect                     # pick a connection and open a session
dbear dump                        # interactive: pick source, writes a file
dbear transfer                    # interactive: source -> destination (destructive on destination)
```

## Agent / JSON mode

No TUI, no prompts. Results are JSON on stdout; errors are one JSON line on stderr. Passwords are never printed.

```
dbear ls                                  [{name,type,host,port,database,username}]
dbear resolve <name>                      the one matching connection
dbear schema <conn> [--table T]           tables and columns
dbear query <conn> "<sql>" [--write] [--limit N] [--timeout SECS]
dbear dump <conn> -o FILE [-s schemas] --yes
dbear transfer <src> <dst> [-s schemas] --yes
dbear help agent                          the full contract
```

- `query` is read-only unless `--write` is given.
- `transfer` overwrites the destination; `--yes` skips confirmation, so only pass it deliberately.

Exit codes:

| Code | Meaning |
| --- | --- |
| 0 | ok |
| 1 | generic error |
| 2 | usage error |
| 3 | connection not found |
| 4 | ambiguous; the error JSON has `candidates` |
| 5 | connection/auth failure |
| 6 | refused (e.g. write without `--write`, missing `--yes`) |

## Use with coding agents

dbear embeds a skill for Claude Code-style agents (source: `skills/dbear/SKILL.md`):

```sh
dbear skill install                         # ~/.claude/skills/dbear/SKILL.md
dbear skill install --dir .claude/skills    # just for one project
dbear skill print > SKILL.md                # any other agent
```

Re-run `dbear skill install` after upgrading dbear to update it.

## Config and security

Connections live in `~/.config/dbear/config.json` (override with `--config`). It contains plaintext passwords, so dbear writes it with mode 0600 in a 0700 directory, atomically. Don't commit it or paste it into chats; the agent skill forbids agents from reading it.
