//go:build 386 || arm

// Package hugeslice is the longest slice there is, for the 32-bit tests.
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

// Get returns the test binary's one slice of math.MaxInt32 zero bytes, or skips the test unless
// GOFIBER_TEST_HUGE_SLICES is set: it takes 2 GiB of address space. It must not be written.
func Get(t testing.TB) []byte {
	t.Helper()
	if os.Getenv("GOFIBER_TEST_HUGE_SLICES") == "" {
		t.Skip("set GOFIBER_TEST_HUGE_SLICES=1 to scan a slice of math.MaxInt32 bytes")
	}
	once.Do(func() {
		buf = make([]byte, math.MaxInt32)
		// The slice is half of a 32-bit address space and is never freed. At the collector's
		// usual pace the heap may double before the next cycle, which is all the space there is:
		// the limit makes it collect in time, whatever the tests after this one allocate. A
		// limit that is lower already, as GOMEMLIMIT sets one, stays: this one is never a raise.
		debug.SetMemoryLimit(min(debug.SetMemoryLimit(-1), math.MaxInt32+1<<30))
	})
	return buf
}
