package graphwalk

import "encoding/binary"

// SkipWeights counts whole stride-byte blocks at the front of data whose
// leading 8 little-endian signed int64 weights are all strictly greater than
// bound. Equal cost may improve tie-breaking, and invalid weights with bit 63
// set stop scanning so the scalar decoder can report ErrPage. Returns 0 if
// stride < 64 or stride > len(data).
//
// Dispatches to AVX2 (amd64) or NEON (arm64) when built with GOEXPERIMENT=simd
// on Go 1.27, and falls back to scalar otherwise.
func SkipWeights(data []byte, bound int64, stride int) int {
	return skipWeights(data, bound, stride)
}

// Count whole blocks that cannot improve a known path. Equal cost may
// improve the tie break. Signed comparisons also stop on invalid weights
// with bit 63 set so the scalar decoder can report them.
func skipWeightsScalar(data []byte, bound int64, stride int) int {
	if stride < 64 || stride > len(data) {
		return 0
	}
	i := 0
	for len(data)-i >= stride {
		b := data[i : i+64]
		if int64(binary.LittleEndian.Uint64(b[0:])) <= bound ||
			int64(binary.LittleEndian.Uint64(b[8:])) <= bound ||
			int64(binary.LittleEndian.Uint64(b[16:])) <= bound ||
			int64(binary.LittleEndian.Uint64(b[24:])) <= bound ||
			int64(binary.LittleEndian.Uint64(b[32:])) <= bound ||
			int64(binary.LittleEndian.Uint64(b[40:])) <= bound ||
			int64(binary.LittleEndian.Uint64(b[48:])) <= bound ||
			int64(binary.LittleEndian.Uint64(b[56:])) <= bound {
			break
		}
		i += stride
	}
	return i
}
