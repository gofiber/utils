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
goos: linux
goarch: arm64
pkg: github.com/gofiber/utils/v2
cpu: unknown

```text
// go test ./... -benchmem -run=^$ -bench=Benchmark_ -count=1
// (swar's Benchmark_Load8_Fusion, an advisory codegen guard, is deliberately omitted)

# Case Conversion
Benchmark_ToLowerBytes/empty/fiber-4                              413006319    2.836  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/empty/fiber/unsafe-4                       459872385    2.605  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/empty/default-4                            268497390    4.503  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/http-get/fiber-4                           305542003    3.938  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/http-get/fiber/unsafe-4                    207466786    5.767  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/http-get/default-4                          34786390    34.69  ns/op     8  B/op   1  allocs/op
Benchmark_ToLowerBytes/http-get-upper/fiber-4                      76584069    22.03  ns/op     3  B/op   1  allocs/op
Benchmark_ToLowerBytes/http-get-upper/fiber/unsafe-4              208011283    5.780  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/http-get-upper/default-4                    38194408    29.89  ns/op     8  B/op   1  allocs/op
Benchmark_ToLowerBytes/header-content-type-mixed/fiber-4           14583817    77.73  ns/op    48  B/op   1  allocs/op
Benchmark_ToLowerBytes/header-content-type-mixed/fiber/unsafe-4    73171177    16.48  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/header-content-type-mixed/default-4         12113180    107.6  ns/op    48  B/op   1  allocs/op
Benchmark_ToLowerBytes/large-lower/fiber-4                        153415393    7.830  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/large-lower/fiber/unsafe-4                  82052128    14.55  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/large-lower/default-4                        9463298    126.2  ns/op    64  B/op   1  allocs/op
Benchmark_ToLowerBytes/large-upper/fiber-4                         12835368    95.64  ns/op    64  B/op   1  allocs/op
Benchmark_ToLowerBytes/large-upper/fiber/unsafe-4                  82329094    14.57  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/large-upper/default-4                        8210714    145.9  ns/op    64  B/op   1  allocs/op
Benchmark_ToLowerBytes/large-mixed/fiber-4                         12884640    96.84  ns/op    64  B/op   1  allocs/op
Benchmark_ToLowerBytes/large-mixed/fiber/unsafe-4                  82304250    14.53  ns/op     0  B/op   0  allocs/op
Benchmark_ToLowerBytes/large-mixed/default-4                        7857868    151.7  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpperBytes/empty/fiber-4                              390246888    3.051  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/empty/fiber/unsafe-4                       462307536    2.602  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/empty/default-4                            268418007    4.470  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/http-get/fiber-4                            78474902    21.89  ns/op     3  B/op   1  allocs/op
Benchmark_ToUpperBytes/http-get/fiber/unsafe-4                    214641492    5.591  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/http-get/default-4                          43644382    33.42  ns/op     8  B/op   1  allocs/op
Benchmark_ToUpperBytes/http-get-upper/fiber-4                     305051617    3.941  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/http-get-upper/fiber/unsafe-4              214536784    5.588  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/http-get-upper/default-4                    36704342    32.31  ns/op     8  B/op   1  allocs/op
Benchmark_ToUpperBytes/header-content-type-mixed/fiber-4           15174632    78.52  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpperBytes/header-content-type-mixed/fiber/unsafe-4    71385901    17.03  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/header-content-type-mixed/default-4         11412369    95.26  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpperBytes/large-lower/fiber-4                         12671220    96.80  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpperBytes/large-lower/fiber/unsafe-4                  79289397    15.12  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/large-lower/default-4                        8156787    146.6  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpperBytes/large-upper/fiber-4                        155108466    7.729  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/large-upper/fiber/unsafe-4                  79509421    15.09  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/large-upper/default-4                        9357398    127.3  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpperBytes/large-mixed/fiber-4                         12355821    100.2  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpperBytes/large-mixed/fiber/unsafe-4                  79309100    15.09  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpperBytes/large-mixed/default-4                        8125213    145.7  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/empty/fiber-4                                   554784066    2.164  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/empty/fiber/unsafe-4                            429821210    2.813  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/empty/default-4                                 475386330    2.513  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get/fiber-4                                 81911295    21.80  ns/op     3  B/op   1  allocs/op
Benchmark_ToUpper/http-get/fiber/unsafe-4                         213472362    5.616  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get/default-4                               24633945    56.85  ns/op     8  B/op   1  allocs/op
Benchmark_ToUpper/http-get-upper/fiber-4                          356432856    3.362  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get-upper/fiber/unsafe-4                   213681014    5.648  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get-upper/default-4                        186442680    6.443  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/header-content-type-mixed/fiber-4                 8333198    141.1  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpper/header-content-type-mixed/fiber/unsafe-4         71782849    16.84  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/header-content-type-mixed/default-4               3446163    347.7  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpper/large-lower/fiber-4                              12822889    98.60  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-lower/fiber/unsafe-4                       76445103    15.66  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-lower/default-4                             2718001    440.0  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-upper/fiber-4                             165088123    7.277  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-upper/fiber/unsafe-4                       76235684    15.67  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-upper/default-4                            13063640    91.81  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-mixed/fiber-4                              11537755    100.8  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-mixed/fiber/unsafe-4                       76341127    15.65  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-mixed/default-4                             2594040    478.7  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/empty/fiber-4                                   542336022    2.209  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/empty/fiber/unsafe-4                            429398432    2.794  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/empty/default-4                                 427926000    2.829  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/fiber-4                                357395336    3.357  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/fiber/unsafe-4                         213435896    5.623  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/default-4                              186457617    6.439  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get-upper/fiber-4                           81617917    21.57  ns/op     3  B/op   1  allocs/op
Benchmark_ToLower/http-get-upper/fiber/unsafe-4                   214093569    5.610  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get-upper/default-4                         24473419    55.47  ns/op     8  B/op   1  allocs/op
Benchmark_ToLower/header-content-type-mixed/fiber-4                10362668    122.0  ns/op    48  B/op   1  allocs/op
Benchmark_ToLower/header-content-type-mixed/fiber/unsafe-4         74705840    16.59  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/header-content-type-mixed/default-4               6204757    186.1  ns/op    48  B/op   1  allocs/op
Benchmark_ToLower/large-lower/fiber-4                             158801048    7.551  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-lower/fiber/unsafe-4                       82497393    14.55  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-lower/default-4                            13011716    91.82  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-upper/fiber-4                              12722546    96.84  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-upper/fiber/unsafe-4                       76709763    14.63  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-upper/default-4                             2738683    437.9  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-mixed/fiber-4                              12596388    97.07  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-mixed/fiber/unsafe-4                       82317997    14.56  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-mixed/default-4                             2798774    428.8  ns/op    64  B/op   1  allocs/op

# Add Trailing Slash
Benchmark_AddTrailingSlashBytes/empty-4                           100000000    12.12  ns/op     1  B/op   1  allocs/op
Benchmark_AddTrailingSlashBytes/slash-only-4                     1000000000   0.8396  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashBytes/short-no-slash-4                   61266591    26.54  ns/op     4  B/op   1  allocs/op
Benchmark_AddTrailingSlashBytes/short-with-slash-4               1000000000   0.8381  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashBytes/path-no-slash-4                    22996023    60.46  ns/op    16  B/op   1  allocs/op
Benchmark_AddTrailingSlashBytes/path-with-slash-4                1000000000   0.8390  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashString/empty-4                         1000000000   0.5590  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashString/slash-only-4                    1000000000   0.8383  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashString/short-no-slash-4                  57495865    25.92  ns/op     4  B/op   1  allocs/op
Benchmark_AddTrailingSlashString/short-with-slash-4              1000000000   0.8381  ns/op     0  B/op   0  allocs/op
Benchmark_AddTrailingSlashString/path-no-slash-4                   23711980    62.07  ns/op    16  B/op   1  allocs/op
Benchmark_AddTrailingSlashString/path-with-slash-4               1000000000   0.8396  ns/op     0  B/op   0  allocs/op

# EqualFold
Benchmark_EqualFoldBytes/fiber-4                                   61760145    19.33  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFoldBytes/default-4                                 11040730    108.6  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold/fiber-4                                        72612904    16.53  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold/default-4                                      11048042    108.4  ns/op     0  B/op   0  allocs/op

# Search
// amd64 note: IndexAny2/IndexAny3 dispatch to package simd for 32+ byte
// inputs, on arm64 for 128+ byte inputs only. For amd64 numbers
// see the Benchmark_Memchr2/Benchmark_Memchr3 rows in the simd section
// below (the kernels these functions dispatch to).
Benchmark_IndexAny2/7B/swar-4                                     153202768    7.833  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/7B/scalar-4                                   178574558    6.717  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/7B/stdlib-indexany-4                           33484603    35.87  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/8B/swar-4                                     252369302    4.759  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/8B/scalar-4                                   163239073    7.328  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/8B/stdlib-indexany-4                           29550326    40.66  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/16B/swar-4                                    225528193    5.321  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/16B/scalar-4                                   85536094    13.99  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/16B/stdlib-indexany-4                          59191928    20.27  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/32B/swar-4                                    154502120    7.743  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/32B/scalar-4                                   43677360    27.50  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/32B/stdlib-indexany-4                          37717669    31.82  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/64B/swar-4                                     96368373    12.46  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/64B/scalar-4                                   22091972    54.30  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/64B/stdlib-indexany-4                          20604171    58.28  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/512B/swar-4                                    38514093    31.20  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/512B/scalar-4                                   2783113    430.7  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny2/512B/stdlib-indexany-4                          2731904    439.2  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/7B/swar-4                                     126272046    9.503  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/7B/scalar-4                                   147063475    8.144  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/8B/swar-4                                     237002200    5.063  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/8B/scalar-4                                   129908071    9.236  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/16B/swar-4                                    186149013    6.447  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/16B/scalar-4                                   65937888    18.23  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/32B/swar-4                                    124022455    9.676  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/32B/scalar-4                                   33106344    36.25  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/64B/swar-4                                     74355453    16.18  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/64B/scalar-4                                   16675978    71.97  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/512B/swar-4                                    30697742    39.06  ns/op     0  B/op   0  allocs/op
Benchmark_IndexAny3/512B/scalar-4                                   2093098    573.2  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-8B/swar-4                                186777566    6.429  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-8B/scalar-4                              254599393    4.745  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-32B/swar-4                               100000000    10.62  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-32B/scalar-4                              27166256    44.13  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/hit-32B/swar-4                                 80899701    14.83  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/hit-32B/scalar-4                               25405834    47.25  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/hit-tail/swar-4                                58796629    20.40  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/hit-tail/scalar-4                              11513916    104.1  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-64B/swar-4                                74106231    16.19  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-64B/scalar-4                              12282760    97.75  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-512B/swar-4                               12712062    94.34  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/miss-512B/scalar-4                              1405776    853.7  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/long-hit-64B/swar-4                            65657398    18.24  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/long-hit-64B/scalar-4                          15430477    77.66  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/long-miss-64B/swar-4                           75313128    15.94  ns/op     0  B/op   0  allocs/op
Benchmark_IndexFold/long-miss-64B/scalar-4                         15095440    79.35  ns/op     0  B/op   0  allocs/op

# ASCII
// amd64 note: IsASCII dispatches to package simd for 32+ byte inputs;
// its arm64 rows keep the portable SWAR path. IndexNonQuotable dispatches
// for such inputs on both. See the simd section below for amd64 numbers.
Benchmark_IsASCII/7B/swar-4                                       125376673    9.557  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/7B/scalar-4                                     153368817    7.825  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/8B/swar-4                                       249656751    4.807  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/8B/scalar-4                                     142967130    8.387  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/16B/swar-4                                      268006398    4.478  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/16B/scalar-4                                     93193329    12.84  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/32B/swar-4                                      267417546    4.507  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/32B/scalar-4                                     55015960    21.78  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/64B/swar-4                                      225927990    5.338  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/64B/scalar-4                                     30249802    39.67  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/512B/swar-4                                      70450719    17.04  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/512B/scalar-4                                     4113901    291.3  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/7B/swar-4                               79309897    15.10  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/7B/scalar-4                            100000000    11.18  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/8B/swar-4                              214482118    5.592  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/8B/scalar-4                             94571478    12.60  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/16B/swar-4                             178479639    6.723  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/16B/scalar-4                            50284209    23.79  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/32B/swar-4                             164891023    7.279  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/32B/scalar-4                            26039012    46.11  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/64B/swar-4                             125459508    9.562  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/64B/scalar-4                            13212968    90.92  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/512B/swar-4                             23185866    51.72  ns/op     0  B/op   0  allocs/op
Benchmark_IndexNonQuotable/512B/scalar-4                            1672436    717.5  ns/op     0  B/op   0  allocs/op

# Trim
Benchmark_TrimRight/fiber-4                                       429301152    2.797  ns/op     0  B/op   0  allocs/op
Benchmark_TrimRight/default-4                                     268148436    4.475  ns/op     0  B/op   0  allocs/op
Benchmark_TrimRightBytes/fiber-4                                  429159836    2.797  ns/op     0  B/op   0  allocs/op
Benchmark_TrimRightBytes/default-4                                268283386    4.471  ns/op     0  B/op   0  allocs/op
Benchmark_TrimLeft/fiber-4                                        429004719    2.808  ns/op     0  B/op   0  allocs/op
Benchmark_TrimLeft/default-4                                      268123164    4.486  ns/op     0  B/op   0  allocs/op
Benchmark_TrimLeftBytes/fiber-4                                   427744712    2.800  ns/op     0  B/op   0  allocs/op
Benchmark_TrimLeftBytes/default-4                                 251969481    4.761  ns/op     0  B/op   0  allocs/op
Benchmark_Trim/fiber-4                                            178579933    6.718  ns/op     0  B/op   0  allocs/op
Benchmark_Trim/default-4                                          171214450    7.156  ns/op     0  B/op   0  allocs/op
Benchmark_Trim/default.trimspace-4                                142860106    8.431  ns/op     0  B/op   0  allocs/op
Benchmark_TrimBytes/fiber-4                                       178553557    6.723  ns/op     0  B/op   0  allocs/op
Benchmark_TrimBytes/default-4                                     171539899    7.005  ns/op     0  B/op   0  allocs/op
Benchmark_TrimBytes/default.trimspace-4                           143107483    8.389  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/empty-4                                1000000000   0.5636  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/empty-4                               611790122    1.972  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/spaces-4                                302708448    3.988  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/spaces-4                              267661359    4.480  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/ascii-word-4                            194364890    6.159  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/ascii-word-4                          161089170    7.391  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/auth-header-bearer-4                    158500662    7.574  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/auth-header-bearer-4                  133780371    8.963  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/auth-header-basic-4                     186263198    6.439  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/auth-header-basic-4                   165002786    7.278  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/accept-encoding-4                       192703063    6.161  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/accept-encoding-4                     161903623    7.481  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/content-type-4                          194874048    6.160  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/content-type-4                        160011212    7.453  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/x-forwarded-for-4                       214622710    5.591  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/x-forwarded-for-4                     181500470    6.619  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/query-params-4                          194640536    6.167  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/query-params-4                        160254108    7.526  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/ascii-long-4                            142985872    8.394  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/ascii-long-4                          122551584    9.805  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/no-trim-4                              1000000000    1.118  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/no-trim-4                             305999101    3.909  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/fiber/mixed-whitespace-4                      158628427    7.570  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpace/default/mixed-whitespace-4                    133674022    8.953  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/empty-4                           1000000000   0.5592  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/empty-4                          536106018    2.245  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/spaces-4                           305763985    3.916  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/spaces-4                         252082804    4.777  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/ascii-word-4                       194397386    6.456  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/ascii-word-4                     159721378    7.632  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/auth-header-bearer-4               158150798    7.589  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/auth-header-bearer-4             133916281    8.966  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/auth-header-basic-4                186350208    6.445  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/auth-header-basic-4              164726406    7.295  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/accept-encoding-4                  194396436    6.165  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/accept-encoding-4                158932502    7.543  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/content-type-4                     194851966    6.201  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/content-type-4                   159018610    7.528  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/x-forwarded-for-4                  214206174    5.603  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/x-forwarded-for-4                180107232    6.643  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/query-params-4                     194930991    6.178  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/query-params-4                   157725716    7.569  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/ascii-long-4                       141508954    8.404  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/ascii-long-4                     122368882    9.840  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/no-trim-4                         1000000000    1.121  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/no-trim-4                        305734594    3.922  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/fiber/mixed-whitespace-4                 158212046    7.581  ns/op     0  B/op   0  allocs/op
Benchmark_TrimSpaceBytes/default/mixed-whitespace-4               133872702    9.036  ns/op     0  B/op   0  allocs/op

# Convert
Benchmark_ConvertToBytes/fiber-4                                  195027490    6.154  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/int-4                                          330290559    3.631  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/int8-4                                         359830868    3.339  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/int16-4                                        330522966    3.631  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/int32-4                                        330540026    3.632  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/int64-4                                        343752176    3.491  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/uint-4                                         343846926    3.504  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/uint8-4                                        328710850    3.644  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/uint16-4                                       330016692    3.630  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/uint32-4                                       330241150    3.632  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/uint64-4                                       343526563    3.493  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/string-4                                       357883632    3.373  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/[]uint8-4                                       22184536    63.65  ns/op    16  B/op   1  allocs/op
Benchmark_ToString/bool-4                                         338720617    3.541  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/float32-4                                       18814104    71.58  ns/op     4  B/op   1  allocs/op
Benchmark_ToString/float64-4                                       17648842    75.65  ns/op     4  B/op   1  allocs/op
Benchmark_ToString/time.Time-4                                     11518172    109.8  ns/op    24  B/op   1  allocs/op
Benchmark_ToString/time.Time#01-4                                  11604435    109.1  ns/op    24  B/op   1  allocs/op
Benchmark_ToString/[]string-4                                      20338966    68.44  ns/op    16  B/op   1  allocs/op
Benchmark_ToString/[]int-4                                         31553911    46.06  ns/op     8  B/op   1  allocs/op
Benchmark_ToString/[2]int-4                                        13058037    97.50  ns/op    16  B/op   1  allocs/op
Benchmark_ToString/[][]int-4                                        2604465    442.7  ns/op   112  B/op   6  allocs/op
Benchmark_ToString/[]interface_{}-4                                 3734620    322.8  ns/op    72  B/op   3  allocs/op
Benchmark_ToString/utils.MyStringer-4                             185876689    6.429  ns/op     0  B/op   0  allocs/op
Benchmark_ToString/utils.CustomType-4                               5166692    241.9  ns/op    16  B/op   1  allocs/op
Benchmark_ToString_concurrency/int-4                             1000000000   0.9361  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/int8-4                            1000000000   0.8200  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/int16-4                           1000000000    1.007  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/int32-4                           1000000000   0.9260  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/int64-4                           1000000000   0.9403  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/uint-4                            1000000000   0.9291  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/uint8-4                           1000000000   0.8615  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/uint16-4                          1000000000    1.005  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/uint32-4                          1000000000   0.9399  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/uint64-4                          1000000000   0.9273  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/string-4                          1000000000   0.7583  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/[]uint8-4                           87060325    11.61  ns/op    16  B/op   1  allocs/op
Benchmark_ToString_concurrency/bool-4                            1000000000   0.9422  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/float32-4                           62118151    18.81  ns/op     4  B/op   1  allocs/op
Benchmark_ToString_concurrency/float64-4                           58956871    19.97  ns/op     4  B/op   1  allocs/op
Benchmark_ToString_concurrency/time.Time-4                         50573311    23.38  ns/op    24  B/op   1  allocs/op
Benchmark_ToString_concurrency/time.Time#01-4                      53813818    23.39  ns/op    24  B/op   1  allocs/op
Benchmark_ToString_concurrency/[]string-4                          88098830    14.67  ns/op    16  B/op   1  allocs/op
Benchmark_ToString_concurrency/[]int-4                            100000000    10.78  ns/op     8  B/op   1  allocs/op
Benchmark_ToString_concurrency/[2]int-4                            49748194    24.42  ns/op    16  B/op   1  allocs/op
Benchmark_ToString_concurrency/[][]int-4                           12756649    101.0  ns/op   112  B/op   6  allocs/op
Benchmark_ToString_concurrency/[]interface_{}-4                    15427178    75.83  ns/op    72  B/op   3  allocs/op
Benchmark_ToString_concurrency/utils.MyStringer-4                 904883576    1.378  ns/op     0  B/op   0  allocs/op
Benchmark_ToString_concurrency/utils.CustomType-4                  19232488    75.47  ns/op    16  B/op   1  allocs/op
Benchmark_UnsafeBytes/unsafe-4                                   1000000000   0.9805  ns/op     0  B/op   0  allocs/op
Benchmark_UnsafeBytes/default-4                                    22052844    62.63  ns/op    16  B/op   1  allocs/op
Benchmark_UnsafeString/unsafe-4                                  1000000000   0.5585  ns/op     0  B/op   0  allocs/op
Benchmark_UnsafeString/default-4                                   22663620    62.61  ns/op    16  B/op   1  allocs/op
Benchmark_ByteSize/0-4                                           1000000000   0.5586  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSize/1-4                                             71781243    20.75  ns/op     2  B/op   1  allocs/op
Benchmark_ByteSize/500-4                                           61724676    27.37  ns/op     4  B/op   1  allocs/op
Benchmark_ByteSize/1024-4                                          62815579    25.92  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1126-4                                          48502387    32.57  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1048576-4                                       61511989    26.09  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1153024-4                                       52143433    32.18  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1073741824-4                                    61993692    25.97  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1180696576-4                                    51121875    32.13  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1099511627776-4                                 63043159    25.95  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1209033293824-4                                 50039092    31.62  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1125899906842624-4                              62653948    25.70  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1238050092875776-4                              51482365    31.90  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1152921504606846976-4                           60184995    25.96  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1267763295104794624-4                           49288279    31.73  ns/op     5  B/op   1  allocs/op

# Format and Append
Benchmark_FormatUint/small/fiber-4                                247008703    4.844  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint/small/strconv-4                              234297440    5.120  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint/medium/fiber-4                                18928630    63.41  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint/medium/strconv-4                              18023456    70.45  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint/large/fiber-4                                 14288659    85.91  ns/op    24  B/op   1  allocs/op
Benchmark_FormatUint/large/strconv-4                               12957207    96.33  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/small_pos/fiber-4                             245244900    4.883  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_pos/strconv-4                           234392473    5.115  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_neg/fiber-4                             246421549    4.875  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_neg/strconv-4                            60771880    26.20  ns/op     3  B/op   1  allocs/op
Benchmark_FormatInt/medium_pos/fiber-4                             18846796    65.47  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_pos/strconv-4                           18136635    68.33  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_neg/fiber-4                             19429929    65.48  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_neg/strconv-4                           17687354    69.16  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/large_pos/fiber-4                              14630263    81.48  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_pos/strconv-4                            13049636    91.61  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_neg/fiber-4                              18584868    63.75  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_neg/strconv-4                            17498288    82.73  ns/op    24  B/op   1  allocs/op
Benchmark_FormatUint32/fiber-4                                     21528375    57.82  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint32/strconv-4                                   19082176    63.53  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt32/fiber-4                                      21563022    60.37  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt32/strconv-4                                    19808830    66.15  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint16/fiber-4                                     50661012    30.44  ns/op     5  B/op   1  allocs/op
Benchmark_FormatUint16/strconv-4                                   38800204    34.87  ns/op     5  B/op   1  allocs/op
Benchmark_FormatInt16/fiber-4                                      37958580    39.82  ns/op     8  B/op   1  allocs/op
Benchmark_FormatInt16/strconv-4                                    29262064    43.82  ns/op     8  B/op   1  allocs/op
Benchmark_FormatUint8/fiber-4                                     249982560    4.805  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint8/strconv-4                                    60725923    26.85  ns/op     3  B/op   1  allocs/op
Benchmark_FormatInt8/fiber-4                                      245206666    4.893  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt8/strconv-4                                     53061722    30.01  ns/op     4  B/op   1  allocs/op
Benchmark_AppendUint/fiber-4                                      100000000    11.33  ns/op     0  B/op   0  allocs/op
Benchmark_AppendUint/strconv-4                                     75054385    15.91  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/small_neg/fiber-4                             231144326    5.193  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/small_neg/strconv-4                           204493815    5.868  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/medium_neg/fiber-4                            100000000    11.97  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/medium_neg/strconv-4                           69413468    17.37  ns/op     0  B/op   0  allocs/op

# Token
Benchmark_GenerateSecureToken/16_bytes-4                            2882167    430.0  ns/op    24  B/op   1  allocs/op
Benchmark_GenerateSecureToken/32_bytes-4                            2392962    507.5  ns/op    48  B/op   1  allocs/op
Benchmark_TokenGenerators/UUIDv4-4                                  2191288    537.1  ns/op    64  B/op   2  allocs/op
Benchmark_TokenGenerators/SecureToken-4                             2401443    511.4  ns/op    48  B/op   1  allocs/op

# HTTP
Benchmark_GetMIME/fiber-4                                          34357716    34.90  ns/op     0  B/op   0  allocs/op
Benchmark_GetMIME/default-4                                        11496126    104.6  ns/op     0  B/op   0  allocs/op
Benchmark_ParseVendorSpecificContentType/vendorContentType-4       59221564    20.27  ns/op     0  B/op   0  allocs/op
Benchmark_ParseVendorSpecificContentType/defaultContentType-4     238817836    5.027  ns/op     0  B/op   0  allocs/op
Benchmark_StatusMessage/fiber-4                                  1000000000   0.5590  ns/op     0  B/op   0  allocs/op
Benchmark_StatusMessage/default-4                                 429637698    2.791  ns/op     0  B/op   0  allocs/op

# IP
Benchmark_IsIPv4/fiber-4                                           67951393    17.59  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv4/default-4                                         31031065    38.26  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv6/fiber-4                                           20964297    57.20  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv6/default-4                                         11951845    100.3  ns/op     0  B/op   0  allocs/op

# Parse
Benchmark_ParseUint/fiber-4                                       214479051    5.580  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint/fiber_bytes-4                                 204896961    5.887  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint/default-4                                      52350162    22.88  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/6digit-4                            204497074    5.868  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/8digit-4                            248065869    4.818  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/12digit-4                           173888629    6.881  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/19digit-4                           132675298    9.045  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/1digit-4                            245732202    4.877  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/4digit-4                            204437688    5.867  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/fiber-4                                        204742832    5.860  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/fiber_bytes-4                                  195509642    6.139  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/default-4                                       46531722    25.67  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt32/fiber-4                                      204752788    5.860  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt32/fiber_bytes-4                                195393159    6.139  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt32/default-4                                     46729959    25.68  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/fiber-4                                      195366603    6.140  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/fiber_bytes-4                                186517684    6.473  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/default-4                                     67047417    17.86  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/fiber-4                                       186425517    6.418  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/fiber_bytes-4                                 204717236    5.870  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/default-4                                      85716342    13.95  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/fiber-4                                     214924017    5.581  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/fiber_bytes-4                               204663090    5.861  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/default-4                                    52415193    22.89  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/fiber-4                                     204560678    5.868  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/fiber_bytes-4                               195202827    6.147  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/default-4                                    79423022    15.09  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/fiber-4                                      225862288    5.309  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/fiber_bytes-4                                226214084    5.311  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/default-4                                    100000000    11.18  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat64/fiber-4                                     60205930    20.00  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat64/fiber_bytes-4                               59634819    20.11  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat64/default-4                                   32435580    37.20  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat32/fiber-4                                     45564970    26.28  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat32/fiber_bytes-4                               45200394    26.57  ns/op     0  B/op   0  allocs/op
Benchmark_ParseFloat32/default-4                                   32037546    37.44  ns/op     0  B/op   0  allocs/op

# Time
Benchmark_CalculateTimestamp/fiber-4                             1000000000   0.5703  ns/op     0  B/op   0  allocs/op
Benchmark_CalculateTimestamp/default-4                             35413852    33.97  ns/op     0  B/op   0  allocs/op
Benchmark_CalculateTimestamp/fiber_asserted-4                       5515471    228.0  ns/op     0  B/op   0  allocs/op
Benchmark_CalculateTimestamp/default_asserted-4                     4770764    256.4  ns/op     0  B/op   0  allocs/op

# URL
Benchmark_AppendPathSegmentsEscape/1-segment/fiber-4               75050016    15.93  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/1-segment/split-loop-4          40475563    29.64  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/3-segments/fiber-4              71489077    16.93  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/3-segments/split-loop-4         22243128    53.86  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/6-segments/fiber-4              70837486    16.77  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/6-segments/split-loop-4         12425986    96.52  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/escaping/fiber-4                29973726    39.93  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/escaping/split-loop-4           14887057    81.17  ns/op     0  B/op   0  allocs/op

# XML
Benchmark_GolangXMLEncoder-4                                         285944     4234  ns/op  4864  B/op  12  allocs/op
Benchmark_DefaultXMLEncoder-4                                        280940     4231  ns/op  4864  B/op  12  allocs/op
Benchmark_DefaultXMLDecoder-4                                        146901     8573  ns/op  2713  B/op  54  allocs/op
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
their benchmarks are recorded separately from the arm64 catalog above. The
block also carries the current numbers for the paths reworked on the same machine (integer formatting
and parsing, `GetMIME`, `EqualFold`, the folded prefix and suffix tests,
`ByteSize`, `AppendPathSegmentsEscape`, `IsIPv6`, and `ToLower` and
`ToUpper` of the `strings` package, which its command measures too):

Environment:
goos: linux
goarch: amd64
pkg: github.com/gofiber/utils/v2
cpu: AMD EPYC

```text
// go test -benchmem -run=^$ -count=1 . ./strings -bench='^Benchmark_(FormatUint|FormatInt|FormatUint32|FormatInt32|FormatUint16|FormatInt16|AppendUint|AppendInt|EqualFold|EqualFoldBytes|EqualFold_Short|HasPrefixFold|HasSuffixFold|HashFold|ByteSize|GetMIME|AppendHTTPDate|ParseHTTPDate|AppendDuration|AppendQueryEscape|AppendPathSegmentsEscape|AppendQueryUnescape|AppendPathUnescape|AppendJSONString|ParseIPv4|ParseIPv6|CanonicalHeaderKey|IndexControl|CutByte|LastCutByte|SplitHostPort|SplitTrimSeq|IsIPv4|IsIPv6|ParseUint|ParseUint_DigitRuns|ParseInt|ParseInt_Signed|ParseInt_Rejected|ParseInt32|ParseInt16|ParseInt8|ParseUint32|ParseUint16|ParseUint8|AppendJSONString_Mixed|ToUpper|ToLower|ToLower_Unchanged)$'
Benchmark_EqualFoldBytes/fiber-4                                  100000000    11.50  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFoldBytes/default-4                                 29915740    37.88  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold/fiber-4                                       100000000    10.15  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold/default-4                                      26185491    47.36  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/3B/fiber-4                              504399279    2.380  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/3B/default-4                            368248152    3.440  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/4B/fiber-4                              553223530    2.140  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/4B/default-4                            263318520    4.606  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/5B/fiber-4                              554130968    2.165  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/5B/default-4                            408361442    2.922  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/7B/fiber-4                              551979690    2.173  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/7B/default-4                            351540172    3.406  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/8B/fiber-4                              612106386    1.952  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/8B/default-4                            314955553    3.829  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/10B/fiber-4                             432416655    2.771  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/10B/default-4                           258552475    4.668  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/16B/fiber-4                             442214912    2.695  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/16B/default-4                           167518098    7.133  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/other-length/fiber-4                   1000000000    1.092  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/other-length/default-4                  681292498    1.755  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/other-4B/fiber-4                        639245372    1.884  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/other-4B/default-4                      609991814    1.962  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/same-4B/fiber-4                         726458916    1.661  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/same-4B/default-4                       490288683    2.479  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/same-16B/fiber-4                        439123710    2.637  ns/op     0  B/op   0  allocs/op
Benchmark_EqualFold_Short/same-16B/default-4                      186382015    6.433  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-16B/fiber-4                          535552015    2.243  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-16B/fiber-except-tab-4               468498085    2.328  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-16B/default-4                        135930187    8.820  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-64B/fiber-4                          193891083    6.196  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-64B/fiber-except-tab-4               193728108    6.211  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/clean-64B/default-4                         27492823    42.16  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/ctl-at-end-64B/fiber-4                     163044225    7.208  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/ctl-at-end-64B/fiber-except-tab-4          163386868    7.381  ns/op     0  B/op   0  allocs/op
Benchmark_IndexControl/ctl-at-end-64B/default-4                    28796575    42.18  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSize/0-4                                           1000000000   0.2286  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSize/1-4                                            133460997    9.148  ns/op     2  B/op   1  allocs/op
Benchmark_ByteSize/500-4                                          129578386    9.233  ns/op     4  B/op   1  allocs/op
Benchmark_ByteSize/1024-4                                         126554829    9.321  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1126-4                                         100000000    10.12  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1048576-4                                      130147381    9.293  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1153024-4                                      100000000    10.38  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1073741824-4                                   127520042    9.571  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1180696576-4                                   100000000    10.03  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1099511627776-4                                128639262    9.726  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1209033293824-4                                100000000    10.29  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1125899906842624-4                             100000000    10.31  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1238050092875776-4                             100000000    10.47  ns/op     5  B/op   1  allocs/op
Benchmark_ByteSize/1152921504606846976-4                          125453707    9.427  ns/op     3  B/op   1  allocs/op
Benchmark_ByteSize/1267763295104794624-4                          100000000    10.30  ns/op     5  B/op   1  allocs/op
Benchmark_CutByte/fiber-4                                         378670116    3.178  ns/op     0  B/op   0  allocs/op
Benchmark_CutByte/default-4                                       295404222    4.099  ns/op     0  B/op   0  allocs/op
Benchmark_CutByte/fiber-bytes-4                                   367221274    3.270  ns/op     0  B/op   0  allocs/op
Benchmark_CutByte/default-bytes-4                                 296395160    4.104  ns/op     0  B/op   0  allocs/op
Benchmark_LastCutByte/fiber-4                                     612194518    1.960  ns/op     0  B/op   0  allocs/op
Benchmark_LastCutByte/default-4                                   542334315    2.303  ns/op     0  B/op   0  allocs/op
Benchmark_AppendDuration/micros/fiber-4                           194983250    6.154  ns/op     0  B/op   0  allocs/op
Benchmark_AppendDuration/micros/default-4                          75971028    15.20  ns/op     8  B/op   1  allocs/op
Benchmark_AppendDuration/micros/fmt-4                              20849865    57.88  ns/op    16  B/op   2  allocs/op
Benchmark_AppendDuration/millis-frac/fiber-4                      138245168    8.678  ns/op     0  B/op   0  allocs/op
Benchmark_AppendDuration/millis-frac/default-4                     60198470    19.00  ns/op    16  B/op   1  allocs/op
Benchmark_AppendDuration/millis-frac/fmt-4                         19301458    62.43  ns/op    24  B/op   2  allocs/op
Benchmark_AppendDuration/hours/fiber-4                            162136684    7.396  ns/op     0  B/op   0  allocs/op
Benchmark_AppendDuration/hours/default-4                           59526752    19.99  ns/op     8  B/op   1  allocs/op
Benchmark_AppendDuration/hours/fmt-4                               19307744    62.63  ns/op    16  B/op   2  allocs/op
Benchmark_FormatUint/small/fiber-4                               1000000000   0.4336  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint/small/strconv-4                              981425314    1.138  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint/hundreds/fiber-4                            1000000000   0.4245  ns/op     0  B/op   0  allocs/op
Benchmark_FormatUint/hundreds/strconv-4                           125054535    9.622  ns/op     3  B/op   1  allocs/op
Benchmark_FormatUint/medium/fiber-4                                77288348    15.48  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint/medium/strconv-4                              66874113    15.06  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint/large/fiber-4                                 69282576    17.08  ns/op    24  B/op   1  allocs/op
Benchmark_FormatUint/large/strconv-4                               55596614    21.67  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/small_pos/fiber-4                            1000000000   0.4430  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_pos/strconv-4                           950768614    1.295  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_neg/fiber-4                            1000000000   0.4349  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/small_neg/strconv-4                           123479173    9.730  ns/op     3  B/op   1  allocs/op
Benchmark_FormatInt/hundreds_pos/fiber-4                         1000000000   0.4345  ns/op     0  B/op   0  allocs/op
Benchmark_FormatInt/hundreds_pos/strconv-4                        120611919    9.931  ns/op     3  B/op   1  allocs/op
Benchmark_FormatInt/medium_pos/fiber-4                             78614023    15.12  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_pos/strconv-4                           80617312    15.02  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_neg/fiber-4                             76413248    15.40  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/medium_neg/strconv-4                           78010659    15.01  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt/large_pos/fiber-4                              69358263    17.32  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_pos/strconv-4                            54626775    22.04  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_neg/fiber-4                              68255844    17.68  ns/op    24  B/op   1  allocs/op
Benchmark_FormatInt/large_neg/strconv-4                            54068155    22.62  ns/op    24  B/op   1  allocs/op
Benchmark_FormatUint32/fiber-4                                     84621112    14.36  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint32/strconv-4                                   78291716    15.58  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt32/fiber-4                                      79779378    14.65  ns/op    16  B/op   1  allocs/op
Benchmark_FormatInt32/strconv-4                                    75837319    16.24  ns/op    16  B/op   1  allocs/op
Benchmark_FormatUint16/fiber-4                                    100000000    10.05  ns/op     5  B/op   1  allocs/op
Benchmark_FormatUint16/strconv-4                                   93090280    11.25  ns/op     5  B/op   1  allocs/op
Benchmark_FormatInt16/fiber-4                                     100000000    11.09  ns/op     8  B/op   1  allocs/op
Benchmark_FormatInt16/strconv-4                                    92879084    12.14  ns/op     8  B/op   1  allocs/op
Benchmark_AppendUint/fiber-4                                      167907091    7.141  ns/op     0  B/op   0  allocs/op
Benchmark_AppendUint/strconv-4                                    161861754    7.404  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/small_neg/fiber-4                             729558046    1.677  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/small_neg/strconv-4                           343900623    3.489  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/medium_neg/fiber-4                            160823434    7.462  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/medium_neg/strconv-4                          152661481    7.876  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/status/fiber-4                                642130152    1.791  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/status/strconv-4                              204775832    5.860  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/port/fiber-4                                  630311701    1.851  ns/op     0  B/op   0  allocs/op
Benchmark_AppendInt/port/strconv-4                                204650490    5.859  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/2B/fiber-4                                     611628219    1.953  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/2B/default-4                                   213938967    5.527  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/4B/fiber-4                                     741180076    1.626  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/4B/default-4                                    52159015    19.54  ns/op     8  B/op   1  allocs/op
Benchmark_HashFold/12B/fiber-4                                    441732540    2.726  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/12B/default-4                                   40709098    29.76  ns/op    16  B/op   1  allocs/op
Benchmark_HashFold/17B/fiber-4                                    269968179    4.445  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/17B/default-4                                   32976601    36.40  ns/op    24  B/op   1  allocs/op
Benchmark_HashFold/48B/fiber-4                                    194656316    6.159  ns/op     0  B/op   0  allocs/op
Benchmark_HashFold/48B/default-4                                   17374611    68.74  ns/op    48  B/op   1  allocs/op
Benchmark_CanonicalHeaderKey/canonical/fiber-4                    198308967    6.067  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical/default-4                   89444710    13.34  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/common-lower/fiber-4                  62003100    18.83  ns/op    16  B/op   1  allocs/op
Benchmark_CanonicalHeaderKey/common-lower/default-4                39553576    30.29  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/custom-lower/fiber-4                  46855926    25.14  ns/op    24  B/op   1  allocs/op
Benchmark_CanonicalHeaderKey/custom-lower/default-4                27669847    43.19  ns/op    24  B/op   1  allocs/op
Benchmark_CanonicalHeaderKey/canonical-short/fiber-4              356911352    3.356  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical-short/default-4            238950163    5.029  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical-long/fiber-4               100000000    11.44  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical-long/default-4              41221658    29.01  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical-underscore/fiber-4          91326229    13.23  ns/op     0  B/op   0  allocs/op
Benchmark_CanonicalHeaderKey/canonical-underscore/default-4        89598314    13.43  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/host-port/fiber-4                         224730646    5.383  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/host-port/default-4                       169053190    7.125  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/ipv6-port/fiber-4                         152277744    7.817  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/ipv6-port/default-4                       154673134    7.763  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/missing-port/fiber-4                      246750440    4.865  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/missing-port/default-4                     69487644    16.86  ns/op    32  B/op   1  allocs/op
Benchmark_SplitHostPort/long-host-port/fiber-4                    148407332    8.081  ns/op     0  B/op   0  allocs/op
Benchmark_SplitHostPort/long-host-port/default-4                  149519691    8.014  ns/op     0  B/op   0  allocs/op
Benchmark_GetMIME/fiber-4                                          69763965    17.17  ns/op     0  B/op   0  allocs/op
Benchmark_GetMIME/default-4                                        23006919    51.76  ns/op     0  B/op   0  allocs/op
Benchmark_AppendHTTPDate/fiber-4                                   76048850    15.77  ns/op     0  B/op   0  allocs/op
Benchmark_AppendHTTPDate/default-4                                 18862326    63.72  ns/op     0  B/op   0  allocs/op
Benchmark_ParseHTTPDate/fiber-4                                   123251954    9.729  ns/op     0  B/op   0  allocs/op
Benchmark_ParseHTTPDate/default-4                                  14756990    81.05  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv4/fiber-4                                       149943967    8.109  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv4/default-4                                      93437924    13.26  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv6/compressed/fiber-4                             61748659    19.41  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv6/compressed/default-4                           50386744    24.13  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv6/full/fiber-4                                   47375640    25.32  ns/op     0  B/op   0  allocs/op
Benchmark_ParseIPv6/full/default-4                                 34250422    36.21  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv4/fiber-4                                          149930629    7.941  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv4/default-4                                         60286602    19.91  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv6/fiber-4                                           55614354    22.53  ns/op     0  B/op   0  allocs/op
Benchmark_IsIPv6/default-4                                         30447349    40.84  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-2B/fiber-4                       487544942    2.467  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-2B/fiber-grow-4                  100000000    11.16  ns/op     8  B/op   1  allocs/op
Benchmark_AppendJSONString/clean-2B/default-4                      20620759    57.95  ns/op    24  B/op   2  allocs/op
Benchmark_AppendJSONString/clean-7B/fiber-4                       326056856    3.676  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-7B/fiber-grow-4                   73657725    15.99  ns/op    16  B/op   1  allocs/op
Benchmark_AppendJSONString/clean-7B/default-4                      20196693    59.37  ns/op    32  B/op   2  allocs/op
Benchmark_AppendJSONString/clean-12B/fiber-4                      194918110    6.161  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-12B/fiber-grow-4                  66140700    17.69  ns/op    16  B/op   1  allocs/op
Benchmark_AppendJSONString/clean-12B/default-4                     19582402    61.64  ns/op    32  B/op   2  allocs/op
Benchmark_AppendJSONString/clean-16B/fiber-4                      192912249    6.192  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-16B/fiber-grow-4                  63121160    18.42  ns/op    24  B/op   1  allocs/op
Benchmark_AppendJSONString/clean-16B/default-4                     19254127    62.70  ns/op    40  B/op   2  allocs/op
Benchmark_AppendJSONString/clean-64B/fiber-4                       81972672    14.64  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/clean-64B/fiber-grow-4                  34522264    35.74  ns/op    80  B/op   1  allocs/op
Benchmark_AppendJSONString/clean-64B/default-4                     11803050    98.20  ns/op    96  B/op   2  allocs/op
Benchmark_AppendJSONString/escaped-7B/fiber-4                     133784779    8.969  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/escaped-7B/fiber-grow-4                 56100254    21.03  ns/op    16  B/op   1  allocs/op
Benchmark_AppendJSONString/escaped-7B/default-4                    19127248    62.12  ns/op    32  B/op   2  allocs/op
Benchmark_AppendJSONString/escaped-64B/fiber-4                     21306177    56.19  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/escaped-64B/fiber-grow-4                16110644    74.69  ns/op    80  B/op   1  allocs/op
Benchmark_AppendJSONString/escaped-64B/default-4                    9789435    126.4  ns/op    96  B/op   2  allocs/op
Benchmark_AppendJSONString/unicode-6B/fiber-4                     176130813    6.822  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/unicode-6B/fiber-grow-4                 78966943    15.15  ns/op     8  B/op   1  allocs/op
Benchmark_AppendJSONString/unicode-6B/default-4                    19344385    63.43  ns/op    24  B/op   2  allocs/op
Benchmark_AppendJSONString/unicode-64B/fiber-4                     19111536    62.97  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString/unicode-64B/fiber-grow-4                14666047    80.57  ns/op    96  B/op   1  allocs/op
Benchmark_AppendJSONString/unicode-64B/default-4                    8596428    146.2  ns/op   112  B/op   2  allocs/op
Benchmark_AppendJSONString_Mixed/fiber-4                          164059768    7.321  ns/op     0  B/op   0  allocs/op
Benchmark_AppendJSONString_Mixed/default-4                         16343930    74.21  ns/op    34  B/op   2  allocs/op
Benchmark_HasPrefixFold/bearer-hit/fiber-4                        563273893    2.130  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/bearer-hit/default-4                      359889847    3.552  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/bearer-miss/fiber-4                       725005818    1.549  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/bearer-miss/default-4                     398035641    2.859  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/text-hit/fiber-4                          572261421    2.184  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/text-hit/default-4                        240330444    4.998  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/multipart-hit/fiber-4                     225185758    5.286  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/multipart-hit/default-4                    97813038    10.97  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/multipart-miss/fiber-4                    800376800    1.510  ns/op     0  B/op   0  allocs/op
Benchmark_HasPrefixFold/multipart-miss/default-4                  550257590    2.155  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/gzip-hit/fiber-4                          539493405    2.259  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/gzip-hit/default-4                        263416077    4.541  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/gzip-miss/fiber-4                         825598052    1.459  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/gzip-miss/default-4                       551562008    2.188  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/json-hit/fiber-4                          533241345    2.266  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/json-hit/default-4                        237376146    5.054  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/atomxml-hit/fiber-4                       387287972    3.054  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/atomxml-hit/default-4                     195430047    6.096  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/charset-miss/fiber-4                      792025636    1.518  ns/op     0  B/op   0  allocs/op
Benchmark_HasSuffixFold/charset-miss/default-4                    550014590    2.196  ns/op     0  B/op   0  allocs/op
Benchmark_SplitTrimSeq/accept-encoding/fiber-4                    100000000    10.93  ns/op     0  B/op   0  allocs/op
Benchmark_SplitTrimSeq/accept-encoding/default-4                  100000000    12.05  ns/op     0  B/op   0  allocs/op
Benchmark_SplitTrimSeq/accept/fiber-4                              42289586    27.97  ns/op     0  B/op   0  allocs/op
Benchmark_SplitTrimSeq/accept/default-4                            42454503    28.27  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryEscape/clean-64B/fiber-4                      81432594    14.72  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryEscape/clean-64B/fiber-grow-4                 36148125    33.84  ns/op    64  B/op   1  allocs/op
Benchmark_AppendQueryEscape/clean-64B/default-4                    78635824    15.60  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryEscape/mixed-64B/fiber-4                      20437754    58.89  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryEscape/mixed-64B/fiber-grow-4                 11793355    97.42  ns/op    96  B/op   1  allocs/op
Benchmark_AppendQueryEscape/mixed-64B/default-4                    13005004    92.29  ns/op   192  B/op   2  allocs/op
Benchmark_AppendQueryEscape/words-64B/fiber-4                      27404911    43.43  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryEscape/words-64B/fiber-grow-4                 17439121    68.87  ns/op    64  B/op   1  allocs/op
Benchmark_AppendQueryEscape/words-64B/default-4                    23537982    50.91  ns/op    64  B/op   1  allocs/op
Benchmark_AppendPathSegmentsEscape/1-segment/fiber-4              175823223    6.804  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/1-segment/split-loop-4          95644065    12.54  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/3-segments/fiber-4             158413801    7.524  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/3-segments/split-loop-4         52552544    23.00  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/6-segments/fiber-4             157259882    7.624  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/6-segments/split-loop-4         33473480    35.93  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/escaping/fiber-4                65740614    18.08  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathSegmentsEscape/escaping/split-loop-4           35968183    33.71  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/plain-64B/fiber-4                   175490161    6.991  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/plain-64B/fiber-grow-4               50444383    27.35  ns/op    64  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/plain-64B/default-4                  25638055    47.29  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/escaped-64B/fiber-4                  21979556    54.83  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/escaped-64B/fiber-grow-4             13772655    78.30  ns/op    48  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/escaped-64B/default-4                11377462    105.1  ns/op    48  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/utf8-62B/fiber-4                     27377839    43.38  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/utf8-62B/fiber-grow-4                18554820    64.48  ns/op    48  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/utf8-62B/default-4                   15285100    77.81  ns/op    48  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/words-64B/fiber-4                    17185525    69.57  ns/op     0  B/op   0  allocs/op
Benchmark_AppendQueryUnescape/words-64B/fiber-grow-4               12964858    92.78  ns/op    64  B/op   1  allocs/op
Benchmark_AppendQueryUnescape/words-64B/default-4                   9871710    121.8  ns/op    64  B/op   1  allocs/op
Benchmark_AppendPathUnescape/plain-25B/fiber-4                    234319374    5.115  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathUnescape/plain-25B/default-4                   72071664    16.57  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathUnescape/escaped-31B/fiber-4                   67918944    17.59  ns/op     0  B/op   0  allocs/op
Benchmark_AppendPathUnescape/escaped-31B/default-4                 24224860    48.68  ns/op    24  B/op   1  allocs/op
Benchmark_ParseUint/fiber-4                                       435044092    2.754  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint/fiber_bytes-4                                 416113161    2.881  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint/default-4                                     120269314    9.700  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/1digit-4                            691110105    1.720  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/4digit-4                            416968428    2.827  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/6digit-4                            465687811    2.593  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/8digit-4                            513034827    2.344  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/12digit-4                           297786486    4.036  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint_DigitRuns/19digit-4                           228515065    5.247  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/fiber-4                                        406021910    2.950  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/fiber_bytes-4                                  385698476    3.126  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt/default-4                                      100000000    10.70  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/1digit/fiber-4                          521581034    2.330  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/1digit/default-4                        235460314    5.114  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/4digit/fiber-4                          366961588    3.265  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/4digit/default-4                        157262575    7.645  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/9digit/fiber-4                          246058186    4.870  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/9digit/default-4                        100000000    11.20  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/13digit/fiber-4                         250436427    4.799  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Signed/13digit/default-4                        84858943    13.97  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt_Rejected/empty/fiber-4                          66423478    17.60  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/empty/default-4                        58040912    21.50  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/letters/fiber-4                        70029506    22.51  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/letters/default-4                      31654773    36.90  ns/op    51  B/op   2  allocs/op
Benchmark_ParseInt_Rejected/digit-letter/fiber-4                   50533086    23.61  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/digit-letter/default-4                 29531974    40.30  ns/op    52  B/op   2  allocs/op
Benchmark_ParseInt_Rejected/decimal/fiber-4                        49577688    24.66  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/decimal/default-4                      31361666    39.06  ns/op    51  B/op   2  allocs/op
Benchmark_ParseInt_Rejected/sign-letters/fiber-4                   49002238    25.30  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/sign-letters/default-4                 31329456    38.99  ns/op    52  B/op   2  allocs/op
Benchmark_ParseInt_Rejected/range/fiber-4                          40707404    29.10  ns/op    48  B/op   1  allocs/op
Benchmark_ParseInt_Rejected/range/default-4                        20830078    57.20  ns/op    72  B/op   2  allocs/op
Benchmark_ParseInt32/fiber-4                                      406434462    2.930  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt32/fiber_bytes-4                                390405516    3.071  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt32/default-4                                    100000000    11.14  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/fiber-4                                      431058730    2.783  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/fiber_bytes-4                                415222126    2.890  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt16/default-4                                    144602074    8.334  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/fiber-4                                       438507063    2.776  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/fiber_bytes-4                                 502470855    2.578  ns/op     0  B/op   0  allocs/op
Benchmark_ParseInt8/default-4                                     182205512    6.635  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/fiber-4                                     429351799    2.800  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/fiber_bytes-4                               412056102    2.931  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint32/default-4                                   100000000    10.03  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/fiber-4                                     453077994    2.633  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/fiber_bytes-4                               430595367    2.800  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint16/default-4                                   169294245    6.892  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/fiber-4                                      518343084    2.313  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/fiber_bytes-4                                498505411    2.264  ns/op     0  B/op   0  allocs/op
Benchmark_ParseUint8/default-4                                    194387546    6.312  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/empty/fiber-4                                   925193274    1.283  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/empty/fiber/unsafe-4                            809444800    1.379  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/empty/default-4                                 902084982    1.475  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get/fiber-4                                174769713    7.068  ns/op     3  B/op   1  allocs/op
Benchmark_ToUpper/http-get/fiber/unsafe-4                         401547654    2.892  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get/default-4                               81739375    14.24  ns/op     8  B/op   1  allocs/op
Benchmark_ToUpper/http-get-upper/fiber-4                          743740549    1.622  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get-upper/fiber/unsafe-4                   414163286    3.025  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/http-get-upper/default-4                        417655436    2.929  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/header-content-type-mixed/fiber-4                52953897    22.19  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpper/header-content-type-mixed/fiber/unsafe-4        131269321    9.129  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/header-content-type-mixed/default-4              18427132    66.50  ns/op    48  B/op   1  allocs/op
Benchmark_ToUpper/large-lower/fiber-4                              42488814    27.36  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-lower/fiber/unsafe-4                      128319412    9.345  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-lower/default-4                            11910369    98.78  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-upper/fiber-4                             223474567    5.363  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-upper/fiber/unsafe-4                      128468251    9.320  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-upper/default-4                            29750172    40.13  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-mixed/fiber-4                              43377013    27.01  ns/op    64  B/op   1  allocs/op
Benchmark_ToUpper/large-mixed/fiber/unsafe-4                      128142428    9.326  ns/op     0  B/op   0  allocs/op
Benchmark_ToUpper/large-mixed/default-4                             9086331    133.8  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/empty/fiber-4                                  1000000000    1.309  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/empty/fiber/unsafe-4                            937442076    1.287  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/empty/default-4                                 740319064    1.621  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/fiber-4                                735701953    1.636  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/fiber/unsafe-4                         431342164    2.927  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get/default-4                              465530377    2.436  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get-upper/fiber-4                          167997105    7.028  ns/op     3  B/op   1  allocs/op
Benchmark_ToLower/http-get-upper/fiber/unsafe-4                   454994864    2.626  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/http-get-upper/default-4                         77124836    14.41  ns/op     8  B/op   1  allocs/op
Benchmark_ToLower/header-content-type-mixed/fiber-4                58671098    20.03  ns/op    48  B/op   1  allocs/op
Benchmark_ToLower/header-content-type-mixed/fiber/unsafe-4        133666311    8.873  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/header-content-type-mixed/default-4              24268660    52.22  ns/op    48  B/op   1  allocs/op
Benchmark_ToLower/large-lower/fiber-4                             222710824    5.415  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-lower/fiber/unsafe-4                      131995626    9.092  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-lower/default-4                            48451848    24.45  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-upper/fiber-4                              39805887    26.55  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-upper/fiber/unsafe-4                      132362310    9.033  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-upper/default-4                            11955555    97.72  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-mixed/fiber-4                              57595311    20.62  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower/large-mixed/fiber/unsafe-4                      132402537    9.082  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower/large-mixed/default-4                             9143246    129.0  ns/op    64  B/op   1  allocs/op
Benchmark_ToLower_Unchanged/1B/fiber-4                            749267931    1.376  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/1B/default-4                          615965514    1.954  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/3B/fiber-4                            783751693    1.543  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/3B/default-4                          453798219    2.814  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/7B/fiber-4                            743642289    1.617  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/7B/default-4                          258660331    4.594  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/10B/fiber-4                           626874382    1.879  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/10B/default-4                         194951332    5.983  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/17B/fiber-4                           428584579    2.790  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/17B/default-4                         129384264    8.889  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/31B/fiber-4                           408724964    2.939  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/31B/default-4                          72293346    15.44  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/40B/fiber-4                           304104196    3.949  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/40B/default-4                          62950578    19.29  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/50B/fiber-4                           246676820    4.860  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/50B/default-4                          52717862    23.38  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/68B/fiber-4                           177359515    6.828  ns/op     0  B/op   0  allocs/op
Benchmark_ToLower_Unchanged/68B/default-4                          36428714    34.55  ns/op     0  B/op   0  allocs/op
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
(32) bytes or more (`MemchrPair`: 32 bytes past its offset). `ByteSet` does
from 8 bytes on, with one vector per iteration. On arm64, `Memchr2`,
`Memchr3`, `MemchrPair`, and `ByteSet` dispatch to NEON assembly from the
same lengths on, and `Accelerated` still reports the AVX2 tier only.
Everything else falls back to portable loops, most of them built on the
`swar` primitives, so it builds and behaves identically on every platform.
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
scalar loops, since a `[256]bool` is not in the form a kernel looks bytes
up in. `ByteSet`, below, brings a set of bytes into that form once. There
is deliberately no single-needle `Memchr`: `bytes.IndexByte` is already
vector-accelerated by the Go runtime. `Memmem`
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
runs; shorter inputs keep the existing SWAR paths). `IndexNonQuotable`
dispatches to the kernel of `ByteSet` from the same length on, on arm64 as
well. `IndexAny2` and `IndexAny3` dispatch from 128 bytes there: the NEON
kernels are faster from 32 bytes on when nothing matches, but a match near
the start costs them about 2 ns more than the word loop. A walk over the
elements of a header list of 128 bytes or more pays that for each element.
`IsASCII` keeps its word loop there.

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
`simd.MinLen` never reach these kernels at all. Inputs of 32-127 bytes do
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
allocating conversions, where the allocation dominates.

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

