package utils

import (
	"encoding/binary"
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
// \ufffd. The output is byte-identical to json.Marshal of s through Go 1.26. From Go 1.27, Marshal
// writes a raw U+FFFD for an invalid byte instead; both decode to the same string.
//
// dst must not alias s. If s has 7 bytes or more and dst cannot hold it with its quotes, dst grows
// once to fit them, and then for any escapes as append does. If dst has room for the result,
// nothing is written behind it.
func AppendJSONString[S byteSeq](dst []byte, s S) []byte {
	bs := unsafeconv.Bytes(s)
	n := len(bs)
	// i is the first byte that needs work, or n if there is none, as in most inputs.
	i := 0
	if n < 16 {
		// Under 16 bytes, like keys and many values, the input is one or two words, read as
		// overlapping windows. If nothing needs escaping, the same words are stored behind the
		// opening quote, followed by the closing one, with no append and no call to copy them.
		// appendJSONShort takes ASCII under 8 bytes with something to escape, and anything under
		// 4 bytes that is not plain, one byte at a time.
		if n > 6 {
			// append allocates at least 8 bytes, which hold 6 and their quotes, so Grow can only
			// save an allocation above that.
			dst = slices.Grow(dst, n+2)
		}
		dst = append(dst, '"')
		l := len(dst)
		switch {
		case n == 0:
			return append(dst, '"')
		case n < 4:
			// The first, middle and last byte cover them all.
			b0, b1, b2 := bs[0], bs[n>>1], bs[n-1]
			if jsonSafeTable[b0] && jsonSafeTable[b1] && jsonSafeTable[b2] {
				if i = n; cap(dst)-l > n {
					d := dst[l : l+n+1]
					d[0], d[n>>1], d[n-1], d[n] = b0, b1, b2, '"'
					return dst[:l+n+1]
				}
				break
			}
			return appendJSONShort(dst, bs)
		case n < 8:
			// The upper lanes are the last four bytes.
			w := uint64(load4(bs, 0)) | uint64(load4(bs, n-4))<<32
			if m := jsonUnsafeMask(w); m != 0 {
				if w&swar.HighBits == 0 {
					return appendJSONShort(dst, bs)
				}
				// Text outside ASCII goes to the loop below, which reads runes without a call.
				if i = swar.FirstLane(m); i >= 4 {
					i += n - 8
				}
				break
			}
			if i = n; cap(dst)-l > n {
				d := dst[l : l+n+1]
				binary.LittleEndian.PutUint32(d, uint32(w))
				binary.LittleEndian.PutUint32(d[n-4:], uint32(w>>32))
				d[n] = '"'
				return dst[:l+n+1]
			}
		case !jsonSafeTable[bs[0]]:
			// 8 to 15 bytes whose first byte already needs work, as in text outside ASCII: i
			// stays 0, and only that byte has been read.
		default:
			w0, w1 := swar.Load8(bs, 0), swar.Load8(bs, n-8)
			if i = swar.FirstLane(jsonUnsafeMask(w0)); i == 8 {
				i = n - 8 + swar.FirstLane(jsonUnsafeMask(w1))
			}
			if i == n && cap(dst)-l > n {
				d := dst[l : l+n+1]
				swar.Store8(d, 0, w0)
				swar.Store8(d, n-8, w1)
				d[n] = '"'
				return dst[:l+n+1]
			}
		}
	} else {
		dst = slices.Grow(dst, n+2)
		dst = append(dst, '"')
		// Two words per branch, then the last two. Those may overlap each other and bytes
		// already seen to be clean.
		found := false
		for ; i <= n-16; i += 16 {
			w := bs[i : i+16]
			m0, m1 := jsonUnsafeMask(swar.Load8(w, 0)), jsonUnsafeMask(swar.Load8(w, 8))
			if m0|m1 != 0 {
				if m0 == 0 {
					i, m0 = i+8, m1
				}
				i += swar.FirstLane(m0)
				found = true
				break
			}
		}
		if !found && i < n {
			at := min(i, n-8)
			m0, m1 := jsonUnsafeMask(swar.Load8(bs, at)), jsonUnsafeMask(swar.Load8(bs, n-8))
			switch {
			case m0 != 0:
				i = at + swar.FirstLane(m0)
			case m1 != 0:
				i = n - 8 + swar.FirstLane(m1)
			default:
				i = n
			}
		}
	}
	start := 0
escape:
	for i < n {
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
			if i == n {
				return append(dst, '"')
			}
		} else {
			// Read a run of bytes >= 0x80 rune by rune, without a scan or a call for each. The
			// bytes alone show whether a rune is well formed and whether it is one of the two
			// that are escaped. Anything else is not a rune, and its first byte becomes \ufffd,
			// as every byte does where utf8.DecodeRune finds no rune.
			for {
				switch {
				case c >= 0xC2 && c <= 0xDF && i+1 < n && bs[i+1]&0xC0 == 0x80:
					i += 2
				case c >= 0xE0 && c <= 0xEF && i+2 < n && plainRune3(c, bs[i+1], bs[i+2]):
					i += 3
				case c >= 0xF0 && c <= 0xF4 && i+3 < n && plainRune4(c, bs[i+1], bs[i+2], bs[i+3]):
					i += 4
				case c == 0xE2 && i+2 < n && bs[i+1] == 0x80 && bs[i+2]|1 == 0xA9:
					// U+2028 and U+2029, which plainRune3 leaves to this case.
					if start < i {
						dst = append(dst, bs[start:i]...)
					}
					dst = append(dst, '\\', 'u', '2', '0', '2', '8'+bs[i+2]&1)
					i += 3
					start = i
				default:
					if start < i {
						dst = append(dst, bs[start:i]...)
					}
					dst = append(dst, '\\', 'u', 'f', 'f', 'f', 'd')
					i++
					start = i
				}
				if i >= n {
					if start == i {
						return append(dst, '"') // an escape ends the input: nothing is left to copy
					}
					break escape
				}
				if c = bs[i]; c < utf8.RuneSelf {
					break
				}
			}
		}
		// Find the next byte that needs work.
		for ; i <= n-8; i += 8 {
			if m := jsonUnsafeMask(swar.Load8(bs, i)); m != 0 {
				i += swar.FirstLane(m)
				continue escape
			}
		}
		if start <= n-8 {
			// Nothing in the last 8 bytes has been escaped so far, so read them as one word.
			// Bytes already scanned are shifted out. The zero lanes shifted in at the top get
			// flagged, so if the rest is clean, the first of them gives n.
			i += swar.FirstLane(jsonUnsafeMask(swar.Load8(bs, n-8) >> (8 * uint(8-n+i))))
			continue
		}
		// One byte at a time for an input under 8 bytes, or after an escape in the last 8 bytes,
		// where another one is likely and a table lookup finds it for less than a word costs.
		for i < n && jsonSafeTable[bs[i]] {
			i++
		}
	}
	if l := len(dst); start == 0 && uint(n-4) < 4 && cap(dst)-l > n {
		// 4 to 7 bytes with a rune in them and nothing to escape: store them as two windows, as
		// above, wherever the rune is.
		d := dst[l : l+n+1]
		binary.LittleEndian.PutUint32(d, load4(bs, 0))
		binary.LittleEndian.PutUint32(d[n-4:], load4(bs, n-4))
		d[n] = '"'
		return dst[:l+n+1]
	}
	dst = append(dst, bs[start:]...)
	return append(dst, '"')
}

