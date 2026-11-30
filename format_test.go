package utils

import (
	"math"
	"math/rand"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_FormatUint(t *testing.T) {
	t.Parallel()
	tests := []uint64{
		0, 1, 9, 10, 11, 99, 100, 101, 999, 1000,
		12345, 123456789, 9999999999,
		math.MaxUint32, math.MaxUint64,
	}
	for _, tt := range tests {
		expected := strconv.FormatUint(tt, 10)
		result := FormatUint(tt)
		require.Equal(t, expected, result, "FormatUint(%d)", tt)
	}
}

func Test_FormatInt(t *testing.T) {
	t.Parallel()
	tests := []int64{
		0, 1, -1, 9, -9, 10, -10, 99, -99, 100, -100,
		12345, -12345, 123456789, -123456789,
		math.MaxInt32, math.MinInt32,
		math.MaxInt64, math.MinInt64,
	}
	for _, tt := range tests {
		expected := strconv.FormatInt(tt, 10)
		result := FormatInt(tt)
		require.Equal(t, expected, result, "FormatInt(%d)", tt)
	}
}

func Test_FormatUint32(t *testing.T) {
	t.Parallel()
	tests := []uint32{0, 1, 99, 100, 12345, math.MaxUint32}
	for _, tt := range tests {
		expected := strconv.FormatUint(uint64(tt), 10)
		result := FormatUint32(tt)
		require.Equal(t, expected, result, "FormatUint32(%d)", tt)
	}
}

func Test_FormatInt32(t *testing.T) {
	t.Parallel()
	tests := []int32{0, 1, -1, 99, -99, math.MaxInt32, math.MinInt32}
	for _, tt := range tests {
		expected := strconv.FormatInt(int64(tt), 10)
		result := FormatInt32(tt)
		require.Equal(t, expected, result, "FormatInt32(%d)", tt)
	}
}

func Test_FormatUint16(t *testing.T) {
	t.Parallel()
	tests := []uint16{0, 1, 99, 100, 12345, math.MaxUint16}
	for _, tt := range tests {
		expected := strconv.FormatUint(uint64(tt), 10)
		result := FormatUint16(tt)
		require.Equal(t, expected, result, "FormatUint16(%d)", tt)
	}
}

func Test_FormatInt16(t *testing.T) {
	t.Parallel()
	tests := []int16{0, 1, -1, 99, -99, math.MaxInt16, math.MinInt16}
	for _, tt := range tests {
		expected := strconv.FormatInt(int64(tt), 10)
		result := FormatInt16(tt)
		require.Equal(t, expected, result, "FormatInt16(%d)", tt)
	}
}

func Test_FormatUint8(t *testing.T) {
	t.Parallel()
	tests := []uint8{0, 1, 99, 100, math.MaxUint8}
	for _, tt := range tests {
		expected := strconv.FormatUint(uint64(tt), 10)
		result := FormatUint8(tt)
		require.Equal(t, expected, result, "FormatUint8(%d)", tt)
	}
}

func Test_FormatInt8(t *testing.T) {
	t.Parallel()
	tests := []int8{0, 1, -1, 99, -99, math.MaxInt8, math.MinInt8}
	for _, tt := range tests {
		expected := strconv.FormatInt(int64(tt), 10)
		result := FormatInt8(tt)
		require.Equal(t, expected, result, "FormatInt8(%d)", tt)
	}
}

func Test_AppendUint(t *testing.T) {
	t.Parallel()
	tests := []uint64{0, 1, 99, 100, 12345, 123456789, math.MaxUint64}
	for _, tt := range tests {
		expected := strconv.AppendUint([]byte("prefix"), tt, 10)
		result := AppendUint([]byte("prefix"), tt)
		require.Equal(t, expected, result, "AppendUint(%d)", tt)
	}
}

func Test_AppendInt(t *testing.T) {
	t.Parallel()
	tests := []int64{0, 1, -1, 99, -99, 100, -100, 12345, -12345, math.MaxInt64, math.MinInt64}
	for _, tt := range tests {
		expected := strconv.AppendInt([]byte("prefix"), tt, 10)
		result := AppendInt([]byte("prefix"), tt)
		require.Equal(t, expected, result, "AppendInt(%d)", tt)
	}
}

func Test_AppendInt_SmallNegativeCache(t *testing.T) {
	t.Parallel()
	// Test all small negative integers that should use the cache (-1 to -99)
	for i := int64(-1); i >= -99; i-- {
		t.Run(strconv.FormatInt(i, 10), func(t *testing.T) {
			t.Parallel()
			expected := strconv.AppendInt([]byte("prefix"), i, 10)
			result := AppendInt([]byte("prefix"), i)
			require.Equal(t, expected, result)
		})
	}
	// Verify boundary: -100 should NOT use the cache
	t.Run("boundary/-100", func(t *testing.T) {
		t.Parallel()
		expected := strconv.AppendInt([]byte("prefix"), -100, 10)
		result := AppendInt([]byte("prefix"), -100)
		require.Equal(t, expected, result)
	})
}

// Benchmarks

func Benchmark_FormatUint(b *testing.B) {
	inputs := []struct {
		name  string
		value uint64
	}{
		{"small", 42},
		{"hundreds", 404},
		{"medium", 123456789},
		{"large", math.MaxUint64},
	}

	for _, input := range inputs {
		b.Run(input.name+"/fiber", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				FormatUint(input.value)
			}
		})
		b.Run(input.name+"/strconv", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				strconv.FormatUint(input.value, 10)
			}
		})
	}
}

