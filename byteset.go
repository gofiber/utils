package utils

import (
	"github.com/gofiber/utils/v2/internal/unsafeconv"
	"github.com/gofiber/utils/v2/simd"
)

// IndexIn returns the index of the first byte of s that is in set, or -1.
func IndexIn[S byteSeq](s S, set *simd.ByteSet) int {
	return set.Index(unsafeconv.Bytes(s))
}

// IndexNotIn returns the index of the first byte of s that is not in set, or -1: s consists of the
// bytes of set if there is none.
func IndexNotIn[S byteSeq](s S, set *simd.ByteSet) int {
	return set.IndexNot(unsafeconv.Bytes(s))
}
