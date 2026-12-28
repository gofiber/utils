package utils

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gofiber/utils/v2/simd"
)

func Test_IndexIn_IndexNotIn(t *testing.T) {
	t.Parallel()
	digits := simd.NewByteSet(func(c byte) bool { return c >= '0' && c <= '9' })
	for _, tt := range []struct {
		s         string
		in, notIn int
	}{
		{s: "", in: -1, notIn: -1},
		{s: "7", in: 0, notIn: -1},
		{s: "port 8080", in: 5, notIn: 0},
		{s: "20261228 is a date, and long enough for a kernel", in: 0, notIn: 8},
	} {
		require.Equal(t, tt.in, IndexIn(tt.s, digits), tt.s)
		require.Equal(t, tt.in, IndexIn([]byte(tt.s), digits), tt.s)
		require.Equal(t, tt.notIn, IndexNotIn(tt.s, digits), tt.s)
		require.Equal(t, tt.notIn, IndexNotIn([]byte(tt.s), digits), tt.s)
	}
}