### Sets of bytes

`simd.ByteSet` scans for any set of byte values, such as the characters that
a grammar allows in a token: `Index` finds the first byte in the set and
`IndexNot` the first one outside it. `utils.IndexIn` and `utils.IndexNotIn`
do the same for strings.

```go
// The characters of a token (RFC 9110 Section 5.6.2).
var tokenChars = simd.NewByteSet(func(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
		strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0
})

isToken := name != "" && utils.IndexNotIn(name, tokenChars) < 0
```

The low four bits of a byte select an entry in a table and the high four a
bit in it, which takes three shuffles a vector, whatever the set. Inputs
under 8 bytes, and CPUs without a kernel, take a byte at a time. Against
`MemchrNotInTable`, medians of 18 runs of `Benchmark_ByteSet` over six link
layouts on an Intel Xeon @ 2.10GHz, with nothing to find:

| Input | `MemchrNotInTable` | `ByteSet.IndexNot` |
|---|---|---|
| 1 to 7 B | 9.1 ns | 11.2 ns |
| 8 to 15 B | 14.6 ns | 5.8 ns |
| 16 to 31 B | 23.5 ns | 5.8 ns |
| 64 B | 38.4 ns | 6.9 ns |
| 512 B | 179 ns | 22.2 ns |
| 4 KiB | 1299 ns | 146 ns |

