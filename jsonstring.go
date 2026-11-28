package utils

import (
	"slices"
	"unicode/utf8"

	"github.com/gofiber/utils/v2/internal/unsafeconv"
	"github.com/gofiber/utils/v2/swar"
)

const (
	ampLanes = uint64('&') * swar.Ones
	gtLanes  = uint64('>') * swar.Ones
)

const jsonHexDigits = "0123456789abcdef"

// DEL passes, as in encoding/json; bytes >= 0x80 are false and take the UTF-8 path.
var jsonSafeTable = buildJSONSafeTable()

func buildJSONSafeTable() [256]bool {
	var t [256]bool
	for c := byte(0x20); c < utf8.RuneSelf; c++ {
		t[c] = c != '"' && c != '\\' && c != '<' && c != '>' && c != '&'
	}
	return t
}

// AppendJSONString appends s to dst as a double-quoted JSON string. '<', '>' and '&' become
// \u00XX, U+2028 and U+2029 are escaped, and each invalid UTF-8 byte becomes the six characters
// \ufffd. That is byte-identical to json.Marshal of s through Go 1.26; from Go 1.27 Marshal writes
// a raw U+FFFD for an invalid byte instead, and both decode to the same string. dst must not alias
// s. One too small for s and its quotes grows once, to hold them, and with the escapes as append
// does.
func AppendJSONString[S byteSeq](dst []byte, s S) []byte {
	bs := unsafeconv.Bytes(s)
	n := len(bs)
	dst = slices.Grow(dst, n+2)
	dst = append(dst, '"')
	start, i := 0, 0
	// Up to the first byte that needs anything, two words per branch: most inputs have none.
	for ; i <= n-16; i += 16 {
		w := bs[i : i+16]
		if jsonUnsafeMask(swar.Load8(w, 0))|jsonUnsafeMask(swar.Load8(w, 8)) != 0 {
			break
		}
	}
scan:
	for i < n {
		switch {
		case i <= n-8:
			m := jsonUnsafeMask(swar.Load8(bs, i))
			if m == 0 {
				i += 8
				continue
			}
			i += swar.FirstLane(m)
		case n >= 8:
			// The last word overlaps bytes already scanned: they are shifted out, and the zero
			// lanes that come in above the rest are masked.
			rest := uint(n - i)
			m := jsonUnsafeMask(swar.Load8(bs, n-8)>>(8*(8-rest))) & (1<<(8*rest) - 1)
			if m == 0 {
				break scan
			}
			i += swar.FirstLane(m)
		default:
			if jsonSafeTable[bs[i]] {
				i++
				continue
			}
		}
		c := bs[i]
		if c < utf8.RuneSelf {
			dst = append(dst, bs[start:i]...)
			switch c {
			case '"', '\\':
				dst = append(dst, '\\', c)
			case '\b':
				dst = append(dst, '\\', 'b')
			case '\f':
				dst = append(dst, '\\', 'f')
			case '\n':
				dst = append(dst, '\\', 'n')
			case '\r':
				dst = append(dst, '\\', 'r')
			case '\t':
				dst = append(dst, '\\', 't')
			default:
				dst = append(dst, '\\', 'u', '0', '0', jsonHexDigits[c>>4], jsonHexDigits[c&0x0F])
			}
			i++
			start = i
			continue
		}
		// A run of bytes of 0x80 or more is read here, rune by rune, without a scan for each.
		// Well-formed two- and three-byte runes, as nearly all are, are told from their bytes;
		// longer and malformed ones are utf8.DecodeRune's.
		for {
			switch {
			case c >= 0xC2 && c <= 0xDF && i+1 < n && bs[i+1]&0xC0 == 0x80:
				i += 2
			case c >= 0xE0 && c <= 0xEF && i+2 < n && plainRune3(c, bs[i+1], bs[i+2]):
				i += 3
			default:
				r, size := utf8.DecodeRune(bs[i:])
				switch {
				case r == utf8.RuneError && size == 1:
					dst = append(dst, bs[start:i]...)
					dst = append(dst, '\\', 'u', 'f', 'f', 'f', 'd')
					i++
					start = i
				case r == '\u2028' || r == '\u2029':
					dst = append(dst, bs[start:i]...)
					dst = append(dst, '\\', 'u', '2', '0', '2', byte('8'+r-'\u2028'))
					i += size
					start = i
				default:
					i += size
				}
			}
			if i >= n || bs[i] < utf8.RuneSelf {
				break
			}
			c = bs[i]
		}
	}
	dst = append(dst, bs[start:]...)
	return append(dst, '"')
}

// plainRune3 reports whether c, c1 and c2, with c in 0xE0..0xEF, are a well-formed rune other
// than U+2028 and U+2029.
func plainRune3(c, c1, c2 byte) bool {
	if c1&0xC0 != 0x80 || c2&0xC0 != 0x80 {
		return false
	}
	switch c {
	case 0xE0:
		return c1 >= 0xA0 // below it, an overlong form
	case 0xED:
		return c1 < 0xA0 // from it on, the surrogates
	case 0xE2:
		return c1 != 0x80 || c2|1 != 0xA9 // U+2028 and U+2029
	}
	return true
}

// jsonUnsafeMask flags lanes of w needing escaping or UTF-8 handling; exact only in and
// below the first set lane, which is all the first-match scan uses.
func jsonUnsafeMask(w uint64) uint64 {
	// '"' and '&' differ in one bit, as '<' and '>' do: with that bit set, one test takes both.
	quoteAmp := (w | 0x04*swar.Ones) ^ ampLanes
	angle := (w | 0x02*swar.Ones) ^ gtLanes
	backslash := w ^ backslashLanes
	// swar.ZeroLanes for each of the three, and its borrow for a lane below 0x20; a lane of 0x80
	// or more has its top bit in w itself.
	return ((quoteAmp-swar.Ones)&^quoteAmp | (angle-swar.Ones)&^angle | (backslash-swar.Ones)&^backslash |
		(w - 0x20*swar.Ones) | w) & swar.HighBits
}
