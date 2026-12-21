# Cosmos DB

[![version](https://img.shields.io/github/tag/cosmos/cosmos-db.svg)](https://github.com/cosmos/cosmos-db/releases/latest)
[![license](https://img.shields.io/github/license/cosmos/cosmos-db.svg)](https://github.com/cosmos/cosmos-db/blob/master/LICENSE)
[![API Reference](https://camo.githubusercontent.com/915b7be44ada53c290eb157634330494ebe3e30a/68747470733a2f2f676f646f632e6f72672f6769746875622e636f6d2f676f6c616e672f6764646f3f7374617475732e737667)](https://pkg.go.dev/github.com/cosmos/cosmos-db)
[![codecov](https://codecov.io/gh/cosmos/cosmos-db/branch/master/graph/badge.svg)](https://codecov.io/gh/cosmos/cosmos-db)
![Lint](https://github.com/cosmos/cosmos-db/workflows/Lint/badge.svg?branch=master)
![Test](https://github.com/cosmos/cosmos-db/workflows/Test/badge.svg?branch=master)
[![Discord chat](https://img.shields.io/discord/669268347736686612.svg)](https://discord.gg/cosmosnetwork)

## Celestia fork

This is the [Celestia](https://celestia.org) fork of [cosmos/cosmos-db](https://github.com/cosmos/cosmos-db). [celestia-app](https://github.com/celestiaorg/celestia-app) uses it through a `replace` directive in its `go.mod`. The Celestia protocol team maintains it (see [CODEOWNERS](.github/CODEOWNERS)).

### How it differs from upstream

- **Configurable Pebble block cache** (release `v1.1.3-celestia.1`, branch `release/v1.1.x`). Set the `pebble.cache_size` option (`PebbleCacheSizeKey`) to the block cache size in bytes. If you do not set it, or set it to zero or less, Pebble uses its default of 8 MiB. All other code is the same as upstream `v1.1.3`.
- **CI only on `main`**. `main` has no code changes from upstream `main`. It adds a workflow that requests reviewers on new PRs, runs CI on merge queue events, pushes the build-test image to this repository's registry, runs CodeQL in that image, and pins GitHub Actions to commit SHAs.

The Go module path is still `github.com/cosmos/cosmos-db`, so consumers must use a `replace` directive:

```go
replace github.com/cosmos/cosmos-db => github.com/celestiaorg/cosmos-db v1.1.3-celestia.1
```

### Branches

The protocol team maintains these branches:

| Branch | Purpose |
|--------|---------|
| `main` | Default branch. It follows upstream `main` and holds this fork's CI and repo settings. |
| `release/v1.1.x` | Celestia releases (`v1.1.3-celestia.N`). It starts at upstream `v1.1.3` and holds the Celestia changes. celestia-app uses releases from this branch. |

Open PRs for a Celestia release against `release/v1.1.x`. Open PRs for CI or repo settings against `main`. Other branches are not maintained.

### Releases

Celestia releases come from `release/vX.Y.x` branches that start at an upstream tag. Tag them `vX.Y.Z-celestia.N`, where `vX.Y.Z` is the upstream base version and `N` counts up from 1.

Common database interface for various database backends. Primarily meant for applications built on [Tendermint](https://github.com/tendermint/tendermint), such as the [Cosmos SDK](https://github.com/cosmos/cosmos-sdk), but can be used independently of these as well.

### Minimum Go Version

Go 1.19+

## Supported Database Backends

- **MemDB [stable]:** An in-memory database using [Google's B-tree package](https://github.com/google/btree). Has very high performance both for reads, writes, and range scans, but is not durable and will lose all data on process exit. Does not support transactions. Suitable for e.g. caches, working sets, and tests. Used for [IAVL](https://github.com/tendermint/iavl) working sets when the pruning strategy allows it.

- **[GoLevelDB](https://github.com/syndtr/goleveldb)**: a pure Go implementation of [LevelDB](https://github.com/google/leveldb) (see below). Currently the default on-disk database used in the Cosmos SDK.

- **[LevelDB](https://github.com/google/leveldb)** using [levigo Go wrapper](https://github.com/jmhodges/levigo). Uses LSM-trees for on-disk storage, which have good performance for write-heavy workloads, particularly on spinning disks, but requires periodic compaction to maintain decent read performance and reclaim disk space. Does not support transactions.

- **[RocksDB](https://github.com/cosmos/gorocksdb):** A [Go wrapper](https://github.com/cosmos/gorocksdb) around [RocksDB](https://rocksdb.org). Similarly to LevelDB (above) it uses LSM-trees for on-disk storage, but is optimized for fast storage media such as SSDs and memory. Supports atomic transactions, but not full ACID transactions.

- **[Pebble](https://github.com/cockroachdb/pebble):** a RocksDB/LevelDB inspired key-value database in Go using RocksDB file format and LSM-trees for on-disk storage. Supports snapshots.

## Meta-databases

- **PrefixDB [stable]:** A database which wraps another database and uses a static prefix for all keys. This allows multiple logical databases to be stored in a common underlying databases by using different namespaces. Used by the Cosmos SDK to give different modules their own namespaced database in a single application database.

## Tests

To test common databases, run `make test`. If all databases are available on the local machine, use `make test-all` to test them all.
