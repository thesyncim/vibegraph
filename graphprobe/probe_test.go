package graphprobe

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/thesyncim/vibegraph/graphwalk"
)

func TestGraphProbePage(t *testing.T) {
	var buf [MaxKeyBytes + 8]byte
	ids := binary.LittleEndian.AppendUint32(buf[:0], 42)
	key := bytes.Repeat([]byte{0xfc}, MaxKeyBytes)
	for _, want := range []Page{{}, {IDs: ids}, {IDs: ids, Next: key, Skip: graphwalk.Batch - 1}} {
		got, err := DecodePage(want.Finish())
		if err != nil || !bytes.Equal(got.IDs, want.IDs) || !bytes.Equal(got.Next, want.Next) || got.Skip != want.Skip {
			t.Fatalf("got %+v, %v, want %+v", got, err, want)
		}
		if cap(got.IDs) != len(got.IDs) || cap(got.Next) != len(got.Next) {
			t.Fatalf("expected capped slices: cap(IDs)=%d len(IDs)=%d cap(Next)=%d len(Next)=%d",
				cap(got.IDs), len(got.IDs), cap(got.Next), len(got.Next))
		}
	}
	for i, data := range [][]byte{
		nil, {0, 0, 0}, {1, 0, 0, 0},
		Page{IDs: []byte{1}}.Finish(),
		Page{Next: key}.Finish(),
		Page{IDs: ids[:4:4], Skip: 1}.Finish(),
		Page{IDs: ids[:4:4], Next: key, Skip: graphwalk.Batch}.Finish(),
		Page{IDs: ids[:4:4], Next: append(key, 1)}.Finish(),
	} {
		if _, err := DecodePage(data); err != ErrPage {
			t.Fatalf("malformed page %d returned %v", i, err)
		}
	}
}

func TestProbePresentAndValid(t *testing.T) {
	var empty Probe
	if empty.Present() || empty.Valid() {
		t.Fatalf("zero Probe must be neither Present nor Valid")
	}

	vertexCount := Probe{Relation: 1, SchemaHash: 7}
	if !vertexCount.Present() || !vertexCount.Valid() {
		t.Fatalf("expected vertex count probe to be present and valid")
	}
	vertexCheck := Probe{Relation: 1, SchemaHash: 7, IDs: make([]byte, 8)}
	if !vertexCheck.Valid() {
		t.Fatalf("expected 2-ID vertex membership probe to be valid")
	}
	edgeBatch := Probe{
		Relation:   1,
		SchemaHash: 7,
		Source:     1,
		Target:     2,
		IDs:        make([]byte, 4*graphwalk.Batch),
		Start:      bytes.Repeat([]byte{0x01}, MaxKeyBytes),
	}
	if !edgeBatch.Valid() {
		t.Fatalf("expected max-batch edge probe to be valid")
	}
	weighted := edgeBatch
	weighted.Projection = graphwalk.Projection{Blocks: true, Weight: 3, Edge: 4, Filter: 5, Value: []byte("ok")}
	if !weighted.Valid() {
		t.Fatalf("expected weighted filtered block probe to be valid")
	}

	cases := []struct {
		name string
		p    Probe
	}{
		{"blocks_without_weight", Probe{Relation: 1, SchemaHash: 1, Source: 1, Target: 2, IDs: make([]byte, 4), Projection: graphwalk.Projection{Blocks: true}}},
		{"zero_relation", Probe{SchemaHash: 1}},
		{"zero_schema_hash", Probe{Relation: 1}},
		{"unaligned_ids", Probe{Relation: 1, SchemaHash: 1, IDs: make([]byte, 3)}},
		{"value_without_filter", Probe{Relation: 1, SchemaHash: 1, Source: 1, Target: 2, IDs: make([]byte, 4), Projection: graphwalk.Projection{Value: []byte("x")}}},
		{"vertex_with_edge_col", Probe{Relation: 1, SchemaHash: 1, Projection: graphwalk.Projection{Edge: 1}}},
		{"vertex_with_predicate", Probe{Relation: 1, SchemaHash: 1, Projection: graphwalk.Projection{Predicate: []byte("a=1")}}},
		{"vertex_with_weight", Probe{Relation: 1, SchemaHash: 1, Projection: graphwalk.Projection{Weight: 1}}},
		{"vertex_with_filter", Probe{Relation: 1, SchemaHash: 1, Projection: graphwalk.Projection{Filter: 1}}},
		{"vertex_with_target", Probe{Relation: 1, SchemaHash: 1, Target: 2}},
		{"vertex_too_many_ids", Probe{Relation: 1, SchemaHash: 1, IDs: make([]byte, 12)}},
		{"vertex_with_start", Probe{Relation: 1, SchemaHash: 1, Start: []byte{1}}},
		{"edge_zero_target", Probe{Relation: 1, SchemaHash: 1, Source: 1, IDs: make([]byte, 4)}},
		{"edge_empty_ids", Probe{Relation: 1, SchemaHash: 1, Source: 1, Target: 2}},
		{"edge_too_many_ids", Probe{Relation: 1, SchemaHash: 1, Source: 1, Target: 2, IDs: make([]byte, 4*(graphwalk.Batch+1))}},
		{"edge_start_too_long", Probe{Relation: 1, SchemaHash: 1, Source: 1, Target: 2, IDs: make([]byte, 4), Start: make([]byte, MaxKeyBytes+1)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.p.Present() {
				t.Fatalf("expected Present() == true")
			}
			if tc.p.Valid() {
				t.Fatalf("expected Valid() == false")
			}
		})
	}
}

