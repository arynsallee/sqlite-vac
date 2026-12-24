# sqlite-vac

SQLite files collect free pages after deletes and schema churn. This helper reads the header, shells out to `sqlite3` for an incremental vacuum, and prints page counts before and after.

## What it does

- Reads page size, page count, and freelist totals from the SQLite header.
- Runs `PRAGMA incremental_vacuum(N)` through the `sqlite3` CLI.
- Reports pages reclaimed and leaves the database usable.
- Refuses nonsensical page limits and non-SQLite files.

## Usage

```sh
go run . app.db --pages 200
```

```text
before: 1842 pages, 311 free
after:  1531 pages, reclaimed 311
```

Limit work to a single batch:

```sh
go run . app.db --pages 50
```

Preview without writing:

```sh
go run . app.db --pages 200 --dry-run
```

## Edge cases

- The database must be writable by the current user.
- `sqlite3` must be on `PATH`, or pass `--sqlite /path/to/sqlite3`.
- A busy database can return `database is locked`; stop writers and retry.
- Page counts come from SQLite, not from file size alone.

## Test

```sh
go test ./...
```

Tested with table-driven cases for header parsing and page-count output.

## License

MIT. See LICENSE.
