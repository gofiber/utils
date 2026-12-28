package simd

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Test_ByteSet looks for bytes of one kind among bytes of the other, inside and outside of sets over
// all 256 values. The planted ones go in from the end, so that the first of many has to be found.
func Test_ByteSet(t *testing.T) {
	t.Parallel()
	for seed, size := range []int{0, 3, 60, 128, 200, 253, 256} {
		dice := fill(256, uint64(seed)+1)
		member := func(c byte) bool { return int(dice[c]) < size }
		set := NewByteSet(member)

		var outside, inside []byte
		for c := range 256 {
			require.Equal(t, member(byte(c)), set.Contains(byte(c)), "%#x", c)
			if member(byte(c)) {
				inside = append(inside, byte(c))
			} else {
				outside = append(outside, byte(c))
			}
		}
		for _, tt := range []struct {
			index        func(p []byte) int
			name         string
			skip, wanted []byte
		}{
			{name: "Index", index: set.Index, skip: outside, wanted: inside},
			{name: "IndexNot", index: set.IndexNot, skip: inside, wanted: outside},
		} {
			for n := 0; n <= 130 && len(tt.skip) > 0; n++ {
				p := make([]byte, n)
				for i := range p {
					p[i] = tt.skip[(i+n)%len(tt.skip)]
				}
				require.Equal(t, -1, tt.index(p), "%s, %d bytes, set of %d", tt.name, n, len(inside))
				for i := n - 1; i >= 0 && len(tt.wanted) > 0; i-- {
					p[i] = tt.wanted[(i+n)%len(tt.wanted)]
					require.Equal(t, i, tt.index(p), "%s, %d bytes, set of %d", tt.name, n, len(inside))
				}
			}
		}
	}
}
