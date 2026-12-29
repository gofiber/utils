package simd

// ByteSet is a set of byte values to scan for, such as the characters that a grammar allows in a
// token. Make one with NewByteSet and keep it. It is safe for concurrent use.
//
// With AVX2 or NEON, Index and IndexNot scan 32 bytes per step from 8 bytes on, whatever the set.
// Shorter inputs, and other CPUs, go one byte at a time. A step costs the same wherever in it the
// scan ends, so if most scans end within a few bytes, a loop over a table is faster.
type ByteSet struct {
	// rows is member in the form the kernels look up. The low four bits of a byte select an entry
	// and the high four select a bit in it. Bytes below 0x80 use the first 16 entries and the
	// others use the last 16.
	rows   [32]byte
	member [256]bool
}

// What byteSetScan looks for.
const (
	outsideSet uint32 = 0
	insideSet  uint32 = 1<<32 - 1
)

// NewByteSet returns the set of the byte values for which in returns true.
func NewByteSet(in func(c byte) bool) *ByteSet {
	s := new(ByteSet)
	for c := range s.member {
		if in(byte(c)) {
			s.member[c] = true
			s.rows[c>>7<<4|c&0x0F] |= 1 << (c >> 4 & 7)
		}
	}
	return s
}

// Contains reports whether c is in the set.
func (s *ByteSet) Contains(c byte) bool {
	return s.member[c]
}

// Index returns the index of the first byte of p that is in the set, or -1.
func (s *ByteSet) Index(p []byte) int {
	if byteSetKernel(len(p)) {
		return byteSetScan(p, &s.rows, insideSet)
	}
	member := &s.member // checked for nil here and not in the loop
	for i, c := range p {
		if member[c] {
			return i
		}
	}
	return -1
}

// IndexNot returns the index of the first byte of p that is not in the set, or -1.
func (s *ByteSet) IndexNot(p []byte) int {
	if byteSetKernel(len(p)) {
		return byteSetScan(p, &s.rows, outsideSet)
	}
	member := &s.member // checked for nil here and not in the loop
	for i, c := range p {
		if !member[c] {
			return i
		}
	}
	return -1
}
