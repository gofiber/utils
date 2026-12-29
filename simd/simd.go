// Package simd provides byte searches and a few other byte operations with assembly
// kernels, and portable fallbacks that give the same results.
//
// On amd64 CPUs with AVX2, Memchr2, Memchr3, MemchrPair, MemchrDigit, MemchrWord,
// MemchrNotWord, IsASCII, FirstNonASCII, and CountNonASCII have kernels for inputs
// of MinLen bytes or more, ByteSet for 8 bytes or more, and Memmem for haystacks of
// 65 or 128 bytes or more, depending on the needle. On arm64, Memchr2, Memchr3,
// MemchrPair, and ByteSet have NEON kernels from the same lengths on. Accelerated
// reports whether the AVX2 kernels are active. CRC32 and CopyLowerMask do not need
// AVX2, so it does not matter for them.
//
// MemchrInTable and MemchrNotInTable are plain scalar loops, because a kernel
// cannot look bytes up in a [256]bool. ByteSet converts a set of bytes once into a
// form it can use. There is no single-byte search, because the Go runtime already
// vectorizes bytes.IndexByte.
//
// The package works on []byte only. The generic helpers of the top-level utils
// package also take strings.
//
// Adapted from the coregex project, https://github.com/coregx/coregex
// (package simd), Copyright (c) 2025 Andrey Kolkov and contributors,
// MIT License. See the LICENSE file in this directory for the full text.
package simd

// MinLen is the input length from which the assembly kernels are used. Below one
// 32-byte vector their setup costs more than they save. Callers that choose
// between their own word loops and this package should compare with this
// constant, so that they follow when it is retuned. ByteSet does its own routing.
const MinLen = 32

// Accelerated reports whether the AVX2 assembly kernels are in use on this CPU.
// The NEON kernels on arm64, CRC32 and CopyLowerMask do not depend on it.
func Accelerated() bool {
	return hasAVX2
}
