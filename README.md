# db-monitor

Database monitoring tool. This first iteration provides the `db-health`
command, which checks the health of a MySQL database connection.

## Build

```sh
go build ./cmd/db-health
```

## Usage

```sh
db-health [config-path]
```

`config-path` defaults to `config.json` in the current directory.

### Config file

JSON file with the following fields:

| Field      | Required | Description                          |
|------------|----------|--------------------------------------|
| `host`     | yes      | MySQL host                           |
| `port`     | yes      | MySQL port                           |
| `user`     | yes      | MySQL user                           |
| `password` | yes      | MySQL password (may be empty)        |
| `database` | yes      | Database name                        |
| `timeout`  | no       | Connection timeout in seconds (default 5) |

Example (`config.example.json`):

```json
{
  "host": "127.0.0.1",
  "port": 3306,
  "user": "root",
  "password": "secret",
  "database": "mydb",
  "timeout": 5
}
```

### Output

- Connection succeeds: prints `OK <latency>ms` to stdout, exits `0`.
- Connection fails (bad credentials, unreachable host, timeout, missing or
  malformed config): prints an error to stderr, exits non-zero.

## Test

```sh
go test ./...
```
