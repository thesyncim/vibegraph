# API Reference

Complete exported surface of `github.com/thesyncim/vibegraph` (root package `vibegraph`). `internal/idxutil` is module-internal.

## Constants

- **Format**: `Magic` (`"VGRAPH01"`), `FormatVersion` (`1`), `FormatVersion2` (`2`), `HeaderFlagEdgePayloads`, `MaxEdgePayloadWidth` (`64`), `FileAlign` (`65536`), `ArrayAlign` (`128`), `HeaderSize` (`768`), `PayloadHeaderSize` (`512`), `SectionCount` (`18`), `PayloadSectionCount` (`5`).
- **Sentinels & limits**: `InvalidNodeID`, `InvalidSpanID`, `UnknownDay`, `MinFiniteDay`, `MaxFiniteDay`, `MaxImplicitDocSpanCount` (`1<<20`), `DefaultHashSeed`, `MaxKeyedNodes` (`1<<29`).
- **Base section indices**: `SecHashTable`, `SecKinds`, `SecScopeMasks`, `SecFromDays`, `SecToDays`, `SecFlags`, `SecKeyHashes`, `SecTreeLinks`, `SecOutOffsets`, `SecOutEdges`, `SecInOffsets`, `SecInEdges`, `SecSpans`, `SecHyperOffsets`, `SecHyperTuples`, `SecDocSpans`, `SecColdOffsets`, `SecColdBlob`.
- **Payload section indices (`FormatVersion2`)**: `PayloadSecOutRank`, `PayloadSecInRank`, `PayloadSecOffsets`, `PayloadSecInMap`, `PayloadSecBlob`.
- **Traversal & PPR**: `DirOut`, `DirIn`, `DirBoth`, `PPRScale` (`1<<30`), `DefaultPPRAlpha`, `DefaultPPREpsilon`, `DefaultPPRMaxPushes`.
- **Typed walk**: `MaxWalkStates` (`16`), `DefaultWalkMaxVisits` (`4096`), `DefaultWalkMaxFanoutPerState` (`256`), `WalkTruncatedNone`, `WalkTruncatedMaxVisits`, `WalkTruncatedMaxFanout`, `WalkTruncatedMaxHits`.
- **Doc span sources**: `DocSpanSourceImplicit`, `DocSpanSourceBaseTable`, `DocSpanSourceOverlayTable`.

## Sentinel Errors

- `ErrBadMagic`, `ErrUnsupportedVersion`, `ErrCorrupt`, `ErrChecksumMismatch`, `ErrTooLarge`, `ErrBadAlignment`, `ErrFault`, `ErrClosed`
- `ErrInvalidNodeID`, `ErrInvalidSpanID`, `ErrInvalidTree`, `ErrDuplicateKeyHash`, `ErrAlreadySealed`
- `ErrBaseMismatch`, `ErrInvalidEdgeOrdinal`, `ErrInvalidDFA`, `ErrInvalidSignedMasks`, `ErrScratchTooSmall`, `ErrInvalidPayloadWidth`

## Package-Level Functions

- `OpenBytes(data []byte) (*Reader, error)` — opens an immutable in-memory `VGRAPH01` image.
- `OpenFile(path string) (*Reader, error)` — mmaps (Unix/Windows) or reads (other platforms) a sealed `VGRAPH01` file.
- `HashKey(seed uint64, key []byte) uint64` — deterministic non-zero key hash for node lookup.
- `ValidateTreeLinks(nodeCount uint32, treeAt func(uint32) TreeLink, docSpanTotal uint64) error` — zero-allocation pre-order hierarchy validator.
- `TraversePinnedInto[T ~uint32](base *Reader, delta *DeltaOverlay, seeds []uint32, maxHops int, dir Direction, ...) []T`
- `MapGraphWork(dir string, size int) ([]byte, func() error, error)` — provisions an unlinked temporary mmap workspace (`errors.ErrUnsupported` on non-Unix stubs).
- `CurrentMappedMemStats() MappedMemStats` — lock-free snapshot of live/peak/cumulative mapped bytes.
- `RecordMapAlloc(size uint64)` / `RecordMapFree(size uint64)` — lock-free virtual-memory mapping accounting hooks used by root `vibegraph` and `vibegraph/graph`.
- `NewOffHeapAllocator(opts ...vibemem.Option) *vibemem.Allocator` — creates a `vibemem` off-heap allocator.
- `AcquireWorkBuffer(alloc *vibemem.Allocator, size int) (vibemem.Lease, error)` — acquires an off-heap working buffer lease (`ErrClosed` if `alloc == nil`).

## Builder

