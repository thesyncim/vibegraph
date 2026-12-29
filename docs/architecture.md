# Architecture

`vibegraph` implements the `VGRAPH01` bidirectional sealed graph format, zero-allocation traversal and analytics kernels, and atomic copy-on-write delta overlays.

## Package Layout

| Package | Role |
| --- | --- |
| `github.com/thesyncim/vibegraph` | Sealed `VGRAPH01` v1/v2 builder & mmap reader, `DeltaBuilder`/`DeltaOverlay`, `Tombstones`, Push-PPR, PPR, PageRank, bidirectional BFS/Dijkstra, SCC/WCC, typed DFA walk, Davis signed-graph decomposition, `PageSource`, and `vibemem` off-heap work helpers. |
| `github.com/thesyncim/vibegraph/graph` | High-level domain-agnostic graph layer (`Reader`, `View`, `Analyzer`, `Handle`, `MemoryBuilder`/`MemoryReader`, `VGraphBuilder`/`VGraphReader`, `DeltaBuilder`/`DeltaOverlay`, `DistanceReader`, `TraversalShard`, `FileTraversalShard`, `DistributedTraversal`, `TraversalClient`/`ServeTraversal`, `FileWorkspace`, `PageRankWorkspace`). Excludes SQL-coupled `sqlgraph/` and `cluster_bench_test.go`. |
| `github.com/thesyncim/vibegraph/graphwalk` | Standard-library-only bounded sparse BFS `Frontier`, indexed Dijkstra/unit-cost `Search` with pointer-free slabs and dirty-list resets, `Projection` layout descriptor, and SIMD-accelerated `Contains` / `SkipWeights` packed adjacency kernels (`GOEXPERIMENT=simd` AVX2/NEON with scalar fallback). |
| `github.com/thesyncim/vibegraph/internal/idxutil` | Leaf-clean open-addressing `IDMap`/`FlatMap`/`TermMap` helpers and `Mix32`/`Mix64`/`SplitMix64` mixers (standard library `math/bits` only). |

External dependencies:

- `github.com/thesyncim/vibekit/crc32c` (`v0.2.0`) — shared Castagnoli CRC-32C table.
- `github.com/thesyncim/vibekit/flatmap` (`v0.2.0`) — pointer-free open-addressing maps and sets backing delta and scratch tables.
- `github.com/thesyncim/vibemem` (`v0.1.2`) — off-heap allocator (`Allocator`, `Lease`) with RSS reclamation and `-tags memguard` guard-page protection.
- `github.com/pierrec/lz4/v4` (`v4.1.28`) — pure-Go LZ4 block compression/decompression for `graph`'s `BFS1` scan frames (`compressedIDs` flag).
- `github.com/cespare/xxhash/v2` (`v2.3.0`) — XXH64 section checksums.
- `golang.org/x/sys` (`v0.47.0`) — `unix.Mmap`/`Munmap`/`Madvise` and `windows.CreateFileMapping`/`MapViewOfFile`.

## VGRAPH01 Binary Format

Sealed images are immutable, deterministic, 64 KB-aligned (`FileAlign = 65536`) files with 128-byte intra-region array alignment (`ArrayAlign = 128`, matching Apple Silicon cache lines and natural alignment on 32-bit and 64-bit targets).

### Headers

- **`FileHeader` (768 bytes at offset `0`)**: stores `Magic` (`"VGRAPH01"`), `Version` (`FormatVersion = 1` or `FormatVersion2 = 2`), `HeaderFlags` (`HeaderFlagEdgePayloads`), `Generation`, `HashSeed`, `FileSize`, random/sequential region bounds, node/edge/span/hyper/hash/doc-span counts, `NormalizerHash`, `BaseContentSHA256`, 18 fixed `SectionDesc` entries, and `HeaderCRC32C`.
- **`PayloadHeader` (512 bytes at offset `768`, `FormatVersion2` only)**: stores `PayloadEdgeCount`, `Widths[256]` (fixed payload width `0..64` bytes per `EdgeType`), 5 `SectionDesc` entries (`PayloadSecOutRank`, `PayloadSecInRank`, `PayloadSecOffsets`, `PayloadSecInMap`, `PayloadSecBlob`), and `PayloadHeaderCRC32C`.

### Section Layout & Checksumming

Every `SectionDesc` (32 bytes) records `Offset`, `Length`, `XXH64`, `CRC32C` (computed with `vibekit/crc32c.Table`), and `Flags`.

