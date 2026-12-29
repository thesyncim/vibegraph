# vibegraph

Pure-Go, zero-CGO bidirectional sealed memory-mapped graph engine (`VGRAPH01`) with copy-on-write delta overlays, deterministic fixed-point Q30 Personalized PageRank, typed DFA walks, Davis signed-graph clusterability, and zero-allocation traversals.

Built on [vibekit](https://github.com/thesyncim/vibekit) (`v0.2.0`) and [vibemem](https://github.com/thesyncim/vibemem) (`v0.1.2`), extracted from VibeDB's `internal/vgraph`, `graph/` (as `github.com/thesyncim/vibegraph/graph` in `v0.2.0`), `internal/graphwalk` (as stdlib-only `github.com/thesyncim/vibegraph/graphwalk` in `v0.3.0`), and `internal/graphprobe` (as `github.com/thesyncim/vibegraph/graphprobe` in `v0.4.0`).

## Guarantees

- **Zero CGO** (`CGO_ENABLED=0` across all platforms).
- **No dependency on `vibedb`**: minimal pure-Go module graph (`xxhash/v2`, `pierrec/lz4/v4`, `vibekit`, `vibemem`, `golang.org/x/sys`).
- **Narrow `unsafe` surface**:
  - Root package: `layout.go` (zero-copy mmap section slicing and alignment-checked casting) and `mmap_windows.go` (`MapViewOfFile` slice construction).
  - `graph` subpackage: `graph/targets_arm64.go` (ARM64 `simd/archsimd` `CSREdge.Target` gather) and `graph/workspace.go` (aligned typed slice views over mapped `FileWorkspace` / `PageRankWorkspace` scratch buffers).
  - `graphwalk` subpackage: zero `unsafe`, zero external dependencies (Go standard library only, optional `simd/archsimd` under `GOEXPERIMENT=simd`).
  - `graphprobe` subpackage: zero `unsafe`, zero external dependencies (Go standard library and `github.com/thesyncim/vibegraph/graphwalk` only).
- **0 B/op, 0 allocs/op hot paths**: reusable scratch types (`PushPPRScratch`, `PPRScratch`, `ShortestPathScratch`, `TraverseScratch`, `IntersectScratch`, `ComponentScratch`, `WalkScratch`, `SignedScratch`, `AnalysisScratch`, `DistributedScratch`, `ReadScratch`, and `graphwalk.Frontier`) execute with zero heap allocations after warmup.
- **Deterministic fixed-point Q30 math**: `PushPPRInto` preserves exact mass conservation (`MassP + MassR + Lost == PPRScale`) identically across `GOEXPERIMENT=simd`, scalar, and `386` targets.
- **Copy-on-write delta overlays**: atomic `Pin`/`Unpin`/`Close` lifetimes with chunked 4096-bit COW `Tombstones` and full SHA-256 base-image verification.
- **Go 1.27** required.

## Install

```bash
go get github.com/thesyncim/vibegraph@v0.4.0
```

## Quickstart

```go
package main

import (
	"fmt"

	"github.com/thesyncim/vibegraph"
)

func main() {
	b := vibegraph.NewBuilder(1)
	n0, _ := b.AddNode(vibegraph.NodeMeta{KeyHash: 100})
	n1, _ := b.AddNode(vibegraph.NodeMeta{KeyHash: 200})
	n2, _ := b.AddNode(vibegraph.NodeMeta{KeyHash: 300})
	n3, _ := b.AddNode(vibegraph.NodeMeta{KeyHash: 400})

	_ = b.AddEdge(n0, vibegraph.CSREdge{Target: n1, Span: vibegraph.InvalidSpanID, Type: 1})
	_ = b.AddEdge(n1, vibegraph.CSREdge{Target: n2, Span: vibegraph.InvalidSpanID, Type: 1})
	_ = b.AddEdge(n2, vibegraph.CSREdge{Target: n3, Span: vibegraph.InvalidSpanID, Type: 1})
	_ = b.AddEdge(n0, vibegraph.CSREdge{Target: n3, Span: vibegraph.InvalidSpanID, Type: 2})

	raw, err := b.SealBytes()
	if err != nil {
		panic(err)
	}
	r, err := vibegraph.OpenBytes(raw)
	if err != nil {
		panic(err)
	}
	defer func() { _ = r.Close() }()

	var sp vibegraph.ShortestPathScratch
	path, cost, ok := r.ShortestPathInto(n0, n3, vibegraph.DirOut, vibegraph.EdgeFilter{}, nil, &sp, nil)
	fmt.Printf("path=%v cost=%d ok=%v\n", path, cost, ok)

	var ppr vibegraph.PushPPRScratch
	ppr.Prepare(64)
	scores := r.PushPPRInto([]uint32{n0}, vibegraph.PushPPRConfig{TopK: 2}, &ppr, nil)
	st := ppr.LastStats()
	fmt.Printf("top=%d conserved=%v\n", scores[0].Node, st.MassP+st.MassR+st.Lost == vibegraph.PPRScale)
}
```

## Benchmarks

Measured on **Apple M4 Max** (`darwin/arm64`), **Go 1.27.0**, `GOEXPERIMENT=simd`, `-benchmem -benchtime=500ms`:

| Benchmark | Time / op | Work / op | Alloc bytes | Allocs |
| --- | ---: | ---: | ---: | ---: |
| `BenchmarkLane32E_VGraph/ShortestPath_BFS-16` | 32.75 ns | — | 0 B/op | 0 allocs/op |
| `BenchmarkLane32E_VGraph/ShortestPath_Weighted-16` | 87.23 ns | — | 0 B/op | 0 allocs/op |
| `BenchmarkLane32E_VGraph/FlatMap_u64U32_Get-16` | 115.9 ns | — | 0 B/op | 0 allocs/op |
| `BenchmarkLane32E_VGraph/TraverseTyped_Near2-16` | 221.3 ns | — | 0 B/op | 0 allocs/op |
| `BenchmarkSubtreeUnionIntersect_100k_500k-16` | 1.47 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkShortestPath_100k_500k/BFS/bidirectional-16` | 6.57 µs | 1,671 edges/op | 0 B/op | 0 allocs/op |
| `BenchmarkShortestPath_100k_500k/BFS/unidirectional-oracle-16` | 1.72 ms | 170,319 edges/op | 0 B/op | 0 allocs/op |
| `BenchmarkLane32E_VGraph/PPRInto_Top20-16` | 10.98 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkPPR_100k_500k-16` | 33.42 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkPPR_DeltaHub_100k_500k-16` | 46.93 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkShortestPath_100k_500k/Dijkstra/bidirectional-16` | 82.08 µs | 3,706 edges/op | 0 B/op | 0 allocs/op |
| `BenchmarkShortestPath_100k_500k/Dijkstra/unidirectional-oracle-16` | 10.67 ms | 256,809 edges/op | 0 B/op | 0 allocs/op |
| `BenchmarkLane32E_VGraph/AccumulatePageRank_Unfiltered-16` | 97.40 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkDeepTreeValidation-16` | 167.88 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkLane32E_VGraph/TraverseTyped_Wide6-16` | 169.80 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkLane32E_VGraph/AccumulatePageRank_Filtered-16` | 187.35 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkLane32E_VGraph/WCC_Unfiltered-16` | 287.37 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkLane32E_VGraph/SCC_Unfiltered-16` | 524.36 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkWeaklyConnectedComponents_100k_500k/all-16` | 1.76 ms | — | 0 B/op | 0 allocs/op |
| `BenchmarkWeaklyConnectedComponents_100k_500k/type=1-16` | 1.83 ms | — | 0 B/op | 0 allocs/op |
| `BenchmarkStronglyConnectedComponents_100k_500k/type=1-16` | 3.94 ms | — | 0 B/op | 0 allocs/op |
| `BenchmarkStronglyConnectedComponents_100k_500k/all-16` | 4.18 ms | — | 0 B/op | 0 allocs/op |

On the 100k-node / 500k-edge graph, bidirectional search is **261.7x faster** than the unidirectional BFS oracle and **130.0x faster** than the unidirectional Dijkstra oracle, with `0 B/op` and `0 allocs/op`.

### `graph` Subpackage (`github.com/thesyncim/vibegraph/graph`)

Measured on **Apple M4 Max** (`darwin/arm64`), **Go 1.27.0**, `GOMAXPROCS=2 GOEXPERIMENT=simd`, `-benchmem -benchtime=500ms`:

| Benchmark | Time / op | Work / op | Alloc bytes | Allocs |
| --- | ---: | ---: | ---: | ---: |
| `BenchmarkShardExpand/7-2` | 22.58 ns | — | 0 B/op | 0 allocs/op |
| `BenchmarkShardExpand/32-2` | 26.01 ns | — | 0 B/op | 0 allocs/op |
| `BenchmarkShardExpand/64-2` | 33.88 ns | — | 0 B/op | 0 allocs/op |
| `BenchmarkShardExpand/256-2` | 72.32 ns | — | 0 B/op | 0 allocs/op |
| `BenchmarkShardExpand/1024-2` | 244.0 ns | — | 0 B/op | 0 allocs/op |
| `BenchmarkTypedTraversal/near-2` | 240.2 ns | 155.0 nodes/op | 0 B/op | 0 allocs/op |
| `BenchmarkDistanceColdNearby-2` | 776.8 ns | — | 4,816 B/op | 3 allocs/op |
| `BenchmarkTopPageRank-2` | 640.68 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkDistanceWarmChain-2` | 644.51 µs | — | 0 B/op | 0 allocs/op |
| `BenchmarkTypedTraversal/wide-2` | 1.03 ms | 32,104 nodes/op | 0 B/op | 0 allocs/op |
| `BenchmarkDistributedTraversal/direct-2` | 3.43 ms | 32,104 nodes/op | 0 B/op | 0 allocs/op |
| `BenchmarkDistributedTraversal/stream-2` | 4.80 ms | 32,104 nodes/op | 23 B/op | 0 allocs/op |

### `graphwalk` Subpackage (`github.com/thesyncim/vibegraph/graphwalk`)

Measured on **Apple M4 Max** (`darwin/arm64`), **Go 1.27.0**, `GOMAXPROCS=2 GOEXPERIMENT=simd`, `-benchmem -benchtime=200ms`:

| Benchmark | Time / op | Alloc bytes | Allocs |
| --- | ---: | ---: | ---: |
| `BenchmarkGraphPacked/16/dispatch-2` (vs 7.45 ns scalar) | 2.74 ns | 0 B/op | 0 allocs/op |
| `BenchmarkGraphPacked/64/dispatch-2` (vs 30.17 ns scalar) | 4.84 ns | 0 B/op | 0 allocs/op |
| `BenchmarkGraphPacked/256/dispatch-2` (vs 137.3 ns scalar) | 14.91 ns | 0 B/op | 0 allocs/op |
| `BenchmarkGraphPacked/1024/dispatch-2` (vs 533.3 ns scalar) | 57.12 ns | 0 B/op | 0 allocs/op |
| `BenchmarkRoutePage-2` | 102.4 ns | 0 B/op | 0 allocs/op |
| `BenchmarkWeightPruning/dispatch-2` (vs 222.5 ns scalar) | 125.8 ns | 0 B/op | 0 allocs/op |
| `BenchmarkRouteUnitPageMiss-2` | 474.3 ns | 0 B/op | 0 allocs/op |
| `BenchmarkRouteSearchSparse/unit_64-2` | 1.61 µs | 0 B/op | 0 allocs/op |
| `BenchmarkRouteSearchSparse/weighted_64-2` | 1.75 µs | 0 B/op | 0 allocs/op |

### `graphprobe` Subpackage (`github.com/thesyncim/vibegraph/graphprobe`)

Measured on **Apple M4 Max** (`darwin/arm64`), **Go 1.27.0**, `GOMAXPROCS=2`, `-benchmem -benchtime=200ms`:

| Benchmark | Time / op | Alloc bytes | Allocs |
| --- | ---: | ---: | ---: |
| `BenchmarkAdjacencyFence-2` | 12.17 ns | 0 B/op | 0 allocs/op |
| `BenchmarkPageFinish-2` | 35.07 ns | 0 B/op | 0 allocs/op |
| `BenchmarkDecodePage-2` | 62.22 ns | 0 B/op | 0 allocs/op |

## Documentation

- [Documentation Index](docs/README.md)
- [Architecture](docs/architecture.md) — `VGRAPH01` binary layout, CSR + delta slabs, CRC32C/XXH64/SHA-256 verification, algorithms, memory lifecycle via `vibemem`, and concurrency contract
- [API Reference](docs/api.md) — complete exported surface
- [Testing & Verification](docs/testing.md) — unit, `-race`, `GOEXPERIMENT=simd`, `-tags memguard`, fuzzing, benchmarks, and cross-builds

## Verification

```bash
go vet ./...
go test -race -count=1 ./...
GOEXPERIMENT=simd go test -count=1 ./...
go test -tags memguard -count=1 -run TestOffHeapWorkBuffer .
go test -run=^$ -fuzz=FuzzOpenBytes -fuzztime=2s .
go test -run=^$ -fuzz=FuzzGraphWalkSIMD -fuzztime=2s ./graphwalk
GOEXPERIMENT=simd go test -run=^$ -fuzz=FuzzGraphWalkSIMD -fuzztime=2s ./graphwalk
go test -run=^$ -fuzz=FuzzDecodePage -fuzztime=2s ./graphprobe
```

## License

[MIT](LICENSE)