The lengths of the first three change from one input to the next, so a byte
loop also pays for a mispredicted end. A scan that ends within the first few
bytes is where the byte loop wins.

### CRC-32 of any polynomial

`hash/crc32` is fast for the IEEE and Castagnoli polynomials and takes any
other one a byte at a time. `simd.CRC32` returns the same values for every
polynomial and, from 64 bytes on, folds the input with carry-less
multiplication: `PCLMULQDQ` on amd64, `PMULL` on arm64. Shorter inputs and
CPUs without the instruction take slicing-by-8, one table lookup a byte.

```go
var checksums = simd.NewCRC32(0xD5828281) // holds 8 KiB of tables: make it once

sum := checksums.Checksum(body)
```

Medians of ten runs on an Intel Xeon @ 2.10GHz:

| Input | `hash/crc32` | slicing-by-8 | `simd.CRC32` |
|---|---|---|---|
| 8 B | 7.9 ns | 4.0 ns | 5.2 ns |
| 64 B | 124 ns | 21.6 ns | 11.5 ns |
| 512 B | 1251 ns | 269 ns | 23.3 ns |
| 4 KiB | 10241 ns | 2303 ns | 167 ns |

`go test ./simd -run='^$' -bench='^Benchmark_CRC32$' -count=10` reproduces
them.

