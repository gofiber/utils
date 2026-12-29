package utils

import (
	"bytes"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gofiber/utils/v2/internal/caseconv"
	"github.com/stretchr/testify/require"
)

// Scalar references: oracles and benchmark baselines for the SWAR code.
func refIndexAny2(s string, a, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == a || s[i] == b {
			return i
		}
	}
	return -1
}

func refIndexAny3(s string, a, b, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == a || s[i] == b || s[i] == c {
			return i
		}
	}
	return -1
}

func refIndexFold(s, needle string) int {
	if len(needle) == 0 {
		return 0
	}
	fold := func(c byte) byte {
		if c >= 'A' && c <= 'Z' {
			return c + 'a' - 'A'
		}
		return c
	}
	for i := 0; i+len(needle) <= len(s); i++ {
		ok := true
		for j := 0; j < len(needle); j++ {
			if fold(s[i+j]) != fold(needle[j]) {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

func refIndexNonQuotable(s string) int {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c == '\\' || c == '"' || (c < 0x20 && c != '\t') || c == 0x7f {
			return i
		}
	}
	return -1
}

func Test_IndexAny_Fixed(t *testing.T) {
	t.Parallel()
	require.Equal(t, -1, IndexAny2("", ',', '"'))
	require.Equal(t, 0, IndexAny2(",", ',', '"'))
	require.Equal(t, 3, IndexAny2([]byte("abc,def"), ',', '"'))
	require.Equal(t, 5, IndexAny2("abcde\"fgh,ij", '"', ','))
	require.Equal(t, -1, IndexAny3("abcdefgh", ',', '"', '\\'))
	require.Equal(t, 7, IndexAny3("abcdefg\\", ',', '"', '\\'))
	// Needles 0x00 and >= 0x80 must work exactly.
	require.Equal(t, 2, IndexAny2("ab\x00cd", 0x00, 0x01))
	require.Equal(t, 4, IndexAny2("abcd\xe9f", 0xE9, 0x01))
}

func Test_Search_Randomized(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewSource(7)) //nolint:gosec // deterministic test data

	for range 30000 {
		// Lengths 0..100: every %8 tail, the overlap reads, 2+ IsASCII 32-byte iterations.
		n := rng.Intn(101)
		buf := make([]byte, n)
		for i := range buf {
			if rng.Intn(8) == 0 {
				buf[i] = byte(rng.Intn(256))
			} else {
				buf[i] = "abcDEF,\"\\\x00\x7f\xe9\t :."[rng.Intn(15)]
			}
		}
		s := string(buf)

		a, b, c := byte(rng.Intn(256)), byte(rng.Intn(256)), byte(rng.Intn(256))
		require.Equal(t, refIndexAny2(s, a, b), IndexAny2(s, a, b), "IndexAny2 %q %q %q", s, a, b)
		require.Equal(t, refIndexAny2(s, a, b), IndexAny2(buf, a, b))
		require.Equal(t, refIndexAny3(s, a, b, c), IndexAny3(s, a, b, c), "IndexAny3 %q", s)
		require.Equal(t, refIndexAny3(s, a, b, c), IndexAny3(buf, a, b, c))

		require.Equal(t, refIndexNonQuotable(s), IndexNonQuotable(s), "IndexNonQuotable %q", s)
		require.Equal(t, refIndexNonQuotable(s), IndexNonQuotable(buf))
		require.Equal(t, isASCIIRef(s), IsASCII(s), "IsASCII %q", s)
		require.Equal(t, isASCIIRef(s), IsASCII(buf))

		var needle string
		if n > 0 && rng.Intn(2) == 0 {
			start := rng.Intn(n)
			end := start + rng.Intn(min(n-start, 12)+1)
			needle = s[start:end]
			if rng.Intn(2) == 0 {
				nb := []byte(needle)
				for i := range nb {
					if rng.Intn(2) == 0 {
						if nb[i] >= 'a' && nb[i] <= 'z' {
							nb[i] -= 'a' - 'A'
						} else if nb[i] >= 'A' && nb[i] <= 'Z' {
							nb[i] += 'a' - 'A'
						}
					}
				}
				needle = string(nb)
			}
		} else {
			nb := make([]byte, rng.Intn(12))
			for i := range nb {
				nb[i] = byte(rng.Intn(256))
			}
			needle = string(nb)
		}
		require.Equal(t, refIndexFold(s, needle), IndexFold(s, needle), "IndexFold %q %q", s, needle)
		require.Equal(t, refIndexFold(s, needle), IndexFold(buf, needle))
		require.Equal(t, refIndexFold(s, needle) >= 0, ContainsFold(s, needle))
	}
}

func isASCIIRef(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func Test_IndexFold_Fixed(t *testing.T) {
	t.Parallel()
	require.Equal(t, 0, IndexFold("", ""))
	require.Equal(t, 0, IndexFold("abc", ""))
	require.Equal(t, -1, IndexFold("", "a"))
	require.Equal(t, 0, IndexFold("NO-CACHE", "no-cache"))
	require.Equal(t, 10, IndexFold("max-age=0,No-Cache,private", "no-cache"))
	require.Equal(t, 4, IndexFold([]byte("xyz BeArEr token"), "bearer"))
	// Fold only A-Z/a-z: |0x20 would match CR as '-' and \xc9 as \xe9.
	require.Equal(t, -1, IndexFold("no\rcache", "no-cache"))
	require.Equal(t, -1, IndexFold("NO\rCACHE", "no-cache"))
	require.Equal(t, 0, IndexFold("\xc9abc", "\xc9ABC"))
	require.Equal(t, -1, IndexFold("\xe9abc", "\xc9abc"))
	require.Equal(t, 2, IndexFold("__Proxy-Authorization: basic", "proxy-authorization"))
	require.Equal(t, -1, IndexFold("__Proxy-Authorizatio", "proxy-authorization!"))
	require.Equal(t, 12, IndexFold("aaaaaaaaaaaaNO-CACHE", "no-cache"))
	require.Equal(t, 5, IndexFold("aaaaaGZip", "gzip"))
	// First-byte candidates overrunning the last valid start must not match.
	require.Equal(t, -1, IndexFold("aaaaaaagz", "gzip"))
	require.Equal(t, 0, IndexFold("gZiP, deflate", "GzIp"))
	require.True(t, ContainsFold("Cache-Control: NO-CACHE", "no-cache"))
	require.False(t, ContainsFold("Cache-Control: no\rcache", "no-cache"))
	require.Equal(t, 21, IndexFold("x-real-ip, x-req-id, Proxy-Authorization", "proxy-authorization"))
	require.Equal(t, 7, IndexFold("cookie CONTENT-type: text", "content-type"))
	require.Equal(t, -1, IndexFold("cookie CONTENT-typ: text.", "content-type"))
	require.Equal(t, 12, IndexFold("abcdefghijklTRANSFER-ENCODING", "transfer-encoding"))
	require.Equal(t, 0, IndexFold("authorizatioN", "authorization"))
	require.Equal(t, -1, IndexFold("authorizatio", "authorization"))
	// First candidate in the scalar remainder, where the folded needle is built.
	require.Equal(t, 10, IndexFold("aaaaaaaaaaGZ", "gz"))
	require.Equal(t, -1, IndexFold("aaaaaaaaaaGx", "gz"))
	require.Equal(t, 2, IndexFold("__proxy-authorizatXYZ", "PROXY-AUTHORIZAT"))
	require.Equal(t, -1, IndexFold("__proxy-authorizaQXYZ", "PROXY-AUTHORIZAT"))
}

func requireIndexFold(tb testing.TB, s, needle string) {
	tb.Helper()
	want := refIndexFold(s, needle)
	if got := IndexFold(s, needle); got != want {
		tb.Fatalf("IndexFold(%d bytes, %q) = %d, want %d", len(s), needle, got, want)
	}
	if got := IndexFold([]byte(s), needle); got != want {
		tb.Fatalf("IndexFold(bytes %d, %q) = %d, want %d", len(s), needle, got, want)
	}
}

// Test_IndexFold_Adversarial searches needles that match up to their last bytes at every start, which
// costs len(s)*len(needle)/8 without a bound on failed verifications, at sizes around the Rabin-Karp handover.
func Test_IndexFold_Adversarial(t *testing.T) {
	t.Parallel()
	for _, k := range []int{9, 15, 16, 17, 24, 31, 33, 64, 65, 100, 129, 300} {
		for _, n := range []int{k, k + 1, 2 * k, 200, 1000, 5000} {
			hay := strings.Repeat("a", n)
			for _, needle := range []string{
				strings.Repeat("A", k-1) + "b",
				"b" + strings.Repeat("A", k-1),
				strings.Repeat("A", k/2) + "b" + strings.Repeat("a", k-k/2-1),
				strings.Repeat("A", k),
			} {
				requireIndexFold(t, hay, needle)
				requireIndexFold(t, needle+hay, needle)
				requireIndexFold(t, hay+needle, needle)
				requireIndexFold(t, hay+strings.ToUpper(needle)+hay, needle)
				requireIndexFold(t, strings.Repeat("ab", n/2)+needle, needle)
			}
		}
	}
}

// Test_IndexFold_SmallAlphabet uses four bytes so candidates, partial matches and the Rabin-Karp switch are common.
func Test_IndexFold_SmallAlphabet(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewSource(21)) //nolint:gosec // deterministic test data
	const alphabet = "aAbB"
	random := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = alphabet[rng.Intn(len(alphabet))]
		}
		return string(b)
	}
	for range 8000 {
		hay := random(rng.Intn(500))
		needle := random(9 + rng.Intn(40))
		if len(hay) > len(needle) && rng.Intn(2) == 0 {
			at := rng.Intn(len(hay) - len(needle) + 1)
			hay = hay[:at] + strings.ToUpper(needle) + hay[at+len(needle):]
		}
		requireIndexFold(t, hay, needle)
	}
}

