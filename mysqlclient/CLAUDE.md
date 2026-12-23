# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Lint (run before committing)
make locallint      # tidy, vendor, fmt, then lint
make lint           # lint only (CI equivalent)

# Tests
go test ./...                        # run all tests
go test -run TestFunctionName ./...  # run a single test

# Vendoring
go mod tidy && go mod vendor
```

The lint pipeline uses **gofumpt** for formatting and **golangci-lint** v2.1.6 with ~80 linters. Import order must be: standard library → third-party → local modules (`gitlab.matrixport.com/...`). Max line length is 150 chars.

## Architecture

This is a single Go package (`mysqlclient`) — a GORM 2.0 wrapper for MySQL used as an internal library at MatrixPort. All files are in the root package.

### Key components

**`client.go`** — Entry point. `NewMysqlDB(*DatabaseConf) *gorm.DB` builds the connection with pooling, TLS, custom logger, and optional read replicas via `gorm.io/plugin/dbresolver`. Credentials are masked in logs via `maskSensitiveInfo()`.

**`transaction.go` / `transaction_imp.go`** — `Tx` interface and `TxImp` implementation wrapping `*gorm.DB`. Provides `CreateOne`, `Count`, `Take`, `Find`, `Update`, `Lock`, and `Transaction(func(Tx) error)` — the standard way to run transactions. Use `NewTxImp(db).Transaction(func(tx Tx) error { ... })`.

**`common.go`** — `Conditioner` fluent builder for GORM queries (operators: Eq, Neq, Lt, Lte, Gt, Gte, Like, In, NotIn, Or, And). Also defines `Conditions`, `Locker`, and `Pager` interfaces.

**`util.go`** — `AutoMigrateWithPanic()` for schema migration with index creation; `RangeWithPage()` returns a channel for lazy-loading large datasets (default page size 2000); `BatchTrunkDecimalPrecision()` recursively truncates decimal fields in structs.

**`logger.go`** — `mcLogImpl` implements GORM's logger interface, integrating with `gitlab.matrixport.com/common/log` (zap). Logs slow queries above a configurable threshold.

**`replicas.go`** — `UseReplicasScope()` and `UseReplicasExpression()` route queries to read replicas. Replicas configured via `DatabaseConf.Replicas []*DatabaseUriItems`.

### Patterns

- **Error handling**: All DB errors go through `errors.V2MysqlErr()` from `gitlab.matrixport.com/base/errors`, then annotated with `errors.Annotate()`.
- **Custom GORM types**: Implement `ICustomGormField` — requires `GormDataType()`, `GormValue()`, `Scan()`, `Value()`.
- **Index definitions**: Models implement `IndexDef() []IndexDef` (discovered via reflection in `AutoMigrateWithPanic`).
- **Decimal precision**: Financial amounts use `github.com/shopspring/decimal`; use `BatchTrunkDecimalPrecision()` to normalize precision on response structs.
- **Logging**: Use `gitlab.matrixport.com/common/log`, never `fmt.Printf` or `log` stdlib.