### Copy, lower case and positions in one pass

`simd.CopyLowerMask` copies its input, writes it a second time with the ASCII
letters in lower case, and returns where a byte occurs in the first 64 as a
bitmap. A router gets from one pass over a request path the path it keeps, the
form it matches, and the slashes both are cut at.

```go
path, lower := make([]byte, len(target)), make([]byte, len(target))
slashes := simd.CopyLowerMask(path, lower, target, '/')

for ; slashes != 0; slashes &= slashes - 1 {
	start := bits.TrailingZeros64(slashes) + 1 // of a segment
	// ...
}
```

The kernels keep to SSE2 and NEON, which every amd64 and arm64 CPU has, so
they are not gated on `simd.Accelerated`, and they take inputs of any length.
From 4 to 64 bytes there is no loop, only overlapping loads. On amd64, medians of
12 runs of `Benchmark_CopyLowerMask` over three link layouts on an Intel Xeon @
2.10GHz; on arm64, a single run of the benchmark job:

| Input | amd64, word loop | `simd.CopyLowerMask` | arm64, word loop | `simd.CopyLowerMask` |
|---|---|---|---|---|
| 1 to 7 B | 14.7 ns | 8.0 ns | 14.2 ns | 8.6 ns |
| 8 to 15 B | 8.7 ns | 5.8 ns | 9.5 ns | 8.8 ns |
| 16 to 31 B | 16.3 ns | 6.0 ns | 16.3 ns | 8.9 ns |
| 32 to 64 B | 25.8 ns | 7.6 ns | 26.0 ns | 12.3 ns |
| 512 B | 175 ns | 24.5 ns | 186 ns | 40.1 ns |

