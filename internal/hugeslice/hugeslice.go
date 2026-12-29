//go:build 386 || arm

// Package hugeslice provides the longest possible slice for the 32-bit tests.
package hugeslice

import (
	"math"
	"os"
	"runtime/debug"
	"sync"
	"testing"
)

var (
	once sync.Once
	buf  []byte
)

// Get returns a slice of math.MaxInt32 zero bytes that the whole test binary shares and must not
// write to. It takes 2 GiB of address space, so the test is skipped unless
// GOFIBER_TEST_HUGE_SLICES is set.
func Get(t testing.TB) []byte {
	t.Helper()
	if os.Getenv("GOFIBER_TEST_HUGE_SLICES") == "" {
		t.Skip("set GOFIBER_TEST_HUGE_SLICES=1 to scan a slice of math.MaxInt32 bytes")
	}
	once.Do(func() {
		buf = make([]byte, math.MaxInt32)
		// The slice takes half of a 32-bit address space and is never freed. At its usual pace
		// the collector may let the heap double before the next cycle, which would use up all of
		// it. The limit makes it collect in time, whatever later tests allocate. A lower limit
		// that is already set, for example by GOMEMLIMIT, stays.
		debug.SetMemoryLimit(min(debug.SetMemoryLimit(-1), math.MaxInt32+1<<30))
	})
	return buf
}