func Benchmark_FormatInt(b *testing.B) {
	inputs := []struct {
		name  string
		value int64
	}{
		{"small_pos", 42},
		{"small_neg", -42},
		{"hundreds_pos", 404},
		{"medium_pos", 123456789},
		{"medium_neg", -123456789},
		{"large_pos", math.MaxInt64},
		{"large_neg", math.MinInt64},
	}

	for _, input := range inputs {
		b.Run(input.name+"/fiber", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				FormatInt(input.value)
			}
		})
		b.Run(input.name+"/strconv", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				strconv.FormatInt(input.value, 10)
			}
		})
	}
}

func Benchmark_FormatUint32(b *testing.B) {
	input := uint32(123456789)

	b.Run("fiber", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			FormatUint32(input)
		}
	})
	b.Run("strconv", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			strconv.FormatUint(uint64(input), 10)
		}
	})
}

func Benchmark_FormatInt32(b *testing.B) {
	input := int32(-123456789)

	b.Run("fiber", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			FormatInt32(input)
		}
	})
	b.Run("strconv", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			strconv.FormatInt(int64(input), 10)
		}
	})
}

func Benchmark_FormatUint16(b *testing.B) {
	input := uint16(12345)

	b.Run("fiber", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			FormatUint16(input)
		}
	})
	b.Run("strconv", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			strconv.FormatUint(uint64(input), 10)
		}
	})
}

func Benchmark_FormatInt16(b *testing.B) {
	input := int16(-12345)

	b.Run("fiber", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			FormatInt16(input)
		}
	})
	b.Run("strconv", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			strconv.FormatInt(int64(input), 10)
		}
	})
}

func Benchmark_FormatUint8(b *testing.B) {
	input := uint8(255)

	b.Run("fiber", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			FormatUint8(input)
		}
	})
	b.Run("strconv", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			strconv.FormatUint(uint64(input), 10)
		}
	})
}

func Benchmark_FormatInt8(b *testing.B) {
	input := int8(-128)

	b.Run("fiber", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			FormatInt8(input)
		}
	})
	b.Run("strconv", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			strconv.FormatInt(int64(input), 10)
		}
	})
}

func Benchmark_AppendUint(b *testing.B) {
	input := uint64(123456789)
	dst := make([]byte, 0, 32)

	b.Run("fiber", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			AppendUint(dst, input)
		}
	})
	b.Run("strconv", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			strconv.AppendUint(dst, input, 10)
		}
	})
}

func Benchmark_AppendInt(b *testing.B) {
	inputs := []struct {
		name  string
		value int64
	}{
		{"small_neg", -42},
		{"medium_neg", -123456789},
		{"status", 200},
		{"port", 8080},
	}
	dst := make([]byte, 0, 32)

	for _, input := range inputs {
		b.Run(input.name+"/fiber", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				AppendInt(dst, input.value)
			}
		})
		b.Run(input.name+"/strconv", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				strconv.AppendInt(dst, input.value, 10)
			}
		})
	}
}

