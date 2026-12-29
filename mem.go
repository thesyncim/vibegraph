package vibegraph

import (
	"sync/atomic"

	"github.com/thesyncim/vibemem"
)

// MappedMemStats reports lock-free telemetry for OS virtual memory mappings
// owned by vibegraph (read-only VGRAPH01 file mappings and temporary
// MapGraphWork scratch mappings).
type MappedMemStats struct {
	LiveBytes       uint64
	PeakBytes       uint64
	TotalAllocBytes uint64
	TotalFreeBytes  uint64
	LiveAllocs      uint64
	TotalAllocs     uint64
	TotalFrees      uint64
}

var (
	mappedLiveBytes       atomic.Uint64
	mappedPeakBytes       atomic.Uint64
	mappedTotalAllocBytes atomic.Uint64
	mappedTotalFreeBytes  atomic.Uint64
	mappedTotalAllocs     atomic.Uint64
	mappedTotalFrees      atomic.Uint64
)

// RecordMapAlloc records size bytes of a newly created OS virtual memory mapping
// in the telemetry returned by CurrentMappedMemStats.
func RecordMapAlloc(size uint64) {
	mappedTotalAllocs.Add(1)
	mappedTotalAllocBytes.Add(size)
	live := mappedLiveBytes.Add(size)
	for {
		peak := mappedPeakBytes.Load()
		if live <= peak || mappedPeakBytes.CompareAndSwap(peak, live) {
			break
		}
	}
}

// RecordMapFree records size bytes released by an unmapped OS virtual memory
// mapping in the telemetry returned by CurrentMappedMemStats. Callers must
// invoke it at most once per corresponding RecordMapAlloc call.
func RecordMapFree(size uint64) {
	mappedTotalFrees.Add(1)
	mappedTotalFreeBytes.Add(size)
	if size > 0 {
		mappedLiveBytes.Add(^(size - 1))
	}
}

// CurrentMappedMemStats returns an atomic snapshot of mapped memory telemetry.
func CurrentMappedMemStats() MappedMemStats {
	allocs := mappedTotalAllocs.Load()
	frees := mappedTotalFrees.Load()
	live := uint64(0)
	if allocs > frees {
		live = allocs - frees
	}
	return MappedMemStats{
		LiveBytes:       mappedLiveBytes.Load(),
		PeakBytes:       mappedPeakBytes.Load(),
		TotalAllocBytes: mappedTotalAllocBytes.Load(),
		TotalFreeBytes:  mappedTotalFreeBytes.Load(),
		LiveAllocs:      live,
		TotalAllocs:     allocs,
		TotalFrees:      frees,
	}
}

// NewOffHeapAllocator constructs a vibemem.Allocator for off-heap graph
// working buffers with OS RSS reclamation and optional -tags memguard
// guard-page protection. Callers must call Close when finished.
func NewOffHeapAllocator(opts ...vibemem.Option) *vibemem.Allocator {
	return vibemem.New(opts...)
}

// AcquireWorkBuffer acquires an off-heap working buffer lease of size bytes
// from alloc. Calling Lease.Release returns the slot to alloc without waiting
// for Go's garbage collector.
func AcquireWorkBuffer(alloc *vibemem.Allocator, size int) (vibemem.Lease, error) {
	if alloc == nil {
		return vibemem.Lease{}, ErrClosed
	}
	return alloc.Acquire(size)
}
