package utils

import (
	"math"
	"math/bits"
	"strconv"

	"github.com/gofiber/utils/v2/internal/unsafeconv"
	"github.com/gofiber/utils/v2/swar"
)

const (
	maxUint64Cutoff = math.MaxUint64 / 10
	maxUint64Cutlim = math.MaxUint64 % 10
)

type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}
type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// ParseUint parses a decimal ASCII string or byte slice into a uint64, or returns 0 and an error.
func ParseUint[S byteSeq](s S) (uint64, error) {
	return parseInteger("ParseUint", s, unsignedInt, math.MaxUint64)
}

// ParseNativeUint is ParseUint for a uint.
func ParseNativeUint[S byteSeq](s S) (uint, error) {
	n, err := parseInteger("ParseNativeUint", s, unsignedInt, math.MaxUint)
	return uint(n), err
}

// ParseInt is ParseUint for an int64, with an optional sign.
func ParseInt[S byteSeq](s S) (int64, error) {
	n, err := parseInteger("ParseInt", s, signedInt, math.MaxInt64)
	return int64(n), err
}

// ParseNativeInt is ParseInt for an int.
func ParseNativeInt[S byteSeq](s S) (int, error) {
	n, err := parseInteger("ParseNativeInt", s, signedInt, math.MaxInt)
	return int(n), err
}

// ParseInt32 is ParseInt for an int32.
func ParseInt32[S byteSeq](s S) (int32, error) {
	n, err := parseInteger("ParseInt32", s, signedInt, math.MaxInt32)
	return int32(n), err
}

// ParseInt16 is ParseInt for an int16.
func ParseInt16[S byteSeq](s S) (int16, error) {
	n, err := parseInteger("ParseInt16", s, signedInt, math.MaxInt16)
	return int16(n), err
}

// ParseInt8 is ParseInt for an int8.
func ParseInt8[S byteSeq](s S) (int8, error) {
	if len(s) == 0 {
		return 0, &strconv.NumError{Func: "ParseInt8", Num: "", Err: strconv.ErrSyntax}
	}

	neg := false
	i := 0
	switch s[0] {
	case '-':
		neg = true
		i++
	case '+':
		i++
	}
	if i == len(s) {
		return 0, &strconv.NumError{Func: "ParseInt8", Num: string(s), Err: strconv.ErrSyntax}
	}

	if len(s)-i <= 3 {
		var n uint16
		for ; i < len(s); i++ {
			c := s[i] - '0'
			if c > 9 {
				return 0, &strconv.NumError{Func: "ParseInt8", Num: string(s), Err: strconv.ErrSyntax}
			}
			n = n*10 + uint16(c)
		}
		if neg {
			if n > 128 {
				return 0, &strconv.NumError{Func: "ParseInt8", Num: string(s), Err: strconv.ErrRange}
			}
			if n == 128 {
				return math.MinInt8, nil
			}
			return -int8(n), nil
		}
		if n > math.MaxInt8 {
			return 0, &strconv.NumError{Func: "ParseInt8", Num: string(s), Err: strconv.ErrRange}
		}
		return int8(n), nil
	}

	n, err := parseInteger("ParseInt8", s, signedInt, math.MaxInt8)
	return int8(n), err
}

// ParseUint32 is ParseUint for a uint32.
func ParseUint32[S byteSeq](s S) (uint32, error) {
	n, err := parseInteger("ParseUint32", s, unsignedInt, math.MaxUint32)
	return uint32(n), err
}

// ParseUint16 is ParseUint for a uint16.
func ParseUint16[S byteSeq](s S) (uint16, error) {
	n, err := parseInteger("ParseUint16", s, unsignedInt, math.MaxUint16)
	return uint16(n), err
}

// ParseUint8 is ParseUint for a uint8.
func ParseUint8[S byteSeq](s S) (uint8, error) {
	if len(s) == 0 {
		return 0, &strconv.NumError{Func: "ParseUint8", Num: "", Err: strconv.ErrSyntax}
	}

	if len(s) <= 3 {
		var n uint16
		for i := range len(s) {
			c := s[i] - '0'
			if c > 9 {
				return 0, &strconv.NumError{Func: "ParseUint8", Num: string(s), Err: strconv.ErrSyntax}
			}
			n = n*10 + uint16(c)
		}
		if n > math.MaxUint8 {
			return 0, &strconv.NumError{Func: "ParseUint8", Num: string(s), Err: strconv.ErrRange}
		}
		return uint8(n), nil
	}

	n, err := parseInteger("ParseUint8", s, unsignedInt, math.MaxUint8)
	return uint8(n), err
}