- `NewBuilder(generation uint64) *Builder`
- `SetHashSeed(seed uint64) error`, `SetNormalizerHash(h [32]byte) error`, `SetEdgePayloadWidth(edgeType, width uint8) error`
- `AddNode(meta NodeMeta) (uint32, error)`, `AddEdge(src uint32, e CSREdge) error`, `AddEdgeWithPayload(src uint32, e CSREdge, payload []byte) error`
- `AddSpan(sp ProvenanceSpan) (uint32, error)`, `AddHyper(h HyperTuple) error`, `SetDocSpans(docOrds []uint32) error`, `SetColdRecord(id uint32, payload []byte) error`
- `SealBytes() ([]byte, error)`, `SealToFile(path string) ([32]byte, error)`

## Reader

- **Lifecycle & pinning**: `Pin() bool`, `RetainPinned() bool`, `Unpin()`, `Close() error`, `Closed() bool`
- **Metadata & integrity**: `Header() FileHeader`, `Generation() uint64`, `HashSeed() uint64`, `NormalizerHash() [32]byte`, `BaseContentSHA256() [32]byte`, `NodeCount() uint32`, `EdgeCount() uint64`, `SpanCount() uint32`, `HyperCount() uint32`, `HasDocSpanTable() bool`, `HasEdgeType(uint8) bool`, `PayloadWidth(uint8) uint8`, `VerifyFullSHA256() error`, `EnsureFullSHA256Verified() error`
- **Node & hierarchy access**: `LookupByHash(uint64) (uint32, bool)`, `NodeMeta(uint32) (NodeMeta, bool)`, `NodeKind(uint32) (uint16, bool)`, `NodeTreeLink(uint32) (TreeLink, bool)`, `NodeTreeLinkUnpinned(uint32) (TreeLink, bool)`, `SubtreeContains(ancestor, node uint32) bool`, `DocOrdsInto(uint32, []uint32) []uint32`, `DocSpansInto(uint32, []DocSpanRange) []DocSpanRange`, `ColdRecord(uint32) ([]byte, bool)`, `ColdRecordInto(uint32, []byte) ([]byte, bool)`, `RawColdRecord(uint32) ([]byte, bool)`
- **Edges, payloads, spans, hypers**: `OutEdgeRange`, `OutEdgeRangeUnpinned`, `InEdgeRange`, `InEdgeRangeUnpinned`, `OutEdgesInto`, `InEdgesInto`, `RawOutEdges`, `RawInEdges`, `OutEdgePayloadCopy`, `InEdgePayloadCopy`, `RawOutEdgePayload`, `RawInEdgePayload`, `ForEachOutWithPayload`, `ForEachInWithPayload`, `Span`, `HyperByContextInto`, `RawHypers`
- **Algorithms**: `AccumulatePageRank`, `PPRInto`, `PushPPRInto`, `ShortestPathInto`, `TraverseTypedInto`, `SubtreeUnionIntersectInto`, `StronglyConnectedComponentsInto`, `WeaklyConnectedComponentsInto`, `TypedWalkInto`, `SignedComponentsInto`

## DeltaBuilder & DeltaOverlay

- `NewDeltaBuilder(base *Reader, generation uint64) (*DeltaBuilder, error)`
- `NewDeltaBuilderWithExpectedBase(base *Reader, expectedBaseSHA256 [32]byte, generation uint64) (*DeltaBuilder, error)`
- `(parent *DeltaOverlay) DeriveBuilder(generation uint64) (*DeltaBuilder, error)`
- `DeltaBuilder`: `AddNode`, `AmendNode`, `SetAddedNodeBaseAncestor`, `SetEdgePayloadWidth`, `AddEdge`, `AddEdgeWithPayload`, `UpsertEdgeWithPayload`, `RemoveAddedEdgeMatching`, `TombstoneBaseEdge`, `TombstoneBaseEdgeMatching`, `AddSpan`, `AddHyper`, `AppendDocOrds`, `AppendDocSpan`, `SetColdRecord`, `SetOnClose`, `Build() (*DeltaOverlay, error)`, `Discard()`
- `DeltaOverlay`:
  - Lifecycle & base: `Pin`, `Unpin`, `Close`, `Closed`, `Base`, `Generation`, `BaseContentSHA256`, `ValidateBase`
  - Counts & delta inspection: `NodeCount`, `EdgeCount`, `SpanCount`, `NodeHasDelta`, `AddedNodeParent`, `AddedNodeBaseAncestor`, `AddedOutEdges`, `AddedInEdges`, `AddedOutEdgePayloads`, `AddedInEdgePayloads`, `AddedHypers`, `ExtraDocSpans`, `OutTombstoneCount`, `InTombstoneCount`, `OutTombstoned`, `InTombstoned`
  - Read accessors: `LookupByHash`, `NodeMeta`, `NodeTreeLink`, `NodeTreeLinkUnpinned`, `SubtreeContains`, `DocOrdsInto`, `DocSpansInto`, `ColdRecord`, `ColdRecordInto`, `RawColdRecord`, `PayloadWidth`, `OutEdgesInto`, `InEdgesInto`, `OutEdgePayloadCopy`, `InEdgePayloadCopy`, `RawOutEdgePayload`, `RawInEdgePayload`, `ForEachOutWithPayload`, `ForEachInWithPayload`, `Span`, `HyperByContextInto`
  - Algorithms: `PPRInto`, `PushPPRInto`, `ShortestPathInto`, `TraverseTypedInto`, `SubtreeUnionIntersectInto`, `StronglyConnectedComponentsInto`, `WeaklyConnectedComponentsInto`, `TypedWalkInto`, `SignedComponentsInto`