func Test_indexFoldRK(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewSource(5)) //nolint:gosec // deterministic test data
	for range 1200 {
		hay := make([]byte, rng.Intn(80))
		for i := range hay {
			hay[i] = "abAB"[rng.Intn(4)]
		}
		needle := make([]byte, 9+rng.Intn(12))
		for i := range needle {
			needle[i] = "abAB"[rng.Intn(4)]
		}
		for from := 0; from <= len(hay)+2; from++ {
			want := -1
			if from <= len(hay) {
				if i := refIndexFold(string(hay[from:]), string(needle)); i >= 0 {
					want = from + i
				}
			}
			require.Equal(t, want, indexFoldRK(string(hay), from, string(needle)), "%q %q from %d", hay, needle, from)
			require.Equal(t, want, indexFoldRK(hay, from, string(needle)), "bytes %q %q from %d", hay, needle, from)
		}
	}
}

// refHasPrefixFold/refHasSuffixFold reduce to refIndexFold on the clipped window, where 0 means equal.
func refHasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && refIndexFold(s[:len(prefix)], prefix) == 0
}

func refHasSuffixFold(s, suffix string) bool {
	return len(s) >= len(suffix) && refIndexFold(s[len(s)-len(suffix):], suffix) == 0
}

func Test_HasPrefixFold_HasSuffixFold_Fixed(t *testing.T) {
	t.Parallel()
	require.True(t, HasPrefixFold("", ""))
	require.True(t, HasSuffixFold("", ""))
	require.True(t, HasPrefixFold("x", ""))
	require.True(t, HasSuffixFold("x", ""))
	require.False(t, HasPrefixFold("", "a"))
	require.False(t, HasSuffixFold("", "a"))
	require.False(t, HasPrefixFold("bear", "bearer "))
	require.False(t, HasSuffixFold("zip", "gzip"))

	require.True(t, HasPrefixFold("Bearer abc.def", "bearer "))
	require.True(t, HasPrefixFold([]byte("BEARER abc.def"), "bearer "))
	require.False(t, HasPrefixFold("Basic QWxhZGRpbg==", "bearer "))
	require.True(t, HasSuffixFold("application/vnd.api+JSON", "+json"))
	require.True(t, HasSuffixFold([]byte("deflate, GZIP"), "gzip"))
	require.False(t, HasSuffixFold("deflate, GZIPx", "gzip"))

	require.True(t, HasPrefixFold("MULTIPART/FORM-DATA; boundary=X", "multipart/form-data"))
	require.False(t, HasPrefixFold("multipart/form-datX; boundary=X", "multipart/form-data"))
	require.True(t, HasPrefixFold("multipart/form-data", "multipart/form-data"))
	require.True(t, HasSuffixFold("application/ATOM+XML", "atom+xml"))
	require.False(t, HasSuffixFold("application/atomxxml", "atom+xml"))
	require.True(t, HasSuffixFold("PROXY-AUTHORIZATION", "proxy-authorization"))

	require.True(t, HasPrefixFold("GZip", "gzip"))
	require.True(t, HasSuffixFold("GZip", "gzip"))

	require.False(t, HasPrefixFold("no\rcache", "no-cache"))
	require.False(t, HasSuffixFold("xno\rcache", "no-cache"))
	require.True(t, HasPrefixFold("\xc9abcdefgh", "\xc9ABCDEFGH"))
	require.False(t, HasPrefixFold("\xe9abcdefgh", "\xc9abcdefgh"))
	require.True(t, HasSuffixFold("x\xc9abcdefg", "\xc9ABCDEFG"))
	require.False(t, HasSuffixFold("x\xe9abcdefg", "\xc9abcdefg"))
}

