// Package simd provides SIMD-accelerated byte searching and validation primitives
// for the Fiber ecosystem: multi-needle scans, character-class scans, paired-byte
// scans, substring search, and ASCII validation.
//
// On amd64 CPUs with AVX2, inputs of MinLen bytes or more go to assembly kernels in
// Memchr2, Memchr3, MemchrPair, MemchrDigit, MemchrWord, MemchrNotWord, IsASCII,
// FirstNonASCII, and CountNonASCII. arm64 has NEON kernels for Memchr2, Memchr3,
// MemchrPair, and ByteSet only. Everywhere else, portable SWAR loops built on the
// swar package do the work. Accelerated reports whether the AVX2 tier is active.
//
// The AVX2 kernels above take four 32-byte vectors per iteration. The first-match
// scans and IsASCII combine the per-vector masks, so a 128-byte block costs one
// mask extraction and one branch. The scans that report a position then extract
// the four masks again in address order to find the hit. CountNonASCII cannot do
// that, because a combined mask loses the count. Its block loop counts per lane
// in vector byte lanes and reduces them once at the end. The remaining whole
// vectors are extracted and population-counted, which is why this kernel needs
// POPCNT as well as AVX2.
//
// Memmem prefilters on amd64. Needles of 2-6 bytes with two distinct values go
// through the MemchrPair kernel in haystacks of 65 bytes or more. Longer or
// single-valued needles go through a bytes.IndexByte scan for a single rare byte
// in haystacks of 128 bytes or more. Shorter haystacks, and all of them without
// AVX2, go to bytes.Index.
//
// MemchrInTable and MemchrNotInTable are plain scalar loops on every architecture,
// because a kernel cannot look bytes up in a [256]bool. ByteSet converts any set
// of bytes once into a form it can use, so its scans have AVX2 and NEON kernels
// for inputs of 8+ bytes. The AVX2 one takes one vector per iteration.
//
// There is no single-byte search here, because the Go runtime already vectorizes
// bytes.IndexByte on all major architectures.
//
// CRC32 is the one type here that does not search. It computes checksums with any
// polynomial, folding with carry-less multiplication on amd64 and arm64. Neither
// AVX2 nor Accelerated matters for it.
//
// CopyLowerMask copies its input, writes a second copy in lower case, and marks
// where one byte occurs. Its kernels only need SSE2 and NEON, so Accelerated does
// not matter for it either.
//
// This package works on []byte only. The generic helpers of the top-level utils
// package are built on it and also take strings, so callers with a string can use
// those instead of converting.
//
// Adapted from the coregex project, https://github.com/coregx/coregex
// (package simd), Copyright (c) 2025 Andrey Kolkov and contributors,
// MIT License. See the LICENSE file in this directory for the full text.
package simd

// MinLen is the input length from which the assembly kernels are used. They
// consume whole 32-byte vectors, and below one vector their setup costs more
// than they save, so shorter inputs take the SWAR fallbacks. Callers that
// choose between their own word loops and this package, as the top-level utils
// helpers do, should compare with this constant instead of a literal 32, so
// that they follow when it is retuned. ByteSet does its own routing.
const MinLen = 32

// Accelerated reports whether the AVX2 assembly kernels are in use on this
// CPU. When false, all functions use portable fallback implementations, except
// for the NEON kernels of Memchr2, Memchr3, MemchrPair, and ByteSet on arm64 and
// for CRC32 and CopyLowerMask.
func Accelerated() bool {
	return hasAVX2
}
