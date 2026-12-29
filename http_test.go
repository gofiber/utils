// ⚡️ Fiber is an Express inspired web framework written in Go with ☕️
// 🤖 Github Repository: https://github.com/gofiber/fiber
// 📌 API Documentation: https://docs.gofiber.io

package utils

import (
	"mime"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_GetMIME(t *testing.T) {
	t.Parallel()
	res := GetMIME(".json")
	require.Equal(t, "application/json", res)

	res = GetMIME(".xml")
	require.Equal(t, "application/xml", res)

	res = GetMIME("xml")
	require.Equal(t, "application/xml", res)

	res = GetMIME("unknown")
	require.Equal(t, MIMEOctetStream, res)

	res = GetMIME(".zst")
	require.Equal(t, "application/zstd", res)

	res = GetMIME("zst")
	require.Equal(t, "application/zstd", res)

	res = GetMIME("cbor")
	require.Equal(t, "application/cbor", res)

	res = GetMIME("PNG")
	require.Equal(t, "image/png", res)

	res = GetMIME(".JSON")
	require.Equal(t, "application/json", res)

	res = GetMIME("")
	require.Empty(t, res)

	err := mime.AddExtensionType(".mjs", "application/javascript")
	if err == nil {
		res = GetMIME(".mjs")
		require.Equal(t, "application/javascript", res)
	}
	require.NoError(t, err)

	require.Equal(t, "application/json", GetMIME(".JSON"))
	require.Equal(t, MIMEOctetStream, GetMIME("  .json"))
}

func Test_GetMIME_FallbackWithoutParameters(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ ext, registered, want string }{
		// mime appends "; charset=utf-8" to a text type on its own
		{ext: ".utilstext", registered: "text/x-utils", want: "text/x-utils"},
		{ext: ".utilscharset", registered: "text/x-utils-cs; charset=iso-8859-1", want: "text/x-utils-cs"},
		{ext: ".utilsquoted", registered: `multipart/x-utils; boundary="a;b"`, want: "multipart/x-utils"},
		{ext: ".utilsspace", registered: "application/x-utils ; q=1", want: "application/x-utils"},
	} {
		require.NoError(t, mime.AddExtensionType(tc.ext, tc.registered))
		require.Equal(t, tc.want, GetMIME(tc.ext))
		require.Equal(t, tc.want, GetMIME(tc.ext[1:]))
	}
}

func Benchmark_GetMIME(b *testing.B) {
	var res string
	b.Run("fiber", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			res = GetMIME(".xml")
			res = GetMIME(".txt")
			res = GetMIME(".png")
			res = GetMIME(".exe")
			res = GetMIME(".json")
		}
		require.Equal(b, "application/json", res)
	})
	b.Run("default", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			res = mime.TypeByExtension(".xml")
			res = mime.TypeByExtension(".txt")
			res = mime.TypeByExtension(".png")
			res = mime.TypeByExtension(".exe")
			res = mime.TypeByExtension(".json")
		}
		require.Equal(b, "application/json", res)
	})
}

