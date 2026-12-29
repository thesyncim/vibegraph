# Testing & Verification

## Verification Matrix

| Check | Command | Purpose |
| --- | --- | --- |
| Static analysis | `go vet ./...` | Compiler and vet diagnostics across all packages. |
| Race & unit tests | `go test -race -count=1 ./...` | Full unit test suite, runnable `Example*` tests, `mem_test.go`, and race detector checks. |
| Go 1.27 SIMD | `GOEXPERIMENT=simd go test -count=1 ./...` | Verifies identical behavior and determinism with SIMD enabled. |
| Off-heap guard pages | `go test -tags memguard -count=1 -run TestOffHeapWorkBuffer .` | Exercises `vibemem` work buffers under hardware `PROT_NONE` guard pages. |
| Fuzz smoke | `go test -run=^$ -fuzz=FuzzOpenBytes -fuzztime=2s .` / `go test -run=^$ -fuzz=FuzzGraphWalkSIMD -fuzztime=2s ./graphwalk` (scalar & `GOEXPERIMENT=simd`) / `go test -run=^$ -fuzz=FuzzDecodePage -fuzztime=2s ./graphprobe` | Fuzzes `OpenBytes` (v1, v2 payload, and empty `VGRAPH01` images), `graphwalk.Contains`/`SkipWeights` parity vs scalar references, and `graphprobe.DecodePage` round-trip/invariants. |

## Cross-Compilation Matrix

```bash
GOOS=linux GOARCH=amd64 GOEXPERIMENT=simd go build ./...
GOOS=linux GOARCH=arm64 go build ./...
GOOS=linux GOARCH=386 go build ./...
GOOS=windows GOARCH=386 go build ./...
GOOS=windows GOARCH=amd64 go build ./...
```

## Benchmarks

Reproduce the `README.md` Apple M4 Max Go 1.27 `GOEXPERIMENT=simd` table with:

```bash
GOEXPERIMENT=simd go test -run=^$ \
  -bench='^(BenchmarkDeepTreeValidation|BenchmarkSubtreeUnionIntersect_100k_500k|BenchmarkPPR_100k_500k|BenchmarkPPR_DeltaHub_100k_500k|BenchmarkShortestPath_100k_500k|BenchmarkStronglyConnectedComponents_100k_500k|BenchmarkWeaklyConnectedComponents_100k_500k|BenchmarkLane32E_VGraph)$' \
  -benchmem -benchtime=500ms .
```

Additional larger-scale benchmarks live in `pr5_bench_test.go` (`BenchmarkPushPPR_2M_5M`, `BenchmarkPushPPR_TypeWeights_2M_5M`, `BenchmarkTypedWalk_2M_5M`, `BenchmarkSignedComponents_2M_5M`) and `traverse_test.go` (`BenchmarkSubtreeUnionIntersect_Hub5000_100k_500k`).

Reproduce the `README.md` `graph` subpackage benchmark table with:

```bash
GOMAXPROCS=2 GOEXPERIMENT=simd go test -run=^$ \
  -bench='^(BenchmarkTypedTraversal|BenchmarkShardExpand|BenchmarkDistanceColdNearby|BenchmarkDistanceWarmChain|BenchmarkDistributedTraversal|BenchmarkTopPageRank)$' \
  -benchmem -benchtime=500ms ./graph
```

Reproduce the `README.md` `graphprobe` subpackage benchmark table with:

```bash
GOMAXPROCS=2 go test -run=^$ \
  -bench='^Benchmark(DecodePage|PageFinish|AdjacencyFence)$' \
  -benchmem -benchtime=200ms ./graphprobe
```

## Notable Test Coverage

- `mmap_guard_unix_test.go` & `payload_guard_unix_test.go` — bracket `PROT_READ` v1 and v2 payload mappings with `PROT_NONE` guard pages to prove zero out-of-bounds reads, strict 3-index `cap == len` slices, and zero pin leaks on simulated faults.
- `alloc_norace_test.go` — verifies `0 allocs/op` contracts across hot traversal, PPR, Push-PPR, typed walk, and signed-graph primitives (runs without `-race`).
- `validate_cursor_test.go` — verifies deep tree validation (`0 allocs/op`) and mapped incoming mirror cursors via `MapGraphWork` including missing `TMPDIR` fail-closed handling.
- `mem_test.go` — verifies lock-free `CurrentMappedMemStats()` tracking across `OpenFile`/`Close` and `vibemem` off-heap buffer acquire/read/write/release/close lifecycle.
- `example_test.go` & `graph/example_test.go` — runnable `Example` and `ExampleDeltaOverlay` doc tests.
- `format_test.go` — `VGRAPH01` v1/v2 round-trip, corruption/checksum rejection, and `FuzzOpenBytes`.
- `graph/scan_test.go`, `graph/distributed_test.go`, `graph/shard_file_test.go` — `BFS1` LZ4 scan-frame round-trip and malformed-frame rejection, distributed traversal parity, and unlinked `FileTraversalShard` mapping lifecycle verified via `vgraph.CurrentMappedMemStats()`.
- `graphwalk/frontier_test.go`, `graphwalk/routes_test.go`, `graphwalk/packed_test.go`, `graphwalk/weights_test.go`, `graphwalk/graphwalk_simd_test.go`, `graphwalk/example_test.go` — sparse budget/limit and `Charge` admission, pointer-free slab checks, exact dirty-list resets, randomized all-pairs Dijkstra oracle parity, unit-cost and parallel-edge tie-breaking, cached `Search`, `Projection.Width`, malformed page rejection, `ErrCostOverflow`, SIMD/scalar fuzz parity (`FuzzGraphWalkSIMD`), and `0 allocs/op` verification (`TestGraphWalkZeroAllocs`).
- `graphprobe/probe_test.go` & `graphprobe/example_test.go` — `Probe.Present`/`Valid` framing validation, `Page.Finish`/`DecodePage` round-trip and capped-slice checks, malformed trailer rejection, `AdjacencyFence` determinism and non-zero invariant, `0 allocs/op` checks (`TestGraphProbeZeroAllocs`), `FuzzDecodePage`, and runnable `ExamplePage_Finish` / `ExampleProbe_Valid` doc tests.