// isEightDigits is exact: a lane >= 0xFA can carry into its neighbor but fails its own high-nibble test.
func isEightDigits(w uint64) bool {
	const (
		highNibbles = 0xF0F0F0F0F0F0F0F0
		sixes       = 0x0606060606060606
		threes      = 0x3333333333333333
	)
	return (w&highNibbles)|((w+sixes)&highNibbles)>>4 == threes
}

// parse8Digits converts 8 digit bytes to a value; every lane must be a digit.
func parse8Digits(w uint64) uint64 {
	const (
		pairMask = 0x000000FF000000FF
		mul1     = 100 + (1000000 << 32)
		mul2     = 1 + (10000 << 32)
	)
	w -= digitZeros
	w = w*10 + w>>8
	return ((w&pairMask)*mul1 + (w>>16&pairMask)*mul2) >> 32
}

// intKind is what parseInteger reads.
type intKind uint8

const (
	unsignedInt intKind = iota // digits
	signedInt                  // digits after an optional sign
	afterSign                  // the digits after that sign, for parseInteger itself, which has their error to give: this one's only says no
)

// parseInteger parses s into an integer of at most maxRange and, for a signedInt, of at least
// -maxRange-1, as strconv.ParseUint and strconv.ParseInt do in base 10 but for the zero result of
// an error. It returns the two's-complement bits, which each parser above converts to its own
// type: they are plain forwarding calls to this one body.
//
// The body holds what nearly every input is, 1 to 20 digits after an optional sign, and what
// it calls for the rest it calls last, so that it keeps none of its arguments for after a call.
func parseInteger[S byteSeq](fn string, s S, kind intKind, maxRange uint64) (uint64, error) {
	tooBig := false  // digits and nothing else, of a value out of range
	digits := len(s) // the bytes that should be digits: all of them, or all behind the sign
	if kind == signedInt && len(s) > 1 && (s[0] == '-' || s[0] == '+') {
		neg := s[0] == '-'
		limit := maxRange // of the digits: a '-' in front of them raises it by one
		if neg {
			limit++
		}
		// Up to 8 digits after the sign are read here, as below: a second call costs more than
		// they do. More of them are read by that call, like any others: only the limit and the
		// result depend on the sign, and reading them here, from s[1:], would make every load of
		// an unsigned input wait for s[0].
		t := s[1:]
		digits = len(t)
		n, ok := uint64(0), false
		switch k := len(t); {
		case k < 4:
			n, ok = addDigits(t, 0, 0)
		case k < 8:
			w := (uint64(load4(t, 0))|uint64(load4(t, k-4))<<(8*(k-4)))<<(8*(8-k)) | digitZeros>>(8*k)
			n, ok = parse8Digits(w), isEightDigits(w)
		case k == 8:
			w := swar.Load8(t, 0)
			n, ok = parse8Digits(w), isEightDigits(w)
		default:
			var err error
			if n, err = parseInteger(fn, t, afterSign, limit); err != nil {
				tooBig = err == strconv.ErrRange //nolint:errorlint,err113 // parseInteger's own answer, never wrapped
				break
			}
			ok = true
		}
		if ok {
			if n <= limit {
				if neg {
					n = -n
				}
				return n, nil
			}
			tooBig = true
		}
	} else {
		// A uint64 holds 19 digits and the 20 of its largest values, so the range is checked
		// once, at the end.
		switch k := len(s); {
		case k < 4:
			if n, ok := addDigits(s, 0, 0); ok && k > 0 {
				if n <= maxRange {
					return n, nil
				}
				tooBig = true
			}
		case k < 8:
			// 4 to 7 digits: two overlapping 4-byte windows, moved to the top lanes behind '0's.
			w := (uint64(load4(s, 0))|uint64(load4(s, k-4))<<(8*(k-4)))<<(8*(8-k)) | digitZeros>>(8*k)
			if isEightDigits(w) {
				if n := parse8Digits(w); n <= maxRange {
					return n, nil
				}
				tooBig = true
			}
		case k <= 20:
			w := swar.Load8(s, 0)
			if !isEightDigits(w) {
				break
			}
			n := parse8Digits(w)
			read := 8
			if k >= 16 {
				w = swar.Load8(s, 8)
				if !isEightDigits(w) {
					break
				}
				n = n*100000000 + parse8Digits(w)
				read = 16
			}
			if left := k - read; left >= 3 {
				// The last word overlaps digits already read: '0's take their lanes.
				seen := uint64(1)<<(8*uint(8-left)) - 1 // unsigned: no test for a negative shift
				w = swar.Load8(s, k-8)&^seen | digitZeros&seen
				if !isEightDigits(w) {
					break
				}
				if k == 20 {
					// The one length at which digits can leave a uint64.
					hi, lo := bits.Mul64(n, pow10[4])
					sum, carry := bits.Add64(lo, parse8Digits(w), 0)
					if hi|carry != 0 {
						tooBig = true
						break
					}
					n = sum
				} else {
					n = n*pow10[left&7] + parse8Digits(w)
				}
			} else {
				// One or two digits cost less a byte at a time.
				var ok bool
				if n, ok = addDigits(s, read, n); !ok {
					break
				}
			}
			if n <= maxRange {
				return n, nil
			}
			tooBig = true
		}
		if kind == afterSign {
			// The caller, above, has the error to give: it only needs to know which one.
			if tooBig {
				return 0, strconv.ErrRange
			}
			return 0, strconv.ErrSyntax
		}
	}

	// Not a number of the type. strconv reads the digits as the unsigned type of the same
	// width, and reports those above it before a byte behind them that is no digit: up to 20
	// bytes that are not all digits are a syntax error for sure only where the digits before
	// that byte are too few to be out of range.
	switch {
	case tooBig:
		return 0, numError(fn, s, strconv.ErrRange)
	case digits == 0 || digits <= 20 && pow10[digits-1] <= maxRange:
		return 0, numError(fn, s, strconv.ErrSyntax)
	}
	return parseIntegerRest(fn, s, kind, maxRange)
}

