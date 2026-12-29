package utils

import (
	"net"
)

// hexFieldMaxLen is the number of hex digits an IPv6 field may hold.
const hexFieldMaxLen = 4

// IsIPv4 reports whether s is a dotted-decimal IPv4 address. It accepts exactly
// what net.ParseIP accepts for IPv4 but builds no net.IP slice, so it does not
// allocate. ParseIPv4 accepts the same strings and also returns the address.
func IsIPv4(s string) bool {
	_, ok := ParseIPv4(s)
	return ok
}

// IsIPv6 reports whether s is an IPv6 address. It accepts exactly what
// net.ParseIP accepts for IPv6 but builds no net.IP slice, so it does not
// allocate. net.ParseIP rejects zones, which rules out a "%zone" suffix.
//
// ParseIPv6 follows netip.ParseAddr and does accept zones, so the two disagree
// on zoned input. That is intended. If you rely on IsIPv6 to reject zones,
// check for '%' yourself before switching to ParseIPv6.
func IsIPv6(s string) bool {
	ellipsis := -1 // position of ellipsis in ip

	// Might have leading ellipsis
	if len(s) >= 2 && s[0] == ':' && s[1] == ':' {
		ellipsis = 0
		s = s[2:]
		// Might be only ellipsis
		if len(s) == 0 {
			return true
		}
	}

	// Loop, parsing hex numbers followed by colon.
	i := 0
	for i < net.IPv6len {
		// Hex field. The limit on the digit count is what rejects "00001": leading zeros keep the
		// value below 0xFFFF however many there are, so a limit on the value alone would let an
		// over-long field through. Four digits cannot exceed 0xFFFF, so the value needs no check.
		//
		// The first digit is tested by range, which needs no load from memory. It alone
		// settles the shortest addresses, such as "::1", and most input that is not an
		// address. The digits after it take one table lookup each.
		if len(s) == 0 {
			return false
		}
		if c := s[0]; (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
		ci := 1
		for ; ci < len(s) && unhexTable[s[ci]] != 0xFF; ci++ {
			if ci == hexFieldMaxLen {
				return false
			}
		}

		if ci < len(s) && s[ci] == '.' {
			if ellipsis < 0 && i != net.IPv6len-net.IPv4len {
				return false
			}
			if i+net.IPv4len > net.IPv6len {
				return false
			}

			if !IsIPv4(s) {
				return false
			}

			s = ""
			i += net.IPv4len
			break
		}

		// Save this 16-bit chunk.
		i += 2

		// Stop at end of string.
		s = s[ci:]
		if len(s) == 0 {
			break
		}

		// Otherwise must be followed by colon and more.
		if s[0] != ':' || len(s) == 1 {
			return false
		}
		s = s[1:]

		// Look for ellipsis.
		if s[0] == ':' {
			if ellipsis >= 0 { // already have one
				return false
			}
			ellipsis = i
			s = s[1:]
			if len(s) == 0 { // can be at end
				break
			}
		}
	}

	// Must have used entire string.
	if len(s) != 0 {
		return false
	}

	// If didn't parse enough, expand ellipsis.
	if i < net.IPv6len {
		if ellipsis < 0 {
			return false
		}
	} else if ellipsis >= 0 {
		// Ellipsis must represent at least one 0 group.
		return false
	}
	return true
}
