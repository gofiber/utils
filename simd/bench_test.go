package simd

import (
	"bytes"
	"hash/crc32"
	"strconv"
	"strings"
	"testing"
)

// The benchmarks pair each function with the closest idiomatic alternative
// (stdlib where one exists, a scalar loop otherwise) using the
// fiber-vs-default sub-run naming shared with the other packages. Inputs are
// worst-case misses so every variant scans the full haystack.

var benchSizes = []int{8, 32, 64, 512, 4096}

func benchName(n int) string {
	return strconv.Itoa(n) + "B"
}

// benchData is 'a'..'w' repeating: pure ASCII, no digits, no match for the
// searched needles below.
func benchData(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a' + byte(i%23)
	}
	return b
}

func Benchmark_Memchr2(b *testing.B) {
	for _, n := range benchSizes {
		data := benchData(n)
		b.Run(benchName(n)+"/simd", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if Memchr2(data, 'z', 'y') != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/scalar", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if memchr2Generic(data, 'z', 'y') != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/default", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if bytes.ContainsAny(data, "zy") {
					b.Fatal("unexpected match")
				}
			}
		})
	}
}

func Benchmark_Memchr3(b *testing.B) {
	for _, n := range benchSizes {
		data := benchData(n)
		b.Run(benchName(n)+"/simd", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if Memchr3(data, 'z', 'y', 'x') != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/scalar", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if memchr3Generic(data, 'z', 'y', 'x') != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/default", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if bytes.ContainsAny(data, "zyx") {
					b.Fatal("unexpected match")
				}
			}
		})
	}
}

func Benchmark_MemchrPair(b *testing.B) {
	for _, n := range benchSizes {
		data := benchData(n)
		b.Run(benchName(n)+"/simd", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if MemchrPair(data, 'a', 'c', 1) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		// The SWAR fallback directly: through the exported function it is
		// reached only below the AVX2 dispatch length on amd64 hosts.
		b.Run(benchName(n)+"/swar", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if memchrPairGeneric(data, 'a', 'c', 1) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/scalar", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if refMemchrPair(data, 'a', 'c', 1) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
	}
}

func Benchmark_MemchrDigit(b *testing.B) {
	for _, n := range benchSizes {
		data := benchData(n)
		b.Run(benchName(n)+"/simd", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if MemchrDigit(data) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/scalar", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if memchrDigitGeneric(data) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
	}
}

// benchNonWordData is a repeating run of punctuation and spaces holding no
// \w character, so MemchrWord has to scan the whole haystack. benchData
// cannot serve here: its first byte is already a word character.
func benchNonWordData(n int) []byte {
	const punct = "!\"#$%&'()*+,-./:;<=>?@[\\]^`{|}~ "
	b := make([]byte, n)
	for i := range b {
		b[i] = punct[i%len(punct)]
	}
	return b
}

func Benchmark_MemchrWord(b *testing.B) {
	for _, n := range benchSizes {
		data := benchNonWordData(n)
		b.Run(benchName(n)+"/simd", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if MemchrWord(data) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/scalar", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if memchrWordGeneric(data) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
	}
}

func Benchmark_MemchrNotWord(b *testing.B) {
	for _, n := range benchSizes {
		data := benchData(n)
		b.Run(benchName(n)+"/simd", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if MemchrNotWord(data) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/scalar", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if memchrNotWordGeneric(data) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
	}
}

// memmemBenchSizes brackets the routing points memmemMinPairedHaystack
// (65) and memmemMinSingleHaystack (128) encode. Benchmark_Memmem
// measures the exported routing end to end — its simd rows up to 64B run
// bytes.Index plus dispatch, so they show routing overhead only — while
// Benchmark_Memmem_Prefilter forces the prefilter helpers at every size,
// making the crossovers themselves reproducible from this file.
var memmemBenchSizes = []int{8, 32, 64, 96, 128, 192, 512, 4096}

func Benchmark_Memmem(b *testing.B) {
	needle := []byte("q7z")
	for _, n := range memmemBenchSizes {
		data := benchData(n)
		b.Run(benchName(n)+"/simd", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if Memmem(data, needle) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/default", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if bytes.Contains(data, needle) {
					b.Fatal("unexpected match")
				}
			}
		})
	}
}

// Benchmark_Memmem_Prefilter drives the prefilter helpers directly,
// bypassing Memmem's routing, so the memmemMinPairedHaystack and
// memmemMinSingleHaystack tradeoffs are measurable instead of asserted.
// Each helper gets the needle shape Memmem actually routes to it: the
// paired scan (short needle, two distinct rare bytes) is level with
// bytes.Index's brute-force kernel at 64B and wins from 65B up, where
// bytes.Index switches to a first-byte-anchored loop.
// The single scan (long needle) anchors on 'q', which benchData's
// repeating 'a'..'w' cycle yields every 23 bytes, so from a few hundred
// bytes up it burns its miss budget and lands on the fallback, tracking
// bytes.Index within a constant — the documented bounded worst case; its
// wins come on data where the anchor byte is genuinely rare.
func Benchmark_Memmem_Prefilter(b *testing.B) {
	pairNeedle := []byte("q7z")
	pairInfo := SelectRareBytes(pairNeedle)
	singleNeedle := []byte("the quick brown fox")
	singleInfo := SelectRareBytes(singleNeedle)
	for _, n := range memmemBenchSizes {
		data := benchData(n)
		b.Run(benchName(n)+"/paired", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if memmemPaired(data, pairNeedle, pairInfo) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/paired-stdlib", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if bytes.Contains(data, pairNeedle) {
					b.Fatal("unexpected match")
				}
			}
		})
		if n < len(singleNeedle) {
			continue
		}
		b.Run(benchName(n)+"/single", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if memmemSingle(data, singleNeedle, singleInfo.Byte1, singleInfo.Index1) != -1 {
					b.Fatal("unexpected match")
				}
			}
		})
		b.Run(benchName(n)+"/single-stdlib", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if bytes.Contains(data, singleNeedle) {
					b.Fatal("unexpected match")
				}
			}
		})
	}
}