- **Random-access region (`MADV_RANDOM`)**:
  - `SecHashTable` (`HashSlot`, 16 B) — open-addressing `KeyHash -> NodeID` index (`KeyHash == 0` empty sentinel)
  - `SecKinds` (`uint16`), `SecScopeMasks` (`uint32`), `SecFromDays` (`int32`), `SecToDays` (`int32`), `SecFlags` (`uint32`), `SecKeyHashes` (`uint64`) — SoA hot node columns
  - `SecTreeLinks` (`TreeLink`, 16 B) — pre-order hierarchy bounds (`ancestor <= desc && desc <= tree[ancestor].SubtreeEnd`)
- **Sequential-access region (`MADV_SEQUENTIAL`)**:
  - `SecOutOffsets` / `SecInOffsets` (`uint64`) and `SecOutEdges` / `SecInEdges` (`CSREdge`, 16 B) — mirrored outgoing and incoming CSR arrays; incoming adjacency is emitted in canonical `(src ASC, outEdgeIdx ASC)` order
  - `SecSpans` (`ProvenanceSpan`, 16 B), `SecHyperOffsets` / `SecHyperTuples` (`HyperTuple`, 24 B)
  - `SecDocSpans` (explicit document-ordinal table; implicit expansion capped at `MaxImplicitDocSpanCount = 1<<20`)
  - `SecColdOffsets` / `SecColdBlob` — cold variable-length node payloads
  - In `FormatVersion2`, the 5 payload sections store zero-duplicate canonical fixed-width edge payloads mapped from both outgoing and incoming ordinals.

Full-image integrity can be verified on demand via `Reader.VerifyFullSHA256` or cached once via `Reader.EnsureFullSHA256Verified`.

### Safety Around `mmap`

- Read-only mappings slice to exact 3-index capacity (`data[:n:n]`) so `append` can never write into `PROT_READ` memory.
- On Unix and Windows, `mmap` reads run inside address-scoped `debug.SetPanicOnFault` guards (`withFaultGuard`) converting truncated-file `SIGBUS` faults into `ErrFault`.
- For file-backed opens with more than `maxHeapCursorNodes` (`1<<20`) nodes, `checkMappedMirrors` maps the incoming CSR mirror-validation cursor into a temporary unlinked file via `MapGraphWork` rather than allocating 8 bytes/node on the Go heap.

## Copy-on-Write Delta Slabs

`DeltaBuilder` stages mutations against a sealed `*Reader` (or derives from an existing `*DeltaOverlay` via `DeriveBuilder`) without rewriting the base image:

- **Base verification**: `NewDeltaBuilderWithExpectedBase` and `DeltaOverlay.ValidateBase` enforce matching `BaseContentSHA256`.
- **Flat delta storage**: added nodes, edges, payloads, spans, hyper-tuples, doc spans, and cold records are flattened into pointer-free `vibekit/flatmap` tables and contiguous slices (`u32RangeMap` + flat data slab).
- **Chunked COW `Tombstones`**: tracks deleted base CSR edge ordinals in 4096-bit chunks (64 `uint64` words = 512 B). Derived sets share unchanged chunk pointers and copy only the first chunk touched by a mutation, keyed by monotonic atomic owner IDs (`nextTombstoneOwner`). Published overlays probe `Has` concurrently without locks and with zero allocations.

## Algorithms

All analytics accept reusable scratch structs and destination slices, run identically on `Reader`, `DeltaOverlay`, and (for Push-PPR, typed walks, and signed components) `PageSource`.