func TestAdjacencyFence(t *testing.T) {
	if got := AdjacencyFence(0, 0); got == 0 || got&1 != 1 {
		t.Fatalf("AdjacencyFence(0,0) = %#x, want nonzero odd", got)
	}
	a := AdjacencyFence(51, 3)
	b := AdjacencyFence(51, 4)
	c := AdjacencyFence(52, 3)
	if a == b || a == c || b == c {
		t.Fatalf("expected distinct fences: %#x %#x %#x", a, b, c)
	}
	if got := AdjacencyFence(51, 3); got != a {
		t.Fatalf("AdjacencyFence not deterministic: %#x != %#x", got, a)
	}
}

func TestGraphProbeZeroAllocs(t *testing.T) {
	var buf [64]byte
	ids := binary.LittleEndian.AppendUint32(buf[:0], 7)
	ids = binary.LittleEndian.AppendUint32(ids, 11)
	key := []byte("resume-key")
	p := Page{IDs: ids, Next: key, Skip: 2}
	raw := p.Finish()

	if allocs := testing.AllocsPerRun(100, func() {
		if _, err := DecodePage(raw); err != nil {
			t.Fatal(err)
		}
	}); allocs != 0 {
		t.Fatalf("DecodePage allocs = %v, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		p := Page{IDs: ids[:8], Next: key, Skip: 2}
		if got := p.Finish(); len(got) != len(raw) {
			t.Fatal(len(got))
		}
	}); allocs != 0 {
		t.Fatalf("Page.Finish allocs = %v, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		if AdjacencyFence(51, 3) == 0 {
			t.Fatal("zero fence")
		}
	}); allocs != 0 {
		t.Fatalf("AdjacencyFence allocs = %v, want 0", allocs)
	}
}

func FuzzDecodePage(f *testing.F) {
	var ids [8]byte
	binary.LittleEndian.PutUint32(ids[0:], 1)
	binary.LittleEndian.PutUint32(ids[4:], 2)
	f.Add(Page{}.Finish())
	f.Add(Page{IDs: ids[:]}.Finish())
	f.Add(Page{IDs: ids[:], Next: []byte("next"), Skip: 3}.Finish())
	f.Add([]byte{1, 2, 3})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff})

	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := DecodePage(data)
		if err != nil {
			if err != ErrPage {
				t.Fatalf("unexpected error: %v", err)
			}
			return
		}
		if len(p.IDs)%4 != 0 || len(p.Next) > MaxKeyBytes || p.Skip >= graphwalk.Batch {
			t.Fatalf("invariant violated: %+v", p)
		}
		if len(p.Next) == 0 && p.Skip != 0 {
			t.Fatalf("nonzero skip with empty continuation: %+v", p)
		}
		if len(p.Next) > 0 && len(p.IDs) == 0 {
			t.Fatalf("continuation with empty IDs: %+v", p)
		}
		if cap(p.IDs) != len(p.IDs) || cap(p.Next) != len(p.Next) {
			t.Fatalf("uncapped slices returned")
		}
		reencoded := (Page{IDs: bytes.Clone(p.IDs), Next: p.Next, Skip: p.Skip}).Finish()
		if !bytes.Equal(reencoded, data) {
			t.Fatalf("round-trip mismatch")
		}
	})
}

func BenchmarkDecodePage(b *testing.B) {
	var buf [512]byte
	ids := buf[:0]
	for i := uint32(0); i < 32; i++ {
		ids = binary.LittleEndian.AppendUint32(ids, i)
	}
	raw := (Page{IDs: ids, Next: []byte("0123456789abcdef"), Skip: 5}).Finish()
	b.ReportAllocs()
	for b.Loop() {
		p, err := DecodePage(raw)
		if err != nil || len(p.IDs) != 128 {
			b.Fatal(err)
		}
	}
}

func BenchmarkPageFinish(b *testing.B) {
	var buf [512]byte
	for i := uint32(0); i < 32; i++ {
		binary.LittleEndian.PutUint32(buf[i*4:], i)
	}
	key := []byte("0123456789abcdef")
	b.ReportAllocs()
	for b.Loop() {
		out := (Page{IDs: buf[:128], Next: key, Skip: 5}).Finish()
		if len(out) != 148 {
			b.Fatal(len(out))
		}
	}
}

func BenchmarkAdjacencyFence(b *testing.B) {
	var sink uint64
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink ^= AdjacencyFence(51, uint64(i))
	}
	if sink == 0 && b.N > 0 {
		b.Fatal("unexpected zero sink")
	}
}