// Benchmark_Memmem_Adversarial pins the miss-budget fallback: every
// haystack position is a rare-byte anchor and the needle mismatches only at
// its last byte, the shape that used to degrade to O(n*m). With the budget
// it must track bytes.Index within a constant.
func Benchmark_Memmem_Adversarial(b *testing.B) {
	// The mismatch byte must rank as more common than 'z' so the rare-byte
	// selection anchors on 'z' and every haystack position is a candidate.
	haystack := bytes.Repeat([]byte{'z'}, 1<<20)
	needle := append(bytes.Repeat([]byte{'z'}, 999), 'e')
	b.Run("simd", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if Memmem(haystack, needle) != -1 {
				b.Fatal("unexpected match")
			}
		}
	})
	b.Run("default", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if bytes.Contains(haystack, needle) {
				b.Fatal("unexpected match")
			}
		}
	})
}

func Benchmark_IsASCII(b *testing.B) {
	for _, n := range benchSizes {
		data := benchData(n)
		b.Run(benchName(n)+"/simd", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if !IsASCII(data) {
					b.Fatal("unexpected non-ASCII")
				}
			}
		})
		b.Run(benchName(n)+"/swar", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if !isASCIIGeneric(data) {
					b.Fatal("unexpected non-ASCII")
				}
			}
		})
	}
}

func Benchmark_FirstNonASCII(b *testing.B) {
	for _, n := range benchSizes {
		data := benchData(n)
		b.Run(benchName(n)+"/simd", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if FirstNonASCII(data) != -1 {
					b.Fatal("unexpected non-ASCII")
				}
			}
		})
		b.Run(benchName(n)+"/swar", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if firstNonASCIIGeneric(data) != -1 {
					b.Fatal("unexpected non-ASCII")
				}
			}
		})
	}
}