func Test_ParseVendorSpecificContentType(t *testing.T) {
	t.Parallel()

	cType := ParseVendorSpecificContentType("application/json")
	require.Equal(t, "application/json", cType)

	cType = ParseVendorSpecificContentType("multipart/form-data; boundary=abc123")
	require.Equal(t, "multipart/form-data; boundary=abc123", cType)

	cType = ParseVendorSpecificContentType("application/vnd.api+json; version=1")
	require.Equal(t, "application/json", cType)
	cType = ParseVendorSpecificContentType("application/vnd.dummy+x-www-form-urlencoded")
	require.Equal(t, "application/x-www-form-urlencoded", cType)

	cType = ParseVendorSpecificContentType("something invalid")
	require.Equal(t, "something invalid", cType)

	cType = ParseVendorSpecificContentType("application/vnd.custom+xml; charset=utf-8")
	require.Equal(t, "application/xml", cType)

	cType = ParseVendorSpecificContentType("text/vnd.example+plain")
	require.Equal(t, "text/plain", cType)

	cType = ParseVendorSpecificContentType("aaaaaaaaaaa/vnd.api+json")
	require.Equal(t, "aaaaaaaaaaa/json", cType)

	cType = ParseVendorSpecificContentType("application/vnd.test+json;boundary=test")
	require.Equal(t, "application/json", cType)

	cType = ParseVendorSpecificContentType("application/vnd.api+json+extra; param=value")
	require.Equal(t, "application/json+extra", cType)

	cType = ParseVendorSpecificContentType("application/json; charset=utf-8+extra")
	require.Equal(t, "application/json", cType)

	require.Empty(t, ParseVendorSpecificContentType(""))
	require.Equal(t, "+", ParseVendorSpecificContentType("+"))
	require.Equal(t, ";", ParseVendorSpecificContentType(";"))
	require.Equal(t, "/", ParseVendorSpecificContentType("/"))

	cType = ParseVendorSpecificContentType("multipart/form-data; boundary=dart-http-boundary-ZnVy.ICWq+7HOdsHqWxCFa8g3D.KAhy+Y0sYJ_lBADypu8po3_X")
	require.Equal(t, "multipart/form-data", cType)

	cType = ParseVendorSpecificContentType("multipart/form-data")
	require.Equal(t, "multipart/form-data", cType)

	cType = ParseVendorSpecificContentType("application/vnd.api+json; version=1")
	require.Equal(t, "application/json", cType)

	cType = ParseVendorSpecificContentType("application/vnd.api+json")
	require.Equal(t, "application/json", cType)

	// Upper case is parsed only with case-insensitive matching.
	cType = ParseVendorSpecificContentType("APPLICATION/VND.API+JSON")
	require.Equal(t, "APPLICATION/JSON", cType)

	cType = ParseVendorSpecificContentType("APPLICATION/VND.API+JSON", true)
	require.Equal(t, "application/json", cType)

	cType = ParseVendorSpecificContentType("application/vnd.dummy+x-www-form-urlencoded")
	require.Equal(t, "application/x-www-form-urlencoded", cType)

	cType = ParseVendorSpecificContentType("something invalid")
	require.Equal(t, "something invalid", cType)

	cType = ParseVendorSpecificContentType("invalid+withoutSlash")
	require.Equal(t, "invalid+withoutSlash", cType)
}

// Test_ParseVendorSpecificContentType_Malformed covers types without the
// expected shape. A '/' was once spliced in from the parameters or from behind
// the '+', and whitespace before a ';' was kept.
func Test_ParseVendorSpecificContentType_Malformed(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		input    string
		expected string
		desc     string
	}{
		{"application/vnd.api+json ; charset=utf-8", "application/json", "space before the semicolon"},
		{"application/vnd.api+json\t;charset=utf-8", "application/json", "tab before the semicolon"},
		{"application/vnd.api+json ", "application/json", "trailing space"},
		{"application/vnd.api+json \t ; v=1", "application/json", "mixed whitespace"},
		{"text/vnd.example+plain ; v=1", "text/plain", "whitespace with a type of its own"},
		{"application/vnd.api+ ;v=1", "application/", "nothing left of the suffix"},
		{"a+b/c", "a+b/c", "plus before the slash"},
		{"+/", "+/", "plus and slash only"},
		{"x+y; z=a/b", "x+y; z=a/b", "slash only in the parameters"},
		{"x+y/z; a=b", "x+y/z; a=b", "plus in the type"},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.expected, ParseVendorSpecificContentType(tc.input), "input: %q", tc.input)
			require.LessOrEqual(t, len(ParseVendorSpecificContentType(tc.input)), len(tc.input), "the result is never longer than the input")

			upper := strings.ToUpper(tc.input)
			want := strings.ToLower(tc.expected)
			if tc.expected == tc.input {
				want = upper
			}
			require.Equal(t, want, ParseVendorSpecificContentType(upper, true), "upper case, input: %q", upper)
		})
	}
}