### Benchmarks

Because the AVX2 kernels only engage on amd64, their benchmark numbers are
recorded separately from the arm64 catalog above:

Environment:
goos: linux
goarch: amd64
pkg: github.com/gofiber/utils/v2/simd
cpu: Intel(R) Xeon(R) Processor @ 2.10GHz

```text
// go test ./simd/ -benchmem -run=^$ -bench=Benchmark_ -count=1
Benchmark_Memchr2/8B/simd-4                                       235090512    5.348  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/8B/scalar-4                                     375918792    3.156  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/8B/default-4                                     35162572    28.71  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/32B/simd-4                                      301847659    3.971  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/32B/scalar-4                                    167911951    7.092  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/32B/default-4                                    46618014    25.72  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/64B/simd-4                                      274461100    4.445  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/64B/scalar-4                                    100000000    12.69  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/64B/default-4                                    30377964    42.85  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/512B/simd-4                                     121583472    9.987  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/512B/scalar-4                                    15688388    81.16  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/512B/default-4                                    6701437    180.8  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/4096B/simd-4                                     19418085    63.79  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/4096B/scalar-4                                    2268274    526.0  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr2/4096B/default-4                                    915014     1302  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/8B/simd-4                                       216885416    5.588  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/8B/scalar-4                                     290562381    4.096  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/8B/default-4                                     41765649    29.03  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/32B/simd-4                                      272486895    4.380  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/32B/scalar-4                                    149433213    7.899  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/32B/default-4                                    43598443    27.04  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/64B/simd-4                                      238924370    5.047  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/64B/scalar-4                                     87265123    13.36  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/64B/default-4                                    28873980    42.58  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/512B/simd-4                                      89759858    13.22  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/512B/scalar-4                                    11927365    101.6  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/512B/default-4                                    6669838    181.0  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/4096B/simd-4                                     13343889    90.53  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/4096B/scalar-4                                    1643894    724.8  ns/op     0  B/op   0  allocs/op
Benchmark_Memchr3/4096B/default-4                                    915670     1321  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/8B/simd-4                                    157443685    7.672  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/8B/swar-4                                    267457995    5.530  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/8B/scalar-4                                  170547230    7.052  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/32B/simd-4                                   131171173    10.26  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/32B/swar-4                                   142458112    7.449  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/32B/scalar-4                                  53723138    22.85  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/64B/simd-4                                   203165258    5.876  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/64B/swar-4                                    99804624    12.17  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/64B/scalar-4                                  27424692    43.75  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/512B/simd-4                                   84995851    13.99  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/512B/swar-4                                   14526560    80.69  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/512B/scalar-4                                  3447703    350.1  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/4096B/simd-4                                  15467804    77.77  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/4096B/swar-4                                   1972975    609.2  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrPair/4096B/scalar-4                                  447801     2685  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/8B/simd-4                                   215323677    5.711  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/8B/scalar-4                                 419137502    2.571  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/32B/simd-4                                  317237684    4.045  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/32B/scalar-4                                200638900    5.899  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/64B/simd-4                                  293172882    4.129  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/64B/scalar-4                                135288340    9.162  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/512B/simd-4                                 141413923    8.511  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/512B/scalar-4                                18690861    64.49  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/4096B/simd-4                                 24031008    50.09  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrDigit/4096B/scalar-4                                2738710    437.9  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/8B/simd-4                                    212358567    5.587  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/8B/scalar-4                                  319631480    3.841  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/32B/simd-4                                   272171586    4.438  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/32B/scalar-4                                 129895140    9.560  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/64B/simd-4                                   239955206    5.030  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/64B/scalar-4                                  71609624    17.37  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/512B/simd-4                                   87634392    13.30  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/512B/scalar-4                                  9278802    128.7  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/4096B/simd-4                                  13359123    89.28  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrWord/4096B/scalar-4                                 1212919     1069  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/8B/simd-4                                 186701840    6.170  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/8B/scalar-4                               315998030    4.202  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/32B/simd-4                                253278840    4.481  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/32B/scalar-4                              141041427    8.613  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/64B/simd-4                                249861964    4.800  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/64B/scalar-4                               78097111    15.33  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/512B/simd-4                                92992387    12.73  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/512B/scalar-4                               9551590    126.4  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/4096B/simd-4                               13617282    88.36  ns/op     0  B/op   0  allocs/op
Benchmark_MemchrNotWord/4096B/scalar-4                              1298208    951.6  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/8B/simd-4                                        155910144    7.603  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/8B/default-4                                     186822115    6.423  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/32B/simd-4                                       115758283    10.37  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/32B/default-4                                    127999606    9.579  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/64B/simd-4                                        90870264    13.31  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/64B/default-4                                     99954079    12.07  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/96B/simd-4                                        74839972    16.10  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/96B/default-4                                     36188745    33.24  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/128B/simd-4                                       71319782    16.61  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/128B/default-4                                    21774367    57.29  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/192B/simd-4                                       77462238    15.66  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/192B/default-4                                    13564821    85.27  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/512B/simd-4                                       50233492    21.66  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/512B/default-4                                     5595124    213.5  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/4096B/simd-4                                      13242771    90.05  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem/4096B/default-4                                     784119     1570  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/8B/paired-4                            122670117    9.857  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/8B/paired-stdlib-4                     161225602    6.372  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/32B/paired-4                           100000000    11.77  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/32B/paired-stdlib-4                    136305006    8.791  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/32B/single-4                           110875009    10.74  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/32B/single-stdlib-4                     82015122    14.66  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/64B/paired-4                           137256784    8.761  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/64B/paired-stdlib-4                     99491886    11.86  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/64B/single-4                            54182470    24.03  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/64B/single-stdlib-4                     29796631    39.75  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/96B/paired-4                           124374703    9.619  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/96B/paired-stdlib-4                     31690257    32.40  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/96B/single-4                            36904608    31.97  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/96B/single-stdlib-4                     51780114    23.25  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/128B/paired-4                          100000000    10.16  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/128B/paired-stdlib-4                    22278648    56.47  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/128B/single-4                           27373890    44.85  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/128B/single-stdlib-4                    36733276    31.78  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/192B/paired-4                          111067191    10.72  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/192B/paired-stdlib-4                    13574790    89.78  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/192B/single-4                           16917154    72.29  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/192B/single-stdlib-4                    14940970    79.18  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/512B/paired-4                           68318967    17.09  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/512B/paired-stdlib-4                     5599396    214.4  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/512B/single-4                            5599054    211.9  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/512B/single-stdlib-4                     6005430    199.6  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/4096B/paired-4                          14625760    82.99  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/4096B/paired-stdlib-4                     776854     1514  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/4096B/single-4                            703300     1617  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Prefilter/4096B/single-stdlib-4                     734648     1517  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Adversarial/simd-4                                     729  1648387  ns/op     0  B/op   0  allocs/op
Benchmark_Memmem_Adversarial/default-4                                  736  1634578  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/8B/simd-4                                       544944664    2.209  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/8B/swar-4                                       855450054    1.376  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/32B/simd-4                                      376697284    3.146  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/32B/swar-4                                      542912217    2.218  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/64B/simd-4                                      348589098    3.430  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/64B/swar-4                                      424109620    2.860  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/512B/simd-4                                     232855012    5.179  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/512B/swar-4                                      82549423    14.38  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/4096B/simd-4                                     42453504    28.17  ns/op     0  B/op   0  allocs/op
Benchmark_IsASCII/4096B/swar-4                                     15510576    75.45  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/8B/simd-4                                 410618828    3.099  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/8B/swar-4                                 524935300    2.453  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/32B/simd-4                                366024775    3.590  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/32B/swar-4                                432387414    2.768  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/64B/simd-4                                345145298    3.543  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/64B/swar-4                                187103794    6.378  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/512B/simd-4                               179820586    6.662  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/512B/swar-4                                37086333    31.89  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/4096B/simd-4                               38011008    34.64  ns/op     0  B/op   0  allocs/op
Benchmark_FirstNonASCII/4096B/swar-4                                8064098    159.7  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/8B/simd-4                                 230611392    5.204  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/8B/swar-4                                 412821224    2.878  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/32B/simd-4                                354016407    3.274  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/32B/swar-4                                229978534    5.093  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/64B/simd-4                                323846845    3.706  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/64B/swar-4                                164137548    7.347  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/512B/simd-4                               155247860    7.675  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/512B/swar-4                                30345871    39.27  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/4096B/simd-4                               28477579    42.79  ns/op     0  B/op   0  allocs/op
Benchmark_CountNonASCII/4096B/swar-4                                4817210    245.4  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/8B/simd-4                                         100000000    10.23  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/8B/scalar-4                                       298583680    4.560  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/8B/default-4                                      138529036    8.060  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/32B/simd-4                                        100000000    10.91  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/32B/scalar-4                                      122136960    9.869  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/32B/default-4                                      25227138    46.78  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/64B/simd-4                                        100000000    11.47  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/64B/scalar-4                                       55436438    21.61  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/64B/default-4                                       9653184    127.4  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/512B/simd-4                                        47460878    25.66  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/512B/scalar-4                                       4102714    268.2  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/512B/default-4                                       864990     1249  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/4096B/simd-4                                        7128847    166.3  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/4096B/scalar-4                                       511144     2300  ns/op     0  B/op   0  allocs/op
Benchmark_CRC32/4096B/default-4                                      116344    10224  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/1to7B/simd-4                                    100000000    10.17  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/1to7B/scalar-4                                  143508030    8.505  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/8to15B/simd-4                                   205015575    6.148  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/8to15B/scalar-4                                  75628200    14.92  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/16to31B/simd-4                                  171771612    5.927  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/16to31B/scalar-4                                 49593920    23.28  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/64B/simd-4                                      172479990    9.101  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/64B/scalar-4                                     29362060    40.62  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/512B/simd-4                                      54137395    22.33  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/512B/scalar-4                                     6417440    182.1  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/4096B/simd-4                                      8123701    147.8  ns/op     0  B/op   0  allocs/op
Benchmark_ByteSet/4096B/scalar-4                                     910060     1307  ns/op     0  B/op   0  allocs/op
Benchmark_CopyLowerMask/1to7B/simd-4                              162021237    7.743  ns/op     0  B/op   0  allocs/op
Benchmark_CopyLowerMask/1to7B/scalar-4                             76625186    14.86  ns/op     0  B/op   0  allocs/op
Benchmark_CopyLowerMask/8to15B/simd-4                             204770994    5.871  ns/op     0  B/op   0  allocs/op
Benchmark_CopyLowerMask/8to15B/scalar-4                           136784533    8.793  ns/op     0  B/op   0  allocs/op
Benchmark_CopyLowerMask/16to31B/simd-4                            197296598    6.100  ns/op     0  B/op   0  allocs/op
Benchmark_CopyLowerMask/16to31B/scalar-4                           69099116    16.35  ns/op     0  B/op   0  allocs/op
Benchmark_CopyLowerMask/32to64B/simd-4                            157751919    7.644  ns/op     0  B/op   0  allocs/op
Benchmark_CopyLowerMask/32to64B/scalar-4                           44778812    26.75  ns/op     0  B/op   0  allocs/op
Benchmark_CopyLowerMask/512B/simd-4                                45712048    25.39  ns/op     0  B/op   0  allocs/op
Benchmark_CopyLowerMask/512B/scalar-4                               6315241    176.9  ns/op     0  B/op   0  allocs/op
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
<tr><td valign="top"><strong>🪴 Fiber Friend</strong></td><td><a href="https://www.kamaslau.com/works?utm_source=github&amp;utm_medium=profile&amp;utm_campaign=always-on" title="@kamaslau"><img src="https://github.com/kamaslau.png" width="32" alt="@kamaslau" /></a></td></tr>
</table>

### 🎁 One-time Sponsors

<table>
<tr><td valign="top"><strong>🪴 Fiber Friend</strong></td><td><a href="https://github.com/Gl1tchedPixzl" title="@Gl1tchedPixzl"><img src="https://github.com/Gl1tchedPixzl.png" width="26" alt="@Gl1tchedPixzl" /></a></td></tr>
</table>
<!-- sponsors -->
<!-- skip-docs -->
