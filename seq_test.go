package utils

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// refSplitTrim is the reference for SplitTrimSeq: split, trim, drop empties.
func refSplitTrim(s string, sep byte) []string {
	var out []string
	for part := range strings.SplitSeq(s, string(sep)) {
		if part = TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func splitTrimSamples() []string {
	return []string{
		"",
		",",
		" , ,",
		"\t,\r\n",
		"a",
		" a ",
		"a,b",
		"a, b ,c",
		",,a,,",
		"a,",
		",a",
		"gzip, deflate, br",
		"text/html;q=0.9, */*;q=0.8",
		"keep-alive,\tUpgrade",
		" leading, trailing ",
		"no separator at all",
	}
}

func Test_SplitTrimSeq(t *testing.T) {
	t.Parallel()
	for _, in := range splitTrimSamples() {
		for _, sep := range []byte{',', ';', ' '} {
			want := refSplitTrim(in, sep)
			var got []string
			for elem := range SplitTrimSeq(in, sep) {
				got = append(got, elem)
			}
			require.Equal(t, want, got, "SplitTrimSeq(%q, %q)", in, sep)

			var gotBytes []string
			for elem := range SplitTrimSeq([]byte(in), sep) {
				gotBytes = append(gotBytes, string(elem))
			}
			require.Equal(t, want, gotBytes, "SplitTrimSeq(%q, %q) bytes", in, sep)
		}
	}

	// Breaking out of the loop stops the iteration after the first element.
	count := 0
	seq := SplitTrimSeq("a, b, c", ',')
	for elem := range seq {
		require.Equal(t, "a", elem)
		count++
		break
	}
	require.Equal(t, 1, count)

	// A retained sequence starts over on every traversal, even after a break.
	for range 2 {
		var got []string
		for elem := range seq {
			got = append(got, elem)
		}
		require.Equal(t, []string{"a", "b", "c"}, got)
	}

	// Elements alias the input rather than copying it.
	in := []byte(" gzip , br")
	for elem := range SplitTrimSeq(in, ',') {
		require.Same(t, &in[1], &elem[0])
		break
	}
}

// countSplitTrimSeq and countSplitSeq range outside the b.Loop body, which
// disables inlining for calls made directly inside it.
func countSplitTrimSeq(s string, sep byte) int {
	n := 0
	for range SplitTrimSeq(s, sep) {
		n++
	}
	return n
}

func countSplitSeq(s, sep string) int {
	n := 0
	for part := range strings.SplitSeq(s, sep) {
		if TrimSpace(part) != "" {
			n++
		}
	}
	return n
}

func Benchmark_SplitTrimSeq(b *testing.B) {
	inputs := []struct {
		name  string
		value string
	}{
		{"accept-encoding", "gzip, deflate, br"},
		{"accept", "text/html, application/xhtml+xml, application/xml;q=0.9, image/avif, image/webp, */*;q=0.8"},
	}
	var count int
	for _, input := range inputs {
		b.Run(input.name+"/fiber", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				count += countSplitTrimSeq(input.value, ',')
			}
		})
		b.Run(input.name+"/default", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				count += countSplitSeq(input.value, ",")
			}
		})
	}
	_ = count
}

// Test_SplitTrimSeq_StdlibParity compares SplitTrimSeq with strings.SplitSeq plus TrimSpace, with
// empty elements dropped.
func Test_SplitTrimSeq_StdlibParity(t *testing.T) {
	t.Parallel()
	for _, sep := range []byte{',', ';', ' ', '\t', 'a', 0x00, 0xff} {
		alphabet := string([]byte{sep, ' ', '\t', '\n', '"', 'a'})
		forEachString(alphabet, 6, func(s string) {
			var want []string
			for part := range strings.SplitSeq(s, string([]byte{sep})) {
				if part = strings.TrimSpace(part); part != "" {
					want = append(want, part)
				}
			}
			var got, gotBytes []string
			for elem := range SplitTrimSeq(s, sep) {
				got = append(got, elem)
			}
			for elem := range SplitTrimSeq([]byte(s), sep) {
				gotBytes = append(gotBytes, string(elem))
			}
			if strings.Join(got, "\x00") != strings.Join(want, "\x00") || len(got) != len(want) {
				t.Fatalf("SplitTrimSeq(%q, %#x) = %q, want %q", s, sep, got, want)
			}
			if strings.Join(gotBytes, "\x00") != strings.Join(want, "\x00") || len(gotBytes) != len(want) {
				t.Fatalf("SplitTrimSeq(bytes %q, %#x) = %q, want %q", s, sep, gotBytes, want)
			}
		})
	}
}