func Test_PrefixSuffixFold_Randomized(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewSource(13)) //nolint:gosec // deterministic test data

	for range 30000 {
		n := rng.Intn(41)
		buf := make([]byte, n)
		for i := range buf {
			if rng.Intn(8) == 0 {
				buf[i] = byte(rng.Intn(256))
			} else {
				buf[i] = "abcDEF,\"\\\x00\x7f\xe9\t :."[rng.Intn(15)]
			}
		}
		s := string(buf)

		k := rng.Intn(min(n, 12) + 1)
		var needle []byte
		switch rng.Intn(3) {
		case 0:
			needle = []byte(s[:k])
		case 1:
			needle = []byte(s[n-k:])
		default:
			needle = make([]byte, rng.Intn(12))
			for i := range needle {
				needle[i] = byte(rng.Intn(256))
			}
		}
		for i := range needle {
			if rng.Intn(2) == 0 {
				if needle[i] >= 'a' && needle[i] <= 'z' {
					needle[i] -= 'a' - 'A'
				} else if needle[i] >= 'A' && needle[i] <= 'Z' {
					needle[i] += 'a' - 'A'
				}
			}
		}
		nd := string(needle)

		require.Equal(t, refHasPrefixFold(s, nd), HasPrefixFold(s, nd), "HasPrefixFold %q %q", s, nd)
		require.Equal(t, refHasPrefixFold(s, nd), HasPrefixFold(buf, nd))
		require.Equal(t, refHasSuffixFold(s, nd), HasSuffixFold(s, nd), "HasSuffixFold %q %q", s, nd)
		require.Equal(t, refHasSuffixFold(s, nd), HasSuffixFold(buf, nd))
	}
}

