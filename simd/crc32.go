package simd

import (
	"encoding/binary"
	"hash/crc32"
)

// CRC32 computes CRC-32 checksums of one polynomial and is fast for any of them. hash/crc32 is only
// fast for crc32.IEEE and crc32.Castagnoli and takes the rest a byte at a time. Make one with NewCRC32
// and keep it, because it holds 8 KiB of tables. It is safe for concurrent use.
type CRC32 struct {
	// tables are the slicing-by-8 tables: tables[k][b] is the state after the byte b and k zero bytes.
	tables [8][256]uint32
	folds  crcFolds
}

// crcFoldMinLen is the shortest input the kernels take: the four 16-byte blocks they work on.
const crcFoldMinLen = 64

// crcFolds holds the constants that move a 16-byte block forward over the input without changing
// the checksum. The two halves of the block are multiplied by them and added to the block they
// land on. far moves a block 64 bytes and near moves it 16.
type crcFolds struct {
	far, near [2]uint64
}

// NewCRC32 returns the CRC32 of poly, given in the reversed form that crc32.MakeTable takes.
func NewCRC32(poly uint32) *CRC32 {
	c := new(CRC32)
	c.tables[0] = *crc32.MakeTable(poly)
	for b, state := range c.tables[0] {
		for k := 1; k < len(c.tables); k++ {
			state = c.tables[0][byte(state)] ^ state>>8
			c.tables[k][b] = state
		}
	}
	c.folds = crcFolds{
		far:  [2]uint64{crcPower(512+32, poly), crcPower(512-32, poly)},
		near: [2]uint64{crcPower(128+32, poly), crcPower(128-32, poly)},
	}
	return c
}

// crcPower returns x^n mod poly in the bit order of the kernels. A product of two reversed numbers
// comes out one bit short there, which the shift makes up for.
func crcPower(n int, poly uint32) uint64 {
	r := uint32(1) << 31 // x^0, reversed as poly is
	for range n {
		r = r>>1 ^ poly&-(r&1)
	}
	return uint64(r) << 1
}

// Checksum returns the CRC-32 of p, the same value as crc32.Checksum(p, crc32.MakeTable(poly)).
func (c *CRC32) Checksum(p []byte) uint32 {
	state := ^uint32(0)
	if hasCLMUL && len(p) >= crcFoldMinLen {
		// The kernel reduces all that it read to 16 bytes with the same checksum.
		var rest [16]byte
		n := len(p) &^ 15
		crcFold(state, p[:n], &c.folds, &rest)
		state = c.update(0, rest[:])
		p = p[n:]
	}
	return ^c.update(state, p)
}

// update advances state over p, eight bytes per step with one lookup for each.
func (c *CRC32) update(state uint32, p []byte) uint32 {
	t := &c.tables
	for ; len(p) >= 8; p = p[8:] {
		state ^= binary.LittleEndian.Uint32(p)
		state = t[7][byte(state)] ^ t[6][byte(state>>8)] ^ t[5][byte(state>>16)] ^ t[4][state>>24] ^
			t[3][p[4]] ^ t[2][p[5]] ^ t[1][p[6]] ^ t[0][p[7]]
	}
	for _, b := range p {
		state = t[0][byte(state)^b] ^ state>>8
	}
	return state
}
