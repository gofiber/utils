<p align="center">
  <img height="125" alt="Fiber Utils" src="https://raw.githubusercontent.com/gofiber/utils/master/.github/logo-dark.svg#gh-dark-mode-only" />
  <img height="125" alt="Fiber Utils" src="https://raw.githubusercontent.com/gofiber/utils/master/.github/logo.svg#gh-light-mode-only" />
</p>

# Fiber Utils

![Release](https://img.shields.io/github/release/gofiber/utils.svg)
![Test](https://github.com/gofiber/utils/workflows/Test/badge.svg)
![Codecov](https://img.shields.io/codecov/c/github/gofiber/utils?token=3Cr92CwaPQ&style=flat-square&logo=codecov&label=codecov)
![Linter](https://github.com/gofiber/utils/actions/workflows/lint.yml/badge.svg)
[![Benchmarks](https://img.shields.io/badge/%F0%9F%93%8A%20benchmarks-charts-00ACD7.svg)](https://gofiber.github.io/utils/benchmarks/)
[![Discord](https://img.shields.io/badge/discord-join%20channel-7289DA)](https://gofiber.io/discord)

A collection of common functions for [Fiber](https://github.com/gofiber/fiber) with better performance, fewer allocations, and fewer dependencies.

## Benchmarks

Per-commit benchmark charts: <https://gofiber.github.io/utils/benchmarks/>

Each table below starts with the `go test` command that produced it. Maintainers refresh the
numbers with `make benchupdate`, or by commenting `/bench-readme` (arm64) or
`/bench-readme-amd64` on a pull request.

The tables are single runs. What the sections further down say about a change is measured
against the code before it, with `benchstat` over repeated runs of several builds whose
function layouts differ (`-ldflags=-randlayout=N`), or, where they say "as pairs", on a
shared machine whose speed changes for seconds at a time: every input is then run on the old
and on the new code back to back on one CPU, for twelve layouts of each twice, and the
figure is the median of the 24 ratios, with a sign test of them for whether it is more than
chance.

Environment:
goos: darwin
goarch: arm64
pkg: github.com/gofiber/utils/v2
cpu: Apple M2 Pro

```text
// go test ./... -benchmem -run=^$ -bench=Benchmark_ -count=1
// (swar's Benchmark_Load8_Fusion, an advisory codegen guard, is deliberately omitted)

# Case Conversion
Benchmark_ToLowerBytes/empty/fiber-12                              599341221    1.970  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/empty/fiber/unsafe-12                       613673802    1.951  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/empty/default-12                            363300402    3.316  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/http-get/fiber-12                           350302147    3.434  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/http-get/fiber/unsafe-12                    250488015    4.803  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/http-get/default-12                          65883986    18.03  ns/op     8  B/op   1  allocs/op
Benchmark_ToLowerBytes/http-get-upper/fiber-12                      95234625    12.53  ns/op     3  B/op   1  allocs/op
Benchmark_ToLowerBytes/http-get-upper/fiber/unsafe-12              242418936    4.802  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/http-get-upper/default-12                    86405012    13.85  ns/op     8  B/op   1  allocs/op
Benchmark_ToLowerBytes/header-content-type-mixed/fiber-12           52263289    22.74  ns/op    48  B/op   1  allocs/op
Benchmark_ToLowerBytes/header-content-type-mixed/fiber/unsafe-12   131711175    9.101  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/header-content-type-mixed/default-12         25312339    47.13  ns/op    48  B/op   1  allocs/op
Benchmark_ToLowerBytes/large-lower/fiber-12                        120148472    10.02  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/large-lower/fiber/unsafe-12                 100000000    10.57  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/large-lower/default-12                       16746064    71.43  ns/op    64  B/op   1  allocs/op
Benchmark_ToLowerBytes/large-upper/fiber-12                         46270634    26.82  ns/op    64  B/op   1  allocs/op
Benchmark_ToLowerBytes/large-upper/fiber/unsafe-12                 100000000    10.71  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/large-upper/default-12                       15734505    76.92  ns/op    64  B/op   1  allocs/op
Benchmark_ToLowerBytes/large-mixed/fiber-12                         46607823    26.06  ns/op    64  B/op   1  allocs/op
Benchmark_ToLowerBytes/large-mixed/fiber/unsafe-12                 100000000    10.86  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/large-mixed/default-12                       16291084    73.76  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpperBytes/empty/fiber-12                              607678140    1.976  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/empty/fiber/unsafe-12                       611928006    1.981  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/empty/default-12                            362632894    3.309  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/http-get/fiber-12                            95358867    12.55  ns/op     3  B/op   1  allocs/op
Benchmark_ToUpperBytes/http-get/fiber/unsafe-12                    249490471    4.905  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/http-get/default-12                          79248020    14.63  ns/op     8  B/op   1  allocs/op
Benchmark_ToUpperBytes/http-get-upper/fiber-12                     365516280    3.330  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/http-get-upper/fiber/unsafe-12              249981619    4.803  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/http-get-upper/default-12                    64343162    19.01  ns/op     8  B/op   1  allocs/op
Benchmark_ToUpperBytes/header-content-type-mixed/fiber-12           52506741    22.69  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpperBytes/header-content-type-mixed/fiber/unsafe-12   130478352    9.350  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/header-content-type-mixed/default-12         22415607    54.44  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpperBytes/large-lower/fiber-12                         44765679    26.92  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpperBytes/large-lower/fiber/unsafe-12                 100000000    13.68  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/large-lower/default-12                       14464340    110.7  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpperBytes/large-upper/fiber-12                        100000000    11.98  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/large-upper/fiber/unsafe-12                  83808488    13.94  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/large-upper/default-12                       13142096    87.35  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpperBytes/large-mixed/fiber-12                         33038661    32.75  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpperBytes/large-mixed/fiber/unsafe-12                 100000000    10.93  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/large-mixed/default-12                       15034422    98.27  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/empty/fiber-12                                   595298628    2.309  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/empty/fiber/unsafe-12                            595273404    2.021  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/empty/default-12                                 636980288    1.883  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get/fiber-12                                 97025577    12.40  ns/op     3  B/op   1  allocs/op
Benchmark_ToUpper/http-get/fiber/unsafe-12                         244711635    4.857  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get/default-12                               59790234    19.54  ns/op     8  B/op   1  allocs/op
Benchmark_ToUpper/http-get-upper/fiber-12                          383218539    3.056  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get-upper/fiber/unsafe-12                   247851331    4.864  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get-upper/default-12                        223044249    5.182  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/header-content-type-mixed/fiber-12                52628502    24.13  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpper/header-content-type-mixed/fiber/unsafe-12        127726341    9.233  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/header-content-type-mixed/default-12              11549816    104.0  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpper/large-lower/fiber-12                              42409070    26.04  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-lower/fiber/unsafe-12                      100000000    11.00  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-lower/default-12                             7051911    169.0  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-upper/fiber-12                             123837582    9.590  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-upper/fiber/unsafe-12                      100000000    10.83  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-upper/default-12                            19115356    61.51  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-mixed/fiber-12                              45872143    27.77  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-mixed/fiber/unsafe-12                      100000000    11.00  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-mixed/default-12                             5927710    203.1  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/empty/fiber-12                                   613625554    1.952  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/empty/fiber/unsafe-12                            572670608    1.989  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/empty/default-12                                 644769141    1.863  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/fiber-12                                395302272    3.034  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/fiber/unsafe-12                         252231990    4.813  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/default-12                              284202345    4.219  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get-upper/fiber-12                          100000000    12.08  ns/op     3  B/op   1  allocs/op
Benchmark_ToLower/http-get-upper/fiber/unsafe-12                   252859507    4.816  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get-upper/default-12                         60415860    19.54  ns/op     8  B/op   1  allocs/op
Benchmark_ToLower/header-content-type-mixed/fiber-12                53446660    22.49  ns/op    48  B/op   1  allocs/op
Benchmark_ToLower/header-content-type-mixed/fiber/unsafe-12        131152108    9.153  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/header-content-type-mixed/default-12              18039788    66.79  ns/op    48  B/op   1  allocs/op
Benchmark_ToLower/large-lower/fiber-12                             120227584    9.982  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-lower/fiber/unsafe-12                      100000000    10.68  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-lower/default-12                            24070928    48.79  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-upper/fiber-12                              44699118    25.92  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-upper/fiber/unsafe-12                      100000000    10.74  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-upper/default-12                             7075200    170.0  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-mixed/fiber-12                              46426453    26.01  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-mixed/fiber/unsafe-12                      100000000    10.74  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-mixed/default-12                             5682778    204.3  ns/op    64  B/op   1  allocs/op

# Add Trailing Slash
Benchmark_AddTrailingSlashBytes/empty-12                          1000000000   0.5857  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashBytes/slash-only-12                     1000000000   0.8694  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashBytes/short-no-slash-12                  100000000    11.65  ns/op     4  B/op   1  allocs/op
Benchmark_AddTrailingSlashBytes/short-with-slash-12               1000000000   0.8867  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashBytes/path-no-slash-12                    93543546    13.36  ns/op    16  B/op   1  allocs/op
Benchmark_AddTrailingSlashBytes/path-with-slash-12                1000000000   0.9011  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashString/empty-12                         1000000000   0.2926  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashString/slash-only-12                    1000000000   0.4482  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashString/short-no-slash-12                 100000000    11.37  ns/op     4  B/op   1  allocs/op
Benchmark_AddTrailingSlashString/short-with-slash-12              1000000000   0.4502  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashString/path-no-slash-12                   82427726    14.41  ns/op    16  B/op   1  allocs/op
Benchmark_AddTrailingSlashString/path-with-slash-12               1000000000   0.4529  ns/op     0  B/op   0  allocs/op

# EqualFold
Benchmark_EqualFoldBytes/fiber-12                                   67368261    18.48  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFoldBytes/default-12                                 17774803    65.91  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold/fiber-12                                        80501566    14.75  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold/default-12                                      18314365    65.96  ns/op     0  B/op   0  allocs/op

# Search
// amd64 note: IndexAny2/IndexAny3 dispatch to package simd for 32+ byte
// inputs; these arm64 rows keep the portable SWAR path. For amd64 numbers
// see the Benchmark_Memchr2/Benchmark_Memchr3 rows in the simd section
// below (the kernels these functions dispatch to).
Benchmark_IndexAny2/7B/swar-12                                     282163779    4.297  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/7B/scalar-12                                   314553402    3.826  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/7B/stdlib-indexany-12                           50085909    23.97  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/8B/swar-12                                     522780714    2.289  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/8B/scalar-12                                   271494799    4.206  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/8B/stdlib-indexany-12                           44831599    26.78  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/16B/swar-12                                    393245086    3.047  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/16B/scalar-12                                  168476984    7.117  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/16B/stdlib-indexany-12                         100000000    10.03  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/32B/swar-12                                    252199587    4.802  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/32B/scalar-12                                   84105762    14.27  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/32B/stdlib-indexany-12                          70291048    17.37  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/64B/swar-12                                    144335962    8.290  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/64B/scalar-12                                   42694686    28.60  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/64B/stdlib-indexany-12                          37615540    32.23  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/512B/swar-12                                    20231538    59.71  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/512B/scalar-12                                   5071586    233.6  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/512B/stdlib-indexany-12                          4448119    274.2  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/7B/swar-12                                     221889592    5.397  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/7B/scalar-12                                   240859849    4.977  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/8B/swar-12                                     445742876    2.689  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/8B/scalar-12                                   211981612    5.620  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/16B/swar-12                                    326475568    3.739  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/16B/scalar-12                                  100000000    10.31  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/32B/swar-12                                    196365920    6.112  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/32B/scalar-12                                   60021255    19.81  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/64B/swar-12                                    100000000    10.98  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/64B/scalar-12                                   31180405    38.97  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/512B/swar-12                                    15466316    79.22  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/512B/scalar-12                                   3911382    307.1  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-8B/swar-12                                332497509    3.634  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-8B/scalar-12                              491493494    2.408  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-32B/swar-12                               149769112    7.928  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-32B/scalar-12                              44041342    27.13  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/hit-32B/swar-12                                138732252    8.758  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/hit-32B/scalar-12                               33871633    30.73  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/hit-tail/swar-12                               100000000    12.34  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/hit-tail/scalar-12                              16138168    75.39  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-64B/swar-12                               100000000    11.37  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-64B/scalar-12                              17902330    67.78  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-512B/swar-12                               17640939    67.65  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-512B/scalar-12                              2211582    544.4  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/long-hit-64B/swar-12                           100000000    11.58  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/long-hit-64B/scalar-12                          23906326    51.33  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/long-miss-64B/swar-12                          100000000    11.33  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/long-miss-64B/scalar-12                         23553600    50.27  ns/op     0  B/op   0  allocs/op

# ASCII
// amd64 note: IsASCII dispatches to package simd for 32+ byte inputs;
// these arm64 rows keep the portable SWAR path. See the simd section
// below for amd64 numbers.
Benchmark_IsASCII/7B/swar-12                                       238699563    5.001  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/7B/scalar-12                                     292669958    4.064  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/8B/swar-12                                       439961722    2.687  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/8B/scalar-12                                     274732192    4.364  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/16B/swar-12                                      367179319    3.255  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/16B/scalar-12                                    179331987    6.706  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/32B/swar-12                                      368345228    3.271  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/32B/scalar-12                                    100000000    11.62  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/64B/swar-12                                      265505815    4.486  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/64B/scalar-12                                     57864440    21.33  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/512B/swar-12                                      47664915    25.14  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/512B/scalar-12                                     7081790    169.5  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/7B/swar-12                              142234436    8.424  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/7B/scalar-12                            142394628    8.174  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/8B/swar-12                              401721262    3.099  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/8B/scalar-12                            138047568    8.654  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/16B/swar-12                             244592613    5.059  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/16B/scalar-12                            75413396    15.94  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/32B/swar-12                             138857455    8.875  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/32B/scalar-12                            39539425    30.18  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/64B/swar-12                              75193269    16.46  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/64B/scalar-12                            20898807    57.81  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/512B/swar-12                              9634008    124.9  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/512B/scalar-12                            2619062    460.6  ns/op     0  B/op   0  allocs/op

# Trim
Benchmark_TrimRight/fiber-12                                       587360972    2.043  ns/op     0  B/op   0  allocs/op
Benchmark_TrimRight/default-12                                     417142952    2.887  ns/op     0  B/op   0  allocs/op
Benchmark_TrimRightBytes/fiber-12                                  590828253    2.067  ns/op     0  B/op   0  allocs/op
Benchmark_TrimRightBytes/default-12                                374548395    3.236  ns/op     0  B/op   0  allocs/op
Benchmark_TrimLeft/fiber-12                                        590822072    2.030  ns/op     0  B/op   0  allocs/op
Benchmark_TrimLeft/default-12                                      408184784    2.967  ns/op     0  B/op   0  allocs/op
Benchmark_TrimLeftBytes/fiber-12                                   592875732    2.033  ns/op     0  B/op   0  allocs/op
Benchmark_TrimLeftBytes/default-12                                 405921434    2.967  ns/op     0  B/op   0  allocs/op
Benchmark_Trim/fiber-12                                            317625432    3.758  ns/op     0  B/op   0  allocs/op
Benchmark_Trim/default-12                                          250173384    4.735  ns/op     0  B/op   0  allocs/op
Benchmark_Trim/default.trimspace-12                                241883282    5.022  ns/op     0  B/op   0  allocs/op
Benchmark_TrimBytes/fiber-12                                       308885211    3.858  ns/op     0  B/op   0  allocs/op
Benchmark_TrimBytes/default-12                                     254064188    4.802  ns/op     0  B/op   0  allocs/op
Benchmark_TrimBytes/default.trimspace-12                           224231778    5.330  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/empty-12                                1000000000   0.3017  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/empty-12                               583064172    2.074  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/spaces-12                                387354229    3.059  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/spaces-12                              320059388    3.651  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/ascii-word-12                            345078337    3.535  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/ascii-word-12                          270603267    4.465  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/auth-header-bearer-12                    291494109    4.141  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/auth-header-bearer-12                  224087944    5.329  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/auth-header-basic-12                     390765345    3.047  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/auth-header-basic-12                   258943531    4.718  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/accept-encoding-12                       344369745    3.490  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/accept-encoding-12                     277203638    4.347  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/content-type-12                          344263705    3.506  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/content-type-12                        276213367    4.343  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/x-forwarded-for-12                       460119685    2.653  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/x-forwarded-for-12                     296468840    4.058  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/query-params-12                          330053276    3.520  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/query-params-12                        275688495    4.352  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/ascii-long-12                            275511898    4.342  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/ascii-long-12                          206143018    5.807  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/no-trim-12                              1000000000   0.5914  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/no-trim-12                             451842741    2.634  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/mixed-whitespace-12                      296083767    4.054  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/mixed-whitespace-12                    224007750    5.294  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/empty-12                           1000000000   0.2914  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/empty-12                          519488766    2.352  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/spaces-12                           410959255    2.966  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/spaces-12                         315602949    3.827  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/ascii-word-12                       341217429    3.519  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/ascii-word-12                     247799318    4.667  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/auth-header-bearer-12               295130076    4.182  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/auth-header-bearer-12             209162235    5.685  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/auth-header-basic-12                393366796    3.053  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/auth-header-basic-12              240882009    4.930  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/accept-encoding-12                  343673244    3.512  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/accept-encoding-12                250962042    4.642  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/content-type-12                     344382758    3.516  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/content-type-12                   250622116    4.693  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/x-forwarded-for-12                  459435145    2.621  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/x-forwarded-for-12                276595178    4.359  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/query-params-12                     341144192    3.526  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/query-params-12                   255843174    4.873  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/ascii-long-12                       270183530    4.445  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/ascii-long-12                     189740618    6.335  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/no-trim-12                         1000000000   0.5969  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/no-trim-12                        406072189    2.941  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/mixed-whitespace-12                 289382116    4.057  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/mixed-whitespace-12               218559462    5.493  ns/op     0  B/op   0  allocs/op

# Convert
Benchmark_ConvertToBytes/fiber-12                                  320332576    3.787  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/int-12                                          499429904    2.382  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/int8-12                                         614406423    1.965  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/int16-12                                        486644316    2.463  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/int32-12                                        495227163    2.422  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/int64-12                                        502362236    2.429  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/uint-12                                         561693333    2.101  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/uint8-12                                        611239028    1.965  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/uint16-12                                       573383422    2.127  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/uint32-12                                       575723191    2.093  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/uint64-12                                       575901750    2.089  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/string-12                                       613909396    1.959  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/[]uint8-12                                       96832432    12.11  ns/op    16  B/op   1  allocs/op
Benchmark_ToString/bool-12                                         608058547    1.990  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/float32-12                                       23195016    47.11  ns/op     4  B/op   1  allocs/op
Benchmark_ToString/float64-12                                       17204126    70.24  ns/op     4  B/op   1  allocs/op
Benchmark_ToString/time.Time-12                                     13103935    91.85  ns/op    24  B/op   1  allocs/op
Benchmark_ToString/time.Time#01-12                                  13198113    91.22  ns/op    24  B/op   1  allocs/op
Benchmark_ToString/[]string-12                                      65187865    18.35  ns/op    16  B/op   1  allocs/op
Benchmark_ToString/[]int-12                                         54417859    21.53  ns/op     8  B/op   1  allocs/op
Benchmark_ToString/[2]int-12                                        32691942    36.57  ns/op    16  B/op   1  allocs/op
Benchmark_ToString/[][]int-12                                        9382754    128.8  ns/op   112  B/op   6  allocs/op
Benchmark_ToString/[]interface_{}-12                                10584483    114.5  ns/op    72  B/op   3  allocs/op
Benchmark_ToString/utils.MyStringer-12                             365979882    3.277  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/utils.CustomType-12                              11649330    102.5  ns/op    16  B/op   1  allocs/op
Benchmark_ToString_concurrency/int-12                             1000000000   0.2619  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/int8-12                            1000000000   0.2202  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/int16-12                           1000000000   0.2708  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/int32-12                           1000000000   0.2658  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/int64-12                           1000000000   0.2658  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/uint-12                            1000000000   0.2281  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/uint8-12                           1000000000   0.2223  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/uint16-12                          1000000000   0.2396  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/uint32-12                          1000000000   0.2273  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/uint64-12                          1000000000   0.2271  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/string-12                          1000000000   0.2117  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/[]uint8-12                          213842515    5.718  ns/op    16  B/op   1  allocs/op
Benchmark_ToString_concurrency/bool-12                            1000000000   0.2118  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/float32-12                          201081819    6.011  ns/op     4  B/op   1  allocs/op
Benchmark_ToString_concurrency/float64-12                          142000966    8.799  ns/op     4  B/op   1  allocs/op
Benchmark_ToString_concurrency/time.Time-12                         71451783    18.04  ns/op    24  B/op   1  allocs/op
Benchmark_ToString_concurrency/time.Time#01-12                      69313578    17.74  ns/op    24  B/op   1  allocs/op
Benchmark_ToString_concurrency/[]string-12                         187564670    6.455  ns/op    16  B/op   1  allocs/op
Benchmark_ToString_concurrency/[]int-12                            262707805    4.498  ns/op     8  B/op   1  allocs/op
Benchmark_ToString_concurrency/[2]int-12                           129274200    8.777  ns/op    16  B/op   1  allocs/op
Benchmark_ToString_concurrency/[][]int-12                           22638411    52.65  ns/op   112  B/op   6  allocs/op
Benchmark_ToString_concurrency/[]interface_{}-12                    34120837    35.36  ns/op    72  B/op   3  allocs/op
Benchmark_ToString_concurrency/utils.MyStringer-12                1000000000   0.4259  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/utils.CustomType-12                  54806094    25.95  ns/op    16  B/op   1  allocs/op
Benchmark_UnsafeBytes/unsafe-12                                   1000000000   0.5658  ns/op     0  B/op   0  allocs/op
Benchmark_UnsafeBytes/default-12                                    88407558    13.50  ns/op    16  B/op   1  allocs/op
Benchmark_UnsafeString/unsafe-12                                  1000000000   0.3545  ns/op     0  B/op   0  allocs/op
Benchmark_UnsafeString/default-12                                  100000000    12.09  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/0-12                                            395954607    3.023  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSize/1-12                                             65295756    18.15  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/500-12                                           58264801    20.92  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1024-12                                          60886531    19.80  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1126-12                                          53409986    22.69  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1048576-12                                       60969927    19.41  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1153024-12                                       53647869    22.12  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1073741824-12                                    63792180    19.05  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1180696576-12                                    54560540    22.02  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1099511627776-12                                 64080169    18.85  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1209033293824-12                                 52957434    22.01  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1125899906842624-12                              65629659    18.33  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1238050092875776-12                              56535770    21.73  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1152921504606846976-12                           64569356    18.56  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/1267763295104794624-12                           56481996    21.10  ns/op    16  B/op   1  allocs/op

# Format and Append
Benchmark_FormatUint/small/fiber-12                                607527520    1.966  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint/small/strconv-12                              607521366    1.973  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint/medium/fiber-12                                64427509    19.04  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint/medium/strconv-12                              59566404    20.42  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint/large/fiber-12                                 45395149    26.16  ns/op    24  B/op   1  allocs/op
Benchmark_FormatUint/large/strconv-12                               45620366    26.38  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/small_pos/fiber-12                             608898928    1.963  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_pos/strconv-12                           598721480    1.976  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_neg/fiber-12                             616958124    1.946  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_neg/strconv-12                            87181050    13.77  ns/op     3  B/op   1  allocs/op
Benchmark_FormatInt/medium_pos/fiber-12                             63105722    19.12  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_pos/strconv-12                           57454753    20.70  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_neg/fiber-12                             63631222    19.10  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_neg/strconv-12                           61296942    20.17  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/large_pos/fiber-12                              48604558    25.08  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_pos/strconv-12                            45605844    26.25  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_neg/fiber-12                              47388217    25.09  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_neg/strconv-12                            45871998    26.10  ns/op    24  B/op   1  allocs/op
Benchmark_FormatUint32/fiber-12                                     63452196    18.63  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint32/strconv-12                                   59485942    20.08  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt32/fiber-12                                      63030724    18.98  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt32/strconv-12                                    61887302    19.69  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint16/fiber-12                                     80149611    14.48  ns/op     5  B/op   1  allocs/op
Benchmark_FormatUint16/strconv-12                                   77022440    15.43  ns/op     5  B/op   1  allocs/op
Benchmark_FormatInt16/fiber-12                                      79013646    15.23  ns/op     8  B/op   1  allocs/op
Benchmark_FormatInt16/strconv-12                                    79695165    15.24  ns/op     8  B/op   1  allocs/op
Benchmark_FormatUint8/fiber-12                                     599811685    1.947  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint8/strconv-12                                    84144096    14.18  ns/op     3  B/op   1  allocs/op
Benchmark_FormatInt8/fiber-12                                      630717244    1.985  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt8/strconv-12                                     83826201    14.24  ns/op     4  B/op   1  allocs/op
Benchmark_AppendUint/fiber-12                                      130817422    9.139  ns/op     0  B/op   0  allocs/op
Benchmark_AppendUint/strconv-12                                    100000000    10.08  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/small_neg/fiber-12                             369512403    3.266  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/small_neg/strconv-12                           213341739    5.627  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/medium_neg/fiber-12                            125937435    9.531  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/medium_neg/strconv-12                          122490632    9.791  ns/op     0  B/op   0  allocs/op

# Token
Benchmark_GenerateSecureToken/16_bytes-12                            4565527    258.6  ns/op    24  B/op   1  allocs/op
Benchmark_GenerateSecureToken/32_bytes-12                            4306404    280.8  ns/op    48  B/op   1  allocs/op
Benchmark_TokenGenerators/UUIDv4-12                                  4019139    288.2  ns/op    64  B/op   2  allocs/op
Benchmark_TokenGenerators/SecureToken-12                             4360036    276.9  ns/op    48  B/op   1  allocs/op

# HTTP
Benchmark_GetMIME/fiber-12                                          22321272    53.90  ns/op     0  B/op   0  allocs/op
Benchmark_GetMIME/default-12                                        17492530    68.46  ns/op     0  B/op   0  allocs/op
Benchmark_ParseVendorSpecificContentType/vendorContentType-12      125467813    9.619  ns/op     0  B/op   0  allocs/op
Benchmark_ParseVendorSpecificContentType/defaultContentType-12     404169172    2.974  ns/op     0  B/op   0  allocs/op
Benchmark_StatusMessage/fiber-12                                  1000000000   0.3349  ns/op     0  B/op   0  allocs/op
Benchmark_StatusMessage/default-12                                 460456902    2.610  ns/op     0  B/op   0  allocs/op

# IP
Benchmark_IsIPv4/fiber-4                                            56396187    21.72  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv4/default-4                                          28357074    40.38  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv6/fiber-4                                            19461662    62.01  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv6/default-4                                          13315670    89.84  ns/op     0  B/op   0  allocs/op

# Parse
Benchmark_ParseUint/fiber-12                                       236748204    5.049  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint/fiber_bytes-12                                 224650773    5.348  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint/default-12                                      88588122    13.75  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/6digit-12                            207540178    5.769  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/8digit-12                            222360716    5.403  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/12digit-12                           156132950    7.699  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/19digit-12                           135049720    8.880  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/1digit-12                            338642533    3.553  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/4digit-12                            212370570    5.672  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/fiber-12                                        299791800    3.981  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/fiber_bytes-12                                  288714712    4.165  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/default-12                                       76370292    15.48  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt32/fiber-12                                      200451391    5.988  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt32/fiber_bytes-12                                201629558    5.956  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt32/default-12                                     78384832    15.71  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/fiber-12                                      220670613    5.462  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/fiber_bytes-12                                220175068    5.430  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/default-12                                    100000000    10.71  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/fiber-12                                       277948545    4.279  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/fiber_bytes-12                                 264784368    4.566  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/default-12                                     142184748    8.373  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/fiber-12                                     238916116    5.025  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/fiber_bytes-12                               222286592    5.409  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/default-12                                    90395479    13.33  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/fiber-12                                     251398184    4.828  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/fiber_bytes-12                               248772012    4.838  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/default-12                                   137015901    8.788  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/fiber-12                                      360430984    3.427  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/fiber_bytes-12                                327526336    3.659  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/default-12                                    181904056    6.438  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat64/fiber-12                                     82912768    14.76  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat64/fiber_bytes-12                               95692504    12.68  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat64/default-12                                   50109265    25.05  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat32/fiber-12                                     76648135    15.76  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat32/fiber_bytes-12                               86422119    13.63  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat32/default-12                                   47198646    25.41  ns/op     0  B/op   0  allocs/op

# Time
Benchmark_CalculateTimestamp/fiber-12                             1000000000   0.3366  ns/op     0  B/op   0  allocs/op
Benchmark_CalculateTimestamp/default-12                             36163686    32.69  ns/op     0  B/op   0  allocs/op
Benchmark_CalculateTimestamp/fiber_asserted-12                       4471299    267.8  ns/op    12  B/op   2  allocs/op
Benchmark_CalculateTimestamp/default_asserted-12                     3991147    298.7  ns/op     8  B/op   2  allocs/op

# URL
Benchmark_AppendPathSegmentsEscape/1-segment/fiber-12               84056664    13.99  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/1-segment/split-loop-12          56022625    21.97  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/3-segments/fiber-12              88724314    13.65  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/3-segments/split-loop-12         36393044    32.41  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/6-segments/fiber-12              87622688    13.82  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/6-segments/split-loop-12         23307777    51.23  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/escaping/fiber-12                37647206    31.85  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/escaping/split-loop-12           21136993    58.06  ns/op     0  B/op   0  allocs/op

# XML
Benchmark_GolangXMLEncoder-12                                         574852     2040  ns/op  4864  B/op  12  allocs/op
Benchmark_DefaultXMLEncoder-12                                        593738     2012  ns/op  4864  B/op  12  allocs/op
Benchmark_DefaultXMLDecoder-12                                        309031     3876  ns/op  2892  B/op  57  allocs/op
```

See all the benchmarks under <https://gofiber.github.io/utils/benchmarks>

## Case-insensitive matching helpers

`EqualFold`, `IndexFold`, `ContainsFold`, `HasPrefixFold`, and
`HasSuffixFold` compare ASCII case-insensitively using the SWAR word
loops: only `A`..`Z`/`a`..`z` fold, every other byte (including bytes
>= 0x80) must match exactly. `HasPrefixFold` and `HasSuffixFold` cover
the header checks Fiber otherwise spells as an allocation-prone
`ToLower` + `HasPrefix`/`HasSuffix` pair (authorization schemes such as
`Bearer`, content-type prefixes such as `multipart/form-data`, suffixes
such as `+json`), and like the other Fold helpers they take the needle
as a plain string because call sites pass constant tokens. Their
`Benchmark_HasPrefixFold`/`Benchmark_HasSuffixFold` numbers are tracked
on the [benchmark charts](https://gofiber.github.io/utils/benchmarks/)
and join the catalog above on its next regeneration.

Two words are compared through their XOR instead of being folded each:
they match when the lanes that differ do so in the case bit alone and
hold a letter, so a word that differs anywhere else is rejected in two
operations, and one in another case costs a single range test, whose
two sums are XORed for the letters and tested against the differing
lanes where they are, without a mask or a shift of its own. A token
of 4 to 7 bytes, as `bearer `, `basic `, `gzip` and `+json` are, is two
overlapping 4-byte windows in one word for `EqualFold`, `HasPrefixFold`
and `HasSuffixFold` alike, and `EqualFold` packs one of 1 to 3 bytes
from its first, middle and last byte.

Measuring `EqualFold` takes more than one build. From 17 bytes on, its
code for strings runs at one of two speeds on an Intel Xeon @ 2.30GHz, by
whether the linker has put the function at 0 or at 32 modulo 64: two equal
strings of 17 bytes take 3.2 ns or 4.9 ns and two of 64 bytes 8.9 ns or
10.9 ns, with the same instructions. An edit anywhere in the package can
move it, so a comparison of one build with another reads up to 50% either
way for nothing. Of 30 builds each with shuffled function layouts
(`-ldflags=-randlayout=N`), the fastest before and the fastest after the
rework of the XOR test above are within 3% of each other at every length,
but for equal inputs of one to three bytes, which take 5% to 7% less, a
mismatch in four to seven bytes, 6% to 8% less, and a mismatch in the
last of 17 bytes, 4.5% more.

`IndexFold` stays linear when the haystack is built against the needle:
for a needle of nine bytes or more, once the candidates that fail their
verification have cost more than a fixed share of the bytes scanned, a
Rabin-Karp search over the folded bytes finishes the job, as in
`strings.Index`. A 1 MiB haystack of `a` searched for `AAAA...b` (63
`A`s) takes 1.7 ms where the candidate-by-candidate check took 21 ms;
benchstat over ten runs on an Intel Xeon @ 2.30GHz, and the ordinary rows
stay within 5% of what they were. `Benchmark_IndexFold/adversarial-*`
reproduces it.

`HashFold` is the hashing half of a case-insensitive lookup table whose
other half is `EqualFold`: strings `EqualFold` reports equal hash equal,
so a table of field or header names can be probed with a key in any case
without first lower-casing a copy of it. It folds each word with
`swar.ToLowerWord` as it loads it and mixes with wyhash's widening
multiply: keys under eight bytes, as most are, pack into one word and
cost one multiply, with the length in the multiplier so that keys which
pack alike, such as `a` and `aa`, stay apart; longer keys take one
multiply for each sixteen bytes before the last sixteen, and two more to
finish. It takes no seed and is no
defense against collisions planned in advance, so it suits keys of the
program's own, such as the fields of a struct, rather than keys an
attacker picks. Against `maphash.String` of a `strings.ToLower` copy,
benchstat over ten runs on an Intel Xeon @ 2.80GHz measured 4.8 ns
against 13.2 ns for a 2-byte key, 4.5 ns against 50.7 ns for a 4-byte
key and 14.7 ns against 184 ns for a 48-byte key, where the copy also
allocates;
`go test -run='^$' -bench='^Benchmark_HashFold$' -benchmem -count=10 . > hashfold.txt`
followed by `benchstat hashfold.txt` reproduces that comparison. The
`HashFold` rows in the amd64 table below, like the table's other rows,
are a single run on the machine its header names.

## HTTP dates

`AppendHTTPDate` and `FormatHTTPDate` write a time in the RFC 9110
preferred HTTP date format (`Mon, 02 Jan 2006 15:04:05 GMT`,
`net/http.TimeFormat`), byte-identical to `time.Format` with that layout
but without walking a layout string: the calendar fields come from one
civil-date conversion of `t.Unix()` (Hinnant's era arithmetic, instead of
the three `abs()` walks behind `Date`, `Clock`, and `Weekday`), and are
written into the fixed-width template with two-digit table lookups.
`ParseHTTPDate` is the reverse: canonical preferred-format input takes a
strict scalar fast path whose validated fields feed `time.Unix` directly
— the same `Time` value `time.Date` builds, minus its normalization pass —
and everything else — the obsolete RFC 850 and asctime forms, unusual
casing, non-GMT zone names, padding — falls back to `time.Parse` on the
text with the space, tab, CR, and LF around it trimmed (unlike
`net/http.ParseTime`, which does not trim), keeping its results and
its errors. Both directions are
pinned to the `time` package by a day-by-day sweep over the years
0..9999. `Date`, `Last-Modified`, and `If-Modified-Since` handling sit on
every request/response, which makes these the highest-leverage helpers in
this group for Fiber.

## URL escaping

`AppendQueryEscape`/`AppendPathEscape` and
`AppendQueryUnescape`/`AppendPathUnescape` produce byte-identical results
(and, for the unescape pair, identical `url.EscapeError` values) to their
`net/url` counterparts, append-style and without allocating when `dst`
has the room. A `dst` too small for `s` itself grows once, to the size of
the result: the bytes to escape, or the `%` to decode, are counted first,
where appending piece by piece grew a `nil` `dst` four or five times for
a 64-byte value. One that holds `s` is not counted, so that a reused
buffer with room for the result pays nothing for that, and grows as
`append` does should the escapes not fit. Nothing is written past the
result.
The escape tables are pinned to `net/url.shouldEscape` by exhaustive
per-byte tests, and bytes that need no escaping are skipped a word at a
time: eight lookups from one load, and one branch. Unescaping jumps
between escape sites with the vectorized
scans (`IndexAny2` when `+` needs rewriting, `bytes.IndexByte` otherwise)
and copies clean spans wholesale, so route parameters and query values
without escapes — the common case — cost one scan and one copy. Once an
escape comes fewer than four bytes after another, as in percent-encoded
UTF-8 or a value dense in `%20` and `+`, a byte loop decodes the rest,
without a scan and a copy for each escape, and looks for the next one
with a scan only after eight bytes without any. Decoding
never grows the input, so `dst` may be `s[:0]` on a common backing array
to unescape in place; escaping can grow the input, so there `dst` must
not alias `s`.

`AppendPathSegmentsEscape` covers a whole multi-segment path in one pass:
it escapes every segment as `AppendPathEscape` does and keeps the `/`
between them. The output equals escaping each segment and joining with
`/`, pinned per byte and by fuzzing; `net/url`'s whole-path escaping
differs, as it also leaves `;` and `,` unescaped. The catalog above
measures it against the per-segment loop a caller writes without it; the
other URL benchmarks are still in the amd64 block below.

## JSON string escaping

`AppendJSONString` appends a value as a double-quoted JSON string,
byte-identical to `encoding/json.Marshal` of the same string through Go
1.26 — including its default HTML escaping (`<`, `>`, `&`), the `\ufffd`
replacement of invalid UTF-8 bytes, and the U+2028/U+2029 escapes — without
any of `Marshal`'s reflection or allocation. From Go 1.27, `Marshal` writes
a raw U+FFFD for an invalid byte where `AppendJSONString` keeps the
six-character `\ufffd` escape; both decode to the same string, and every
other input stays byte-identical. Clean spans are located with a SWAR
scan (the same first-match-mask technique as `IndexNonQuotable`) and
copied wholesale. A word is tested in four steps for the seven kinds of
byte that end such a span: `"` and `&` differ in one bit, as `<` and `>`
do, so setting that bit tests each pair at once, a backslash is the third
test, and one subtraction marks the bytes below 0x20 beside the top bits
the word already has for those of 0x80 and more. A value of under 16
bytes, as a key and many a value are, is read as one or two words of
windows that overlap; with nothing to escape, the same words are stored
behind the opening quote and the closing one behind them, with no `append`
and no call to copy them, and nothing is written behind the result. A
first byte that needs something, as text outside ASCII starts with, is seen
before the words are read. A longer value is scanned two words per branch
up to its first byte that needs something, which most never have, and its
last two words are read as they come, overlapping what was scanned. Behind
an escape in the last 8 bytes, where another one is likely, the bytes are
looked up one at a time.
In a run of non-ASCII bytes, a well-formed rune of two, three or four bytes
is told from its bytes, and so are U+2028, U+2029 and a byte that belongs to
no rune: `utf8.DecodeRune` is not called, and tests compare every lead byte
with every second byte, and four-byte runes at the edges of their ranges,
against a reference that decodes a rune at a time. A `dst` too small for a
value of 7 bytes or more and its quotes grows once, to hold them, where
appending the quotes and the value in turn grew a `nil` one two to five
times; a shorter value fits the 8 bytes an append takes at the least. This
is the building block for hand-rolled JSON hot paths such as access-log
lines and error bodies.

Testing a short value as a whole is what a document of many keys and
values gains from. `Benchmark_AppendJSONString_Mixed` escapes 1024 values of
1 to 24 bytes in turn, whose lengths change from call to call, one in
eight with a quote in it: benchstat over six builds with different
function layouts, four to six runs each, on an Intel Xeon @ 2.30GHz gives
it -29% (13.2 ns to 9.4 ns a value) against the byte loop that read such
values before and took a branch on every length, and a single clean value
-43% at 2 bytes, -45% at 7, -39% at 12, -51% at 16 and -52% at 64.

A value of under 8 bytes that has something to escape is not worth the
words. ASCII of that length with an escape in it, and a value of under 4
bytes that is not all plain, are written by one loop over bytes and runes
that appends as it goes; a value of 4 to 7 bytes with a rune in it is still
scanned as one word, and stored as two 4-byte windows where it turns out to
need no escape. Against that same byte loop, with one such value escaped
again and again as a benchmark of a single input does, and measured as
pairs on an Intel Xeon @ 2.10GHz: a quote alone takes 5.1 ns where it took 7.9 ns, 33% less; `a"` takes 18% less, `a&b` 22%, `<b>` 37%, `a\tb\tc` 26%, `{"a":1}` 20%, an invalid byte 27%, `a\xffb` 21%, U+2028 17%, `Zürich` 14%, `hello"` 11%, `"hello!` 4% and a four-byte rune 3%. Of the 184 inputs that the comparison runs, from an empty value to 256 bytes, into a `dst` with room, as a byte slice and into a `nil` one, 176 take less by more than chance allows and none takes more.

## IP address parsing

`ParseIPv4` and `ParseIPv6` parse addresses into `netip.Addr`, accepting
exactly the strings `netip.ParseAddr` accepts for the respective family
(pinned by fuzzing) while reporting failure with a `bool` instead of a
constructed error. Both take strings or byte slices, so fasthttp-style
callers skip the `string` conversion entirely; remote-address and
trusted-proxy checks parse an IP on every request in Fiber. The one to
three digits of an IPv4 octet are read where they stand, without a loop
or a count of them: a second digit after a zero is a leading zero, and
only a third can pass 255. `IsIPv4` is the same parse. `IsIPv6` tells
the first hex digit of a field by its ranges, without a load from memory,
which alone settles the shortest addresses such as `::1` and most of what
is no address, and the digits behind it with the lookup `ParseIPv6` uses.

## Header key canonicalization

`CanonicalHeaderKey` Title-Cases an HTTP header key exactly like
`net/http.CanonicalHeaderKey`, including its return-unchanged guard for
keys containing non-token bytes. Already-canonical keys — the common case
on receive paths — are validated a word at a time and returned
as-is with zero allocations for strings and byte slices alike: in a key
of letters, digits and hyphens, as nearly all are, a letter is in the
wrong case exactly where its case bit agrees with "follows a hyphen",
which three lane masks settle for eight bytes at once. A key with any
other token byte, such as `_`, takes the table pass it always took, a
few nanoseconds later for the word test that turned it away
(`canonical-underscore` in the benchmark), and one of fewer than four
bytes takes nothing else. Keys that
do need rewriting cost one allocation, and flipping that bit is the whole
rewrite; note that for the ~40 header names
in the stdlib's interning table the stdlib returns a cached string
without allocating, so this helper's edge there is time, not allocations.

## Control-byte scanning

`IndexControl` returns the index of the first ASCII control byte — a byte
below 0x20 or DEL (0x7F), the RFC 5234 CTL set — and `IndexControlExceptTab`
is the same scan with HTAB permitted, which is the byte set an RFC 9110
field value may not contain. Both are SWAR first-match scans
(two words per branch, one overlapping word for the tail) over strings or
byte slices; the HTAB exemption is tested only in words that hold a
control byte, so clean input costs the same either way. They never match
bytes >= 0x80, so unlike
`strings.IndexFunc(s, unicode.IsControl)` they neither decode UTF-8 nor
flag the C1 range hidden inside it. Fiber spells this check by hand in
half a dozen places — header values before they are echoed, request IDs,
`Location` values, log fields, Basic auth credentials — and each copy is
one of these two calls.

## Byte-separator cuts

`CutByte` and `LastCutByte` are `strings.Cut`/`bytes.Cut` for a single
byte separator, around its first or last occurrence, generic over strings
and byte slices. They return the two parts and a found flag exactly like
the stdlib pair (including the `""`/`nil` after-part of a miss), cost one
`IndexByte`/`LastIndexByte`, and spare `[]byte` callers the `[]byte{sep}`
needle and the length dispatch inside `bytes.Index`. `CutByte` beats
`strings.Cut`; `LastCutByte` has no stdlib counterpart, so its row is
measured against a hand-written `LastIndexByte` split, which it trails by
the cost of the call — its value is the generic `[]byte` support and the
readable spelling. Header parameter splits (`;`), `key=value` pairs, and
host/port and name/extension splits are the intended call sites.

## Single-byte trimming

`Trim`, `TrimLeft` and `TrimRight` remove one repeated byte from the ends of
a string or byte slice, generic over both. Unlike `strings.Trim` and
`bytes.Trim`, the cutset is a single `byte`, not a set of characters. The
result is a subslice of the input, never a copy, and it is nil only for a
nil input, where `bytes.Trim` and `bytes.TrimLeft` return nil whenever
nothing is left. `TrimSpace` trims ASCII whitespace only and leaves Unicode
spaces alone.

## Host and port splitting

`SplitHostPort` splits `host:port`, `host%zone:port`, `[host]:port`, and
`[host%zone]:port` with exactly `net.SplitHostPort`'s acceptance rules
(pinned by fuzzing against it), but reports failure with a `bool` instead
of constructing a `*net.AddrError`, and accepts byte slices. Without
brackets, the last colon has to be the only `:`, `[` or `]` there is, so
an input of 8 to 40 bytes is one pass over its words that counts
them, where the stdlib scans it four times; bracketed, shorter and
longer inputs keep the stdlib's `IndexByte` scans, which are vectorized
and overtake the word pass on a long valid `host:port`. A malformed `Host` or
`Forwarded` value costs no allocation, and `[]byte` input needs no
string conversion first.

## List field iteration

`SplitTrimSeq` returns an iterator over the elements of a list separated
by one byte, with ASCII whitespace trimmed from each element and empty
elements skipped — how HTTP list fields such as `Accept-Encoding`,
`Connection`, and `Vary` are read (RFC 9110 Section 5.6.1: optional
whitespace around the commas, empty elements ignored). Quoted strings are
not interpreted, so a field whose elements can hold a quoted comma, such as
`Cache-Control: no-cache="Set-Cookie, Set-Cookie2"`, needs a reader that
honors the quotes. It replaces the `strings.SplitSeq` + `TrimSpace` + emptiness-check
triplet, locates each separator with a single `IndexByte`, works on
strings and byte slices alike, and yields subslices without copying. In
an ordinary caller the iterator inlines and allocates nothing, like
`strings.SplitSeq`; the benchmark ranges inside a helper function for
that reason, because calls made directly inside a `b.Loop` body are
never inlined and would show the closure allocations instead.

## Duration formatting

`AppendDuration` renders a `time.Duration` exactly as `d.String()` does —
"72h3m0.5s", "1.5ms", "0s" — into the caller's buffer, with the two-digit
table for the field digits; a value with no fraction, the common case,
never touches the fraction digits. `d.String()` allocates its result and
`fmt.Fprintf("%v", d)`, which Fiber's logger uses for the latency column,
costs several times more on top; an append-style form makes per-request
duration rendering (access logs, `Server-Timing`) allocation-free.

## Decimal formatting

`FormatUint`/`FormatInt` (and their 32- and 16-bit variants) and
`AppendUint`/`AppendInt` render integers eight digits at a time: a value
below 1e8 becomes eight zero-padded digit lanes through a fixed sequence
of multiplies, shifts, and masks (the SWAR inverse of the 8-digit parse
step in `ParseInt`), so a 64-bit value costs at most three such
conversions and two divisions, all independent of each other, instead of
one dependent divide-and-store per digit; the first significant digit is
found with a trailing-zero count. The values from -99 to 999 come from one
table of strings, indexed by the value plus 99, so that a single unsigned
compare tells whether a value has a result there, whatever its sign; from
100 on, an entry is three bytes of one constant string. `FormatUint`,
`FormatInt` and their narrower forms are that compare and a call for
everything else, which is small enough for the compiler to inline: a
status code, a page number or a rate-limit count costs its caller a
compare and a load, with no call and no allocation, where `strconv`
allocates from 100 on. Such a result is shared by every call and, from 100
on, part of the program's read-only data: it must not be written through
an unsafe view such as `UnsafeBytes` gives. Being inlined, a formatter that
is called through a function value pays for two calls from 1000 on, and
the table is 1099 string headers, 17.6 KB. Behind it, a value of up to
eight digits is one lane group, written into a word of its own, and a
longer one goes through a buffer of two or three.

`AppendUint` and `AppendInt` write one to four digits as bytes from the
tables, and from five digits on store the lane groups into `dst` itself,
as two or three words that overlap and lie inside the result. With room in
`dst` there is no buffer, and no copy of a length that is only known at run
time; no byte behind the result is written, which a test checks with a
canary for every count of digits and both signs. A `dst` that has to grow
takes the buffer and `append`, and grows once, for a sign and its digits
together: a second test counts the allocations with every amount of room
short of the result. Against the code before these changes,
measured as pairs on an Intel Xeon @ 2.10GHz: `FormatInt` takes 0.83 ns to 0.86 ns for 7, 42 or 404, where it took 1.3 ns to 1.4 ns for the first two and 13.3 ns, with an allocation, for the third; it takes 6% to 7% less for a new string of four to eight digits, and what it took from nine on, where the allocation is nearly all of it. `AppendInt` takes 1.5 ns to 1.6 ns for those three values (2.6 ns to 2.7 ns and 5.2 ns before), 2.2 ns for 8080 (5.2 ns), 4.2 ns for 65535 or 12345678 (5.4 ns), 6.8 ns for 2147483647 (7.9 ns), 9.0 ns for the largest `int64` (9.4 ns) and 2.4 ns for -1000 (7.8 ns). Ten values of one to six digits in turn take both of them half the time. Over the 171 inputs of the comparison the geometric mean is -44%, and none of them is slower.

The output is pinned to `strconv` by a dense sweep
plus every decimal and lane-group boundary. `GetMIME` in the same spirit
looks up extensions through a hash table keyed by the extension packed
into one lower-cased word with its length in the top lane, so a hit is a
multiply, a shift, and usually one slot comparison, with no allocation even
for upper-case input.

These helpers were added on an amd64 machine, so like the `simd` numbers
their benchmarks are recorded separately from the arm64 catalog above and
join it on its next regeneration. The block also carries the current
numbers for the paths reworked on the same machine (integer formatting
and parsing, `GetMIME`, `EqualFold`, the folded prefix and suffix tests,
`ByteSize`, `AppendPathSegmentsEscape`, `IsIPv6`, and `ToLower` and
`ToUpper` of the `strings` package, which its command measures too),
whose arm64 rows above predate that work:

Environment:
goos: linux
goarch: amd64
pkg: github.com/gofiber/utils/v2
cpu: Intel(R) Xeon(R) Processor @ 2.10GHz

```text
// go test -benchmem -run=^$ -count=1 . ./strings -bench='^Benchmark_(FormatUint|FormatInt|FormatUint32|FormatInt32|FormatUint16|FormatInt16|AppendUint|AppendInt|EqualFold|EqualFoldBytes|EqualFold_Short|HasPrefixFold|HasSuffixFold|HashFold|ByteSize|GetMIME|AppendHTTPDate|ParseHTTPDate|AppendDuration|AppendQueryEscape|AppendPathSegmentsEscape|AppendQueryUnescape|AppendPathUnescape|AppendJSONString|ParseIPv4|ParseIPv6|CanonicalHeaderKey|IndexControl|CutByte|LastCutByte|SplitHostPort|SplitTrimSeq|IsIPv4|IsIPv6|ParseUint|ParseUint_DigitRuns|ParseInt|ParseInt_Signed|ParseInt_Rejected|ParseInt32|ParseInt16|ParseInt8|ParseUint32|ParseUint16|ParseUint8|AppendJSONString_Mixed|ToUpper|ToLower|ToLower_Unchanged)$'
Benchmark_EqualFoldBytes/fiber-4                                    91529716    14.09  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFoldBytes/default-4                                  16734548    63.84  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold/fiber-4                                         85022397    16.11  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold/default-4                                       20574304    84.50  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/3B/fiber-4                               316105314    3.589  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/3B/default-4                             314984220    4.638  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/4B/fiber-4                               228057678    4.456  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/4B/default-4                             213416344    5.390  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/5B/fiber-4                               440742883    3.387  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/5B/default-4                             256506396    4.644  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/7B/fiber-4                               361438756    3.594  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/7B/default-4                             172474430    6.084  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/8B/fiber-4                               333385771    3.345  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/8B/default-4                             166577552    7.354  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/10B/fiber-4                              303570110    4.467  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/10B/default-4                            129364888    9.293  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/16B/fiber-4                              362788015    3.772  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/16B/default-4                            100000000    10.68  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/other-length/fiber-4                    1000000000    1.293  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/other-length/default-4                   542457480    2.180  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/other-4B/fiber-4                         540211286    2.401  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/other-4B/default-4                       457058847    2.639  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/same-4B/fiber-4                          470683226    2.370  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/same-4B/default-4                        302451250    3.939  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/same-16B/fiber-4                         320226424    3.138  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/same-16B/default-4                       122963478    9.758  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-16B/fiber-4                           277679127    4.009  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-16B/fiber-except-tab-4                409567186    3.653  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-16B/default-4                          57020742    23.90  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-64B/fiber-4                            93466857    12.13  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-64B/fiber-except-tab-4                100000000    10.18  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-64B/default-4                          21202674    66.13  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/ctl-at-end-64B/fiber-4                      126779048    10.39  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/ctl-at-end-64B/fiber-except-tab-4           100000000    10.01  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/ctl-at-end-64B/default-4                     16489339    69.46  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSize/0-4                                            1000000000   0.3477  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSize/1-4                                              99302409    11.14  ns/op     2  B/op   1  allocs/op
Benchmark_ByteSize/500-4                                            72135824    16.24  ns/op     4  B/op   1  allocs/op
Benchmark_ByteSize/1024-4                                           61224526    16.97  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1126-4                                           58721416    17.04  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1048576-4                                        69840928    15.97  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1153024-4                                        68238086    18.51  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1073741824-4                                     92566736    15.40  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1180696576-4                                     75254827    17.13  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1099511627776-4                                  75717927    17.04  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1209033293824-4                                  71468538    19.71  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1125899906842624-4                              100000000    16.47  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1238050092875776-4                               70677625    15.60  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1152921504606846976-4                            79279947    18.24  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1267763295104794624-4                            71946033    18.31  ns/op     5  B/op   1  allocs/op
Benchmark_CutByte/fiber-4                                          274032447    4.540  ns/op     0  B/op   0  allocs/op
Benchmark_CutByte/default-4                                        207736296    5.885  ns/op     0  B/op   0  allocs/op
Benchmark_CutByte/fiber-bytes-4                                    243866102    5.145  ns/op     0  B/op   0  allocs/op
Benchmark_CutByte/default-bytes-4                                  189386107    6.452  ns/op     0  B/op   0  allocs/op
Benchmark_LastCutByte/fiber-4                                      330786458    3.072  ns/op     0  B/op   0  allocs/op
Benchmark_LastCutByte/default-4                                    344999637    3.431  ns/op     0  B/op   0  allocs/op
Benchmark_AppendDuration/micros/fiber-4                            100000000    10.35  ns/op     0  B/op   0  allocs/op
Benchmark_AppendDuration/micros/default-4                           37396023    28.43  ns/op     8  B/op   1  allocs/op
Benchmark_AppendDuration/micros/fmt-4                               12369765    113.0  ns/op    16  B/op   2  allocs/op
Benchmark_AppendDuration/millis-frac/fiber-4                        71363740    16.04  ns/op     0  B/op   0  allocs/op
Benchmark_AppendDuration/millis-frac/default-4                      32380987    37.09  ns/op    16  B/op   1  allocs/op
Benchmark_AppendDuration/millis-frac/fmt-4                           8477389    127.2  ns/op    24  B/op   2  allocs/op
Benchmark_AppendDuration/hours/fiber-4                              98440940    11.79  ns/op     0  B/op   0  allocs/op
Benchmark_AppendDuration/hours/default-4                            38352574    31.07  ns/op     8  B/op   1  allocs/op
Benchmark_AppendDuration/hours/fmt-4                                13341631    108.4  ns/op    16  B/op   2  allocs/op
Benchmark_FormatUint/small/fiber-4                                 936328813    1.160  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint/small/strconv-4                               759129043    1.607  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint/hundreds/fiber-4                             1000000000   0.9808  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint/hundreds/strconv-4                             68586607    16.96  ns/op     3  B/op   1  allocs/op
Benchmark_FormatUint/medium/fiber-4                                 46767374    25.45  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint/medium/strconv-4                               43673302    27.31  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint/large/fiber-4                                  50552010    29.29  ns/op    24  B/op   1  allocs/op
Benchmark_FormatUint/large/strconv-4                                37469702    39.43  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/small_pos/fiber-4                             1000000000    1.095  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_pos/strconv-4                            888326954    1.333  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_neg/fiber-4                             1000000000   0.7920  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_neg/strconv-4                             75785085    15.78  ns/op     3  B/op   1  allocs/op
Benchmark_FormatInt/hundreds_pos/fiber-4                           987992416    1.088  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/hundreds_pos/strconv-4                          71900154    16.59  ns/op     3  B/op   1  allocs/op
Benchmark_FormatInt/medium_pos/fiber-4                              51432667    27.80  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_pos/strconv-4                            43980472    30.29  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_neg/fiber-4                              36614408    27.81  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_neg/strconv-4                            37885579    28.24  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/large_pos/fiber-4                               51202004    29.87  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_pos/strconv-4                             35754762    39.47  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_neg/fiber-4                               30592192    32.83  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_neg/strconv-4                             24507028    41.59  ns/op    24  B/op   1  allocs/op
Benchmark_FormatUint32/fiber-4                                      46825693    24.02  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint32/strconv-4                                    34959679    29.72  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt32/fiber-4                                       45527803    25.06  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt32/strconv-4                                     53924614    26.97  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint16/fiber-4                                      77897215    16.08  ns/op     5  B/op   1  allocs/op
Benchmark_FormatUint16/strconv-4                                    69214322    19.21  ns/op     5  B/op   1  allocs/op
Benchmark_FormatInt16/fiber-4                                       60304455    20.20  ns/op     8  B/op   1  allocs/op
Benchmark_FormatInt16/strconv-4                                     57577111    23.70  ns/op     8  B/op   1  allocs/op
Benchmark_AppendUint/fiber-4                                       125837781    9.404  ns/op     0  B/op   0  allocs/op
Benchmark_AppendUint/strconv-4                                      85049923    13.95  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/small_neg/fiber-4                              534913712    1.986  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/small_neg/strconv-4                            269018552    4.225  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/medium_neg/fiber-4                             121748769    10.17  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/medium_neg/strconv-4                            94094686    12.00  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/status/fiber-4                                 590774956    2.059  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/status/strconv-4                               131760434    8.940  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/port/fiber-4                                   370403011    2.985  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/port/strconv-4                                 126323688    9.597  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/2B/fiber-4                                      412064714    3.544  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/2B/default-4                                    151836010    7.742  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/4B/fiber-4                                      447562194    2.628  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/4B/default-4                                     34686816    34.73  ns/op     8  B/op   1  allocs/op
Benchmark_HashFold/12B/fiber-4                                     249903070    4.064  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/12B/default-4                                    19660501    60.44  ns/op    16  B/op   1  allocs/op
Benchmark_HashFold/17B/fiber-4                                     209598645    6.225  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/17B/default-4                                    15125526    71.55  ns/op    24  B/op   1  allocs/op
Benchmark_HashFold/48B/fiber-4                                     143405025    8.724  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/48B/default-4                                     7636285    143.9  ns/op    48  B/op   1  allocs/op
Benchmark_CanonicalHeaderKey/canonical/fiber-4                     100000000    10.12  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical/default-4                    56642209    19.85  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/common-lower/fiber-4                   36472680    34.26  ns/op    16  B/op   1  allocs/op
Benchmark_CanonicalHeaderKey/common-lower/default-4                 25524898    45.19  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/custom-lower/fiber-4                   22475596    53.14  ns/op    24  B/op   1  allocs/op
Benchmark_CanonicalHeaderKey/custom-lower/default-4                 17731786    75.02  ns/op    24  B/op   1  allocs/op
Benchmark_CanonicalHeaderKey/canonical-short/fiber-4               232258624    5.212  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical-short/default-4             150217718    7.446  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical-long/fiber-4                 67790730    18.72  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical-long/default-4               34340870    43.77  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical-underscore/fiber-4           74036890    16.31  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical-underscore/default-4         73647866    16.86  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/host-port/fiber-4                          161412064    8.268  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/host-port/default-4                         89849095    11.55  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/ipv6-port/fiber-4                           75434559    13.31  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/ipv6-port/default-4                         96930926    12.86  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/missing-port/fiber-4                       155349342    7.634  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/missing-port/default-4                      30013066    34.75  ns/op    32  B/op   1  allocs/op
Benchmark_SplitHostPort/long-host-port/fiber-4                      68188284    16.98  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/long-host-port/default-4                    72415071    16.02  ns/op     0  B/op   0  allocs/op
Benchmark_GetMIME/fiber-4                                           53198600    32.01  ns/op     0  B/op   0  allocs/op
Benchmark_GetMIME/default-4                                         14588120    90.19  ns/op     0  B/op   0  allocs/op
Benchmark_AppendHTTPDate/fiber-4                                    63658116    18.72  ns/op     0  B/op   0  allocs/op
Benchmark_AppendHTTPDate/default-4                                   8968207    127.4  ns/op     0  B/op   0  allocs/op
Benchmark_ParseHTTPDate/fiber-4                                     92633218    13.68  ns/op     0  B/op   0  allocs/op
Benchmark_ParseHTTPDate/default-4                                    7387641    170.4  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv4/fiber-4                                        100000000    10.34  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv4/default-4                                       46207876    25.98  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv6/compressed/fiber-4                              31372849    39.18  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv6/compressed/default-4                            26348853    47.89  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv6/full/fiber-4                                    21515037    54.63  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv6/full/default-4                                  21273069    74.00  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv4/fiber-4                                            77519815    13.82  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv4/default-4                                          47316913    29.21  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv6/fiber-4                                            21635044    59.29  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv6/default-4                                          19093816    71.86  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-2B/fiber-4                        336319606    3.541  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-2B/fiber-grow-4                    62773419    20.74  ns/op     8  B/op   1  allocs/op
Benchmark_AppendJSONString/clean-2B/default-4                       13219890    102.6  ns/op    24  B/op   2  allocs/op
Benchmark_AppendJSONString/clean-7B/fiber-4                        254437515    5.886  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-7B/fiber-grow-4                    37202809    32.25  ns/op    16  B/op   1  allocs/op
Benchmark_AppendJSONString/clean-7B/default-4                        9375284    119.2  ns/op    32  B/op   2  allocs/op
Benchmark_AppendJSONString/clean-12B/fiber-4                       104643759    10.75  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-12B/fiber-grow-4                   27316077    40.68  ns/op    16  B/op   1  allocs/op
Benchmark_AppendJSONString/clean-12B/default-4                      11190388    127.7  ns/op    32  B/op   2  allocs/op
Benchmark_AppendJSONString/clean-16B/fiber-4                       155136548    8.313  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-16B/fiber-grow-4                   30861933    37.73  ns/op    24  B/op   1  allocs/op
Benchmark_AppendJSONString/clean-16B/default-4                      10574443    122.1  ns/op    40  B/op   2  allocs/op
Benchmark_AppendJSONString/clean-64B/fiber-4                        49647422    23.76  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-64B/fiber-grow-4                   13822881    80.22  ns/op    80  B/op   1  allocs/op
Benchmark_AppendJSONString/clean-64B/default-4                       6209322    199.8  ns/op    96  B/op   2  allocs/op
Benchmark_AppendJSONString/escaped-7B/fiber-4                       66021819    17.60  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/escaped-7B/fiber-grow-4                  28849448    41.49  ns/op    16  B/op   1  allocs/op
Benchmark_AppendJSONString/escaped-7B/default-4                      8239695    130.9  ns/op    32  B/op   2  allocs/op
Benchmark_AppendJSONString/escaped-64B/fiber-4                      12024630    96.47  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/escaped-64B/fiber-grow-4                  7311627    150.0  ns/op    80  B/op   1  allocs/op
Benchmark_AppendJSONString/escaped-64B/default-4                     4986031    257.7  ns/op    96  B/op   2  allocs/op
Benchmark_AppendJSONString/unicode-6B/fiber-4                       93163498    11.76  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/unicode-6B/fiber-grow-4                  41970278    29.33  ns/op     8  B/op   1  allocs/op
Benchmark_AppendJSONString/unicode-6B/default-4                      9450186    118.8  ns/op    24  B/op   2  allocs/op
Benchmark_AppendJSONString/unicode-64B/fiber-4                      13804245    90.59  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/unicode-64B/fiber-grow-4                  6901538    168.1  ns/op    96  B/op   1  allocs/op
Benchmark_AppendJSONString/unicode-64B/default-4                     3981231    259.3  ns/op   112  B/op   2  allocs/op
Benchmark_AppendJSONString_Mixed/fiber-4                           100000000    10.08  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString_Mixed/default-4                           9761040    131.0  ns/op    34  B/op   2  allocs/op
Benchmark_HasPrefixFold/bearer-hit/fiber-4                         346374861    3.408  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/bearer-hit/default-4                       202093916    5.915  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/bearer-miss/fiber-4                        751000246    2.004  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/bearer-miss/default-4                      253716319    4.236  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/text-hit/fiber-4                           340255365    3.166  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/text-hit/default-4                         195457248    5.816  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/multipart-hit/fiber-4                      177979290    7.135  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/multipart-hit/default-4                     72274927    17.44  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/multipart-miss/fiber-4                     594339810    2.095  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/multipart-miss/default-4                   469934301    2.660  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/gzip-hit/fiber-4                           345673098    3.151  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/gzip-hit/default-4                         176911892    6.782  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/gzip-miss/fiber-4                          677555563    2.248  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/gzip-miss/default-4                        442414963    2.918  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/json-hit/fiber-4                           308405900    3.570  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/json-hit/default-4                         212898630    5.619  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/atomxml-hit/fiber-4                        261555531    4.465  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/atomxml-hit/default-4                      120952086    10.00  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/charset-miss/fiber-4                       737920929    1.597  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/charset-miss/default-4                     421653172    2.933  ns/op     0  B/op   0  allocs/op
Benchmark_SplitTrimSeq/accept-encoding/fiber-4                      57863020    20.38  ns/op     0  B/op   0  allocs/op
Benchmark_SplitTrimSeq/accept-encoding/default-4                    64171435    19.80  ns/op     0  B/op   0  allocs/op
Benchmark_SplitTrimSeq/accept/fiber-4                               23261817    48.80  ns/op     0  B/op   0  allocs/op
Benchmark_SplitTrimSeq/accept/default-4                             25293739    49.43  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryEscape/clean-64B/fiber-4                       52704178    25.64  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryEscape/clean-64B/fiber-grow-4                  18673788    70.56  ns/op    64  B/op   1  allocs/op
Benchmark_AppendQueryEscape/clean-64B/default-4                     35441247    30.71  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryEscape/mixed-64B/fiber-4                       11246402    124.0  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryEscape/mixed-64B/fiber-grow-4                   6256291    208.9  ns/op    96  B/op   1  allocs/op
Benchmark_AppendQueryEscape/mixed-64B/default-4                      4970865    236.0  ns/op   192  B/op   2  allocs/op
Benchmark_AppendQueryEscape/words-64B/fiber-4                       16051668    74.59  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryEscape/words-64B/fiber-grow-4                   7716046    147.2  ns/op    64  B/op   1  allocs/op
Benchmark_AppendQueryEscape/words-64B/default-4                      9431576    130.8  ns/op    64  B/op   1  allocs/op
Benchmark_AppendPathSegmentsEscape/1-segment/fiber-4                88084178    13.24  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/1-segment/split-loop-4           44193154    27.56  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/3-segments/fiber-4               96428006    12.15  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/3-segments/split-loop-4          26132942    48.63  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/6-segments/fiber-4               65025372    15.80  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/6-segments/split-loop-4          17908993    78.13  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/escaping/fiber-4                 43668297    33.02  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/escaping/split-loop-4            17206774    66.88  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/plain-64B/fiber-4                    112572942    11.21  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/plain-64B/fiber-grow-4                19556089    53.52  ns/op    64  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/plain-64B/default-4                   16080729    72.64  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/escaped-64B/fiber-4                   12735594    88.65  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/escaped-64B/fiber-grow-4               9173457    134.8  ns/op    48  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/escaped-64B/default-4                  5979514    199.1  ns/op    48  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/utf8-62B/fiber-4                      13967665    81.01  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/utf8-62B/fiber-grow-4                 10752225    116.6  ns/op    48  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/utf8-62B/default-4                     7625443    161.2  ns/op    48  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/words-64B/fiber-4                     13096063    113.2  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/words-64B/fiber-grow-4                 6675417    175.5  ns/op    64  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/words-64B/default-4                    4642491    249.6  ns/op    64  B/op   1  allocs/op
Benchmark_AppendPathUnescape/plain-25B/fiber-4                     159918492    7.663  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathUnescape/plain-25B/default-4                    38978491    31.03  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathUnescape/escaped-31B/fiber-4                    43794465    27.20  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathUnescape/escaped-31B/default-4                  10580959    116.4  ns/op    24  B/op   1  allocs/op
Benchmark_ParseUint/fiber-4                                        353616502    3.449  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint/fiber_bytes-4                                  235789948    4.476  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint/default-4                                       58975932    19.64  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/1digit-4                             615499982    1.935  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/4digit-4                             256786304    4.418  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/6digit-4                             315191257    3.724  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/8digit-4                             288733586    3.656  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/12digit-4                            228894783    5.477  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/19digit-4                            141988030    8.152  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/fiber-4                                         239560395    4.769  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/fiber_bytes-4                                   258361650    4.451  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/default-4                                        55049282    22.66  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/1digit/fiber-4                           370648752    3.609  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/1digit/default-4                         135702679    9.103  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/4digit/fiber-4                           262692910    4.730  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/4digit/default-4                          82102328    14.76  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/9digit/fiber-4                           164563782    7.295  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/9digit/default-4                          50823517    23.29  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/13digit/fiber-4                          167798936    7.394  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/13digit/default-4                         32079706    35.76  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Rejected/empty/fiber-4                           28165666    44.56  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/empty/default-4                         22022397    46.78  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/letters/fiber-4                         27937006    41.92  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/letters/default-4                       15124316    69.86  ns/op    51  B/op   2  allocs/op
Benchmark_ParseInt_Rejected/digit-letter/fiber-4                    25194076    44.03  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/digit-letter/default-4                  15709288    71.36  ns/op    52  B/op   2  allocs/op
Benchmark_ParseInt_Rejected/decimal/fiber-4                         26852263    45.25  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/decimal/default-4                       20345218    66.96  ns/op    51  B/op   2  allocs/op
Benchmark_ParseInt_Rejected/sign-letters/fiber-4                    23824404    42.21  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/sign-letters/default-4                  18983583    67.57  ns/op    52  B/op   2  allocs/op
Benchmark_ParseInt_Rejected/range/fiber-4                           29794435    45.05  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/range/default-4                          9892447    110.6  ns/op    72  B/op   2  allocs/op
Benchmark_ParseInt32/fiber-4                                       267942853    4.909  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt32/fiber_bytes-4                                 300899212    3.817  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt32/default-4                                      55770591    22.34  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/fiber-4                                       308125188    4.045  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/fiber_bytes-4                                 312180127    4.958  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/default-4                                      92117702    16.48  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/fiber-4                                        284533340    3.562  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/fiber_bytes-4                                  232079614    6.120  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/default-4                                      100000000    10.09  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/fiber-4                                      291786669    4.131  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/fiber_bytes-4                                318823186    4.201  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/default-4                                     64217235    18.76  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/fiber-4                                      348629151    3.598  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/fiber_bytes-4                                343262428    3.724  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/default-4                                    100000000    12.35  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/fiber-4                                       353625612    3.678  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/fiber_bytes-4                                 341729121    3.458  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/default-4                                     144440990    10.51  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/empty/fiber-4                                    909896764    1.408  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/empty/fiber/unsafe-4                             609985389    2.109  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/empty/default-4                                  674563303    1.657  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get/fiber-4                                 100000000    11.49  ns/op     3  B/op   1  allocs/op
Benchmark_ToUpper/http-get/fiber/unsafe-4                          305913086    3.850  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get/default-4                                38764660    30.18  ns/op     8  B/op   1  allocs/op
Benchmark_ToUpper/http-get-upper/fiber-4                           554125906    2.048  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get-upper/fiber/unsafe-4                    307581696    4.048  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get-upper/default-4                         177472300    6.932  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/header-content-type-mixed/fiber-4                 37825890    41.44  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpper/header-content-type-mixed/fiber/unsafe-4          72602875    13.81  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/header-content-type-mixed/default-4               10065171    137.8  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpper/large-lower/fiber-4                               27178576    47.29  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-lower/fiber/unsafe-4                        88597330    14.86  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-lower/default-4                              6405561    182.6  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-upper/fiber-4                              171990120    7.878  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-upper/fiber/unsafe-4                        94733107    17.63  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-upper/default-4                             24297112    54.60  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-mixed/fiber-4                               21798211    46.01  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-mixed/fiber/unsafe-4                       100000000    11.51  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-mixed/default-4                              5261179    243.0  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/empty/fiber-4                                    961391178    1.427  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/empty/fiber/unsafe-4                             732771300    1.916  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/empty/default-4                                  674244762    1.734  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/fiber-4                                 509085273    2.444  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/fiber/unsafe-4                          319309596    3.744  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/default-4                               345196746    4.100  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get-upper/fiber-4                            89446518    11.61  ns/op     3  B/op   1  allocs/op
Benchmark_ToLower/http-get-upper/fiber/unsafe-4                    377959706    3.281  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get-upper/default-4                          55092057    26.03  ns/op     8  B/op   1  allocs/op
Benchmark_ToLower/header-content-type-mixed/fiber-4                 29347074    40.01  ns/op    48  B/op   1  allocs/op
Benchmark_ToLower/header-content-type-mixed/fiber/unsafe-4          80453866    14.23  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/header-content-type-mixed/default-4               10288484    116.0  ns/op    48  B/op   1  allocs/op
Benchmark_ToLower/large-lower/fiber-4                              175744088    6.145  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-lower/fiber/unsafe-4                        88511455    13.73  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-lower/default-4                             15998192    72.66  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-upper/fiber-4                               26676331    46.83  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-upper/fiber/unsafe-4                       100000000    12.69  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-upper/default-4                              7142284    173.6  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-mixed/fiber-4                               28245038    47.09  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-mixed/fiber/unsafe-4                        85504165    14.11  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-mixed/default-4                              5082324    251.8  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower_Unchanged/1B/fiber-4                             617195358    1.720  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/1B/default-4                           504686594    2.100  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/3B/fiber-4                             544337088    2.032  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/3B/default-4                           316239904    3.425  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/7B/fiber-4                             412525389    2.890  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/7B/default-4                           160511385    8.323  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/10B/fiber-4                            381800899    3.434  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/10B/default-4                          122540200    9.713  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/17B/fiber-4                            293287026    4.198  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/17B/default-4                           69399230    17.34  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/31B/fiber-4                            291943281    3.938  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/31B/default-4                           38755605    31.80  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/40B/fiber-4                            186053154    6.465  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/40B/default-4                           29079849    51.74  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/50B/fiber-4                            175725811    7.205  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/50B/default-4                           26575354    51.15  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/68B/fiber-4                            127890582    9.146  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/68B/default-4                           16100065    80.62  ns/op     0  B/op   0  allocs/op
```

## Integer parsing

`ParseUint`, `ParseInt` and their 8-, 16- and 32-bit and native-width
forms return what `strconv.ParseUint` and `strconv.ParseInt` return in base
10, for strings and byte slices, except that an error comes with a zero
result where strconv clamps, and names the parser that failed in its
`*strconv.NumError`. That is pinned by every short string over the bytes
that matter, every byte at every position of a run of each length, the
values around each width's limits, and fuzzing. All of them forward to one
body, the 8-bit pair behind a loop of its own for up to three digits. An
input of 1 to 20 digits and nothing else, as nearly every one is, is read
with no test for overflow until the end: 19 digits cannot leave a `uint64`,
and the twentieth is added with a check of the carry. The body is a case
for each range of lengths, and none of them is a loop. One digit returns
after its test; of two or three the last is read as `s[k-1]` for both and
the third is added by a conditional move, so that a caller with inputs of
mixed lengths meets one branch on the length where a byte loop has one for
every digit. Four to seven digits are a single word built from two
overlapping 4-byte windows with one shift; eight are one 8-digit word (one
test and three multiplications, the SWAR step); nine to fifteen are that
word and either one or two digits read in a straight line or a last,
overlapping word, whose lanes of digits that were read before are cleared
with a mask from a table; sixteen to twenty are two words and the same. A
sign and up to 19 digits are read in the same way where they stand, behind
one test of the first byte that tells a digit from a sign and from no
number at all. The helpers of these paths are called in the condition of an
`if`: a line that only calls an inlined helper leaves a one-byte no-op in
the machine code, the mark of where the call was.

An input that is no number of the type gets its error without being read
again wherever the kind of error is known: digits and nothing else are out
of range, and a byte that is no digit is a syntax error unless enough
digits stand before it to be out of range first, which strconv reports
then. Only that case and an input of over 20 bytes, which is valid with
zeros in front and is read by words as long as they are zeros, go to the
general loop. An error is an allocation, which is most of its time, and it
is made without a pointer that the garbage collector has to be told of
while it marks: the name of the parser and an empty input are stored as
the constants they are, by `ParseInt` where the error is found and by the
other parsers behind a call, which keeps the body from holding on to
anything for them. `Benchmark_ParseUint_DigitRuns` times each length,
`Benchmark_ParseInt_Signed` the inputs with a sign and
`Benchmark_ParseInt_Rejected` those that are no number; their current
numbers are in the amd64 block above. Against the loops this body replaced,
measured as pairs on an Intel Xeon @ 2.10GHz: `ParseInt` takes 2.1 ns for one digit (2.6 ns before), 2.9 ns for three (3.8 ns), 3.7 ns for four or seven (4.7 ns and 6.1 ns), 3.2 ns for eight (4.0 ns), 4.2 ns for ten (5.5 ns), 4.7 ns for thirteen (7.2 ns) and 5.9 ns for nineteen (7.7 ns); 3.2 ns for a sign and one digit (5.1 ns) and 6.0 ns for a sign and ten (9.0 ns). A pass over 4096 values of one to four digits in random order takes `ParseInt` and `ParseUint` 53% less, one over values of one to nine digits 58% less, and one with a sign in front of half of them 52% less. An input that is no number costs what it did or less: `ParseInt` rejects `abc` and `true` in the same time (29.5 ns and 29.7 ns for the first), `12a4` in 5% less and an empty input in 4% less, and the narrower parsers reject `abc` in 16% less and a value out of their range in 5% less. Over the 631 inputs of the comparison the geometric mean is -21%, and none of them is slower.

## Float parsing

`ParseFloat64` and `ParseFloat32` return the float `strconv.ParseFloat`
returns, bit for bit, for an optional sign, digits with an optional point and
an optional exponent, in strings or byte slices, wherever strconv reads the
number right: with more than 800 digits ahead of the point it keeps 800 and
places the point by that many (`"2"` and 800 zeros with `E-800` gives 0.2), and
these functions return the correctly rounded float instead. The spellings strconv adds
(`inf`, `nan`, hexadecimal floats, underscores) are syntax errors, and a value
too large for the type is a range error; every error comes with a zero
result, where strconv returns ±Inf for a range error. A mantissa up to 2^53
(2^24 for `ParseFloat32`) with an exponent of at most 22 (10) either way is
one multiplication or division by an exact power of ten, which rounds
correctly (Clinger's fast path, strconv's own first step). An exponent past
which every 64-bit mantissa is zero or infinity is settled at once, and so is
a product that is an integer times a power of two (the halfway points between
floats, integers past 2^53, decimals padded with zeros), with integer
arithmetic. Everything else goes to `strconv.ParseFloat`: the text itself up
to 700 bytes, and past that an exact mantissa and exponent or, for a number
with more digits than a `uint64` holds, at most 768 digits, a final 1 for any
nonzero digit after them and an exponent, a form strconv reads correctly
however long the input was. `Benchmark_ParseFloat_Shapes` times each shape
against strconv: 2 to 3 times as fast on the fast path, and 1.3 to 1.7 times
slower on the numbers handed over to it, whose digits are read twice.

## Unsafe views

`UnsafeString` and `UnsafeBytes` convert between a string and a byte slice
without copying, so the two share memory and neither side may be modified
while the other is in use. A write through `UnsafeBytes` faults for a string
literal and changes any other string for every holder of it, a map key, a
header or a cache entry among them; a write to the bytes behind an
`UnsafeString` changes the string under whoever holds it. `CopyBytes` and
`CopyString` give a copy for the side that outlives or modifies the other.

## Filesystem walking

`Walk` is `filepath.Walk` over an `http.FileSystem`, with the same control
flow (`filepath.SkipDir` and `filepath.SkipAll` are returned as they are).
It follows symbolic links, as `http.Dir` does when it opens a file, and the
`FileInfo` it passes comes from that open file, so it never reports a link:
a link to an ancestor repeats the tree until `ELOOP`, and a link that leaves
the tree walks what it points to. A program that serves or indexes what
`Walk` finds has to keep the paths inside the root itself, for example by
resolving each one with `filepath.EvalSymlinks` under the real directory;
`http.FileSystem` has no `Lstat` to do it here.

## Size strings

`ConvertToBytes` turns `42`, `42kb`, `1.5GiB` or `130.51MB` into a byte
count: decimal units are powers of 1000, units with an `i` right after the
letter (`Ki`, `KiB`, `kibibytes`) are powers of 1024, but not the `i` of
`kilobytes` or `gigabytes`, and the result saturates at `math.MaxInt`. The
units run from `k` to `P`, and to `E` when a `b` or `i` follows it (`1.5EB`,
`1EiB`), since a bare `E` is an exponent marker. The
number may have a `+`, a point and an exponent (`+2.01k`, `1.5e3K`), with
any number of digits, and is scaled with 128-bit integer arithmetic, so the
result is the exact product rounded down (`65.35KB` is 65350) and never passes through a
`float64`. A number with more digits than a `uint64` holds is scaled from its
first digits when they and the same digits plus one agree, and otherwise
(`0.000000000931322574615478515625Gi` is exactly one byte) from all of them.
A negative or malformed size is 0, and an unknown unit counts as bytes. A
whole number, with or without a unit, is one digit loop and a multiplication.
`Benchmark_ConvertToBytes_Shapes` times each shape.

`ParseByteSize` is the strict form for configuration values, where a guess is
a bug: it takes the number, any blanks, and at most one unit of `b`, `k` to
`p` (with an `i` for powers of 1024 and a trailing `b`) and `EB` or `Ei`, in
either case, and returns a `*strconv.NumError` for anything else, such as
`10 X`, `5kilobytes`, a negative size, or a size of `math.MaxInt` or more.
The number is scaled by `ConvertToBytes`, so the two agree on every size
`ParseByteSize` accepts.

`ByteSize` goes the other way, in powers of 1024 and with one decimal
place (`1.5KB`, `1023.9KB`, `16EB`). It writes its at most eight bytes
right to left on the stack, so the string it returns is allocated at its
own length, and a size of zero allocates nothing.

## SWAR primitives

The [`swar`](swar/) package exports the SWAR (SIMD within a register)
building blocks the helpers above are composed from: `Load8`/`Store8`,
`Broadcast`, `ZeroLanes`, `MatchByteMask`/`MatchRangeMask`,
`ToLowerWord`/`ToUpperWord`, `FirstLane`/`LastLane`, and the `WordLen`,
`Ones`, `HighBits`, and `LowSeven` constants. They are exported so
downstream packages (Fiber itself, middleware) can fuse their own byte
scans — for example, finding a delimiter while classifying the bytes
before it — without re-deriving the bit tricks. The contracts (`Load8` and
`Store8` panic outside `len`, `ZeroLanes`' approximate mask, the
little-endian lane order) and runnable examples live in the package
documentation.

`Load8` and `Store8` check the offset against `len`, also for a `[]byte`
with spare capacity, where a plain reslice checks `cap` and a miscounted
offset would read or write past `len` without a panic. The check costs a
compare only where the compiler cannot prove the offset and nothing inside
a pinned group (below); the callers' benchmarks show no net change
(geomean -0.3% over 49 rows, `benchstat -count=10`).

The package benchmarks its primitives against their stdlib counterparts
the same way the helpers above do, measuring the canonical loops composed
from them: `Load8`/`Store8` vs `encoding/binary`'s little-endian
`Uint64`/`PutUint64`, a `ZeroLanes` first-match scan vs
`strings.IndexByte`, a `MatchByteMask`+`LastLane` reverse scan vs
`bytes.LastIndexByte`, a `MatchRangeMask` digit scan vs
`strings.IndexAny`, and an in-place `ToLowerWord` loop vs
`bytes.ToLower`. The composed loops are pinned to the stdlib results by a
dedicated test, and the numbers are tracked per commit on the
[benchmark charts](https://gofiber.github.io/utils/benchmarks/). Note
that `strings.IndexByte` is hand-written SIMD assembly and overtakes the
portable SWAR scan on large inputs; the SWAR primitives earn their keep
on short HTTP-sized inputs and on fused scans the stdlib has no single
function for. The package's remaining benchmark, `Benchmark_Load8_Fusion`,
is an advisory codegen guard rather than an API performance promise, so
it is deliberately not part of the catalog above.

## SIMD-accelerated search (package simd)

The [`simd`](simd/) package is the vector-width counterpart to `swar`: byte
searching and validation whose scan kernels dispatch to AVX2 assembly (four
32-byte vectors per iteration) on amd64 CPUs for inputs of `simd.MinLen`
(32) bytes or more (`MemchrPair`: 32 bytes past its offset), and fall back
to portable loops built on the `swar` primitives everywhere else, so it
builds and behaves identically on every platform.
`simd.Accelerated()` reports which mode is active. CPU capability detection
uses [`golang.org/x/sys/cpu`](https://pkg.go.dev/golang.org/x/sys/cpu),
which also verifies OS support for saving the vector register state.

The AVX2-backed kernels are the multi-needle scans (`Memchr2`, `Memchr3`),
the paired-byte scan (`MemchrPair`), the class scans
(`MemchrDigit`/`MemchrDigitAt`, `MemchrWord`/`MemchrNotWord`), the ASCII
scans (`IsASCII`, `FirstNonASCII`, `CountNonASCII`), and the substring
search (`Memmem`), which
prefilters on the needle's rarest bytes (`SelectRareBytes`, `ByteRank`)
before verifying candidates — 2-6 byte needles containing two distinct
values are scanned for their two rarest bytes at the exact relative
distance, longer or single-valued needles for the single rarest byte.
Each kernel classifies four 32-byte vectors per iteration. Where the
result is a position or a yes/no, the four masks are combined, so a
128-byte block costs a single `VPMOVMSKB` and a single branch, and the
scans that report a position re-extract the four masks in address order on
the (rare) hit path. `CountNonASCII` is the exception — a count cannot be
recovered from a combined mask, so its block loop accumulates per-lane
counts in vector byte lanes (a signed compare against zero and a byte
subtract per vector) and reduces them once at the end, while the
remaining whole vectors are extracted and population-counted; it is the
one kernel gated on `POPCNT` in addition to AVX2.
One tier is documented explicitly as unaccelerated:
`MemchrInTable`/`MemchrNotInTable` are plain
scalar loops, since an arbitrary 256-entry membership test has no cheap
vector form. There is deliberately no single-needle `Memchr`:
`bytes.IndexByte` is already vector-accelerated by the Go runtime. `Memmem`
delegates to `bytes.Index` for haystacks of up to 64 bytes, where the
stdlib's brute-force vector kernel is level with the paired prefilter
(`Benchmark_Memmem_Prefilter` forces the prefilter helpers at every size
to keep that measurable); from 65 bytes `bytes.Index` switches to a loop
anchored on the needle's first byte, and the paired scan takes over.
Needles that take the single rare-byte scan keep a 128-byte routing point,
since that scan is less selective. Both prefilters bail to `bytes.Index`
after a bounded number of failed candidate verifications, so even
adversarial inputs — a rare byte everywhere plus a long almost-matching
needle — stay within a constant of the stdlib's O(n+m) (see
`Benchmark_Memmem_Adversarial`). The
package operates on `[]byte` only; the generic top-level helpers `IsASCII`,
`IndexAny2`, and `IndexAny3` dispatch into it automatically for inputs of
`simd.MinLen`+ bytes on amd64, which is where the AVX2 kernels overtake the
SWAR word loops (-35% to -88% ns/op at 32-512B in `benchstat -count=10`
runs; shorter inputs keep the existing SWAR paths).

The kernels are adapted from the [coregex](https://github.com/coregx/coregex)
project's `simd` package (MIT License, Copyright (c) 2025 Andrey Kolkov and
contributors; see [`simd/LICENSE`](simd/LICENSE)), with the legacy-SSE
register moves in the kernels replaced by VEX-encoded ones to avoid AVX-SSE
transition stalls, the scalar tail loops replaced by overlapping vector
rescans at the buffer end (a 63-byte scan previously cost ~3.7x a 64-byte
one), the 32-byte main loops replaced by 4x unrolled 128-byte blocks whose
bound is tested once at the bottom against a precomputed limit pointer, the
`\w` classifier rewritten from three `VPMINUB`/`VPMAXUB` clamp-and-compare
range tests into two `VPSHUFB` nibble-table lookups (with the block test
reduced to one compare over the four raw class values), the digit range
test reduced from two signed compares and a `VPANDN` to one biased
`VPADDB` and one compare, `FirstNonASCII` and `CountNonASCII` given
kernels of their own (they were SWAR-only, and the count kernel's block
loop accumulates in vector byte lanes rather than extracting and
population-counting every vector's mask), the 128-byte block loops
placed at fixed offsets inside a 32-byte code window so their throughput
no longer depends on where the linker places each kernel, and the
fallbacks reworked around the stdlib and the `swar` package as described
above.

Against the pre-unrolling kernels, `benchstat -count=10` on the machine
below reports -26.6%/-49.7% ns/op for `Memchr2` at 512B/4096B,
-17.6%/-34.3% for `Memchr3`, -13.4%/-24.6% for `MemchrPair`,
-39.2%/-50.5% for `MemchrDigit`, -53.5%/-63.7% for `MemchrNotWord`,
-42.2%/-65.7% for `IsASCII`, and -13.7%/-27.1% for `Memmem`, which rides
the paired scan. Those percentages come from `benchstat` over ten runs of
each side; the single-run table below is a catalog, not a base-vs-head
comparison, so subtracting its rows from an older copy of it will not
reproduce them.

Two bands see no benefit and are worth stating plainly. Inputs below
`simd.MinLen` never reach the kernels at all. Inputs of 32-127 bytes do
reach them but skip the 128-byte block loop, so they pay its setup with
nothing to amortize it against: across that band `benchstat` reports the
class scans clearly ahead (`MemchrNotWord` -8.6% at 32B, -18.4% at 64B;
`IsASCII` -5.0%/-4.3%), most rows statistically unchanged, and two small
regressions — `MemchrDigit` +5.6% at 32B and `Memchr3` +3.8% at 64B. Read
those small-input figures against the run's own noise floor: the `default`
legs call unchanged stdlib code, so their movement bounds what a delta of
that size means. They held within 1% in the run quoted here, but a later
run on the same machine drifted up to 17% on those same rows, so anything
under ~10% at 32-64B should be taken as "no measured change" unless its
control legs are quiet.

On the portable side, pinning each unrolled group of words with a reslice
before loading at constant offsets inside it removes the per-load bounds
checks that `swar.Load8` otherwise repeats. Measured with
`benchstat -count=10` against the same fallbacks, at 32B/512B/4KiB:
`IsASCII` -28%/-60%/-63%, `CountNonASCII` -24%/-44%/-44%,
`FirstNonASCII` -23%/-37%/-43%, `Memchr2` -19%/-23%/-25%,
`MemchrDigit` -7%/-12%/-17%, `Memchr3` -8%/-13%/-18%,
`MemchrWord` -11%/-8%/-11%, `MemchrNotWord` -5%/-7%/-6%. The tier a group
adds costs one compare on inputs too short to use it, which shows up as
+3% to +10% on some of the 8B fallback rows — a few tenths of a
nanosecond, and only below the length where the group pays for itself.
`utils.IsASCII` carries the same rework, so the two copies of that scan
stay in step.

Making the counting kernel finish its own sub-vector remainder (rather
than splitting the input in Go and calling the SWAR loop for the tail)
also removed a second non-inlinable call from every whole-vector input:
`CountNonASCII` at 32B went from 11.3ns — behind its own fallback — to
6.8ns, level with it, and it leads from 64B up.

A later audit pass reworked the kernels and fallbacks once more;
`benchstat -count=10` on the machine below, base vs. head, reports:

- `MemchrDigit` -20% at 512B and -27% at 4KiB from the one-add,
  one-compare range test.
- `MemchrWord` -13%/-11% and `MemchrNotWord` -4%/-10% at 512B/4KiB from
  comparing the reduced block once instead of every vector, and their
  SWAR fallbacks -36%/-41% at 32B, -40%/-43% at 64B and -43%/-45% at
  512B: 15 ALU operations per word instead of 26, from case-folding the
  two letter ranges into one test, a one-add underscore test, and a
  single shared ASCII gate.
- `CountNonASCII` -15% at 512B and -41% at 4KiB, with 32B and 64B
  unchanged: the block loop counts in vector byte lanes (a signed compare
  against zero and a byte subtract per vector, flushed through `VPSADBW`
  every 127 blocks) instead of four port-0 `VPMOVMSKB` extractions per
  block. The remaining whole vectors are still extracted and
  population-counted, because the vector reduction is a fixed ten-cycle
  chain that one to three vectors cannot amortize — a first version that
  used the accumulators for those too was 20% slower at 32-64B.
- `MemchrPair`'s SWAR fallback -33% at 32B, -41% at 64B, -51% at 512B and
  -52% at 4KiB, and `MemchrPair` itself -30% at 32B, where the dispatch
  routes to that fallback: it now scans two words per branch through
  pinned three-index windows (no per-load capacity check or pointer
  clamp) and finishes with one overlapping word instead of a scalar
  tail. Before, at 32B, it ran no faster than a plain scalar loop.
- `Memmem` -62% at 96B: needles that take the paired prefilter are routed
  through it from 65-byte haystacks, where `bytes.Index` leaves its
  brute-force vector kernel for a first-byte-anchored loop; 64B and
  128B+ are unchanged.

The same pinned-window rework applied to the case-conversion loops in
`internal/caseconv`, which the `strings` and `bytes` packages' `ToLower`
and `ToUpper` build on, gives on the same machine -27% to -37% ns/op for
the in-place `UnsafeToLower`/`UnsafeToUpper` at 39-64B, -14% to -19% for
the scan-only path that finds nothing to convert, and -5% to -17% for the
allocating conversions, where the allocation dominates. The arm64 catalog
rows above were not regenerated for that change.

`ToLower` and `ToUpper` of both packages forward to `internal/caseconv`,
which has their body four times, for a string and for a byte slice and for
each direction. As one generic function it took a dictionary in the
register where its argument would start, which costs a byte slice that is
returned as it came a move of its three words on the way in and on the way
out. What most calls get is an input with nothing to convert: Fiber
lower-cases the path of every request for its case-insensitive routes, and
the path is in lower case already. Up to 64 bytes, such an input is settled
without the scan that looks for the first letter to convert. Up to three
bytes are looked up, one alone, as the path `/` is, with a single lookup;
four to seven are one word of two overlapping 4-byte windows; eight to
fifteen are two words; and 16 to 64 are the first word, behind a branch of
its own, as an input in mixed case mostly starts with a letter to convert,
and then three, five or seven more by the length, the last ones overlapping
the first, in one branch. An input of up to 32 bytes that does have a
letter to convert is converted as the words it was read as; a longer one is
copied up to the word that holds the first such letter, or to one before
it, and converted from there.

No line of these tests, or of the loop that converts, is a call of an
inlined helper and nothing else. The compiler marks the place of every
inlined call, on an instruction of the same source line if there is one
and with a one-byte no-op if there is none, and a line such as
`w0, w1 := swar.Load8(a, 0), swar.Load8(a, 8)` has none: its instructions
belong to the lines of `Load8`. The test of 33 to 48 bytes ran through
eleven such no-ops, and the conversion loop through twelve for every 32
bytes, close enough together for its speed to depend on the address the
function was linked at. `Benchmark_ToLower_Unchanged` in the `strings`
package times the inputs with nothing to convert, and its numbers are in
the amd64 block of the decimal formatting section. Against the scan and
the generic body before all of this, measured as pairs on an Intel Xeon @
2.10GHz: an input with nothing to convert takes `strings.ToLower` the same at 1 byte, 15% less at 3, 40% less at 7, 38% less at 8, 16 and 32, 13% less at 33, 39% less at 48, 28% less at 64, 4% less at 65, 10% less at 128 and 14% less at 1024, and `bytes.ToLower` the same for an empty slice and for one byte, 31% to 40% less from 8 to 48 bytes but for 33, where it is 15% less, and 24% less at 64. A conversion, which allocates its result, takes 7% to 13% less at 16 and 32 bytes where only the last byte is a letter to convert, 6% less at 1024, and what it took at 33 and at 128. Over the 293 inputs of the comparison in the two packages the geometric means are -15% and -14%, and none of them is slower.

Comparing the base and head test binaries also showed the untouched
`MemchrPair` kernel ~10% slower at 4KiB, purely because the linker had
moved its entry by 32 bytes: on Skylake-derived cores the JCC erratum
mitigation keeps a macro-fused compare-and-branch that crosses or ends on
a 32-byte boundary out of the decoded-uop cache, so the block loop ran
from the legacy decoder. Every block loop is now placed by a `BLOCKALIGN`
macro at a window offset where all of its fused pairs fit (a few
once-per-call NOPs, visible as +5% on `Memchr2` at 512B and nothing at
4KiB), and an amd64 test reads each kernel's code and fails if a later
edit lets a pair straddle a boundary again.

Because the AVX2 kernels only engage on amd64, their benchmark numbers are
recorded separately from the arm64 catalog above:

Environment:
goos: linux
goarch: amd64
pkg: github.com/gofiber/utils/v2/simd
cpu: AMD EPYC

```text
// go test ./simd/ -benchmem -run=^$ -bench=Benchmark_ -count=1
Benchmark_Memchr2/8B/simd-4                                        438827100    2.751  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/8B/scalar-4                                      593404477    2.041  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/8B/default-4                                      80032118    15.64  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/32B/simd-4                                       512293941    2.395  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/32B/scalar-4                                     301949120    4.649  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/32B/default-4                                     76776531    15.63  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/64B/simd-4                                       433758777    2.715  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/64B/scalar-4                                     184668122    6.490  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/64B/default-4                                     41520069    27.35  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/512B/simd-4                                      262840983    4.351  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/512B/scalar-4                                     27931284    43.70  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/512B/default-4                                     5704527    210.4  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/4096B/simd-4                                      38343454    28.02  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/4096B/scalar-4                                     3376074    354.0  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/4096B/default-4                                     711501     1714  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/8B/simd-4                                        354681948    3.244  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/8B/scalar-4                                      439717762    2.660  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/8B/default-4                                      70377523    16.67  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/32B/simd-4                                       491647814    2.388  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/32B/scalar-4                                     221500863    5.426  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/32B/default-4                                     74339248    17.10  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/64B/simd-4                                       433255318    2.765  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/64B/scalar-4                                     134343738    9.015  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/64B/default-4                                     44080189    27.44  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/512B/simd-4                                      218295508    5.438  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/512B/scalar-4                                     19787991    62.38  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/512B/default-4                                     4982817    220.9  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/4096B/simd-4                                      31439382    38.11  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/4096B/scalar-4                                     2460133    488.3  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/4096B/default-4                                     759471     1599  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/8B/simd-4                                     221210430    5.232  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/8B/swar-4                                     348585800    3.556  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/8B/scalar-4                                   529277721    2.295  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/32B/simd-4                                    202178641    5.984  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/32B/swar-4                                    253528896    4.717  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/32B/scalar-4                                   94890778    12.35  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/64B/simd-4                                    345571293    3.425  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/64B/swar-4                                    154802499    7.898  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/64B/scalar-4                                   79833866    24.55  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/512B/simd-4                                   195209959    6.152  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/512B/swar-4                                    22109486    51.10  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/512B/scalar-4                                   5816596    222.8  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/4096B/simd-4                                   33390804    36.36  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/4096B/swar-4                                    2868840    418.4  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/4096B/scalar-4                                   706368     1692  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/8B/simd-4                                    428286242    3.066  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/8B/scalar-4                                  801597561    1.579  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/32B/simd-4                                   531411568    2.375  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/32B/scalar-4                                 369762055    3.232  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/64B/simd-4                                   454296792    2.509  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/64B/scalar-4                                 243953842    4.928  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/512B/simd-4                                  291673386    3.973  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/512B/scalar-4                                 34388494    36.83  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/4096B/simd-4                                  56277913    22.34  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/4096B/scalar-4                                 4410810    279.9  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/8B/simd-4                                     405158480    2.988  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/8B/scalar-4                                   539351959    2.206  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/32B/simd-4                                    449819178    2.570  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/32B/scalar-4                                  215114436    5.620  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/64B/simd-4                                    432078406    2.905  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/64B/scalar-4                                  120594146    9.878  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/512B/simd-4                                   202084159    5.930  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/512B/scalar-4                                  17016954    72.36  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/4096B/simd-4                                   27692071    44.06  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/4096B/scalar-4                                  2019286    576.4  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/8B/simd-4                                  391076607    3.136  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/8B/scalar-4                                476869863    2.345  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/32B/simd-4                                 422039916    2.676  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/32B/scalar-4                               213930672    5.661  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/64B/simd-4                                 424848363    2.867  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/64B/scalar-4                               100000000    10.09  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/512B/simd-4                                204526584    6.270  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/512B/scalar-4                               15132284    77.17  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/4096B/simd-4                                26726410    43.51  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/4096B/scalar-4                               1967492    605.1  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/8B/simd-4                                         238297198    5.078  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/8B/default-4                                      312963876    3.837  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/32B/simd-4                                        223399807    5.164  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/32B/default-4                                     280149112    4.328  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/64B/simd-4                                        181056466    6.644  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/64B/default-4                                     208156309    5.839  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/96B/simd-4                                        140714542    8.129  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/96B/default-4                                      59551779    22.04  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/128B/simd-4                                       121754152    9.157  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/128B/default-4                                     46335471    25.74  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/192B/simd-4                                       141431370    8.391  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/192B/default-4                                     30501302    39.63  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/512B/simd-4                                       100000000    10.81  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/512B/default-4                                     10538218    114.6  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/4096B/simd-4                                       32581954    38.96  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/4096B/default-4                                     1352824    888.7  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/8B/paired-4                             199809792    5.930  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/8B/paired-stdlib-4                      291923088    4.013  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/32B/paired-4                            143105328    8.440  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/32B/paired-stdlib-4                     269666610    4.364  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/32B/single-4                            178805293    6.793  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/32B/single-stdlib-4                     252354752    4.979  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/64B/paired-4                            220193251    5.567  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/64B/paired-stdlib-4                     203060490    6.002  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/64B/single-4                             80880027    14.56  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/64B/single-stdlib-4                     100000000    11.58  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/96B/paired-4                            190965673    5.694  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/96B/paired-stdlib-4                      57875270    20.70  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/96B/single-4                             65319981    17.73  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/96B/single-stdlib-4                      76707356    15.73  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/128B/paired-4                           200099610    6.044  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/128B/paired-stdlib-4                     38150725    26.76  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/128B/single-4                            48030675    25.40  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/128B/single-stdlib-4                     56638509    21.41  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/192B/paired-4                           199293573    6.187  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/192B/paired-stdlib-4                     29952097    40.70  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/192B/single-4                            30438082    39.93  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/192B/single-stdlib-4                     31924005    37.64  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/512B/paired-4                           139797565    8.697  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/512B/paired-stdlib-4                      9185761    122.8  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/512B/single-4                             9594715    121.1  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/512B/single-stdlib-4                      9683748    121.5  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/4096B/paired-4                           32443600    39.69  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/4096B/paired-stdlib-4                     1267646    962.3  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/4096B/single-4                            1218538    931.7  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/4096B/single-stdlib-4                     1293177    927.2  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Adversarial/simd-4                                     1089  1059972  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Adversarial/default-4                                  1124  1045770  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/8B/simd-4                                        493146400    2.510  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/8B/swar-4                                       1000000000    1.086  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/32B/simd-4                                       549037777    2.331  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/32B/swar-4                                       657224274    1.863  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/64B/simd-4                                       537544213    2.260  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/64B/swar-4                                       563848951    2.175  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/512B/simd-4                                      335413507    3.293  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/512B/swar-4                                      149214904    7.730  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/4096B/simd-4                                      78255848    14.58  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/4096B/swar-4                                      22478596    54.43  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/8B/simd-4                                  416852157    2.938  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/8B/swar-4                                  673407130    1.810  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/32B/simd-4                                 520230950    2.360  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/32B/swar-4                                 606508831    1.989  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/64B/simd-4                                 484232101    2.402  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/64B/swar-4                                 432093866    2.813  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/512B/simd-4                                354636026    3.395  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/512B/swar-4                                 79015945    15.00  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/4096B/simd-4                                83377725    16.17  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/4096B/swar-4                                10899777    110.7  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/8B/simd-4                                  407292187    2.925  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/8B/swar-4                                  633446112    1.876  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/32B/simd-4                                 527741985    2.267  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/32B/swar-4                                 520401512    2.198  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/64B/simd-4                                 528453115    2.183  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/64B/swar-4                                 376214196    3.276  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/512B/simd-4                                305556792    3.753  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/512B/swar-4                                 52532768    20.09  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/4096B/simd-4                                67882563    18.61  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/4096B/swar-4                                 8308380    143.3  ns/op     0  B/op   0  allocs/op
```

<!-- skip-docs -->
## ☕ Supporters

Fiber is an open-source project that runs on donations to pay the bills, e.g., our domain name, hosting, and serverless infrastructure. If you want to support Fiber, please become a [GitHub Sponsor](https://github.com/sponsors/gofiber).

<p align="center">
  <a href="https://www.coderabbit.ai/?utm_source=gofiber&utm_medium=sponsor&utm_content=readme">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://www.coderabbit.ai/images/logo-dark.svg">
      <img width="280" height="52" alt="CodeRabbit" src="https://www.coderabbit.ai/images/logo-orange.svg">
    </picture>
  </a>
</p>
<p align="center">
  <a href="https://blacksmith.sh/?utm_source=gofiber&utm_medium=sponsor&utm_content=readme">
    <img width="280" height="96" alt="Blacksmith" src="https://raw.githubusercontent.com/gofiber/.github/main/assets/sponsors/blacksmith.png">
  </a>
</p>
<p align="center">
  <sub><b>Tool Sponsors</b> - supporting Fiber with free IDE licenses and AI credits</sub>
</p>
<p align="center">
  <a href="https://www.jetbrains.com/?from=gofiber" title="JetBrains - IDE licenses"><img width="36" height="36" alt="JetBrains" src="https://github.com/JetBrains.png?size=72"></a>
  &nbsp;
  <a href="https://openai.com/?utm_source=gofiber&utm_medium=sponsor&utm_content=readme" title="OpenAI - AI credits"><img width="36" height="36" alt="OpenAI" src="https://github.com/openai.png?size=72"></a>
  &nbsp;
  <a href="https://www.anthropic.com/?utm_source=gofiber&utm_medium=sponsor&utm_content=readme" title="Anthropic - AI credits"><img width="36" height="36" alt="Anthropic" src="https://github.com/anthropics.png?size=72"></a>
</p>

<!-- sponsors -->

### 📅 Monthly Sponsors

<table>
<tr><td valign="top"><strong>🔥 Fiber Guardian</strong></td><td><a href="https://www.coderabbit.ai/?utm_source=cr_org&amp;utm_medium=github" title="@coderabbitai"><img src="https://github.com/coderabbitai.png" width="50" alt="@coderabbitai" /></a></td></tr>
<tr><td valign="top"><strong>☕ Fiber Supporter</strong></td><td><a href="https://ndole.studio" title="@NdoleStudio"><img src="https://github.com/NdoleStudio.png" width="34" alt="@NdoleStudio" /></a></td></tr>
<tr><td valign="top"><strong>🪴 Fiber Friend</strong></td><td><a href="https://www.kamaslau.com/works?utm_source=github&amp;utm_medium=profile&amp;utm_campaign=always-on" title="@kamaslau"><img src="https://github.com/kamaslau.png" width="32" alt="@kamaslau" /></a>&nbsp;<a href="https://github.com/simonheisstpeter" title="@simonheisstpeter"><img src="https://github.com/simonheisstpeter.png" width="32" alt="@simonheisstpeter" /></a></td></tr>
</table>

### 🎁 One-time Sponsors

<table>
<tr><td valign="top"><strong>🚀 Fiber Hero</strong></td><td><a href="https://www.thanks.dev" title="@thnxdev"><img src="https://github.com/thnxdev.png" width="40" alt="@thnxdev" /></a></td></tr>
<tr><td valign="top"><strong>🪴 Fiber Friend</strong></td><td><a href="https://github.com/Gl1tchedPixzl" title="@Gl1tchedPixzl"><img src="https://github.com/Gl1tchedPixzl.png" width="26" alt="@Gl1tchedPixzl" /></a></td></tr>
</table>
<!-- sponsors -->
<!-- skip-docs -->
