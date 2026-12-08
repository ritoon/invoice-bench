# Analysis of the cross-language campaign of 2026-12-07

Measured from 2026-12-07 to 2026-12-08 on the libraries of the nine languages (Go, TypeScript, Python, Rust, Java, C#, C, C++ and PHP), each at the version of 2026-12-06 (commit `2437608`). For the first time, this campaign measures the 25 modules of `go/libs` in every pass, CPU time and memory included, among them the nine Go modules added on 2026-12-07: audren, gobl.cii, gobl.peppol, gobl.xinvoice, jxsl13, xinv, surfeur, and the seehuhn and pdfkit floors. The protocol is unchanged ([`PROTOCOL.md`](../../PROTOCOL.md)).

The rankings of this run are in the [README](../../README.md#results-of-2026-12-07) and the full tables in [`tables.md`](tables.md). This page says what changed since the run of 2026-12-06 ([analysis](../2026-12-06/ANALYSIS.md), [tables](../2026-12-06/tables.md)) and why. The Go campaign of the same evening is analysed in [`go/results/2026-12-07/ANALYSIS.md`](../../go/results/2026-12-07/ANALYSIS.md).

## Key points

- **No library changed version.** What is new is the scope: the nine Go modules added on 2026-12-07, and the 25 Go modules in every pass of this campaign (on 2026-12-06, it measured one Go module). Since the other libraries kept the same versions, the run also measures how much the figures vary from one run to the next.
- **Part of the run was measured again.** Bursts of load from other processes disturbed the Go, TypeScript and PHP timings and the CPU time and memory pass. These outputs were set aside and measured again into this folder ([Method](#method)).
- **Between the two runs, the median of each language moved by +0.5% (Python) to +4.8% (PHP).** The fastest library of each of the 16 timing columns is the same as on 2026-12-06, and so is the fastest floor ([details](#variation-between-two-runs-at-the-same-versions)).
- **The new Go modules enter one top three**: audren is second on writing (4.5 µs), from a hand-built BASIC model, not comparable with the writes that start from a parsed invoice. jxsl13 extracts the XML of the 149 KB PDF in 73.1 µs (4th of 50 libraries) and scores 77 for Germany. The GOBL libraries reject almost every valid case on GOBL's own rules ([details](#the-nine-new-go-modules)).
- **The Go modules use 129% of a core median, up to 319%** (the pdfkit floor), and peak at 9.9 to 88 MiB, 25 MiB median. Limited to one core, they use 10% less CPU time and take 16.5% longer, median over 181 series ([details](#cpu-time-and-memory-of-the-go-modules)). Some Go benchmarks report no CPU time (speedata, three extractions and one embedding of pdfcpu, the `encoding/xml` floor).
- **One confidence score changed: gobl.de's, from 24 to 11**, at the same version. Its adapter now reports one entry per GOBL fault, like the adapters of the other libraries. Four rows are new: jxsl13 77, gobl.cii 7, gobl.xinvoice 4, gobl.peppol 0.
- **Allocations and accuracy did not change** for the libraries that were already measured ([details](#allocations-and-accuracy)).

## Method

The input files, the operations, the timing and the allocation counters are those of [`PROTOCOL.md`](../../PROTOCOL.md): the same bytes of the ZUGFeRD corpus (commit `84f8d8f`), the same two host PDFs, the same benchmark names as the Go campaign.

| | |
|---|---|
| Machine | Apple M4 Pro, 14 cores, 24 GB of memory |
| System | macOS 26.6 (Darwin 25.6.0) |
| Power | on mains power, high performance mode (`powermode 2`); Docker and Chrome closed |
| Go | 1.27.4 for every module |
| TypeScript | Node 22.15.0 |
| Python | CPython 3.13.18 |
| Rust | rustc 1.93.1 |
| Java | OpenJDK 27.0.1.1, Maven 3.10.2 |
| C# | .NET 11.0.0 (SDK 11.0.100) |
| C and C++ | Apple clang 21 (2100.4.1.1); mupdf 1.28.7, poppler 26.12.0, qpdf 12.4.2 (as on 2026-12-06) |
| PHP | 8.6.0 without OPcache or JIT, Composer 2.11.3 |
| Reported value | median of the 3 series |

Full versions in [`env.txt`](env.txt). The passes, in local time (UTC+1):

| Pass | Time | Load average | Kept |
|---|---|---|---|
| Go campaign: surveys, cases, timings ([analysis](../../go/results/2026-12-07/ANALYSIS.md)) | 19:49 to 20:02 | 1.4 to 4.2 | yes |
| Accuracy surveys, nine languages | 20:02 to 20:12 | 2.9 median, 5.0 max | yes |
| Conformance cases, nine languages | 20:12 to 20:37 (Go until 20:13, TypeScript until 20:31) | 4.6 median, 9.5 max | yes |
| Timings: Go, TypeScript | 20:37 to 21:06 | up to 28 from 20:46 to 20:54 | no |
| Timings: Python, Rust, Java, C#, C, C++ | 21:06 to 21:55 | 2.9 median, 9.0 at 21:09 | yes |
| Timings: PHP | 21:55 to 22:13 | 1.6 to 6.4 | no |
| Allocations: TypeScript, Python, Rust | 22:13 to 22:18 | 2.3 to 3.5 | yes |
| CPU time and memory, nine languages | 22:18 to 23:21 | up to 19 from 22:40 to 22:57 | no |
| Timings again: Go, TypeScript, PHP | 23:25 to 00:11 | Go 2.5 to 4.3, TypeScript 3.8 median, PHP 4.3 median, 10 to 12.5 from 23:59 to 00:02 | yes |
| CPU time and memory again, nine languages | 00:11 to 01:12 | 2.8 median, 1.1 to 7.1 | yes |

The load was read every minute during the campaign, and every 30 seconds during the second measurement, with the three busiest processes whenever it went above 5. Compared with 2026-12-06 at the same versions, the disturbed outputs had:

- five Go modules up to 2.7 times slower (ZeRechnung 1.5 times on average);
- five TypeScript libraries up to 4.8 times slower;
- in PHP, easybill/e-invoicing 20% slower on average (up to 1.7 times);
- in the CPU time and memory pass, the Java libraries up to 8 times slower and the Rust ones up to 1.5 times on average.

They were set aside (not committed), and these passes were measured again into the same folder. From 23:59 to 00:02, during the PHP timings, macOS ran its media analysis (`mediaanalysisd`, up to 3.4 cores). The power source read "Battery Power" once, at 23:58:11, out of 214 readings of the second measurement. The timings of Python, Rust, Java, C#, C and C++ are those of the first pass.

In each language, the median wall-clock time of the kept CPU time and memory pass is within 6% of that of the kept timing pass (ratios from 0.942 for PHP to 1.030 for Python; 3% on 2026-12-06).

## Variation between two runs at the same versions

Change of the medians against 2026-12-06, per language, over every benchmark measured on both dates. For Go, the 16 modules of the Go campaign of 2026-12-06 are compared with the same modules in this campaign.

| Language | Figures compared | Median | 10% of the figures below | 10% above |
|---|---|---|---|---|
| Go | 151 | +2.1% | −2.6% | +6.3% |
| TypeScript | 119 | +2.5% | −3.2% | +11.5% |
| Python | 69 | +0.5% | −1.5% | +8.5% |
| Rust | 76 | +3.4% | −1.2% | +6.1% |
| Java | 65 | +2.6% | −5.1% | +12.6% |
| C# | 110 | +0.6% | −2.4% | +6.3% |
| C | 18 | +1.2% | −0.6% | +3.0% |
| C++ | 40 | +2.4% | −0.8% | +5.6% |
| PHP | 146 | +4.8% | +0.2% | +16.0% |

Averaged over its benchmarks, every library is within 15% of 2026-12-06, except mahdiabderraouf/facturx-php (+21%) and two TypeScript writers measured on one benchmark (node-zugferd +40%, @e-invoice-eu/core +21%). The figures that moved by more than 25%:

- **The two PHP libraries that run `pdfdetach`** vary the most from one pass to the next, without any version change (poppler 26.12.0 on both dates). On 2026-12-06, an extraction took 21.5 ms (facturx-php) and 23.3 ms (php-erechnung-toolkit). On 2026-12-07, it took 27 to 28 and 32 to 35 ms in the set-aside pass, then 28 to 31 and 24 to 25 ms in the kept pass, and 21.3 ms for facturx-php in the CPU time and memory pass. Almost all their time is spent in the child process.
- **horstoeko/invoicesuite (PHP)** writes the 13 KB XML in 9.17 ms instead of 13.94 ms (−34%), and the 19 KB XML in 14.47 ms instead of 11.49 ms (+26%). On 2026-11-22, the two figures were 7.99 and 13.61 ms: this library's writes vary from one run to the next.
- **@conformo/toolkit (TypeScript)** checks a PDF in 95 and 120 ms instead of 72 and 95 ms (+32 and +27%), but embeds 18 to 20% faster. **factur-x (Python)** embeds into the host with a classic xref table in 5.20 ms instead of 3.95 ms (+31%). **Paniolo (Java)** validates the 13 KB XML in 1.01 ms instead of 781 µs (+29%). **drafthorse (Python)** validates the 19 KB XML in 675 µs instead of 533 µs (+27%). **quittio/core (PHP)** extracts the MINIMUM PDF in 72.7 µs instead of 56.4 µs (+29%).
- **andee (Go)** extracts in 616 and 866 µs instead of 501 and 682 µs (+23 and +27%), in this campaign. In the Go campaign of the same evening, it extracts in 487 and 685 µs.

None of these moves changes a first place. On the 16 timing columns, the fastest library and the fastest floor are those of 2026-12-06. Three top threes changed order:

- on embedding into the host with a classic xref table, ZeRechnung (87.3 µs) and pdfa (89.2 µs) swapped places;
- on parsing the 1.3 MB XML, mcp-einvoicing-de and tiime/cross-industry-invoice are level (690 µs);
- on writing, audren, new, comes second.

In the CPU time and memory pass, the medians moved by −1.5% (C#) to +5.9% (TypeScript) on wall-clock time, by −1.7% to +5.5% on CPU time, and by −0.1% to +0.6% on peak memory. The peaks of the JVM vary the most: 10% of the Java series peak at least 14% lower than on 2026-12-06, and 10% about 19% higher or more. The peak of quittio/core (PHP) on the 1.3 MB XML went from 766 MiB to 1.1 GiB; the set-aside pass also measured 1.1 GiB.

## The nine new Go modules

Where they stand among the libraries of the nine languages (rank among the libraries that do the operation, floors apart):

| Module | Extraction, 149 KB PDF | Parsing, 13 KB | Validation, 13 KB | Writing, 13 KB | Embedding, classic xref / xref stream | Germany |
|---|---|---|---|---|---|---|
| audren | — | — | — | 4.5 µs (2/60), hand-built model | — | not rated |
| gobl.cii | — | 468 µs (38/54) | 1.61 ms (35/65) | 24.9 µs (17/60) | — | 7 |
| gobl.peppol | — | 537 µs (40/54) | 1.73 ms (37/65) | 47.2 µs (29/60) | — | 0 |
| gobl.xinvoice | — | 200 µs (24/54) | 400 µs (17/65) | 21.5 µs (13/60) | — | 4 |
| jxsl13 | 73.1 µs (4/50) | 262 µs (29/54) | 921 µs (30/65) | 25.8 µs (18/60) | — | 77 |
| surfeur | — | — | — | 15.9 µs (10/60), hand-built model | 782 µs (16/44) / fails | not rated |
| xinv | — | — | — | — | 1.15 ms (23/44) / 1.20 ms (16/31) | not rated |
| seehuhn (floor) | 132 µs (9th of 13 floors) | — | — | — | 250 µs / 285 µs (2nd of 5 floors, after MuPDF) | — |
| pdfkit (floor) | 993 µs (13th of 13 floors) | — | — | — | — | — |

- **jxsl13** reads the PDF with the same pdfdisassembler package as speedata, and both extract in 73 µs. Its validation runs two rule packs on a non-XRechnung document ([`go/README.md`](../../go/README.md#known-specifics)). With 77 for Germany, it stands between @attestwire/en16931 (TypeScript, 78) and en16931 (TypeScript, 73). It raises the BR-DE and Peppol rules (24 of 31, 22 of 22) but few BR-CL and BR-DEC rules (6 of 22, 1 of 18), and its two rule packs refuse the Extension and CVD documents. `ParseValidate_Large` is not measured.
- **The GOBL libraries** validate the GOBL envelope they import: GOBL's rules reject the test VAT identifiers of the corpus (20 to 26 of the 26 valid files flagged) and of the cases (0 to 6 valid cases accepted out of 208). gobl.xinvoice is the fastest of the four (400 µs to validate 13 KB), on an older GOBL without rule codes, and panics on 3 cases.
- **audren and surfeur** write from hand-built models; audren writes BASIC only, with a single VAT rate. surfeur and xinv embed through pdfcpu or its forks: surfeur fails on the host with an xref stream, like andee and kanjo; xinv succeeds on both hosts.
- **The floors**: seehuhn embeds by incremental update, about 2.3 times slower than MuPDF on both hosts. pdfkit decodes every stream of the file before it extracts, in parallel over `GOMAXPROCS` goroutines.

## CPU time and memory of the Go modules

On 2026-12-06, this pass measured ZeRechnung alone in Go. It now measures 23 of the 25 modules (181 processes, plus as many at `GOMAXPROCS=1`); speedata and the `encoding/xml` floor are missing, since their benchmarks report no CPU time.

| Module | CPU / wall time, median | max. | Peak memory, min. | max. | On one core: CPU time | wall-clock time |
|---|---|---|---|---|---|---|
| andee | 109% | 145% | 22.8 MiB | 32.1 MiB | +3% | +16% |
| angelo | 121% | 155% | 24.6 MiB | 31.4 MiB | −2% | +17% |
| audren | 118% | 118% | 13.9 MiB | 13.9 MiB | +6% | +27% |
| DCNWS | 120% | 201% | 14.8 MiB | 34.1 MiB | −6% | +16% |
| dotwave | 121% | 167% | 22.0 MiB | 28.2 MiB | −8% | +17% |
| fX | 106% | 131% | 21.7 MiB | 27.3 MiB | +2% | +15% |
| gobl.cii | 131% | 166% | 32.6 MiB | 45.0 MiB | −11% | +16% |
| gobl.de | 128% | 132% | 33.4 MiB | 44.5 MiB | −10% | +15% |
| gobl.peppol | 132% | 154% | 33.2 MiB | 44.3 MiB | −12% | +16% |
| gobl.xinvoice | 142% | 157% | 28.7 MiB | 35.9 MiB | −10% | +19% |
| gopdfattach | 151% | 192% | 23.5 MiB | 26.8 MiB | −26% | +14% |
| jxsl13 | 135% | 183% | 15.9 MiB | 44.3 MiB | −6% | +23% |
| kanjo | 118% | 248% | 25.1 MiB | 34.0 MiB | −4% | +15% |
| litho | 202% | 283% | 30.3 MiB | 65.1 MiB | −38% | +26% |
| papierleicht | 192% | 302% | 21.1 MiB | 88.2 MiB | −30% | +36% |
| pdf0 | 144% | 223% | 30.8 MiB | 41.8 MiB | −19% | +20% |
| surfeur | 152% | 188% | 21.5 MiB | 25.2 MiB | −25% | +6% |
| taha | 109% | 114% | 9.9 MiB | 23.9 MiB | 0% | +8% |
| xinv | 178% | 179% | 26.9 MiB | 31.8 MiB | −38% | +15% |
| ZeRechnung | 152% | 193% | 22.8 MiB | 32.0 MiB | −11% | +27% |
| pdfcpu (floor) | 157% | 157% | 24.2 MiB | 29.9 MiB | −39% | −2% |
| pdfkit (floor) | 261% | 319% | 21.0 MiB | 36.2 MiB | −44% | +47% |
| seehuhn (floor) | 125% | 144% | 16.5 MiB | 23.2 MiB | −10% | +11% |

"On one core": median change of the CPU time and of the wall-clock time per operation at `GOMAXPROCS=1`, over the benchmarks of the module. pdfcpu: embedding into the host with a classic xref table only.

- **Every Go module uses more than one core.** The measured goroutine is alone, but the garbage collector works concurrently on other cores (`GOMAXPROCS` is 14 on this machine). The median share goes from 106% (fX) and 109% (andee, taha) to 192% (papierleicht) and 202% (litho). pdfkit also decodes the streams of the PDF on several goroutines (261% median).
- **On one core**, the modules whose share is highest save the most CPU time: −30 to −44% for papierleicht, litho, xinv, pdfcpu and pdfkit. Their wall-clock time grows by up to 47% (pdfkit). For the modules near 110%, the CPU time does not drop, and the wall-clock time still grows by 8 to 17%.
- **Peak memory**: from 9.9 MiB (taha, extraction of the MINIMUM PDF) to 88 MiB (papierleicht, validation of the 1.3 MB XML), runtime included. gobl.cii, gobl.de and gobl.peppol take 33 to 45 MiB, about 10 MiB more than most modules. The largest peaks come from the 1.3 MB XML and from rewriting a whole PDF (litho 65 MiB).
- **Against the other languages**, the median Go process (25 MiB) stands above Rust (7.4 MiB), C (5.8 MiB) and C++ (9.1 MiB), below PHP (43 MiB) and Python (59 MiB), and far below C# (91 MiB), Node (188 MiB) and the JVM (571 MiB).

## Allocations and accuracy

- **Allocations** (TypeScript, Python, Rust): for 261 of the 264 figures, the bytes per call are within 1% of those of 2026-12-06. The three others are TypeScript calls on the 19 KB XML (two writes, one parse), within 4.4%; TypeScript counts the growth of the V8 heap. The numbers of allocations are the same in TypeScript and Rust. In Python, 18 figures differ by a fraction of an allocation (medians of series). The Go figures of this campaign are those of the Go campaign, within a few allocations ([its analysis](../../go/results/2026-12-07/ANALYSIS.md)).
- **Accuracy on the corpus**: the rows of 2026-12-06 did not change. Six rows are new: gobl.cii (20 valid XML files flagged out of 26), gobl.peppol (26), gobl.xinvoice (25), jxsl13 (1, and 104 PDFs extracted), and the seehuhn and pdfkit floors (104 PDFs extracted each).

## Confidence by country

The conformance cases ran from 20:12 to 20:37, with the versions of 2026-12-06 ([tables](tables.md#confidence-germany-de)). One row changed and four are new:

| Library | Germany | EN 16931, CII | EN 16931, UBL | XRechnung, CII | XRechnung, UBL | Valid accepted | Invalid rejected | Expected rule raised |
|---|---|---|---|---|---|---|---|---|
| gobl.de, 2026-12-06 | 24 | 73 | 0 | 11 | 13 | 19/208 | 341/351 | 29/351 |
| gobl.de, 2026-12-07 | **11** | 20 | 0 | 11 | 13 | 6/208 | 341/351 | 29/351 |
| jxsl13 (new) | 77 | 84 | 63 | 85 | 75 | 172/208 | 299/351 | 244/351 |
| gobl.cii (new) | 7 | 19 | 0 | 10 | 0 | 3/208 | 344/351 | 4/351 |
| gobl.xinvoice (new) | 4 | 17 | 0 | 0 | 0 | 1/208 | 339/351 | 0/351 |
| gobl.peppol (new) | 0 | 0 | 0 | 0 | 0 | 0/208 | 351/351 | 16/351 |

- **gobl.de**: its `TestCases` used to join all the GOBL faults of a document into one message. On 2026-12-06, 14 valid EN 16931 CII cases that it rejected with GOBL faults and BR-CO-25, a rule the reference does not check, counted as accepted: the joined GOBL faults carried no identifier the scoring reads. Since 2026-12-07, it reports one entry per fault, as the other adapters do, and the GOBL faults count against it on 13 of these cases: 6 valid cases accepted instead of 19. One case is still accepted under BR-CO-25 alone, and one for gobl.cii.
- **gobl.xinvoice** raises no expected rule under its identifier (0/351): its old GOBL reports `path: message` without rule codes.
- The other scores did not change, ZeRechnung's included (100, an upper bound since the mutation cases come from its tests, marked ‡ in the tables).

## Reproduce

See [Usage](../../README.md#usage) in the README: `./run.sh setup`, then `survey`, `cases`, `bench`, `alloc`, `resources` and `report`, which accept a list of languages (`./run.sh bench go typescript php`). `OUT` sets the output folder: the second measurement of this run used `OUT=results/2026-12-07` with `./run.sh bench go typescript php` then `./run.sh resources`, after midnight. The raw outputs of this campaign are in this folder: `bench_*` for the times, `alloc_*.jsonl` for the allocations, `resources_*.jsonl` for the CPU time and memory, `survey_*` for the accuracy, `cases_*.jsonl` for the conformance cases. Those of the earlier campaigns remain in [`../2026-12-06/`](../2026-12-06/tables.md), [`../2026-11-22/`](../2026-11-22/tables.md) and [`../2026-11-17/`](../2026-11-17/tables.md).