## Key Data Types

- `FileHeader`, `PayloadHeader`, `SectionDesc`, `HashSlot`
- `NodeMeta`, `TreeLink`, `DocSpanRange`, `DocSpanSource`, `CSREdge`, `ProvenanceSpan`, `HyperTuple`
- `Direction`, `EdgeTypeMask` (`AllEdgeTypesMask`, `EdgeTypeMaskOf`), `EdgeFilter` (`IsZero`, `Matches`), `HyperFilter`, `SpanFilter`
- `PPRConfig`, `PushPPRConfig`, `PPRScore`, `PPRStats`, `HubVectorEntry`, `HubVectorInput`, `HubLookupFunc`, `HubVectorTable` (`NewHubVectorTable`, `Lookup`)
- `WalkDFA`, `WalkTransition`, `WalkLimits`, `WalkHit`
- `SignedNode`, `SignedComponent`, `SignedNegativeEdge`, `SignedResult`
- `MappedMemStats`
- `Tombstones` (`Count`, `Derive`, `Has`, `Set`)
- `PageSource` (`NodeCount`, `Page`, `Span`)

## Reusable Scratch Types

- `PushPPRScratch`: `Prepare`, `LastStats`, `ResetStats`, `PagedPushPPR`
- `PPRScratch`: `Prepare`, `LastStats`, `ResetStats`
- `TraverseScratch`: `Prepare`
- `ShortestPathScratch`: `Prepare`
- `IntersectScratch`: `Prepare`
- `ComponentScratch`: `Prepare`
- `WalkScratch`: `Prepare`, `LastTruncated`, `LastVisits`, `ResetStats`, `PagedWalk`
- `SignedScratch`: `Prepare`, `PrepareWithEdgeCap`, `Grow`, `Capacity`, `EdgeCapacity`, `PagedSigned`

---

## Subpackage `github.com/thesyncim/vibegraph/graph`

Promoted in `v0.2.0` (package name `graph`). Excludes SQL-coupled `sqlgraph/` and `cluster_bench_test.go`.

### Core Interfaces & Handles

- `Reader`, `View`, `Analyzer` (`AnalyzerOf(v View) (Analyzer, bool)`), `EmptyReader`, `Handle` (`NewHandle(r Reader, onClose ...func() error) *Handle`)
- `TraversalSource`, `NeighborSource`, `Expander`

### Builders, Readers & Delta Overlays

- `MemoryBuilder` (`NewMemoryBuilder`), `MemoryReader`
- `VGraphBuilder` (`NewVGraphBuilder`), `VGraphReader` (`OpenVGraph`, `OpenVGraphBytes`)
- `DeltaBuilder` (`NewDeltaBuilder`, `NewDeltaBuilderWithExpectedBase`, `DeriveDeltaBuilder`), `DeltaOverlay`
- `DistanceReader` (`NewDistanceReader`)
- `HashKey(seed uint64, key []byte) uint64`

### Sharding, Streaming & Workspaces

- `TraversalRange`, `TraversalRoute`, `Expansion`, `ExpansionPage`, `ReadOperation` (`ReadBulkEdges`)
- `TraversalShard` (`NewTraversalShard`, `NewReaderTraversalShard`, `NewViewTraversalShard`)
- `FileTraversalShard` (`NewFileTraversalShard`, `NewFileShardFromNeighbors`) — unlinked disk-backed immutable shard mapped via `vgraph.RecordMapAlloc`/`RecordMapFree`
- `DistributedTraversal` (`NewDistributedTraversal`)
- `TraversalClient` (`NewTraversalClient`) and `(*TraversalShard).ServeTraversal` / `(*FileTraversalShard).ServeTraversal` (`BFS1` lockstep stream protocol with optional LZ4 block-compressed scan frames)
- `FileWorkspace` (`NewFileWorkspace`), `PageRankWorkspace` (`NewPageRankWorkspace`)