func Test_ParseVendorSpecificContentType_IndexByteOptimization(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		input    string
		expected string
		desc     string
	}{
		{"application/vnd.api+json", "application/json", "plus in middle"},
		{"+json", "+json", "plus at start, no slash"},
		{"application/+json", "application/json", "plus after slash"},
		{"application/json;charset=utf-8", "application/json;charset=utf-8", "semicolon after content type"},
		{";charset=utf-8", ";charset=utf-8", "semicolon at start"},
		{"application/vnd.api+json;version=1", "application/json", "plus before semicolon"},
		{"application/json", "application/json", "normal content type with slash"},
		{"applicationjson", "applicationjson", "no slash in content type"},
		{"app/vnd.test+data/extra", "app/data/extra", "multiple slashes"},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.expected, ParseVendorSpecificContentType(tc.input), "input: %s", tc.input)
		})
	}
}

func Benchmark_ParseVendorSpecificContentType(b *testing.B) {
	b.Run("vendorContentType", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			ParseVendorSpecificContentType("application/vnd.api+json; version=1")
		}
	})

	b.Run("defaultContentType", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			ParseVendorSpecificContentType("application/json")
		}
	})
}

func Test_StatusMessage(t *testing.T) {
	t.Parallel()
	res := StatusMessage(204)
	require.Equal(t, "No Content", res)

	res = StatusMessage(404)
	require.Equal(t, "Not Found", res)

	res = StatusMessage(426)
	require.Equal(t, "Upgrade Required", res)

	res = StatusMessage(511)
	require.Equal(t, "Network Authentication Required", res)

	res = StatusMessage(1337)
	require.Empty(t, res)

	res = StatusMessage(-1)
	require.Empty(t, res)

	res = StatusMessage(0)
	require.Empty(t, res)

	res = StatusMessage(600)
	require.Empty(t, res)

	res = StatusMessage(100)
	require.Equal(t, "Continue", res)

	res = StatusMessage(http.StatusTeapot)
	require.Equal(t, "I'm a teapot", res)
}

func Benchmark_StatusMessage(b *testing.B) {
	b.Run("fiber", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			StatusMessage(http.StatusNotExtended)
		}
	})
	b.Run("default", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			http.StatusText(http.StatusNotExtended)
		}
	})
}

func Test_GetMIME_TableCoverage(t *testing.T) {
	t.Parallel()
	for ext, want := range mimeExtensions {
		require.Equal(t, want, GetMIME(ext), "extension %q", ext)
		require.Equal(t, want, GetMIME("."+ext), "extension .%q", ext)
		require.Equal(t, want, GetMIME(strings.ToUpper(ext)), "extension %q upper-cased", ext)
		// A trailing NUL packs like the key's zero padding but is another extension.
		require.Equal(t, MIMEOctetStream, GetMIME(ext+"\x00"), "extension %q with a trailing NUL", ext)
	}
	seen := make(map[uint64]string, len(mimeExtensions))
	for ext := range mimeExtensions {
		key := packExtension(ext)
		prev, dup := seen[key]
		require.False(t, dup, "extensions %q and %q pack to the same key", prev, ext)
		seen[key] = ext
	}
	require.Panics(t, func() { buildMIMETable(map[string]string{"": "a"}) })
	require.Panics(t, func() { buildMIMETable(map[string]string{"toolongext": "b"}) })
	tooMany := make(map[string]string, mimeTableMaxEntries+1)
	for i := range mimeTableMaxEntries + 1 {
		tooMany["e"+FormatInt(int64(i))] = "x"
	}
	require.Panics(t, func() { buildMIMETable(tooMany) })

	// NUL and non-ASCII bytes are in no mime database: octet-stream everywhere.
	for _, ext := range []string{"\x00", "ht\x00l", "j\xf3on", "1234567\x00", "toolongext\x01", ".\x00\x00\x00\x00\x00\x00\x00\x00"} {
		require.Equal(t, MIMEOctetStream, GetMIME(ext), "extension %q", ext)
	}
}

func Test_StatusMessage_StdlibParity(t *testing.T) {
	t.Parallel()
	// Codes net/http lacks but the status table names, for Fiber and fasthttp.
	extra := map[int]string{
		306: "Switch Proxy",
	}
	for code := -20; code <= 1100; code++ {
		got, want := StatusMessage(code), http.StatusText(code)
		if extraText, ok := extra[code]; ok {
			require.Empty(t, want, "net/http now names %d: drop it from the documented differences", code)
			require.Equal(t, extraText, got, "code %d", code)
			continue
		}
		require.Equal(t, want, got, "code %d", code)
	}
}