func Benchmark_CountNonASCII(b *testing.B) {
	for _, n := range benchSizes {
		data := benchData(n)
		b.Run(benchName(n)+"/simd", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if CountNonASCII(data) != 0 {
					b.Fatal("unexpected non-ASCII")
				}
			}
		})
		b.Run(benchName(n)+"/swar", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if countNonASCIIGeneric(data) != 0 {
					b.Fatal("unexpected non-ASCII")
				}
			}
		})
	}
}

// Benchmark_CRC32 pairs the folding kernel with the table loop behind it and with hash/crc32, which
// takes a polynomial of its own a byte at a time.
func Benchmark_CRC32(b *testing.B) {
	const poly = 0xD5828281
	c, table := NewCRC32(poly), crc32.MakeTable(poly)
	for _, n := range benchSizes {
		data := benchData(n)
		want := crc32.Checksum(data, table)
		for _, leg := range []struct {
			sum  func(p []byte) uint32
			name string
		}{
			{name: "simd", sum: c.Checksum},
			{name: "scalar", sum: func(p []byte) uint32 { return ^c.update(^uint32(0), p) }},
			{name: "default", sum: func(p []byte) uint32 { return crc32.Checksum(p, table) }},
		} {
			b.Run(benchName(n)+"/"+leg.name, func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					if leg.sum(data) != want {
						b.Fatal("wrong checksum")
					}
				}
			})
		}
	}
}

// benchInputs returns benchData of sizes[0] to sizes[1] bytes, and what to call it. Short inputs change their length from
// one to the next, as names, tokens and paths do: a byte loop over inputs of one length gains several nanoseconds from
// the branch predictor.
func benchInputs(sizes [2]int) (name string, inputs [][]byte) { //nolint:nonamedreturns // the pair reads better named
	name, data := benchName(sizes[1]), benchData(sizes[1])
	if sizes[0] < sizes[1] {
		name = strconv.Itoa(sizes[0]) + "to" + name
	}
	inputs = make([][]byte, 4096)
	for i, dice := range fill(len(inputs), 1) {
		inputs[i] = data[:sizes[0]+int(dice)%(sizes[1]-sizes[0]+1)]
	}
	return name, inputs
}

// Benchmark_ByteSet scans for a byte outside the characters of an RFC 9110 token, which the inputs
// never have.
func Benchmark_ByteSet(b *testing.B) {
	set := NewByteSet(func(c byte) bool { return isWordChar(c) || strings.IndexByte("!#$%&'*+-.^`|~", c) >= 0 })
	for _, sizes := range [][2]int{{1, 7}, {8, 15}, {16, 31}, {64, 64}, {512, 512}, {4096, 4096}} {
		name, inputs := benchInputs(sizes)
		for _, leg := range []struct {
			index func(p []byte) int
			name  string
		}{
			{name: "simd", index: set.IndexNot},
			{name: "scalar", index: func(p []byte) int { return MemchrNotInTable(p, &set.member) }},
		} {
			b.Run(name+"/"+leg.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := range b.N {
					if leg.index(inputs[i%len(inputs)]) != -1 {
						b.Fatal("unexpected match")
					}
				}
			})
		}
	}
}

// Benchmark_CopyLowerMask pairs the kernel with the word loop behind it.
func Benchmark_CopyLowerMask(b *testing.B) {
	for _, sizes := range [][2]int{{1, 7}, {8, 15}, {16, 31}, {32, 64}, {512, 512}} {
		name, inputs := benchInputs(sizes)
		dst, lower := make([]byte, sizes[1]), make([]byte, sizes[1])
		for _, leg := range []struct {
			run  func(dst, lower, src []byte, c byte) uint64
			name string
		}{
			{name: "simd", run: CopyLowerMask},
			{name: "scalar", run: copyLowerMaskGeneric},
		} {
			b.Run(name+"/"+leg.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := range b.N {
					if leg.run(dst, lower, inputs[i%len(inputs)], '/') != 0 {
						b.Fatal("unexpected match")
					}
				}
			})
		}
	}
}