// addDigits appends the digits s[i:] to n, and reports false at a byte that is not one. Its
// callers leave it too few of them to overflow.
func addDigits[S byteSeq](s S, i int, n uint64) (uint64, bool) {
	for ; i < len(s); i++ {
		c := s[i] - '0'
		if c > 9 {
			return n, false
		}
		n = n*10 + uint64(c)
	}
	return n, true
}

// numError is the error of fn for s, made behind a call so that parseInteger does not have to
// keep them for it.
//
//go:noinline
func numError[S byteSeq](fn string, s S, err error) error {
	return &strconv.NumError{Func: fn, Num: string(s), Err: err}
}

// parseIntegerRest is strconv's reading of what parseInteger does not settle: an input of over 20
// bytes, which is valid with zeros in front, and one with a byte that is no digit behind enough
// digits to be out of range before it.
func parseIntegerRest[S byteSeq](fn string, s S, kind intKind, maxRange uint64) (uint64, error) {
	i, neg, limit, digitsMax := 0, false, maxRange, maxRange
	if kind == signedInt {
		digitsMax = maxRange<<1 | 1 // the unsigned type of the same width
		if len(s) > 1 && (s[0] == '-' || s[0] == '+') {
			i = 1
			if neg = s[0] == '-'; neg {
				limit++
			}
		}
	}
	// 8 digits a word while they cannot overflow, then one at a time.
	var n uint64
	digits := 0
	for ; digits < 16 && len(s)-i >= 8; digits, i = digits+8, i+8 {
		w := swar.Load8(s, i)
		if !isEightDigits(w) {
			break
		}
		n = n*100000000 + parse8Digits(w)
	}
	for ; i < len(s); i++ {
		c := s[i] - '0'
		if c > 9 {
			if n > digitsMax {
				return 0, numError(fn, s, strconv.ErrRange)
			}
			return 0, numError(fn, s, strconv.ErrSyntax)
		}
		d := uint64(c)
		if digits >= 19 && (n > maxUint64Cutoff || (n == maxUint64Cutoff && d > maxUint64Cutlim)) {
			return 0, numError(fn, s, strconv.ErrRange)
		}
		n = n*10 + d
		digits++
	}
	if n > limit {
		return 0, numError(fn, s, strconv.ErrRange)
	}
	if neg {
		n = -n
	}
	return n, nil
}

// Exact powers of ten per type (5^22 < 2^53, 5^10 < 2^24), for Clinger's fast path.
var (
	float64pow10 = [...]float64{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22}
	float32pow10 = [...]float32{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10}
)

const (
	maxExactMantissa64 = 1 << 53
	maxExactMantissa32 = 1 << 24
	maxParsedExp       = 1 << 50

	// A 64-bit mantissa times 10^exp is 0 below minDecimalExp and infinite above maxDecimalExp.
	minDecimalExp = -342
	maxDecimalExp = 308

	// strconv reads up to maxRawLen bytes right (it keeps 800 digits).
	maxRawLen = 700
)

