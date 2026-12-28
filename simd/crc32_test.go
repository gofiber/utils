package simd

import (
	"hash/crc32"
	"testing"

	"github.com/stretchr/testify/require"
)

// Test_CRC32 takes hash/crc32 as the reference for lengths on both sides of every step: the table
// loop, the blocks of the folding kernels and what they leave.
func Test_CRC32(t *testing.T) {
	t.Parallel()
	data := fill(1<<16, 1)
	for _, poly := range []uint32{0xD5828281, crc32.IEEE, crc32.Castagnoli, crc32.Koopman, 0x04C11DB7, 0} {
		c, table := NewCRC32(poly), crc32.MakeTable(poly)
		require.Zero(t, c.Checksum(nil))
		for n := range 600 {
			p := data[n : 2*n] // from every alignment
			require.Equal(t, crc32.Checksum(p, table), c.Checksum(p), "poly %#x, %d bytes", poly, n)
		}
		require.Equal(t, crc32.Checksum(data, table), c.Checksum(data), "poly %#x", poly)
	}
}
