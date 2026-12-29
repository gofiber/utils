package utils

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func jsonStringInputs() []string {
	return []string{
		"",
		"plain ascii value",
		"with \"quotes\" and \\backslashes\\",
		"tabs\tnewlines\nreturns\r",
		"controls \x00\x01\x1f\x7f",
		"html <b>bold</b> & more",
		"café naïve 日本語",
		"line\u2028and\u2029separators",
		"invalid \xff\xfe utf8 \xc3(",
		"trailing continuation \xc3",
		strings.Repeat("0123456789abcdef", 8),
		strings.Repeat("x", 7) + "\"" + strings.Repeat("y", 9),
	}
}

func Test_AppendJSONString(t *testing.T) {
	t.Parallel()
	for _, in := range jsonStringInputs() {
		assertJSONStringParity(t, in)
	}

	// Every single byte value agrees with encoding/json.
	for i := range 256 {
		assertJSONStringParity(t, string([]byte{byte(i)}))
	}

	// Appending must preserve existing dst content.
	got := AppendJSONString([]byte(`{"msg":`), "hi \"there\"")
	require.Equal(t, `{"msg":"hi \"there\""`, string(got)) //nolint:testifylint // byte-exact comparison is the contract; JSONEq would hide encoding differences
}

// jsonStringReference is AppendJSONString one rune at a time, with one \ufffd for each
// invalid byte on every Go version. The word scan and the shortcuts for runes have to agree
// with it byte for byte.
func jsonStringReference(s string) string {
	out := []byte{'"'}
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			switch {
			case c == '"' || c == '\\':
				out = append(out, '\\', c)
			case c == '\b':
				out = append(out, `\b`...)
			case c == '\f':
				out = append(out, `\f`...)
			case c == '\n':
				out = append(out, `\n`...)
			case c == '\r':
				out = append(out, `\r`...)
			case c == '\t':
				out = append(out, `\t`...)
			case c < 0x20 || c == '<' || c == '>' || c == '&':
				out = append(out, `\u00`...)
				out = append(out, "0123456789abcdef"[c>>4], "0123456789abcdef"[c&0x0f])
			default:
				out = append(out, c)
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			out = append(out, `\ufffd`...)
		case r == '\u2028':
			out = append(out, `\u2028`...)
		case r == '\u2029':
			out = append(out, `\u2029`...)
		default:
			out = append(out, s[i:i+size]...)
		}
		i += size
	}
	return string(append(out, '"'))
}

func assertJSONStringReference(t *testing.T, in string) {
	t.Helper()
	want := jsonStringReference(in)
	if got := string(AppendJSONString(nil, in)); got != want {
		t.Fatalf("AppendJSONString(%q) = %s, want %s", in, got, want)
	}
	if got := string(AppendJSONString(nil, []byte(in))); got != want {
		t.Fatalf("AppendJSONString([]byte(%q)) = %s, want %s", in, got, want)
	}

	// Append behind a prefix, with room to spare, with exactly enough and with one byte less.
	// The prefix must stay, and if the result fits, nothing may be written behind it, because
	// that capacity may hold the caller's data.
	const (
		prefix = `{"k":`
		canary = 0xA5
	)
	buf := make([]byte, len(prefix)+len(want)+16)
	for _, spare := range []int{len(want) + 8, len(want), len(want) - 1} {
		for i := range buf {
			buf[i] = canary
		}
		copy(buf, prefix)
		got := AppendJSONString(buf[:len(prefix):len(prefix)+spare], in)
		if string(got) != prefix+want {
			t.Fatalf("AppendJSONString(%q, %q) with %d spare bytes = %s, want %s", prefix, in, spare, got, prefix+want)
		}
		behind := len(prefix) + spare
		if spare >= len(want) {
			behind = len(prefix) + len(want)
			if &got[0] != &buf[0] {
				t.Fatalf("AppendJSONString(%q, %q) with %d spare bytes left the buffer it fits in", prefix, in, spare)
			}
		}
		for i := behind; i < len(buf); i++ {
			if buf[i] != canary {
				t.Fatalf("AppendJSONString(%q, %q) with %d spare bytes wrote byte %d, behind its result", prefix, in, spare, i)
			}
		}
	}
}

// The reference itself is json.Marshal wherever Marshal still escapes an invalid byte.
func Test_AppendJSONString_Reference(t *testing.T) {
	t.Parallel()
	probe, err := json.Marshal("\xff")
	require.NoError(t, err)
	marshalEscapes := string(probe) == `"\ufffd"`
	for _, in := range jsonStringInputs() {
		assertJSONStringReference(t, in)
		if marshalEscapes || utf8.ValidString(in) {
			want, err := json.Marshal(in)
			require.NoError(t, err)
			require.Equal(t, string(want), jsonStringReference(in), "input %q", in)
		}
	}
}

