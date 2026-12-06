<p align="center">
  <img src="euphoriadb-logo.svg" alt="EuphoriaDB logo" width="480">
</p>

<h1 align="center">EuphoriaDB</h1>

<p align="center">
  A relational database engine built from scratch in Go, inspired by the classic SimpleDB architecture.
</p>

<p align="center">
  <a href="https://github.com/nikhilbhatia08/EuphoriaDB/actions"><img src="https://img.shields.io/badge/build-passing-brightgreen" alt="build status"></a>
  <img src="https://img.shields.io/badge/go-1.2x-00ADD8?logo=go&logoColor=white" alt="go version">
  <img src="https://img.shields.io/badge/build-passing-brightgreen" alt="status">
</p>

---

## About

EuphoriaDB is a relational database management system built from scratch in Go. Inspired by Edward Sciore's *Database Design and Implementation* and its SimpleDB architecture, it is organized in layers—from file and buffer management through transactions and records to SQL parsing and query planning.

The project is a work in progress, built as a deep dive into how databases actually work under the hood: 
 - File management, 
 - Logging, 
 - Buffering, 
 - Transactions, 
 - Record layout, 
 - Query Processing, 
 - Parsing, 
 - and Planning.

## Architecture

EuphoriaDB is organized as a stack of packages, each with a single responsibility:

| Layer | Package | Responsibility |
|---|---|---|
| Storage | `filemgr` | Manages OS files as a virtual disk of fixed-size blocks |
| Storage | `log` | Manages the write-ahead log |
| Storage | `buffer` | Manages an in-memory buffer pool that caches disk blocks |
| Transactions | `transactions` | Implements transactions at the page level (locking + logging) |
| Records | `record` | Implements fixed-length records inside pages |
| Metadata | `metadata` | Maintains metadata in the system catalog |
| Query | `query` | Implements relational algebra operators as composable scans |
| Query | `scan` | Scan interfaces used to traverse query results |
| Query | `types` | Shared value/type definitions |
| Table | `table` | Table-level abstractions over records |
| SQL | `parse` | Parses SQL statements |
| SQL | `plan` / `plan_impl` | A query planner that turns parsed SQL into a scan tree |
| Access | `driver` | Client-facing driver for connecting to the database |
| Access | `server` | Server startup and initialization |

Each layer only depends on the layers beneath it, which keeps the codebase easy to reason about and makes it a useful reference for learning how relational databases are implemented.

### Planned / in-progress

The basic engine above is intentionally simple and not optimized. The following are planned to make query processing more efficient:

- **index** — Static hash and B-tree indexes, plus parser/planner support for using them
- **materialize** — Materialize, sort, group-by, and merge-join operators
- **multibuffer** — Multi-buffer sort and product operators for better buffer utilization
- **opt** — A heuristic-based query optimizer

## Getting started

### Prerequisites

- Go 1.2x or later ([install Go](https://go.dev/doc/install))

### Clone the repository

```bash
git clone https://github.com/nikhilbhatia08/EuphoriaDB.git

cd EuphoriaDB
```

### Build

```bash
go build ./...
```

### Try an example

```bash
go run ./examples/example1
```

## Project Status

EuphoriaDB is under active development, with the core storage, transaction, record, and query layers in place. A hash index implementation is available; B-tree indexing, more efficient query operators, and a query optimizer remain in progress. Expect the API and behavior to change as development continues.

## Contributing

Contributions are welcome. Open an issue to report a bug or discuss a proposed change, and submit a pull request for fixes or features. Work on indexing, query optimization, and SQL support is especially welcome.

## License

This repository currently has no license. Contact the repository owner before using, copying, modifying, or distributing this code.

## Acknowledgements

EuphoriaDB's layered architecture draws inspiration from the SimpleDB design in Edward Sciore's *Database Design and Implementation*. The book has been a valuable guide to the project's storage, transaction, record, and query layers.
