//go:build gc

package utils

import (
	"unsafe"
)

// mayBeNilPointer reports whether v's data word is nil, as it is for a nil pointer. A nil map,
// func, chan or one-pointer struct matches too, and nilReceiverString tells them apart. This relies
// on the gc interface layout. nilPointerReflect is exact but takes +2.4 to +4.2 ns (benchstat
// -count=10, Xeon 2.3 GHz).
func mayBeNilPointer(v any) bool {
	// #nosec G103
	return (*[2]unsafe.Pointer)(unsafe.Pointer(&v))[1] == nil
}