// parseExp reads the exponent in s[i:], clamped to ±maxParsedExp, which no digit count can offset.
func parseExp[S byteSeq](s S, i int) (int64, bool) {
	sign := int64(1)
	if i < len(s) {
		switch s[i] {
		case '-':
			sign = -1
			i++
		case '+':
			i++
		}
	}
	if i == len(s) {
		return 0, false
	}
	var exp int64
	for ; i < len(s); i++ {
		c := s[i] - '0'
		if c > 9 {
			return 0, false
		}
		exp = min(exp*10+int64(c), maxParsedExp)
	}
	return sign * exp, true
}

func parseFloat[S byteSeq](fn string, bitSize int, s S) (float64, error) {
	if len(s) == 0 {
		return 0, &strconv.NumError{Func: fn, Num: "", Err: strconv.ErrSyntax}
	}
	i := 0
	neg := false
	switch s[0] {
	case '-':
		neg = true
		i++
	case '+':
		i++
	}
	if i == len(s) {
		return 0, &strconv.NumError{Func: fn, Num: string(s), Err: strconv.ErrSyntax}
	}
	start := i

	// Once the mantissa reaches maxUint64Cutoff it is a prefix: later integer digits shift the
	// exponent, fractional ones are ignored.
	var mantissa uint64
	var exp10 int
	digits := 0
	truncated := false
	for i < len(s) {
		c := s[i] - '0'
		if c > 9 {
			break
		}
		if mantissa < maxUint64Cutoff {
			mantissa = mantissa*10 + uint64(c)
		} else {
			exp10++
			truncated = truncated || c != 0
		}
		digits++
		i++
	}

	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) {
			c := s[i] - '0'
			if c > 9 {
				break
			}
			if mantissa < maxUint64Cutoff {
				mantissa = mantissa*10 + uint64(c)
				exp10--
			} else {
				truncated = truncated || c != 0
			}
			digits++
			i++
		}
	}

	if digits == 0 {
		return 0, &strconv.NumError{Func: fn, Num: string(s), Err: strconv.ErrSyntax}
	}

	var exp int64
	if i < len(s) {
		var ok bool
		if s[i] == 'e' || s[i] == 'E' {
			exp, ok = parseExp(s, i+1)
		}
		if !ok {
			return 0, &strconv.NumError{Func: fn, Num: string(s), Err: strconv.ErrSyntax}
		}
	}
	exp += int64(exp10)

	if mantissa == 0 {
		if neg {
			return math.Copysign(0, -1), nil
		}
		return 0, nil
	}

	var f float64
	switch {
	case bitSize == 64 && exactFloat64(mantissa, exp):
		f = scale64(mantissa, exp)
	case exp < minDecimalExp:
		f = 0
	case exp > maxDecimalExp:
		f = math.Inf(1)
	case truncated:
		f = parseSlow(bitSize, s, start)
	default:
		var ok bool
		if f, ok = roundExact(mantissa, exp, bitSize); !ok {
			f = parseSlow(bitSize, s, start)
		}
	}
	if f > math.MaxFloat64 {
		return 0, &strconv.NumError{Func: fn, Num: string(s), Err: strconv.ErrRange}
	}
	if neg {
		f = -f
	}
	return f, nil
}

func roundExact(mantissa uint64, exp int64, bitSize int) (float64, bool) {
	if bitSize == 32 {
		if f, ok := scale32(mantissa, exp); ok {
			return f, true
		}
	}
	return exactDyadic(mantissa, exp, bitSize)
}

func parseSlow[S byteSeq](bitSize int, s S, start int) float64 {
	if len(s) <= maxRawLen {
		return parseNormalized(bitSize, unsafeconv.Bytes(s[start:]))
	}
	return parseLong(bitSize, s)
}

// A halfway point between floats has at most 767 digits, so 768 plus a sticky one settle the rounding.
const maxSlowDigits = 768

func parseLong[S byteSeq](bitSize int, s S) float64 {
	var buf [maxSlowDigits + 32]byte
	k, sticky, exp := longDigits(s, buf[:maxSlowDigits])
	text := buf[:k]
	if sticky {
		text, exp = append(text, '1'), exp-1
	}
	text = strconv.AppendInt(append(text, 'e'), exp, 10)
	return parseNormalized(bitSize, text)
}