func Test_IndexNonQuotable_Fixed(t *testing.T) {
	t.Parallel()
	require.Equal(t, -1, IndexNonQuotable(""))
	require.Equal(t, -1, IndexNonQuotable("simple filename.txt"))
	require.Equal(t, 4, IndexNonQuotable(`name"quoted`))
	require.Equal(t, 4, IndexNonQuotable(`name\quoted`))
	require.Equal(t, 0, IndexNonQuotable("\x1ftail"))
	require.Equal(t, 7, IndexNonQuotable("abcdefg\x7f"))
	// obs-text (>= 0x80) is quotable.
	require.Equal(t, -1, IndexNonQuotable("caf\xc3\xa9 r\xc3\xa9sum\xc3\xa9.pdf"))
	// HTAB is valid qdtext (RFC 9110): never flagged, even before a control byte.
	require.Equal(t, -1, IndexNonQuotable([]byte("aaaaaaaaa\ttab")))
	require.Equal(t, -1, IndexNonQuotable("a\tb"))
	require.Equal(t, 9, IndexNonQuotable("aaaaaaaa\t\x1f"))
	require.Equal(t, 3, IndexNonQuotable("ab\t\x08cdefgh"))
	// Borrow-stress: obs-text lanes before a quote, a quote just before a control byte.
	require.Equal(t, 7, IndexNonQuotable("\xff\xff\xff\xff\xff\xff\xff\""))
	require.Equal(t, 1, IndexNonQuotable("a\"\x00defgh"))
}

func Test_IndexNonQuotable(t *testing.T) {
	t.Parallel()
	// Every byte value at every position of clean prefixes up to 40 bytes, so each scan shape sees each byte.
	clean := strings.Repeat("abcdefghijklmnopqrstuvwxyz0123456789", 2)
	for n := 0; n <= 40; n++ {
		for c := range 256 {
			for pos := 0; pos <= n; pos++ {
				s := string(slices.Insert([]byte(clean[:n]), pos, byte(c)))
				if got, want := IndexNonQuotable(s), refIndexNonQuotable(s); got != want {
					t.Fatalf("IndexNonQuotable(%q) = %d, want %d", s, got, want)
				}
			}
		}
	}
}

func Test_IsASCII_Fixed(t *testing.T) {
	t.Parallel()
	require.True(t, IsASCII(""))
	require.True(t, IsASCII("plain ascii filename.txt"))
	require.False(t, IsASCII("caf\xc3\xa9"))
	require.False(t, IsASCII([]byte{0x80}))
	require.True(t, IsASCII([]byte{0x7f, 0x00, 'a'}))
	require.False(t, IsASCII("aaaaaaaaaaaaaaa\xff"))
}