// Every byte that is escaped, alone and before each byte that differs from it in the lowest bit
// of a lane test (which a borrow turns into a false mark above a true one), at every position of
// every length around the word and two-word steps.
func Test_AppendJSONString_EveryPosition(t *testing.T) {
	t.Parallel()
	marks := []string{`"`, `\`, "<", ">", "&", "\n", "\t", "\x00", "\x1f", "\x7f", "\x80", "\xff", "\u00e9", "\u65e5", "\u2028", "\U0001f600"}
	decoys := []string{"", "#", "'", "=", "?", "]", " ", "!", "~"}
	for n := 0; n <= 34; n++ {
		for _, fill := range []byte{'a', ' ', '#', ']'} {
			clean := strings.Repeat(string(fill), n)
			assertJSONStringReference(t, clean)
			for at := 0; at <= n; at++ {
				for _, mark := range marks {
					for _, decoy := range decoys {
						assertJSONStringReference(t, clean[:at]+mark+decoy+clean[at:])
					}
					assertJSONStringReference(t, clean[:at]+mark+mark+clean[at:])
				}
			}
		}
	}
}

// Every lead byte with every second byte and a third from the edges of each class: whole, cut
// short, followed by ASCII or by another byte of 0x80 or more, and across a word.
func Test_AppendJSONString_EveryRuneShape(t *testing.T) {
	t.Parallel()
	thirds := []byte{0x00, 'a', 0x7f, 0x80, 0xa7, 0xa8, 0xa9, 0xaa, 0xbf, 0xc0, 0xe2, 0xff}
	for lead := 0x80; lead <= 0xff; lead++ {
		for second := 0; second <= 0xff; second++ {
			for _, third := range thirds {
				seq := string([]byte{byte(lead), byte(second), third})
				assertJSONStringReference(t, seq[:1])
				assertJSONStringReference(t, seq[:2])
				assertJSONStringReference(t, seq)
				assertJSONStringReference(t, seq+"\x80")
				assertJSONStringReference(t, "0123456"+seq+"x")
				assertJSONStringReference(t, "0123456789abc"+seq[:2])
			}
		}
	}
	// Four-byte runes and their malformed neighbors, which plainRune4 tells apart.
	for _, lead := range []byte{0xf0, 0xf1, 0xf3, 0xf4, 0xf5} {
		for _, second := range []byte{0x7f, 0x80, 0x8f, 0x90, 0xbf, 0xc0} {
			for _, third := range []byte{0x7f, 0x80, 0xbf, 0xc0} {
				for _, fourth := range []byte{0x7f, 0x80, 0xbf, 0xc0} {
					seq := string([]byte{lead, second, third, fourth})
					assertJSONStringReference(t, seq)
					assertJSONStringReference(t, "0123"+seq+"\u00e9x")
				}
			}
		}
	}
}

// AppendJSONString only sends appendJSONShort ASCII under 8 bytes with something to escape, and
// anything under 4 bytes that is not plain. It still has to be right for whatever it gets, so
// this tests every shape of rune and every escape in up to 7 bytes, behind a quote, with room
// for none, some and all of the result.
func Test_AppendJSONString_ShortLoop(t *testing.T) {
	t.Parallel()
	pieces := []string{
		"a", "~", `"`, `\`, "<", "&", "\n", "\t", "\b", "\f", "\r", "\x00", "\x1f", "\x7f",
		"\u00e9", "\u65e5", "\u2028", "\u2029", "\U0001f600", "\U0010ffff",
		"\x80", "\xc3", "\xe6\x97", "\xf0\x9f\x98", "\xf4\x90\x80\x80", "\xf0\x80\x80\x80", "\xff",
	}
	var inputs []string
	for _, a := range pieces {
		inputs = append(inputs, a)
		for _, b := range pieces {
			inputs = append(inputs, a+b)
			for _, c := range []string{"x", `"`, "\u00e9", "\xff"} {
				inputs = append(inputs, a+b+c, c+a+b)
			}
		}
	}
	for _, in := range inputs {
		if len(in) > 7 {
			continue
		}
		want := jsonStringReference(in)
		for _, spare := range []int{0, 1, len(want) - 1, len(want) + 8} {
			dst := append(make([]byte, 0, 1+spare), '"')
			if got := string(appendJSONShort(dst, []byte(in))); got != want {
				t.Fatalf("appendJSONShort(%q) with %d spare bytes = %s, want %s", in, spare, got, want)
			}
		}
	}
}

func Benchmark_AppendJSONString(b *testing.B) {
	inputs := []struct {
		name  string
		value string
	}{
		{"clean-2B", "id"},
		{"clean-7B", "message"},
		{"clean-12B", "content-type"},
		{"clean-16B", "GET /index.html"},
		{"clean-64B", strings.Repeat("clean-log", 7) + "x"},
		{"escaped-7B", `{"a":1}`},
		{"escaped-64B", strings.Repeat(`says "hi" `, 6) + "done"},
		{"unicode-6B", "日本"},
		{"unicode-64B", strings.Repeat("café 日本 ", 6) + "end"},
	}
	for _, input := range inputs {
		dst := make([]byte, 0, 3*len(input.value))
		b.Run(input.name+"/fiber", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				AppendJSONString(dst, input.value)
			}
		})
		// A nil dst grows: once for a value without escapes.
		b.Run(input.name+"/fiber-grow", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				AppendJSONString(nil, input.value)
			}
		})
		b.Run(input.name+"/default", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := json.Marshal(input.value); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// Benchmark_AppendJSONString_Mixed appends 1024 values of 1 to 24 bytes in turn, one in eight of
// them with a quote to escape. The lengths change from call to call, as in a real document, so
// the branches on them cannot be learned as they are with a single input.
func Benchmark_AppendJSONString_Mixed(b *testing.B) {
	const letters = "abcdefghijklmnopqrstuvwxyz_-0123456789"
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // a fixed sequence for a benchmark, not a secret
	// A power of two, so that the index wraps with a mask.
	values := make([]string, 1024)
	for i := range values {
		buf := make([]byte, 1+rng.IntN(24))
		for j := range buf {
			buf[j] = letters[rng.IntN(len(letters))]
		}
		if rng.IntN(8) == 0 {
			buf[rng.IntN(len(buf))] = '"'
		}
		values[i] = string(buf)
	}
	dst := make([]byte, 0, 64)
	b.Run("fiber", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			dst = AppendJSONString(dst[:0], values[i&(len(values)-1)])
			i++
		}
	})
	b.Run("default", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			if _, err := json.Marshal(values[i&(len(values)-1)]); err != nil {
				b.Fatal(err)
			}
			i++
		}
	})
}