// Test_Format_SmallAllocatesNothing is not parallel: AllocsPerRun needs nothing else allocating.
// Up to 999, and down to -99, a decimal string is a piece of a table.
func Test_Format_SmallAllocatesNothing(t *testing.T) {
	var sink string
	for _, n := range []int64{0, 7, 10, 99, 100, 200, 404, 999, -1, -99} {
		want := strconv.FormatInt(n, 10)
		boxed := any(int(n)) // ahead of the measurement: boxing an int of 256 or more allocates
		forms := map[string]func() string{
			"FormatInt":   func() string { return FormatInt(n) },
			"FormatInt32": func() string { return FormatInt32(int32(n)) },
			"FormatInt16": func() string { return FormatInt16(int16(n)) },
			"ToString":    func() string { return ToString(boxed) },
		}
		if n >= 0 {
			forms["FormatUint"] = func() string { return FormatUint(uint64(n)) }
			forms["FormatUint32"] = func() string { return FormatUint32(uint32(n)) }
			forms["FormatUint16"] = func() string { return FormatUint16(uint16(n)) }
		}
		for name, form := range forms {
			require.InDelta(t, 0, testing.AllocsPerRun(20, func() { sink = form() }), 0, "%s(%d)", name, n)
			require.Equal(t, want, sink, "%s(%d)", name, n)
		}
	}
	// One more digit, or a sign before three, is a string of its own.
	require.InDelta(t, 1, testing.AllocsPerRun(20, func() { sink = FormatInt(1000) }), 0)
	require.InDelta(t, 1, testing.AllocsPerRun(20, func() { sink = FormatInt(-100) }), 0)
}

func Test_UintDigits_IntDigits(t *testing.T) {
	t.Parallel()
	checkU := func(n uint64) {
		t.Helper()
		require.Equal(t, len(strconv.FormatUint(n, 10)), uintDigits(n), "n=%d", n)
	}
	for n := range uint64(100000) {
		checkU(n)
	}
	// Every power-of-ten boundary up to the uint64 limit.
	p := uint64(1)
	for range 20 {
		checkU(p - 1)
		checkU(p)
		checkU(p + 1)
		if p > math.MaxUint64/10 {
			break
		}
		p *= 10
	}
	checkU(math.MaxUint64)

	for n := int64(-100000); n < 100000; n++ {
		require.Equal(t, len(strconv.FormatInt(n, 10)), intDigits(n), "n=%d", n)
	}
	require.Equal(t, 20, intDigits(math.MinInt64))
	require.Equal(t, 19, intDigits(math.MaxInt64))
}

// Test_Format_Sweep pins the formatters to strconv over a dense sweep, every decimal and group boundary, and a random spread.
func Test_Format_Sweep(t *testing.T) {
	t.Parallel()
	// The sweep runs hundreds of thousands of values, so it compares directly instead of through require.
	eq := func(name, got, want string) {
		t.Helper()
		if got != want {
			t.Fatalf("%s: got %q, want %q", name, got, want)
		}
	}
	check := func(n uint64) {
		t.Helper()
		want := strconv.FormatUint(n, 10)
		eq("FormatUint", FormatUint(n), want)
		eq("AppendUint", string(AppendUint([]byte("x"), n))[1:], want)
		if n <= math.MaxUint32 {
			eq("FormatUint32", FormatUint32(uint32(n)), want)
		}
		if n <= math.MaxUint16 {
			eq("FormatUint16", FormatUint16(uint16(n)), want)
		}
		if n <= math.MaxInt64 {
			i := int64(n)
			neg := strconv.FormatInt(-i, 10)
			eq("FormatInt", FormatInt(i), want)
			eq("FormatInt", FormatInt(-i), neg)
			eq("AppendInt", string(AppendInt([]byte("x"), -i))[1:], neg)
		}
		if n <= math.MaxInt32 {
			i := int32(n)
			eq("FormatInt32", FormatInt32(i), want)
			eq("FormatInt32", FormatInt32(-i), strconv.FormatInt(int64(-i), 10))
		}
		if n <= math.MaxInt16 {
			i := int16(n)
			eq("FormatInt16", FormatInt16(i), want)
			eq("FormatInt16", FormatInt16(-i), strconv.FormatInt(int64(-i), 10))
		}
	}

	for n := range uint64(300_000) {
		check(n)
	}
	for _, p := range pow10 {
		check(p - 1)
		check(p)
		check(p + 1)
	}
	for _, n := range []uint64{
		99999999, 100000000, 100000001, // one lane group
		9999999999999999, 10000000000000000, 10000000000000001, // two lane groups
		math.MaxUint16, math.MaxInt16, math.MaxUint32, math.MaxInt32,
		math.MaxInt64, math.MaxInt64 + 1, math.MaxUint64,
		1844674407370955161, 1844674407370955162, // largest top groups
	} {
		check(n)
	}
	require.Equal(t, "-9223372036854775808", FormatInt(math.MinInt64))
	require.Equal(t, "-9223372036854775808", string(AppendInt(nil, math.MinInt64)))
	require.Equal(t, "-2147483648", FormatInt32(math.MinInt32))
	require.Equal(t, "-32768", FormatInt16(math.MinInt16))

	// A deterministic pseudo-random spread: a few values at every bit length.
	rng := rand.New(rand.NewSource(1)) //nolint:gosec // deterministic test data
	for range 20000 {
		x := rng.Uint64()
		check(x)
		check(x >> (x % 64))
	}
}

