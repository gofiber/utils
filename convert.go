// ⚡️ Fiber is an Express inspired web framework written in Go with ☕️
// 🤖 Github Repository: https://github.com/gofiber/fiber
// 📌 API Documentation: https://docs.gofiber.io

package utils

import (
	"fmt"
	"math"
	"math/bits"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/utils/v2/internal/unsafeconv"
)

// UnsafeString returns a string that shares b's memory, without allocating.
// Changing b changes it.
func UnsafeString(b []byte) string {
	return unsafeconv.UnsafeString(b)
}

// UnsafeBytes returns a byte slice that shares the memory of s, without
// allocating. Only read it: a write faults if s is a literal and alters any
// other string. Use CopyBytes for a writable copy.
func UnsafeBytes(s string) []byte {
	return unsafeconv.UnsafeBytes(s)
}

// CopyString returns a copy of s that later changes to a buffer behind s do not affect.
func CopyString(s string) string {
	// #nosec G103
	return string(UnsafeBytes(s))
}

// #nosec G103
// CopyBytes returns a copy of b with capacity equal to its length;
// a nil or empty b gives a non-nil empty slice.
func CopyBytes(b []byte) []byte {
	tmp := make([]byte, len(b))
	copy(tmp, b)
	return tmp
}

// ByteSize returns a human-readable byte string such as 10MB or 12.5KB, in powers of 1024 and
// rounded half up to one decimal place: 1048575 bytes is 1MB, not 1024KB.
func ByteSize(bytes uint64) string {
	if bytes == 0 {
		return "0B"
	}
	return formatByteSize(bytes)
}

// formatByteSize is ByteSize for sizes above zero. It is separate so that the
// zero case inlines.
func formatByteSize(bytes uint64) string {
	// Write right to left into a stack buffer, so the string is allocated at
	// its exact length. The longest result, 1023.9KB, is 8 bytes.
	var buf [8]byte
	i := len(buf) - 1
	buf[i] = 'B'
	whole := bytes
	exp := (bits.Len64(bytes) - 1) / 10 // 0 for B, 1 for KB, ... 6 for EB
	if exp > 0 {
		div := uint64(1) << (10 * exp)
		// Tenths of the unit, rounded half up. This cannot overflow a uint64:
		// (bytes%div)*10 + div/2 stays below 1.21e19.
		scaled := (bytes/div)*10 + ((bytes%div)*10+div/2)/div
		if scaled >= 1024*10 {
			// 1023.95 or more of a unit rounds to 1024.0, which is 1.0 of the next; EB tops out at 16.
			scaled = 10
			exp++
		}
		i--
		buf[i] = "KMGTPE"[exp-1]
		whole = scaled / 10
		if fractional := scaled % 10; fractional > 0 {
			i -= 2
			buf[i], buf[i+1] = '.', byte(fractional)+'0'
		}
	}
	for ; whole >= 10; whole /= 10 { // at most 1023
		i--
		buf[i] = byte(whole%10) + '0'
	}
	i--
	buf[i] = byte(whole) + '0'
	return string(buf[i:])
}

// ToString converts arg to a string.
//
// A time.Time, alone or in a slice or array, is formatted with timeFormat[0], or as
// "2006-01-02 15:04:05" without one. A *time.Time uses its String method instead.
//
// An Error or String method that panics on a nil pointer gives "<nil>", as in fmt. Any other panic
// propagates, where fmt would print %!v(PANIC=…).
func ToString(arg any, timeFormat ...string) string {
	switch v := arg.(type) {
	case int:
		return FormatInt(int64(v))
	case int8:
		return FormatInt8(v)
	case int16:
		return FormatInt16(v)
	case int32:
		return FormatInt32(v)
	case int64:
		return FormatInt(v)
	case uint:
		return FormatUint(uint64(v))
	case uint8:
		return FormatUint8(v)
	case uint16:
		return FormatUint16(v)
	case uint32:
		return FormatUint32(v)
	case uint64:
		return FormatUint(v)
	case string:
		return v
	case []byte:
		return string(v)
	case bool:
		return strconv.FormatBool(v)
	case float32:
		return formatFloat(float64(v), 32)
	case float64:
		return formatFloat(v, 64)
	case time.Time:
		if len(timeFormat) > 0 {
			return v.Format(timeFormat[0])
		}
		return formatDateTime(v)
	case reflect.Value:
		if !v.IsValid() || !v.CanInterface() {
			return ""
		}
		return ToString(v.Interface(), timeFormat...)
	// error before fmt.Stringer to match the fmt package's precedence
	case error:
		if mayBeNilPointer(arg) {
			return nilReceiverString(arg, v.Error)
		}
		return v.Error()
	case fmt.Stringer:
		if mayBeNilPointer(arg) {
			return nilReceiverString(arg, v.String)
		}
		return v.String()
	case *string:
		if v != nil {
			return *v
		}
		return ""
	case *int:
		if v != nil {
			return FormatInt(int64(*v))
		}
		return "0"
	case *int64:
		if v != nil {
			return FormatInt(*v)
		}
		return "0"
	case *uint64:
		if v != nil {
			return FormatUint(*v)
		}
		return "0"
	case *float64:
		if v != nil {
			return formatFloat(*v, 64)
		}
		return "0"
	case *bool:
		if v != nil {
			return strconv.FormatBool(*v)
		}
		return "false"
	case []string:
		if len(v) == 0 {
			return "[]"
		}
		size := len(v) + 1
		for _, s := range v {
			size += len(s)
		}
		buf := make([]byte, 0, size)
		buf = append(buf, '[')
		for i, s := range v {
			if i > 0 {
				buf = append(buf, ' ')
			}
			buf = append(buf, s...)
		}
		buf = append(buf, ']')
		return UnsafeString(buf)
	case []int:
		if len(v) == 0 {
			return "[]"
		}
		size := len(v) + 1
		for _, n := range v {
			size += intDigits(int64(n))
		}
		buf := make([]byte, 0, size)
		buf = append(buf, '[')
		for i, n := range v {
			if i > 0 {
				buf = append(buf, ' ')
			}
			buf = AppendInt(buf, int64(n))
		}
		buf = append(buf, ']')
		return UnsafeString(buf)
	default:
		return toStringReflect(arg, timeFormat)
	}
}

