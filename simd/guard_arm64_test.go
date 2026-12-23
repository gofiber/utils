//go:build arm64 && (linux || darwin)

package simd

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Test_NEONKernels_StayInBounds puts the input's last byte before an unmapped page, so an over-read faults.
func Test_NEONKernels_StayInBounds(t *testing.T) {
	t.Parallel()
	for n := MinLen; n <= 200; n++ {
		buf := guardedTail(t, n)
		for i := range buf {
			buf[i] = byte('a' + i%23)
		}
		require.Equal(t, -1, memchr2NEON(buf, 'z', 'y'), "len %d", n)
		require.Equal(t, -1, memchr3NEON(buf, 'z', 'y', 'x'), "len %d", n)
		for offset := 1; offset <= n-MinLen; offset++ {
			require.Equal(t, -1, memchrPairNEON(buf, 'z', 'y', offset), "len %d offset %d", n, offset)
		}

		buf[n-1] = 'z'
		require.Equal(t, n-1, memchr2NEON(buf, 'y', 'z'), "len %d", n)
		require.Equal(t, n-1, memchr3NEON(buf, 'x', 'y', 'z'), "len %d", n)
	}
}