func Test_Search_NamedTypes_SIMDDispatch(t *testing.T) {
	t.Parallel()
	// Named types at 32+ bytes take the simd dispatch, whose zero-copy view assumes string/[]byte layouts.
	type headerString string
	type headerBytes []byte
	long := strings.Repeat("x", 40) + ","
	require.Equal(t, 40, IndexAny2(headerString(long), ',', '"'))
	require.Equal(t, 40, IndexAny2(headerBytes(long), ',', '"'))
	require.Equal(t, 40, IndexAny3(headerString(long), ',', '"', '\\'))
	require.Equal(t, 40, IndexAny3(headerBytes(long), ',', '"', '\\'))
	require.Equal(t, 40, IndexNonQuotable(headerString(long[:40]+"\\")))
	require.Equal(t, 40, IndexNonQuotable(headerBytes(long[:40]+"\\")))
	require.True(t, IsASCII(headerString(long)))
	require.True(t, IsASCII(headerBytes(long)))
	require.False(t, IsASCII(headerString(long+"\xe9")))
	require.False(t, IsASCII(headerBytes(long+"\xe9")))
}

var benchSizes = []int{7, 8, 16, 32, 64, 512}

func benchInput(size, needleAt int, needle byte) string {
	b := make([]byte, size)
	for i := range b {
		b[i] = 'a' + byte(i%23)
	}
	if needleAt >= 0 && needleAt < size {
		b[needleAt] = needle
	}
	return string(b)
}

func Benchmark_IndexAny2(b *testing.B) {
	for _, size := range benchSizes {
		s := benchInput(size, size-1, ',')
		b.Run(FormatInt(int64(size))+"B/swar", func(b *testing.B) {
			b.SetBytes(int64(size))
			var r int
			for b.Loop() {
				r = IndexAny2(s, ',', '"')
			}
			_ = r
		})
		b.Run(FormatInt(int64(size))+"B/scalar", func(b *testing.B) {
			b.SetBytes(int64(size))
			var r int
			for b.Loop() {
				r = refIndexAny2(s, ',', '"')
			}
			_ = r
		})
		b.Run(FormatInt(int64(size))+"B/stdlib-indexany", func(b *testing.B) {
			b.SetBytes(int64(size))
			var r int
			for b.Loop() {
				r = strings.IndexAny(s, ",\"")
			}
			_ = r
		})
	}
}

func Benchmark_IndexAny3(b *testing.B) {
	for _, size := range benchSizes {
		s := benchInput(size, size-1, ';')
		b.Run(FormatInt(int64(size))+"B/swar", func(b *testing.B) {
			b.SetBytes(int64(size))
			var r int
			for b.Loop() {
				r = IndexAny3(s, ';', '"', '\\')
			}
			_ = r
		})
		b.Run(FormatInt(int64(size))+"B/scalar", func(b *testing.B) {
			b.SetBytes(int64(size))
			var r int
			for b.Loop() {
				r = refIndexAny3(s, ';', '"', '\\')
			}
			_ = r
		})
	}
}

func Benchmark_IndexFold(b *testing.B) {
	headers := map[string]string{
		"miss-8B":   "max-age=",
		"miss-32B":  "max-age=31536000, must-revalidat",
		"hit-32B":   "max-age=0, private, No-CaChE, mu",
		"miss-64B":  strings.Repeat("max-age=31536000", 4),
		"hit-tail":  "max-age=31536000, immutable, private, stale-if-error, NO-CACHE",
		"miss-512B": strings.Repeat("max-age=31536000", 32),
	}
	longNeedle := map[string]string{
		"long-miss-64B": strings.Repeat("max-age=31536000", 4),
		"long-hit-64B":  "max-age=31536000, immutable, Proxy-Authorization: basic aaaa",
	}
	for name, s := range headers {
		b.Run(name+"/swar", func(b *testing.B) {
			b.SetBytes(int64(len(s)))
			var r int
			for b.Loop() {
				r = IndexFold(s, "no-cache")
			}
			_ = r
		})
		b.Run(name+"/scalar", func(b *testing.B) {
			b.SetBytes(int64(len(s)))
			var r int
			for b.Loop() {
				r = refIndexFold(s, "no-cache")
			}
			_ = r
		})
	}
	adversarial := map[string]string{
		"adversarial-64KiB": strings.Repeat("a", 64<<10),
		"adversarial-1MiB":  strings.Repeat("a", 1<<20),
	}
	for name, s := range adversarial {
		needle := strings.Repeat("A", 63) + "b"
		b.Run(name+"/swar", func(b *testing.B) {
			b.SetBytes(int64(len(s)))
			var r int
			for b.Loop() {
				r = IndexFold(s, needle)
			}
			_ = r
		})
	}
	for name, s := range longNeedle {
		b.Run(name+"/swar", func(b *testing.B) {
			b.SetBytes(int64(len(s)))
			var r int
			for b.Loop() {
				r = IndexFold(s, "proxy-authorization")
			}
			_ = r
		})
		b.Run(name+"/scalar", func(b *testing.B) {
			b.SetBytes(int64(len(s)))
			var r int
			for b.Loop() {
				r = refIndexFold(s, "proxy-authorization")
			}
			_ = r
		})
	}
}

