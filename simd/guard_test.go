//go:build (amd64 || arm64) && (linux || darwin)

package simd

import (
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

// guardedTail returns a slice of n bytes whose final byte is the last
// readable byte before an unmapped page, plus a cleanup function. Reading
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