// AppendUint and AppendInt store five digits and more into dst as words where it has room for
// them. With more room than the result takes, with exactly that and with one byte less, behind
// a prefix: the prefix stays, the result is strconv's, it stays in the array that it fits in,
// and no byte behind it is written, in capacity that may hold bytes of the caller's.
func Test_Append_Capacity(t *testing.T) {
	t.Parallel()
	const (
		prefix = "id="
		canary = 0xA5
	)
	buf := make([]byte, len(prefix)+20+1+16)
	check := func(name, want string, appendTo func(dst []byte) []byte) {
		t.Helper()
		for _, spare := range []int{len(want) + 9, len(want), len(want) - 1, 0} {
			for i := range buf {
				buf[i] = canary
			}
			copy(buf, prefix)
			got := appendTo(buf[: len(prefix) : len(prefix)+spare])
			if string(got) != prefix+want {
				t.Fatalf("%s with %d spare bytes = %q, want %q", name, spare, got, prefix+want)
			}
			behind := len(prefix) // a dst that has to grow keeps its spare capacity as it was
			if spare >= len(want) {
				behind = len(prefix) + len(want)
				if &got[0] != &buf[0] {
					t.Fatalf("%s with %d spare bytes left the array that it fits in", name, spare)
				}
			}
			for i := behind; i < len(buf); i++ {
				if buf[i] != canary {
					t.Fatalf("%s with %d spare bytes wrote byte %d, behind its result", name, spare, i)
				}
			}
		}
	}
	checkValue := func(n uint64) {
		t.Helper()
		check("AppendUint", strconv.FormatUint(n, 10), func(dst []byte) []byte { return AppendUint(dst, n) })
		if n <= math.MaxInt64 {
			check("AppendInt", strconv.FormatInt(int64(n), 10), func(dst []byte) []byte { return AppendInt(dst, int64(n)) })
			check("AppendInt", strconv.FormatInt(-int64(n), 10), func(dst []byte) []byte { return AppendInt(dst, -int64(n)) })
		}
	}

	for n := range uint64(12_000) {
		checkValue(n)
	}
	// Every count of digits at its first and last value, and the values around each lane group.
	for _, p := range pow10 {
		for _, n := range []uint64{p - 1, p, p + 1, p * 5, p*9 + p/3} {
			checkValue(n)
		}
	}
	for _, n := range []uint64{
		99999999, 100000000, 100000001, 1234500000, 100000000_00000001,
		9999999999999999, 10000000000000000, 10000000000000001,
		math.MaxInt32, math.MaxUint32, math.MaxInt64, math.MaxInt64 + 1, math.MaxUint64,
	} {
		checkValue(n)
	}
	check("AppendInt", "-9223372036854775808", func(dst []byte) []byte { return AppendInt(dst, math.MinInt64) })
	rng := rand.New(rand.NewSource(2)) //nolint:gosec // deterministic test data
	for range 4000 {
		x := rng.Uint64()
		checkValue(x >> (x % 64))
	}
}