// Test_foldEqualWords checks every pair of bytes in every lane against the fold table, next to
// lanes that fold alike and next to one that only looks like a case pair.
func Test_foldEqualWords(t *testing.T) {
	t.Parallel()
	const upper, lower = uint64('Q') * 0x0101010101010101, uint64('q') * 0x0101010101010101
	table := caseconv.ToLowerTable
	for lane := range 8 {
		shift := 8 * lane
		other := 8 * ((lane + 3) % 8)
		for a := range 256 {
			for b := range 256 {
				x := upper&^(0xFF<<shift) | uint64(a)<<shift
				y := lower&^(0xFF<<shift) | uint64(b)<<shift
				if got, want := foldEqualWords(x, y), table[a] == table[b]; got != want {
					t.Fatalf("foldEqualWords(%#x, %#x) = %v, want %v", x, y, got, want)
				}
				// '[' and '{' differ only in the case bit but are not letters.
				x = x&^(0xFF<<other) | '['<<other
				y = y&^(0xFF<<other) | '{'<<other
				if foldEqualWords(x, y) {
					t.Fatalf("foldEqualWords(%#x, %#x) = true", x, y)
				}
			}
		}
	}
}

// Test_foldNeedle compares the packed needle with a byte loop for every length it takes.
func Test_foldNeedle(t *testing.T) {
	t.Parallel()
	src := "aZ[9\x80-Q{\xc9z@m`\xffK" // letters, their neighbors and bytes that must not fold
	for k := 1; k <= 8; k++ {
		for start := 0; start+k <= len(src); start++ {
			needle := src[start : start+k]
			var want uint64
			for j := k - 1; j >= 0; j-- {
				want = want<<8 | uint64(caseconv.ToLowerTable[needle[j]])
			}
			require.Equal(t, want, foldNeedle(needle), "needle %q", needle)
		}
	}
}

// Test_HasPrefixSuffixFold_Lengths covers every needle length around the word paths, with a
// case-flipped twin and a changed byte at every position.
func Test_HasPrefixSuffixFold_Lengths(t *testing.T) {
	t.Parallel()
	base := "Bearer-Token: x7 [aZ]"
	for k := 0; k <= len(base); k++ {
		needle := base[:k]
		flipped := []byte(needle)
		for i, c := range flipped {
			if lc := c | 0x20; lc >= 'a' && lc <= 'z' {
				flipped[i] = c ^ 0x20
			}
		}
		for _, pad := range []string{"", "-", "padding-of-13"} {
			require.True(t, HasPrefixFold(string(flipped)+pad, needle), "len %d pad %q", k, pad)
			require.True(t, HasSuffixFold(pad+string(flipped), needle), "len %d pad %q", k, pad)
			require.True(t, HasPrefixFold(append(flipped[:k:k], pad...), needle), "len %d pad %q", k, pad)
			require.True(t, HasSuffixFold(append([]byte(pad), flipped...), needle), "len %d pad %q", k, pad)
			for i := range k {
				for _, c := range []byte{'!', '[', '{', '@', '`', 0x00, 0x80, 0xFF, flipped[i] ^ 0x01} {
					mutated := append([]byte(nil), flipped...)
					mutated[i] = c
					s := string(mutated) + pad
					require.Equal(t, refHasPrefixFold(s, needle), HasPrefixFold(s, needle), "len %d pos %d byte %#x", k, i, c)
					s = pad + string(mutated)
					require.Equal(t, refHasSuffixFold(s, needle), HasSuffixFold(s, needle), "len %d pos %d byte %#x", k, i, c)
				}
			}
		}
	}
}

