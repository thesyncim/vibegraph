// Package graphprobe defines the storage-independent request descriptor,
// trailer-framed continuation page codec, and adjacency-index incarnation
// fence used to probe live graph relations over packed little-endian pages.
// It uses only the Go standard library and github.com/thesyncim/vibegraph/graphwalk.
package graphprobe

import (
	"encoding/binary"

	"github.com/thesyncim/vibegraph/graphwalk"
)

// MaxKeyBytes is the maximum byte length of a continuation resume key.
const MaxKeyBytes = 256

// ErrPage reports a malformed encoded continuation page.
var ErrPage = graphwalk.ErrPage

// Probe describes a read against one relation at a consistent cut. Field
// ordinals are one-based in the canonical schema order, fenced by SchemaHash.
// Zero selects vertex membership or, without IDs, the vertex count. Nonzero
// Source projects Target for every exact match. IDs and results are packed
// little-endian uint32s. Blocks packs up to eight weights before their ID
// records.
type Probe struct {
	graphwalk.Projection
	SchemaHash               uint64
	Relation, Source, Target uint16
	IDs                      []byte
	// Start is the inclusive primary key of the first unreturned edge of IDs[0].
	Start []byte
}

// Present reports whether any field of p is populated.
func (p Probe) Present() bool {
	return p.Blocks || p.Edge != 0 || len(p.Predicate) > 0 || p.Weight != 0 || p.Filter != 0 || len(p.Value) != 0 || p.Relation != 0 || p.Source != 0 || p.Target != 0 || p.SchemaHash != 0 || len(p.Start) != 0 || len(p.IDs) != 0
}

// Valid reports whether p satisfies the probe framing invariants.
func (p Probe) Valid() bool {
	if p.Blocks && p.Weight == 0 {
		return false
	}
	if p.Relation == 0 || p.SchemaHash == 0 || len(p.IDs)%4 != 0 {
		return false
	}
	if p.Filter == 0 && len(p.Value) != 0 || p.Source == 0 && (p.Edge != 0 || len(p.Predicate) > 0 || p.Weight != 0 || p.Filter != 0) {
		return false
	}
	if p.Source == 0 {
		return p.Target == 0 && len(p.IDs) <= 8 && len(p.Start) == 0
	}
	return len(p.Start) <= MaxKeyBytes && p.Target != 0 && len(p.IDs) > 0 && len(p.IDs) <= 4*graphwalk.Batch
}

// Page returns either a complete result or a resume key plus the number of
// completed input IDs. A nonempty continuation always makes progress.
type Page struct {
	IDs, Next []byte
	Skip      uint16
}

// Finish appends Next and the 4-byte little-endian trailer (Skip in the high
// 16 bits, len(Next) in the low 16 bits) to p.IDs.
func (p Page) Finish() []byte {
	data := append(p.IDs, p.Next...)
	return binary.LittleEndian.AppendUint32(data, uint32(p.Skip)<<16|uint32(len(p.Next)))
}

// DecodePage decodes a trailer-framed page produced by Page.Finish, returning
// capped slices aliasing data. Returns ErrPage on malformed framing or
// out-of-range resume keys or skip counts.
func DecodePage(data []byte) (Page, error) {
	if len(data) < 4 {
		return Page{}, ErrPage
	}
	end := len(data) - 4
	word := binary.LittleEndian.Uint32(data[end:])
	n, skip := int(uint16(word)), uint16(word>>16)
	if n > MaxKeyBytes || n > end || (end-n)%4 != 0 || skip >= graphwalk.Batch ||
		n == 0 && skip != 0 || n > 0 && n == end {
		return Page{}, ErrPage
	}
	return Page{IDs: data[: end-n : end-n], Next: data[end-n : end : end], Skip: skip}, nil
}

// AdjacencyFence identifies one incarnation of a source-partitioned adjacency
// index. A probe against an index relation carries it in place of a row schema
// hash, so a replaced or retired index can never serve a walk planned against
// an older one. The result is never zero.
func AdjacencyFence(indexID, incarnation uint64) uint64 {
	h := indexID*0x9e3779b97f4a7c15 ^ incarnation*0xc2b2ae3d27d4eb4f
	h ^= h >> 29
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 32
	return h | 1
}
