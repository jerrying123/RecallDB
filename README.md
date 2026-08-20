# godb

A pure-Go, embedded, in-process OLAP query engine — built from scratch as a learning project.

The goal is something in the spirit of a tiny [DuckDB](https://duckdb.org/) or [ClickHouse](https://clickhouse.com/): analytical queries over columnar data, but implemented entirely in Go with no CGO and no external dependencies in the core engine. This is **not** intended as a production database; correctness and clarity come first, with performance intuition built along the way.

## Why this project?

Existing analytical options in the Go ecosystem often require CGO (DuckDB bindings) or a networked server (ClickHouse). There is no mature embeddable pure-Go analytical engine today. **godb** is an excuse to learn how one might be built — and to learn Go at the same time.

## Learning goals

- **Go:** modules and package layout, structs and slices, interfaces, generics, testing (`go test`, table-driven tests, `-race`), error handling, and stdlib pieces like `encoding/csv` and `encoding/binary`.
- **Databases:** relational schemas, row vs column storage, query plans, iterator-style execution, parsing, persistence, and parallel aggregation — from the inside out, not by reading a driver API.

## Current status

**Phase 0** — minimal single-table engine (in progress)

Queries are expressed as Go structs and method calls, not SQL text yet. So far:

| Package | Status |
|---------|--------|
| [`engine/table`](engine/table/) | In-memory tables with schema, typed columns (`int`, `string`, `float64`), row storage, and atomic batch insert with validation |
| [`engine/query`](engine/query/) | Query plan types (`Filter`, `Aggregate`, projection fields); `Execute()` not yet implemented |

See [Roadmap](#roadmap) below for what comes next.

## Project layout

```
godb/
├── engine/          # Go module (module path: engine)
│   ├── table/       # Table schema, rows, insert
│   └── query/       # Query plan and execution (WIP)
└── .cursor/rules/   # Mentor/pair-programming rules for AI-assisted learning
```

## Getting started

Requires Go 1.26+ (see [`engine/go.mod`](engine/go.mod)).

```bash
cd engine
go test ./...
```

Run tests for a single package:

```bash
go test -v ./table
go build ./query
```

## Roadmap

Built in order — each phase should be solid before moving on.

| Phase | Focus |
|-------|--------|
| **0** | Single in-memory table; SELECT, WHERE, GROUP BY, aggregates via Go API (no SQL parser) |
| **1** | Columnar storage (struct-of-arrays), null bitmaps, CSV load |
| **2** | Volcano/iterator operators (`Scan`, `Filter`, `Project`, `Aggregate`); row-at-a-time, then vectorized batches |
| **3** | Hand-written recursive-descent SQL parser for the Phase 0 subset; AST → operator tree |
| **4** | On-disk columnar format + write-ahead log |
| **5** | Parallel scans and aggregation; everything tested under `-race` |

## Design constraints

- **Pure Go** — no CGO in the core engine
- **Embedded** — in-process, single static binary (eventually)
- **No external dependencies** for the core engine
- **Learning first** — readable code over premature optimization

## License

TBD — add a license before publishing if you plan to open-source this repo.