// formatFloat is strconv.FormatFloat(v, 'f', -1, bitSize). Below limit the
// float type holds every integer, so a whole number there is its own shortest
// form and can go through FormatInt.
func formatFloat(v float64, bitSize int) string {
	limit := float64(1 << 53)
	if bitSize == 32 {
		limit = 1 << 24
	}
	if v > -limit && v < limit {
		if i := int64(v); float64(i) == v && (i != 0 || !math.Signbit(v)) {
			return FormatInt(i)
		}
	}
	return strconv.FormatFloat(v, 'f', -1, bitSize)
}

// formatDateTime is t.Format(time.DateTime) by way of RFC 3339, which package
// time formats faster.
func formatDateTime(t time.Time) string {
	var buf [len(time.RFC3339) + 8]byte
	b := t.AppendFormat(buf[:0], time.RFC3339)
	if b[4] != '-' { // a year outside 0..9999
		return t.Format(time.DateTime)
	}
	b[10] = ' '
	return string(b[:len(time.DateTime)])
}

// toStringReflect is ToString's reflection fallback. Keeping it separate cuts
// ToString's locals from 472 to 336 bytes and makes /int64 and /string 15% and
// 13% faster (benchstat -count=10, Xeon 2.3 GHz).
func toStringReflect(arg any, timeFormat []string) string {
	rv := reflect.ValueOf(arg)
	if !rv.IsValid() {
		return ""
	}
	kind := rv.Kind()
	if kind == reflect.Pointer && !rv.IsNil() {
		if endlessPointerType(rv.Type()) {
			return fmt.Sprint(arg)
		}
		return ToString(rv.Elem().Interface(), timeFormat...)
	} else if kind == reflect.Slice || kind == reflect.Array {
		n := rv.Len()
		if n == 0 {
			return "[]"
		}
		var buf strings.Builder
		buf.Grow(n * 8)
		buf.WriteByte('[')
		for i := range n {
			if i > 0 {
				buf.WriteByte(' ')
			}
			buf.WriteString(ToString(rv.Index(i).Interface(), timeFormat...))
		}
		buf.WriteByte(']')
		return buf.String()
	}

	return fmt.Sprint(arg)
}

// endlessPointerType reports whether pointer type t leads only to pointers, as in type T *T,
// which would make ToString overflow the stack.
func endlessPointerType(t reflect.Type) bool {
	slow := t
	for {
		for range 2 {
			if t.Kind() != reflect.Pointer {
				return false
			}
			t = t.Elem()
		}
		if slow = slow.Elem(); slow == t {
			return true
		}
	}
}

// nilPointerReflect is mayBeNilPointer without the gc shortcut.
func nilPointerReflect(v any) bool {
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Pointer && rv.IsNil()
}

// nilReceiverString calls method, the Error or String method of an arg whose
// data word is nil. If method panics and arg is a nil pointer, the result is
// "<nil>", as in fmt. For any other value the panic is raised again.
func nilReceiverString(arg any, method func() string) (s string) { //nolint:nonamedreturns // the deferred recover sets the result
	defer func() {
		if r := recover(); r != nil {
			if v := reflect.ValueOf(arg); v.Kind() != reflect.Pointer || !v.IsNil() {
				panic(r)
			}
			s = "<nil>"
		}
	}()
	return method()
}