- **Deterministic Fixed-Point Push-PPR (`PushPPRInto`)**: Q30 (`PPRScale = 1<<30`) FIFO Forward-Push in `O(1/(alpha*epsilon))` time and space independent of `N`. Uses compact 16-byte open-addressing slots (4 per 64-byte cache line), closed-form dangling absorption, optional `TypeWeights[256]`, sealed `HubVectorTable` / `HubLookupFunc` substitution, `MaxHubDegree` capping, and seed first-push protection. Exact conservation holds: `MassP + MassR + Lost == PPRScale`. Ties break deterministically by `(Score DESC, Node ASC)`.
- **Global / Iterative PPR (`PPRInto`) & PageRank (`AccumulatePageRank`)**: dense iterative PageRank step supporting optional context cancellation and delta overlays without allocating.
- **Bidirectional Shortest Path (`ShortestPathInto`)**: level-synchronous bidirectional BFS when `weightFn == nil`; binary-heap bidirectional Dijkstra over `(weight, hops)` with `top(F)+top(B) >= best` termination otherwise. Deterministic tie-break selects fewest hops and lexicographically smallest reverse path.
- **Typed BFS & Subtree Intersection**: `TraverseTypedInto` / `TraversePinnedInto` and `SubtreeUnionIntersectInto` combine `O(1)` pre-order `TreeLink` range containment with sorted edge filtering.
- **Connected Components**: `StronglyConnectedComponentsInto` (Tarjan) and `WeaklyConnectedComponentsInto` with inline `EdgeFilter` matching.
- **Bounded Typed DFA Walk (`TypedWalkInto`)**: up to `MaxWalkStates = 16` states with `WalkLimits` budgets (`DefaultWalkMaxVisits = 4096`, `DefaultWalkMaxFanoutPerState = 256`) and explicit truncation bitmasks.
- **Davis Signed-Graph Clusterability (`SignedComponentsInto`)**: decomposes positive `(+)` connected clusters and classifies negative `(-)` edges as inter-cluster conflicts or intra-cluster internal contradictions.

## Memory Lifecycle & `vibemem`

- **OS virtual-memory telemetry (`mem.go`)**: `mmap_unix.go`, `mmap_windows.go`, `workspace_unix.go`, and `graph/shard_file_unix.go` record live/peak/cumulative mapped bytes through lock-free atomic counters via `RecordMapAlloc`/`RecordMapFree` and expose snapshots through `CurrentMappedMemStats() MappedMemStats`.
- **Off-heap work buffers (`vibemem v0.1.2`)**: `NewOffHeapAllocator(opts ...vibemem.Option)` and `AcquireWorkBuffer(alloc *vibemem.Allocator, size int)` expose `vibemem.Allocator` and value-type `vibemem.Lease` for off-heap working buffers with RSS reclamation and optional `-tags memguard` guard-page protection.

## `graph` Subpackage & `unsafe` Scope

`github.com/thesyncim/vibegraph/graph` layers domain-agnostic graph interfaces, in-memory/sealed/delta adapters, range-sharded traversal (`TraversalShard`, `FileTraversalShard`), a lockstep `BFS1` stream protocol (`TraversalClient`, `ServeTraversal` with optional LZ4-compressed scan frames via `github.com/pierrec/lz4/v4`), and disk-backed analysis workspaces (`FileWorkspace`, `PageRankWorkspace`) directly over root `vibegraph`.

- `graph/targets_arm64.go` uses `unsafe.Pointer` solely to load 16-byte `vgraph.CSREdge` values and store gathered `NodeID` targets through `simd/archsimd` (`GOEXPERIMENT=simd` on `arm64`).
- `graph/workspace.go` uses `unsafe.Slice` solely to project aligned pointer-free typed slices (`NodeID`, `uint32`, `uint64`, `float64`) onto mapped scratch buffers returned by `vgraph.MapGraphWork`, plus `unsafe.Sizeof(vgraph.CSREdge{})`.

## `graphprobe` Subpackage

`github.com/thesyncim/vibegraph/graphprobe` extracts the storage-independent live-graph probe framing (`Probe`, `Page`, `DecodePage`, `AdjacencyFence`) from `vibedb/internal/graphprobe`. It uses only the Go standard library and `github.com/thesyncim/vibegraph/graphwalk`, with zero CGO and zero `unsafe`. Decoded `Page.IDs` and `Page.Next` slices are 3-index capped views over the caller's buffer (`cap == len`), and `Finish` encodes the 4-byte little-endian `(Skip << 16) | len(Next)` trailer in place when backing capacity permits.

## Concurrency Contract

- `Reader` and `DeltaOverlay` use lock-free atomic `pinState` reference counting (`Pin`, `Unpin`, `Close`). `Close` sets `readerClosingFlag` immediately so new `Pin` calls fail closed; OS mappings and `onClose` callbacks are released only when the last active pin exits.
- Builders (`Builder`, `DeltaBuilder`) and scratch structs (`*Scratch`) are **not** safe for concurrent mutation; keep one instance per goroutine or pool them safely across sequential calls.
- Immutable sealed `Reader` and published `DeltaOverlay` instances are safe for arbitrary concurrent reads when properly pinned.
- `HubVectorTable` is immutable after `NewHubVectorTable` and safe for concurrent reads.
- `Tombstones` supports concurrent lock-free reads once published inside a `DeltaOverlay`.