### Configuration, Results & Scratch Types

- Sentinels: `ErrInvalidNodeID`, `ErrInvalidDFA`, `ErrInvalidPayloadWidth`, `ErrTraversalRange`, `ErrExpansion`, `ErrAnalysisCapacity`, `ErrMissingView`, `ErrPageRankConfig`
- Types & helpers: `NodeID` (`InvalidNodeID`), `SpanID` (`InvalidSpanID`), `Day` (`UnknownDay`), `NodeKind`, `NodeMeta`, `TreeLink`, `DocSpanRange`, `DocSpanSource`, `Edge`, `EdgeType`, `EdgeTypeMask` (`AllEdgeTypesMask`, `EdgeTypeMaskOf`), `EdgeFilter`, `Span`, `SpanFilter`, `HyperTuple`, `HyperFilter`, `Direction` (`DirOut`, `DirIn`, `DirBoth`)
- Analytics types: `PPRConfig`, `PushPPRConfig`, `PPRScore`, `PPRStats`, `HubVectorEntry`, `HubVectorInput`, `HubLookupFunc`, `HubVectorTable` (`NewHubVectorTable`), `PageRankConfig`, `PageRankScore` (`TopPageRankInto`), `PageRankStats`, `WalkDFA`, `WalkTransition`, `WalkLimits`, `WalkHit`, `SignedNode`, `SignedComponent`, `SignedNegativeEdge`, `SignedResult`
- Scratch types: `AnalysisScratch`, `DistributedScratch`, `ReadScratch`, `PushPPRScratch`, `PPRScratch`, `TraverseScratch`, `ShortestPathScratch`, `IntersectScratch`, `ComponentScratch`, `WalkScratch`, `SignedScratch`

---

## Subpackage `github.com/thesyncim/vibegraph/graphwalk`

Added in `v0.3.0` (package name `graphwalk`). Pure Go, zero external dependencies (stdlib only), zero `unsafe`, optional `GOEXPERIMENT=simd` AVX2/NEON acceleration for packed adjacency kernels.

- **Constants**: `Batch` (`64`)
- **Sentinel errors**: `ErrLimit`, `ErrPage`, `ErrCostOverflow`
- **Functions**:
  - `Contains(ids []byte, target uint32) bool` — checks a little-endian packed `uint32` batch for `target`.
  - `SkipWeights(data []byte, bound int64, stride int) int` — counts whole `stride`-byte blocks whose leading 8 little-endian signed `int64` weights are strictly greater than `bound`.
- **Types**:
  - `Route` (`Src`, `Dst`, `Edges`, `Weight`, `Filter`, `Value`)
  - `Projection` (`Blocks`, `Weight`, `Filter`, `Edge`, `Predicate`, `Value`; method `Width() int`)
  - `Source` interface (`Endpoints(context.Context, uint32, uint32) (bool, error)`, `ExpandRoute(context.Context, uint32) error`)
  - `Frontier` (`Queue []uint32`, `Limit int64`, `Charge func(int64) error`):
    - `Bytes() int64`, `Trim()`, `Reset()`, `Enqueue(id uint32) error`
    - `Finish()`, `Relax(id uint32, weight uint64) error`, `RelaxEdge(id uint32, weight uint64, edge int64) error`, `RelaxPage(data []byte, weighted bool) (bool, error)`, `RouteEdge(i int) int64`, `Search(ctx context.Context, s Source, q Route) ([]uint32, int64, bool, error)`

---

## Subpackage `github.com/thesyncim/vibegraph/graphprobe`

Added in `v0.4.0` (package name `graphprobe`). Storage-independent, zero-CGO, zero-`unsafe` request descriptor, trailer-framed continuation page codec, and adjacency-index incarnation fence built solely on the Go standard library and `github.com/thesyncim/vibegraph/graphwalk`.

- **Constants**: `MaxKeyBytes` (`256`)
- **Sentinel errors**: `ErrPage` (aliases `graphwalk.ErrPage`)
- **Functions**:
  - `DecodePage(data []byte) (Page, error)` — decodes a trailer-framed page into 3-index capped slices aliasing `data`, rejecting malformed framing, oversized resume keys, and invalid skip counts with `ErrPage`.
  - `AdjacencyFence(indexID, incarnation uint64) uint64` — mixes `(indexID, incarnation)` into a deterministic, never-zero fence value identifying one incarnation of a source-partitioned adjacency index.
- **Types**:
  - `Probe` (embeds `graphwalk.Projection`; fields `SchemaHash uint64`, `Relation, Source, Target uint16`, `IDs, Start []byte`):
    - `Present() bool`, `Valid() bool`
  - `Page` (`IDs, Next []byte`, `Skip uint16`):
    - `Finish() []byte`
