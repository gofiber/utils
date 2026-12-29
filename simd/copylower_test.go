package simd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// refCopyLowerMask is what CopyLowerMask writes to lower, and returns, a byte at a time.
func refCopyLowerMask(src []byte, c byte) (lower []byte, mask uint64) { //nolint:nonamedreturns // the pair reads better named
	lower = bytes.Clone(src)
	for i, b := range src {
		if b == c && i < 64 {
			mask |= 1 << i
		}
		if b >= 'A' && b <= 'Z' {
			lower[i] = b + 'a' - 'A'
		}
	}
	return lower, mask
}

// Test_CopyLowerMask covers every length around the steps of the kernels, and every byte value in each of the steps, also
// as the one looked for.
func Test_CopyLowerMask(t *testing.T) {
	t.Parallel()
	const c = '/'
	for name, run := range map[string]func(dst, lower, src []byte, c byte) uint64{
		"kernel": CopyLowerMask, "generic": copyLowerMaskGeneric,
	} {
		for _, n := range []int{1, 5, 9, 20, 40, 70} {
			for b := range 256 {
				checkCopyLowerMask(t, name, run, bytes.Repeat([]byte{byte(b)}, n), 0, byte(b))
			}
		}
		for n := range 200 {
			for seed := range uint64(12) {
				src := fill(n, seed<<8|uint64(n))
				for i := range src {
					if src[i]%3 == 0 {
						src[i] = c
					}
				}
				for ahead := range 20 {
					checkCopyLowerMask(t, name, run, src, ahead, c)
				}
			}
		}
	}
	require.Zero(t, CopyLowerMask(nil, nil, nil, c))
	short, long := make([]byte, 3, 8), make([]byte, 4) // spare capacity does not count
	require.Panics(t, func() { CopyLowerMask(short, long, []byte("path"), c) })
	require.Panics(t, func() { CopyLowerMask(long, short, []byte("path"), c) })
	require.Equal(t, make([]byte, 3), short, "written ahead of the panic")
	require.Equal(t, make([]byte, 4), long, "written ahead of the panic")
}

// checkCopyLowerMask compares run with refCopyLowerMask, and looks for writes next to its outputs. With ahead, src lies
// in the buffer of dst, which starts that many bytes less one ahead of it.
func checkCopyLowerMask(t *testing.T, name string, run func(dst, lower, src []byte, c byte) uint64, src []byte, ahead int, c byte) {
	t.Helper()
	const margin = 20
	n := len(src)
	if n == 0 {
		return
	}
	want, mask := refCopyLowerMask(src, c)
	dst, lower := bytes.Repeat([]byte{0xEE}, n+2*margin), bytes.Repeat([]byte{0xEE}, n+2*margin)
	in := src
	if ahead > 0 {
		in = dst[margin+ahead-1:][:n]
		copy(in, src)
	}
	require.Equal(t, mask, run(dst[margin:][:n], lower[margin:][:n], in, c), "%s of %q", name, src)
	require.Equal(t, src, dst[margin:][:n], "%s: dst, %d ahead", name, ahead)
	require.Equal(t, want, lower[margin:][:n], "%s: lower of %q", name, src)
	require.Equal(t, 2*margin, bytes.Count(lower[:margin], []byte{0xEE})+bytes.Count(lower[margin+n:], []byte{0xEE}), "%s wrote past %d bytes", name, n)
	require.Equal(t, margin, bytes.Count(dst[:margin], []byte{0xEE}), "%s wrote ahead of dst", name)
}
