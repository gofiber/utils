//go:build (amd64 || arm64) && (linux || darwin)

package simd

import (
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

// guardedTail returns a slice of n bytes whose final byte is the last
// readable byte before an unmapped page. Reading
// even one byte past the end faults.
func guardedTail(t *testing.T, n int) []byte {
	t.Helper()
	pageSize := syscall.Getpagesize()
	require.LessOrEqual(t, n, pageSize, "input must fit in one page")

	// Two pages, then drop read access to the second one.
	region, err := syscall.Mmap(-1, 0, 2*pageSize,
		syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_PRIVATE|syscall.MAP_ANON)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, syscall.Munmap(region))
	})
	require.NoError(t, syscall.Mprotect(region[pageSize:], syscall.PROT_NONE))

	return region[pageSize-n : pageSize : pageSize]
}

// Test_CRC32_StaysInBounds ends the input at an unmapped page, so an over-read faults.
func Test_CRC32_StaysInBounds(t *testing.T) {
	t.Parallel()
	c := NewCRC32(0xD5828281)
	for n := range 200 {
		p := guardedTail(t, n)
		require.Equal(t, ^c.update(^uint32(0), p), c.Checksum(p), "%d bytes", n)
	}
}

// Test_ByteSet_StaysInBounds is Test_CRC32_StaysInBounds for the scans.
func Test_ByteSet_StaysInBounds(t *testing.T) {
	t.Parallel()
	digits := NewByteSet(func(c byte) bool { return c >= '0' && c <= '9' })
	for n := 1; n <= 200; n++ {
		p := guardedTail(t, n)
		require.Equal(t, -1, digits.Index(p), "%d bytes", n)
		p[n-1] = '7'
		require.Equal(t, n-1, digits.Index(p), "%d bytes", n)
	}
}

// Test_CopyLowerMask_StaysInBounds is Test_CRC32_StaysInBounds for a kernel that writes, too.
func Test_CopyLowerMask_StaysInBounds(t *testing.T) {
	t.Parallel()
	for n := 1; n <= 200; n++ {
		src, dst, lower := guardedTail(t, n), guardedTail(t, n), guardedTail(t, n)
		copy(src, fill(n, 1))
		want, mask := refCopyLowerMask(src, src[0])
		require.Equal(t, mask, CopyLowerMask(dst, lower, src, src[0]), "%d bytes", n)
		require.Equal(t, src, dst, "%d bytes", n)
		require.Equal(t, want, lower, "%d bytes", n)
	}
}