func Benchmark_HasPrefixFold(b *testing.B) {
	cases := []struct {
		name   string
		s      string
		prefix string
	}{
		{"bearer-hit", "Bearer abc.def.ghi.jkl.mno.pqr", "bearer "},
		{"bearer-miss", "Basic QWxhZGRpbjpvcGVuIHNlc2FtZQ==", "bearer "},
		{"text-hit", "TEXT/HTML; charset=utf-8", "text/"},
		{"multipart-hit", "MULTIPART/FORM-DATA; boundary=X-BOUNDARY", "multipart/form-data"},
		{"multipart-miss", "application/x-www-form-urlencoded", "multipart/form-data"},
	}
	for _, tc := range cases {
		b.Run(tc.name+"/fiber", func(b *testing.B) {
			b.SetBytes(int64(len(tc.prefix)))
			var r bool
			for b.Loop() {
				r = HasPrefixFold(tc.s, tc.prefix)
			}
			_ = r
		})
		b.Run(tc.name+"/default", func(b *testing.B) {
			b.SetBytes(int64(len(tc.prefix)))
			var r bool
			for b.Loop() {
				r = len(tc.s) >= len(tc.prefix) && strings.EqualFold(tc.s[:len(tc.prefix)], tc.prefix)
			}
			_ = r
		})
	}
}

func Benchmark_HasSuffixFold(b *testing.B) {
	cases := []struct {
		name   string
		s      string
		suffix string
	}{
		{"gzip-hit", "deflate, br, GZIP", "gzip"},
		{"gzip-miss", "deflate, br, zstd", "gzip"},
		{"json-hit", "application/vnd.api+JSON", "+json"},
		{"atomxml-hit", "application/ATOM+XML", "atom+xml"},
		{"charset-miss", "text/html; charset=utf-8", "charset=iso-8859-1"},
	}
	for _, tc := range cases {
		b.Run(tc.name+"/fiber", func(b *testing.B) {
			b.SetBytes(int64(len(tc.suffix)))
			var r bool
			for b.Loop() {
				r = HasSuffixFold(tc.s, tc.suffix)
			}
			_ = r
		})
		b.Run(tc.name+"/default", func(b *testing.B) {
			b.SetBytes(int64(len(tc.suffix)))
			var r bool
			for b.Loop() {
				r = len(tc.s) >= len(tc.suffix) && strings.EqualFold(tc.s[len(tc.s)-len(tc.suffix):], tc.suffix)
			}
			_ = r
		})
	}
}

func Benchmark_IsASCII(b *testing.B) {
	for _, size := range benchSizes {
		s := benchInput(size, -1, 0)
		b.Run(FormatInt(int64(size))+"B/swar", func(b *testing.B) {
			b.SetBytes(int64(size))
			var r bool
			for b.Loop() {
				r = IsASCII(s)
			}
			_ = r
		})
		b.Run(FormatInt(int64(size))+"B/scalar", func(b *testing.B) {
			b.SetBytes(int64(size))
			var r bool
			for b.Loop() {
				r = isASCIIRef(s)
			}
			_ = r
		})
	}
}

func Benchmark_IndexNonQuotable(b *testing.B) {
	for _, size := range benchSizes {
		s := benchInput(size, -1, 0)
		b.Run(FormatInt(int64(size))+"B/swar", func(b *testing.B) {
			b.SetBytes(int64(size))
			var r int
			for b.Loop() {
				r = IndexNonQuotable(s)
			}
			_ = r
		})
		b.Run(FormatInt(int64(size))+"B/scalar", func(b *testing.B) {
			b.SetBytes(int64(size))
			var r int
			for b.Loop() {
				r = refIndexNonQuotable(s)
			}
			_ = r
		})
	}
}

func Test_IndexAny_StdlibParity(t *testing.T) {
	t.Parallel()
	needles := [][3]byte{
		{'a', 'b', 'c'},
		{0x00, 0x01, 0x02},
		{0x7f, 0x80, 0x81},
		{0xff, 0xfe, 0x7e},
		{'"', '\\', '\t'},
		{0x80, 0x80, 0x80},
	}
	for _, nd := range needles {
		a, b, c := nd[0], nd[1], nd[2]
		// Fillers near the needles in value or bit pattern, which an inexact SWAR zero-lane test confuses.
		fillers := []byte{0x00, 0x7f, 0x80, 0xff, a ^ 0x80, a + 1, a - 1, b ^ 1, c + 1, 'x'}
		for n := 0; n <= 70; n++ {
			for _, f := range fillers {
				base := bytes.Repeat([]byte{f}, n)
				requireIndexAny(t, base, a, b, c)
				for pos := range n {
					for _, planted := range []byte{a, b, c} {
						h := bytes.Clone(base)
						h[pos] = planted
						requireIndexAny(t, h, a, b, c)
						for later := pos + 1; later < min(n, pos+3); later++ {
							h2 := bytes.Clone(h)
							h2[later] = a
							requireIndexAny(t, h2, a, b, c)
						}
					}
				}
			}
		}
	}
}

