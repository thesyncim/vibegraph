# Documentation Index

Technical documentation for `github.com/thesyncim/vibegraph`:

- [architecture.md](architecture.md) — `VGRAPH01` v1/v2 binary layout, 64 KB region alignment and `madvise` hints, bidirectional CSR adjacency, copy-on-write delta slabs and `Tombstones`, CRC32C/XXH64/SHA-256 checksumming, Push-PPR / BFS / Dijkstra / PageRank / typed DFA walks / Davis signed-graph algorithms, high-level `graph` reader/sharding/distributed traversal layer, memory lifecycle via `vibemem`, and lock-free `Pin`/`Unpin`/`Close` concurrency contract.
- [api.md](api.md) — Complete reference of exported constants, sentinel errors, structs, interfaces, functions, and methods for `vibegraph`, `vibegraph/graph`, `vibegraph/graphwalk`, and `vibegraph/graphprobe`.
- [testing.md](testing.md) — Test suite, `-race`, `GOEXPERIMENT=simd`, `-tags memguard`, `FuzzOpenBytes`, `FuzzGraphWalkSIMD`, `FuzzDecodePage`, benchmark reproduction commands, and cross-compilation matrix.