// parseNormalized parses text strconv reads right; strconv keeps no reference to it,
// and a range error gives +Inf.
func parseNormalized(bitSize int, text []byte) float64 {
	f, err := strconv.ParseFloat(unsafeconv.UnsafeString(text), bitSize)
	if err != nil {
		return math.Inf(1)
	}
	return f
}

// longDigits copies the first len(buf) significant digits of the valid number s into buf,
// returning their count, whether a nonzero digit followed, and the exponent.
func longDigits[S byteSeq](s S, buf []byte) (int, bool, int64) {
	i := 0
	if s[0] == '-' || s[0] == '+' {
		i++
	}
	n, seen, frac := 0, 0, 0
	sticky, point := false, false
	for ; i < len(s); i++ {
		c := s[i]
		if c == '.' {
			point = true
			continue
		}
		if c-'0' > 9 {
			break
		}
		if point {
			frac++
		}
		if seen == 0 && c == '0' {
			continue
		}
		seen++
		if n < len(buf) {
			buf[n] = c
			n++
		} else if c != '0' {
			sticky = true
		}
	}
	var exp int64
	if i < len(s) {
		exp, _ = parseExp(s, i+1)
	}
	return n, sticky, exp - int64(frac) + int64(seen-n)
}

func exactFloat64(mantissa uint64, exp int64) bool {
	return mantissa <= maxExactMantissa64 && exp > -int64(len(float64pow10)) && exp < int64(len(float64pow10))
}

func scale64(mantissa uint64, exp int64) float64 {
	f := float64(mantissa)
	switch {
	case exp > 0:
		f *= float64pow10[exp]
	case exp < 0:
		f /= float64pow10[-exp]
	}
	return f
}

func scale32(mantissa uint64, exp int64) (float64, bool) {
	if mantissa <= maxExactMantissa32 && exp > -int64(len(float32pow10)) && exp < int64(len(float32pow10)) {
		f := float32(mantissa)
		switch {
		case exp > 0:
			f *= float32pow10[exp]
		case exp < 0:
			f /= float32pow10[-exp]
		}
		return float64(f), true
	}
	if exactFloat64(mantissa, exp) {
		// A second rounding is exact, except at a float32 halfway point: the decimal may lie either side.
		f := scale64(mantissa, exp)
		const halfway = 1 << 28 // the 29 mantissa bits a float32 drops, half set
		if math.Float64bits(f)&(1<<29-1) != halfway {
			return float64(float32(f)), true
		}
	}
	return 0, false
}

// exactDyadic rounds mantissa * 10^exp when it is an integer times 2^exp: float halfway points,
// integers past 2^53, zero-padded decimals.
func exactDyadic(mantissa uint64, exp int64, bitSize int) (float64, bool) {
	var u uint64
	switch {
	case exp >= 0 && exp < int64(len(pow10)):
		hi, lo := bits.Mul64(mantissa, pow10[exp]>>exp)
		if hi != 0 {
			return 0, false
		}
		u = lo
	case exp < 0 && -exp < int64(len(pow10)):
		p5 := pow10[-exp] >> -exp
		if mantissa%5 != 0 || mantissa%p5 != 0 {
			return 0, false
		}
		u = mantissa / p5
	default:
		return 0, false
	}
	f := float64(u)
	if bitSize == 32 {
		f = roundBits(u, 24) // float32(u) rounds twice on 32-bit targets
	}
	if exp >= 0 {
		return f * float64(uint64(1)<<exp), true
	}
	return f / float64(uint64(1)<<-exp), true
}

func roundBits(u uint64, n int) float64 {
	extra := bits.Len64(u) - n
	if extra <= 0 {
		return float64(u)
	}
	m := u >> extra
	rest := u & (1<<extra - 1)
	if half := uint64(1) << (extra - 1); rest > half || (rest == half && m&1 != 0) {
		m++
	}
	return float64(m) * float64(uint64(1)<<extra)
}

// ParseFloat64 is strconv.ParseFloat for decimal input only; on overflow it returns 0 and an error,
// not ±Inf. With over 800 digits before the point it rounds correctly where strconv does not.
func ParseFloat64[S byteSeq](s S) (float64, error) {
	return parseFloat[S]("ParseFloat64", 64, s)
}

// ParseFloat32 is ParseFloat64 for float32, rounded once from the decimal.
func ParseFloat32[S byteSeq](s S) (float32, error) {
	f, err := parseFloat[S]("ParseFloat32", 32, s)
	return float32(f), err
}