// requireIndexAny compares IndexAny2/3 with the earliest bytes.IndexByte hit, and for ASCII needles
// with the stdlib IndexAny.
func requireIndexAny(tb testing.TB, h []byte, a, b, c byte) {
	tb.Helper()
	earliest := func(idx ...int) int {
		best := -1
		for _, i := range idx {
			if i >= 0 && (best < 0 || i < best) {
				best = i
			}
		}
		return best
	}
	hs := string(h)
	want2 := earliest(bytes.IndexByte(h, a), bytes.IndexByte(h, b))
	want3 := earliest(want2, bytes.IndexByte(h, c))
	if a < utf8.RuneSelf && b < utf8.RuneSelf && c < utf8.RuneSelf {
		if std := bytes.IndexAny(h, string([]byte{a, b})); std != want2 {
			tb.Fatalf("bytes.IndexAny(%q, %q%q) = %d, but the earliest IndexByte is %d", h, a, b, std, want2)
		}
		if std := strings.IndexAny(hs, string([]byte{a, b, c})); std != want3 {
			tb.Fatalf("strings.IndexAny(%q, %q%q%q) = %d, but the earliest IndexByte is %d", h, a, b, c, std, want3)
		}
	}
	if got := IndexAny2(h, a, b); got != want2 {
		tb.Fatalf("IndexAny2(len %d, %#x, %#x) = %d, want %d", len(h), a, b, got, want2)
	}
	if got := IndexAny2(hs, a, b); got != want2 {
		tb.Fatalf("IndexAny2(string len %d, %#x, %#x) = %d, want %d", len(h), a, b, got, want2)
	}
	if got := IndexAny3(h, a, b, c); got != want3 {
		tb.Fatalf("IndexAny3(len %d, %#x, %#x, %#x) = %d, want %d", len(h), a, b, c, got, want3)
	}
	if got := IndexAny3(hs, a, b, c); got != want3 {
		tb.Fatalf("IndexAny3(string len %d, %#x, %#x, %#x) = %d, want %d", len(h), a, b, c, got, want3)
	}
}

// Test_Fold_StdlibParity_Exhaustive checks the folded searches against stdlib on lower-cased copies,
// over small alphabets with both cases and the bytes next to the letter ranges.
func Test_Fold_StdlibParity_Exhaustive(t *testing.T) {
	t.Parallel()
	check := func(s, needle string) {
		t.Helper()
		ls, ln := strings.ToLower(s), strings.ToLower(needle)
		want := strings.Index(ls, ln)
		if got := IndexFold(s, needle); got != want {
			t.Fatalf("IndexFold(%q, %q) = %d, want %d", s, needle, got, want)
		}
		if got := IndexFold([]byte(s), needle); got != want {
			t.Fatalf("IndexFold(bytes %q, %q) = %d, want %d", s, needle, got, want)
		}
		if got := ContainsFold(s, needle); got != (want >= 0) {
			t.Fatalf("ContainsFold(%q, %q) = %v, want %v", s, needle, got, want >= 0)
		}
		if got, want := HasPrefixFold(s, needle), strings.HasPrefix(ls, ln); got != want {
			t.Fatalf("HasPrefixFold(%q, %q) = %v, want %v", s, needle, got, want)
		}
		if got, want := HasSuffixFold(s, needle), strings.HasSuffix(ls, ln); got != want {
			t.Fatalf("HasSuffixFold(%q, %q) = %v, want %v", s, needle, got, want)
		}
		if got, want := EqualFold(s, needle), strings.EqualFold(s, needle); got != want {
			t.Fatalf("EqualFold(%q, %q) = %v, want %v", s, needle, got, want)
		}
	}

	forEachString("aA@[-", 5, func(s string) {
		forEachString("aA@[-", 3, func(needle string) { check(s, needle) })
	})
	forEachString("aA", 12, func(s string) {
		forEachString("aA", 6, func(needle string) { check(s, needle) })
	})
	long := "abcdefghijklmnopqrstuvwxyz"
	for n := 0; n <= len(long); n++ {
		for start := 0; start+n <= len(long); start++ {
			needle := long[start : start+n]
			check(strings.ToUpper(long)+"-"+long, needle)
			check(long[:start]+strings.ToUpper(needle)+long[start+n:], needle)
			check(long, strings.ToUpper(needle))
		}
	}
}
