package caseconv

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/require"
)

// refLower and refUpper are the scalar ASCII folds every test measures against;
// bytes >= 0x80 pass through, as both the tables and the kernels promise.
func refLower(b []byte) []byte {
	out := make([]byte, len(b))
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return out
}

func refUpper(b []byte) []byte {
	out := make([]byte, len(b))
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		out[i] = c
	}
	return out
}

func refFirstIndex(b []byte, lo, hi byte) int {
	for i, c := range b {
		if c >= lo && c <= hi {
			return i
		}
	}
	return -1
}

// assertCaseParity runs the whole interface over one input. The randomized and
// fuzz tests share it.
//
// Expected results are computed before each call, and src is compared with an
// untouched copy afterwards. The converters promise only to read src. An illegal
// write there would itself be a case fold, so a reference computed afterwards
// would match the corrupted input and miss the bug.
func assertCaseParity(t *testing.T, src []byte) {
	t.Helper()

	untouched := append([]byte(nil), src...)
	wantLower, wantUpper := refLower(src), refUpper(src)
	wantUp, wantLow := refFirstIndex(src, 'A', 'Z'), refFirstIndex(src, 'a', 'z')

	iUp, iLow := FirstUpperIndex(src), FirstLowerIndex(src)
	require.Equal(t, wantUp, iUp, "FirstUpperIndex(%q)", src)
	require.Equal(t, wantLow, iLow, "FirstLowerIndex(%q)", src)

	// The From converters require a word of input and the scanner's own index.
	if len(src) >= WordLen {
		if iUp >= 0 {
			require.Equal(t, string(wantLower), string(ToLowerFrom(src, iUp)), "ToLowerFrom(%q, %d)", src, iUp)
			require.Equal(t, string(untouched), string(src), "ToLowerFrom wrote through src")
		}
		if iLow >= 0 {
			require.Equal(t, string(wantUpper), string(ToUpperFrom(src, iLow)), "ToUpperFrom(%q, %d)", src, iLow)
			require.Equal(t, string(untouched), string(src), "ToUpperFrom wrote through src")
		}
	}

	// The converters themselves, for both kinds of input: a copy when a letter
	// changes, the input itself when none does.
	gotLower, gotUpper := ToLowerBytes(src), ToUpperBytes(src)
	require.Equal(t, string(wantLower), string(gotLower), "ToLowerBytes(%q)", untouched)
	require.Equal(t, string(wantUpper), string(gotUpper), "ToUpperBytes(%q)", untouched)
	require.Equal(t, string(wantLower), ToLowerString(string(src)), "ToLowerString(%q)", untouched)
	require.Equal(t, string(wantUpper), ToUpperString(string(src)), "ToUpperString(%q)", untouched)
	require.Equal(t, string(untouched), string(src), "ToLower or ToUpper wrote through src")
	if len(src) > 0 {
		require.Equal(t, iUp < 0, &gotLower[0] == &src[0], "ToLower(%q) returns its input only if nothing changes", untouched)
		require.Equal(t, iLow < 0, &gotUpper[0] == &src[0], "ToUpper(%q) returns its input only if nothing changes", untouched)
	}

	lowered := append([]byte(nil), src...)
	ToLowerInPlace(lowered)
	require.Equal(t, string(wantLower), string(lowered), "ToLowerInPlace(%q)", untouched)

	uppered := append([]byte(nil), src...)
	ToUpperInPlace(uppered)
	require.Equal(t, string(wantUpper), string(uppered), "ToUpperInPlace(%q)", untouched)
}

// Test_CaseConv_Randomized covers sub-word inputs, every %WordLen tail, the
// block loop and its overlapping tail, with non-ASCII bytes mixed in.
func Test_CaseConv_Randomized(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewSource(42)) //nolint:gosec // deterministic test data

	for range 4000 {
		src := make([]byte, rng.Intn(101))
		for i := range src {
			src[i] = byte(rng.Intn(256))
		}
		assertCaseParity(t, src)
	}
}

// Test_CaseConv_Lengths walks every length with the changing byte at every
// position, so each word and block offset is the first change once and the
// overlapping tail store meets every residue. The letter-free filler has a byte
// >= 0x80 in every word: without MatchRangeMask's high-bit clear, 0xE9 falsely
// matches 'a'..'z' and this fails.
func Test_CaseConv_Lengths(t *testing.T) {
	t.Parallel()

	for n := range 71 {
		base := make([]byte, n)
		for i := range base {
			base[i] = "40-\xe9/~:9"[i%8] // no letters at all, incl. >= 0x80
		}
		// The untouched filler drives both scanners to -1.
		assertCaseParity(t, base)

		for pos := range n {
			lo := append([]byte(nil), base...)
			lo[pos] = 'A' + byte(pos%26)
			if pos+1 < n {
				lo[pos+1] = 0xE9
			}
			assertCaseParity(t, lo)

			up := append([]byte(nil), base...)
			up[pos] = 'a' + byte(pos%26)
			if pos+1 < n {
				up[pos+1] = 0xE9
			}
			assertCaseParity(t, up)
		}
	}
}

// Test_ConvertFrom_PrefixIsTakenOnTrust checks the prefix skip. No call within
// the contract can show it, because there the skipped bytes are unchanged either
// way. So these calls pass a first above the true first change, which the doc
// warns mis-converts, and fail if the alignment or prefix copy is dropped. The
// results are not a clean unconverted prefix, because the overlapping tail store
// folds src back over part of it.
func Test_ConvertFrom_PrefixIsTakenOnTrust(t *testing.T) {
	t.Parallel()

	// The tail store folds src[n-WordLen:n] over dst, so only byte 0 survives.
	require.Equal(t, "Aaaaaaaab", string(ToLowerFrom([]byte("AAAAAAAAB"), WordLen)))
	require.Equal(t, "aAAAAAAAB", string(ToUpperFrom([]byte("aaaaaaaab"), WordLen)))

	// An unaligned first aligns down, so its whole word folds after all.
	require.Equal(t, "aaaaaaaab", string(ToLowerFrom([]byte("AAAAAAAAB"), WordLen-1)))
	require.Equal(t, "AAAAAAAAB", string(ToUpperFrom([]byte("aaaaaaaab"), WordLen-1)))
}

// FuzzCaseConv is the property test AGENTS.md asks for in bit-twiddling code.
// The seeds cover the word and block boundaries and have non-ASCII bytes at word
// lengths and above, where the kernels do the folding instead of the tables.
func FuzzCaseConv(f *testing.F) {
	f.Add([]byte(""))
	f.Add([]byte("a"))
	f.Add([]byte("Content-Type"))
	f.Add([]byte("0123456A"))
	f.Add([]byte("0123456789abcdefghijklmnopqrstuvW"))
	f.Add([]byte("\xe9A\xe9a"))
	f.Add([]byte("0123456789\xe9\xc3\xa9ABCDEFGHIJKLMNOPQRST"))
	f.Add([]byte("\xffA\xff\xffBCDEFGH\x80ijklmnop\x7f"))
	f.Add([]byte("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"))
	f.Fuzz(func(t *testing.T, src []byte) {
		assertCaseParity(t, src)
	})
}
