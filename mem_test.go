package vibegraph

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/thesyncim/vibemem"
)

func TestMappedMemStatsTracksOpenAndClose(t *testing.T) {
	raw := buildCanonicalFixture(t)
	path := filepath.Join(t.TempDir(), "graph.vg")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	before := CurrentMappedMemStats()
	r, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	during := CurrentMappedMemStats()
	if during.TotalAllocs <= before.TotalAllocs {
		t.Fatalf("expected TotalAllocs to increase on OpenFile: before=%+v during=%+v", before, during)
	}
	if during.LiveBytes <= before.LiveBytes {
		t.Fatalf("expected LiveBytes to increase on OpenFile: before=%+v during=%+v", before, during)
	}

	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	after := CurrentMappedMemStats()
	if after.TotalFrees <= before.TotalFrees {
		t.Fatalf("expected TotalFrees to increase on Close: before=%+v after=%+v", before, after)
	}
	if after.LiveBytes != before.LiveBytes {
		t.Fatalf("LiveBytes leaked after Close: before=%d after=%d", before.LiveBytes, after.LiveBytes)
	}
	if after.PeakBytes < during.LiveBytes {
		t.Fatalf("PeakBytes=%d < during.LiveBytes=%d", after.PeakBytes, during.LiveBytes)
	}
}

func TestOffHeapWorkBuffer(t *testing.T) {
	if _, err := AcquireWorkBuffer(nil, 64); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil allocator err = %v, want %v", err, ErrClosed)
	}

	alloc := NewOffHeapAllocator(vibemem.WithStrictMode(true))
	defer func() {
		if err := alloc.Close(); err != nil {
			t.Fatalf("allocator Close: %v", err)
		}
	}()

	empty, err := AcquireWorkBuffer(alloc, 0)
	if err != nil {
		t.Fatalf("zero-size AcquireWorkBuffer: %v", err)
	}
	empty.Release()

	lease, err := AcquireWorkBuffer(alloc, 4096)
	if err != nil {
		t.Fatalf("AcquireWorkBuffer(4096): %v", err)
	}
	buf := lease.Bytes()
	if len(buf) != 4096 {
		t.Fatalf("len(buf) = %d, want 4096", len(buf))
	}
	want := bytes.Repeat([]byte{0xA5}, len(buf))
	copy(buf, want)
	if !bytes.Equal(lease.Bytes(), want) {
		t.Fatal("off-heap work buffer contents mismatch")
	}
	lease.Release()
}