// appendJSONShort appends an s under 8 bytes that is not plain ASCII, and the closing quote, to
// a dst that ends with the opening quote. It appends one byte or rune at a time. For so few
// bytes that is cheaper than the calls that copy each stretch between two escapes, and dst
// grows the same way. AppendJSONString uses it for ASCII with something to escape and for
// anything under 4 bytes that is not plain.
func appendJSONShort(dst, s []byte) []byte {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if jsonSafeTable[c] {
			dst = append(dst, c)
			continue
		}
		if c < utf8.RuneSelf {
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
			continue
		}
		// A rune, one of the two that are escaped, or not a rune at all, as in
		// AppendJSONString's loop.
		switch left := len(s) - i; {
		case c >= 0xC2 && c <= 0xDF && left > 1 && s[i+1]&0xC0 == 0x80:
			dst = append(dst, c, s[i+1])
			i++
		case c >= 0xE0 && c <= 0xEF && left > 2 && plainRune3(c, s[i+1], s[i+2]):
			dst = append(dst, c, s[i+1], s[i+2])
			i += 2
		case c >= 0xF0 && c <= 0xF4 && left > 3 && plainRune4(c, s[i+1], s[i+2], s[i+3]):
			dst = append(dst, c, s[i+1], s[i+2], s[i+3])
			i += 3
		case c == 0xE2 && left > 2 && s[i+1] == 0x80 && s[i+2]|1 == 0xA9:
			dst = append(dst, '\\', 'u', '2', '0', '2', '8'+s[i+2]&1)
			i += 2
		default:
			dst = append(dst, '\\', 'u', 'f', 'f', 'f', 'd')
		}
	}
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
		return c1 >= 0xA0 // below that, an overlong form
	case 0xED:
		return c1 < 0xA0 // from there on, the surrogates
	case 0xE2:
		return c1 != 0x80 || c2|1 != 0xA9 // U+2028 and U+2029
	}
	return true
}

// plainRune4 reports whether c, c1, c2 and c3, with c in 0xF0..0xF4, are a well-formed rune.
func plainRune4(c, c1, c2, c3 byte) bool {
	if c1&0xC0 != 0x80 || c2&0xC0 != 0x80 || c3&0xC0 != 0x80 {
		return false
	}
	switch c {
	case 0xF0:
		return c1 >= 0x90 // below that, an overlong form
	case 0xF4:
		return c1 < 0x90 // from there on, past U+10FFFF
	}
	return true
}

// jsonUnsafeMask flags the lanes of w that need escaping or UTF-8 handling. It is exact only up
// to and including the first flagged lane, which is all a first-match scan uses.
func jsonUnsafeMask(w uint64) uint64 {
	// '"' and '&' differ in one bit, and so do '<' and '>'. With it set, one test covers both.
	quoteAmp := (w | 0x04*swar.Ones) ^ ampLanes
	angle := (w | 0x02*swar.Ones) ^ gtLanes
	backslash := w ^ backslashLanes
	// This is swar.ZeroLanes for each of the three, plus the same borrow for lanes below 0x20.
	// Lanes of 0x80 or more already have their top bit set in w.
	return ((quoteAmp-swar.Ones)&^quoteAmp | (angle-swar.Ones)&^angle | (backslash-swar.Ones)&^backslash |
		(w - 0x20*swar.Ones) | w) & swar.HighBits
}