// Test_Append_GrowsOnce is not parallel: AllocsPerRun needs nothing else allocating. A dst
// without room for a value grows once, whatever part of the value it still has room for, and
// one with room for all of it does not grow. A sign appended on its own grows a full dst to as
// little as 8 bytes, and the digits behind it would grow it a second time.
func Test_Append_GrowsOnce(t *testing.T) {
	var sink []byte
	backing := make([]byte, 64)
	// What growing once allocates is measured, not assumed: it is what strconv takes to append
	// to a dst that is full.
	full := backing[:8:8]
	once := testing.AllocsPerRun(20, func() { sink = strconv.AppendInt(full, -1, 10) })
	require.Equal(t, "-1", string(sink[8:]))
	check := func(name, want string, appendTo func(dst []byte) []byte) {
		t.Helper()
		for _, used := range []int{0, 4, 9} {
			for spare := 0; spare <= len(want); spare++ {
				dst := backing[: used : used+spare]
				allocs := testing.AllocsPerRun(5, func() { sink = appendTo(dst) })
				if string(sink[used:]) != want {
					t.Fatalf("%s behind %d bytes with %d spare = %q, want %q", name, used, spare, sink[used:], want)
				}
				wantAllocs := once
				if spare == len(want) {
					wantAllocs = 0
				}
				if allocs != wantAllocs {
					t.Fatalf("%s(%s) behind %d bytes with %d spare: %v allocations, want %v", name, want, used, spare, allocs, wantAllocs)
				}
			}
		}
	}
	// Every count of digits, with and without a sign.
	for _, p := range pow10 {
		check("AppendUint", strconv.FormatUint(p, 10), func(dst []byte) []byte { return AppendUint(dst, p) })
		if p <= math.MaxInt64 {
			check("AppendInt", strconv.FormatInt(int64(p), 10), func(dst []byte) []byte { return AppendInt(dst, int64(p)) })
			check("AppendInt", strconv.FormatInt(-int64(p), 10), func(dst []byte) []byte { return AppendInt(dst, -int64(p)) })
		}
	}
	check("AppendInt", "-9223372036854775808", func(dst []byte) []byte { return AppendInt(dst, math.MinInt64) })
	require.InDelta(t, once, testing.AllocsPerRun(20, func() { sink = AppendInt(nil, -10000000) }), 0)
}

// The narrow formatters have tables and shortcuts of their own.
func Test_Format_StrconvParity_Exhaustive(t *testing.T) {
	t.Parallel()
	appended := func(prefix string, got []byte, want string) bool {
		return string(got) == prefix+want
	}
	checkSigned := func(n int64, narrowest int) {
		t.Helper()
		want := strconv.FormatInt(n, 10)
		if narrowest <= 8 {
			if got := FormatInt8(int8(n)); got != want {
				t.Fatalf("FormatInt8(%d) = %q, want %q", n, got, want)
			}
		}
		if narrowest <= 16 {
			if got := FormatInt16(int16(n)); got != want {
				t.Fatalf("FormatInt16(%d) = %q, want %q", n, got, want)
			}
		}
		if got := FormatInt32(int32(n)); got != want {
			t.Fatalf("FormatInt32(%d) = %q, want %q", n, got, want)
		}
		if got := FormatInt(n); got != want {
			t.Fatalf("FormatInt(%d) = %q, want %q", n, got, want)
		}
		if !appended("", AppendInt(nil, n), want) || !appended("x", AppendInt([]byte("x"), n), want) {
			t.Fatalf("AppendInt(%d) differs from %q", n, want)
		}
		if got := ToString(n); got != want {
			t.Fatalf("ToString(%d) = %q, want %q", n, got, want)
		}
	}
	checkUnsigned := func(n uint64, narrowest int) {
		t.Helper()
		want := strconv.FormatUint(n, 10)
		if narrowest <= 8 {
			if got := FormatUint8(uint8(n)); got != want {
				t.Fatalf("FormatUint8(%d) = %q, want %q", n, got, want)
			}
		}
		if narrowest <= 16 {
			if got := FormatUint16(uint16(n)); got != want {
				t.Fatalf("FormatUint16(%d) = %q, want %q", n, got, want)
			}
		}
		if got := FormatUint32(uint32(n)); got != want {
			t.Fatalf("FormatUint32(%d) = %q, want %q", n, got, want)
		}
		if got := FormatUint(n); got != want {
			t.Fatalf("FormatUint(%d) = %q, want %q", n, got, want)
		}
		if !appended("", AppendUint(nil, n), want) || !appended("x", AppendUint([]byte("x"), n), want) {
			t.Fatalf("AppendUint(%d) differs from %q", n, want)
		}
		if got := ToString(n); got != want {
			t.Fatalf("ToString(%d) = %q, want %q", n, got, want)
		}
	}

	for n := math.MinInt16; n <= math.MaxInt16; n++ {
		narrowest := 16
		if n >= math.MinInt8 && n <= math.MaxInt8 {
			narrowest = 8
		}
		checkSigned(int64(n), narrowest)
	}
	for n := 0; n <= math.MaxUint16; n++ {
		narrowest := 16
		if n <= math.MaxUint8 {
			narrowest = 8
		}
		checkUnsigned(uint64(n), narrowest)
	}
}
