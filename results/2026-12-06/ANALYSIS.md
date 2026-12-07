# Analysis of the cross-language campaign of 2026-12-06

> **Note (2026-12-07).** This analysis was written when these benches still took ZeRechnung as their subject, before the repository compared every library alike ([Impartiality](../../README.md#impartiality)). Its sections on ZeRechnung are its author's notes, kept as a record; the figures are those of [`tables.md`](tables.md), and the summary of the run, written for every library alike, is in the [README](../../README.md#results-of-2026-12-06).

Measured on 2026-12-06 on ZeRechnung [v0.3.0](https://github.com/ritoon/zerechnung/releases/tag/v0.3.0) and on the libraries of the eight other languages (TypeScript, Python, Rust, Java, C#, C, C++ and PHP), each at its latest release (commit `2437608`): accuracy on the corpus, response time, allocations per call, CPU time and memory, conformance cases. The protocol is unchanged ([`PROTOCOL.md`](../../PROTOCOL.md)): the same files of the official ZUGFeRD corpus, the same operations, the result checked before each measurement.

The rankings of this run are in the [README](../../README.md#results-of-2026-12-06) and the full tables in [`tables.md`](tables.md). This page says what changed since the run of 2026-11-22 ([analysis](../2026-11-22/ANALYSIS.md), [tables](../2026-11-22/tables.md)) and why. The Go libraries are compared in [`go/results/2026-12-06/ANALYSIS.md`](../../go/results/2026-12-06/ANALYSIS.md).

## Key points

- **One full run instead of three measurements combined.** On 2026-11-22, the TypeScript, Python and Rust figures came from a first run, the Java, C#, C, C++ and PHP figures from a second run, and both embedding benchmarks from a third measurement after the host PDFs were fixed, on battery for the timings. On 2026-12-06, all the passes ran one after the other from 19:34 to 22:45, on mains power, with the same versions from start to end. The machine was not idle at the start (see [Method](#method)).
- **ZeRechnung checks a hybrid PDF in 543 µs instead of 811 µs (−33%)** and allocates 154 KB in 818 allocations instead of 700 KB in 2,383. The check still verifies PDF/A across the whole file; ritoon/zerechnung#91, #112 and #151 made this reading cheaper. zugferd-pdf (Python), which only checks the container, still takes less time (212 µs).
- **ZeRechnung extracts the XML 17 to 26% faster** (149 KB PDF: 31.5 → 23.2 µs) with 187 allocations instead of 228 (ritoon/zerechnung#151). It is now ahead of every floor on the 149 KB and 1.1 MB PDFs, and the fastest Factur-X library on 8 columns out of 16 instead of 7: it takes the 149 KB extraction back from Kura (C++, 27.5 µs).
- **Its other operations moved by −9 to −2%**, within the variation between runs: in the Go campaign of the same evening, the same operations moved by −2 to +6% against 2026-11-22.
- **Its allocation counts no longer depend on the process.** On 2026-11-22, the two campaigns counted 111 and 104 allocations for the same parse, 82 and 75 for the same validation. Since ritoon/zerechnung#216, both count 104 and 75 (details [below](#allocations-of-zerechnung)).
- **Its peak memory grew by 3 to 6.5 MiB** (22 to 32 MiB depending on the operation) for the same bytes allocated per call: the binary of its bench grew from 12.2 to 18.7 MB with the formats and national rules of v0.3.0 (details [below](#peak-memory-of-zerechnung)).
- **Its confidence score for Germany went from 99 to 100**: it now accepts the valid CII case with `TestIndicator` that it rejected on 2026-11-22 (commit [`218a2f2`](https://github.com/ritoon/zerechnung/commit/218a2f2)).
- **The library updates changed little in the rankings.** The largest effects: Antiphon 1.1.0 (C#) extracts twice as slowly with PdfPig but embeds 22 to 24% faster; phive 13 (Java) validates the 1.3 MB XML 23% faster and peaks at half the memory; Paniolo 1.4.0 (Java) now rejects the 351 invalid cases; Balsoft 1.2.3 (C#) embeds into the host with an xref stream 38% more slowly; horstoeko/invoicesuite 0.1.3 (PHP) extracts 92 PDFs instead of 88 ([table](#library-updates)).
- **The libraries whose version did not change moved by a median of −0.3% (TypeScript) to −5.5% (PHP).** The few large moves without a new version are outliers of the 2026-11-22 bench pass or come from a tool update (poppler 26.11 → 26.12 for the PHP libraries that run `pdfdetach`) ([details](#libraries-whose-version-did-not-change)).

## Method

The input files, the operations, the timing and the allocation counters are those of [`PROTOCOL.md`](../../PROTOCOL.md): the same bytes of the ZUGFeRD corpus (commit `84f8d8f`), the same two host PDFs (fixed on 2026-11-22), the same benchmark names as the Go campaign. The timing reproduces `go test -bench . -count 3 -benchtime 1s`; the `resources` pass runs one process per library and per benchmark, one series of one second.

| | |
|---|---|
| Machine | Apple M4 Pro, 14 cores, 24 GB of memory |
| System | macOS 26.6 (Darwin 25.6.0) |
| Power | on mains power, high performance mode (`powermode 2`) |
| Go | 1.27.4, ZeRechnung v0.3.0 |
| TypeScript | Node 22.15.0 |
| Python | CPython 3.13.18 |
| Rust | rustc 1.93.1 |
| Java | OpenJDK 27.0.1.1, Maven 3.10.2 |
| C# | .NET 11.0.0 (SDK 11.0.100) |
| C and C++ | Apple clang 21 (2100.4.1.1); mupdf 1.28.7 (1.28.6 before), poppler 26.12.0 (26.11.0 before), qpdf 12.4.2 |
| PHP | 8.6.0 without OPcache or JIT, Composer 2.11.3 |
| Reported value | median of the 3 series |

Full versions in [`env.txt`](env.txt). The passes, in local time (UTC+1):

| Pass | Time |
|---|---|
| Go campaign: surveys and timings ([analysis](../../go/results/2026-12-06/ANALYSIS.md)) | 19:34 to 19:45 |
| Accuracy surveys, eight languages | 19:44 to 19:54 |
| Timings: ZeRechnung, then TypeScript, Python, Rust, Java, C#, C, C++, PHP | 19:55 to 21:23 (ZeRechnung until 20:00, PHP from 21:05) |
| Allocations: TypeScript, Python, Rust | 21:23 to 21:28 |
| CPU time and memory, nine languages | 21:28 to 22:20 |
| Conformance cases, both campaigns | 22:20 to 22:45 |

At the start, Spotlight was indexing the dependencies installed for the new versions, and Docker and Chrome were running: the load average was around 8. Docker and Chrome were closed some time before 22:03, so part of the timings may have run with them in the background. The CPU and memory pass ran with a load average around 2.5. In each language, the median wall-clock time of that pass is within 3% of that of the timing pass (ratios from 0.985 for Go to 1.025 for C#).

## ZeRechnung v0.3.0

On 2026-11-22, this campaign measured ZeRechnung at commit [`3a3b11a`](https://github.com/ritoon/zerechnung/commit/3a3b11a) and its conformance cases at commit [`724b388`](https://github.com/ritoon/zerechnung/commit/724b388). v0.3.0 is the version that `go/libs/ritoon-zerechnung/go.mod` now requires.

| Operation | 2026-11-22 | 2026-12-06 | Change |
|---|---|---|---|
| Extraction, 149 KB PDF | 31.5 µs · 39 KB · 228 | 23.2 µs · 36 KB · 187 | −26% |
| Extraction, 1.1 MB PDF | 32.9 µs | 26.2 µs | −20% |
| Extraction, MINIMUM PDF | 11.1 µs | 11.0 µs | −1% |
| Extraction, EXTENDED PDF | 36.0 µs | 29.8 µs | −17% |
| Parsing, 13 KB XML | 18.1 µs · 28 KB · 111 | 16.6 µs · 29 KB · 104 | −8% |
| Parsing, 1.3 MB XML | 1.17 ms | 1.07 ms | −9% |
| Full EN 16931 validation, 13 KB XML | 24.8 µs · 23 KB · 82 | 23.8 µs · 23 KB · 75 | −4% |
| Validation, 1.3 MB XML | 794 µs · 1.3 MB · 159 | 773 µs · 1.3 MB · 398 | −3% |
| Writing, 13 KB XML | 3.3 µs · 8 KB · 1 | 3.2 µs · 8 KB · 1 | −3% |
| Embedding, host with a classic xref table | 91.5 µs | 86.8 µs | −5% |
| Embedding, host with an xref stream | 93.1 µs · 226 KB · 376 | 89.5 µs · 219 KB · 328 | −4% |
| Full check, 149 KB PDF | 811 µs · 700 KB · 2,383 | 543 µs · 154 KB · 818 | −33% |
| Full check, 1.1 MB PDF | 856 µs | 597 µs | −30% |

Time · bytes · allocations per call, medians of 3 series.

### Full check of a hybrid PDF

Since ritoon/zerechnung#73 (merged on 2026-11-21, in `3a3b11a`), `Check` verifies the PDF/A requirements across the whole file: every object, the page content, the font programs, the JPEG 2000 images. Three pull requests merged after `3a3b11a` made this reading cheaper without dropping any check:

- [ritoon/zerechnung#91](https://github.com/ritoon/zerechnung/pull/91) and [#112](https://github.com/ritoon/zerechnung/pull/112) (2026-11-22) lightened the PDF/A reading of the fonts and of the XMP;
- [ritoon/zerechnung#151](https://github.com/ritoon/zerechnung/pull/151) (2026-11-23) reads the operands of the content streams as typed values, replaces regular expressions with hand-written code and reads the XMP in blocks.

The bench calls `zerechnung.Check`: it does not use the font cache that a `zerechnung.Checker` keeps from one call to the next (ritoon/zerechnung#151), which would remove most of the decompression of the fonts when the same fonts come back. In this run, four checks that do not do all this work are still faster: zugferd-pdf (Python, 212 and 269 µs, container only) and @attestwire/en16931 (TypeScript, 358 and 396 µs, container and XML, without the page content or the fonts) on both PDFs; OfficeIMO (C#, 254 µs, container, XMP, OutputIntent and fonts, without validating the XML) and en16931 (Rust, 487 µs) on the 149 KB PDF only.

### Extraction

ritoon/zerechnung#151 also sped up `Extract`: 187 allocations instead of 228 on the 149 KB PDF, 36,805 bytes instead of 39 KB. ZeRechnung now allocates fewer bytes than pdfa (Rust, 37,374 bytes), which searches the bytes for the stream without reading the PDF. The MINIMUM PDF did not change (11.1 → 11.0 µs). On the 149 KB PDF, ZeRechnung (23.2 µs) is now ahead of the qpdf floors (25.1 µs in C++, 26.8 µs in C) and of Kura (27.5 µs); on 2026-11-22, qpdf in C (27.9 µs) and Kura (28.9 µs) were ahead of it. qpdf (C++) is still faster on the EXTENDED PDF (24.1 µs against 29.8 µs).

### Other operations

Parsing, validation, writing and embedding moved by −9 to −2% in this campaign. In the Go campaign of the same evening, with 3 series too, the same operations moved by −2 to +6% against the Go campaign of 2026-11-22 (parsing 18.2 → 18.5 µs, validation 24.6 → 26.1 µs, embedding 92.0 → 90.2 µs). These gaps are within the variation between runs: they do not show a change in the code.

### Allocations of ZeRechnung

The XML reader interns the names and the short values in a table of 4,096 slots, indexed by a hash whose seed is drawn at the start of each process. Up to 2026-11-22, each slot held one string: depending on the seed, two strings of the same invoice fell into the same slot and evicted each other on every read. The number of allocations of the same call therefore varied from one process to the next: 111 and 104 for the parse of the 13 KB XML in the two campaigns of 2026-11-22, 82 and 75 for its validation. Since [ritoon/zerechnung#216](https://github.com/ritoon/zerechnung/pull/216) (2026-12-05), a string can take any of four neighbouring slots: both campaigns of this run count 104 and 75.

The validation of the 1.3 MB XML went from 159 to 398 allocations, for the same 1.3 MB. 159 was a favorable draw: the code of 2026-11-22 (commit `724b388`, whose XML reader is that of `3a3b11a`), run again in a new process on the same machine, gives 408.

Embedding into the host with an xref stream makes 328 allocations instead of 376 (219 KB instead of 226 KB).

### Peak memory of ZeRechnung

In the `resources` pass, the peak memory of the processes that run ZeRechnung grew by 3.2 to 6.5 MiB on every series, most of them by 5 to 6 MiB:

| Operation | 2026-11-22 | 2026-12-06 | `GOMAXPROCS=1`, 2026-11-22 | `GOMAXPROCS=1`, 2026-12-06 |
|---|---|---|---|---|
| Extraction, 149 KB PDF | 21.1 MiB | 25.7 MiB | 17.4 MiB | 23.3 MiB |
| Parsing, 13 KB XML | 19.2 MiB | 24.5 MiB | 16.4 MiB | 22.0 MiB |
| Full EN 16931 validation, 13 KB XML | 18.7 MiB | 24.5 MiB | 16.7 MiB | 22.3 MiB |
| Embedding, host with an xref stream | 24.6 MiB | 28.4 MiB | 18.5 MiB | 23.0 MiB |
| Full check, 149 KB PDF | 22.8 MiB | 27.3 MiB | 19.9 MiB | 26.4 MiB |

The bytes allocated per call did not grow (writing: a single 8 KB allocation in both versions; parsing: 29 KB). What grew is the program. v0.3.0 carries the formats and national rules added since 2026-11-22 (KSeF, UBL-TR, Finvoice, ebInterface, e-SLOG, OIOUBL, CIUS-HR, CIUS-RO, VERI*FACTU, TicketBAI, the Swiss QR bill, e-reporting, among others), and the test binary of the bench went from 12.2 MB (`724b388`) to 18.7 MB:

| Section of the binary | `724b388` | v0.3.0 |
|---|---|---|
| Machine code (`__text`) | 3.42 MB | 5.17 MB |
| Function and line tables (`__gopclntab`) | 2.51 MB | 3.70 MB |
| Read-only data (`__rodata`) | 0.97 MB | 1.67 MB |
| Initialized data (`__data`) | 0.91 MB | 1.68 MB |
| Whole file | 12.2 MB | 18.7 MB |

Measured again on the same machine after the run, the bench of `724b388` peaks at 20.4 to 22.1 MB and that of v0.3.0 at 25.3 to 27.4 MB on the same benchmarks. Before any benchmark runs, the gap is only 1.3 to 1.8 MB; the rest appears once a benchmark runs (code and data pages it touches, tables built on first use, once per process). It was not broken down further.

The ranking does not change: the Go package (22 to 32 MiB) stays between Rust, C and C++ (1.7 to 12 MiB, outside the validators and the 1.3 MB XML) and Python (59 MiB median) or PHP (43 MiB median).

## Library updates

Commit `2437608` moved every library to its latest release. In the eight other languages:

| Library | Language | Version | Effect in this run |
|---|---|---|---|
| @ekwo-ai/factur-x | TypeScript | 0.27.0 → 0.33.0 | parsing the 1.3 MB XML 26.78 → 20.66 ms, its validation 27.40 → 24.12 ms, embedding into the host with a classic xref table 595 → 534 µs; the rest within 10% |
| @fin.cx/einvoice | TypeScript | 11.3.1 → 11.3.2 | extraction of the 1.1 MB PDF 506 → 575 µs; the rest within 10% |
| @stackforge-eu/factur-x | TypeScript | 1.4.7 → 1.5.0 | within 10%; XSD validation of the 13 KB XML allocates 108 KB instead of 112 KB |
| mcp-einvoicing-de | Python | 0.11.4 → 0.11.5 (mcp-einvoicing-core 1.36.0 → 1.37.0) | within 10% |
| en16931 | Rust | 0.10.1 → 0.13.0 | within 10%; score unchanged (88) |
| lopdf (floor) | Rust | 0.47.0 → 0.48.0 | within 10% |
| phive + phive-rules | Java | 12.3.0 → 13.0.1, rules 4.7.1 → 5.1.0 | the schematrons run on phoxtrot instead of Saxon-HE: validation of the 1.3 MB XML 6.49 → 5.01 ms (−23%), of the 13 KB XML 564 → 555 µs; peak memory 680 → 331 MiB (13 KB XML) and 1,025 → 756 MiB (1.3 MB XML); 2 VAT category rules and 1 CII-SR rule fewer raised, score unchanged (99) |
| Paniolo | Java | 1.0.0 → 1.4.0 | rejects the 351 invalid cases (348 before), raises 22 BR-CL rules (20 before); parses 23 of the 26 XML files of the corpus (24 before) |
| Antiphon | C# | 1.0.0 → 1.1.0 | extraction now goes through PdfPig 0.1.16 instead of PDFsharp 6.2.4: 79.7 → 151 µs (149 KB PDF), 175 → 392 µs (1.1 MB PDF), peak memory 74 → 90 MiB; embedding 885 → 676 µs (classic xref) and 691 µs (xref stream); validation of the 13 KB XML 5.28 → 4.57 ms; parsing the 1.3 MB XML 2.18 → 2.67 ms |
| Balsoft | C# | 1.1.0 → 1.2.3 | embedding into the host with an xref stream 372 → 512 µs (+38%), into the other 355 → 364 µs; extraction of the 1.1 MB PDF 200 → 174 µs, parsing the 1.3 MB XML 2.68 → 2.34 ms |
| pax.XRechnung.NET | C# | 0.3.3 → 0.3.4 | within 2% |
| atgp/factur-x | PHP | 3.5.0 → 3.5.1 | extraction of the 1.1 MB PDF 2.55 → 2.23 ms; the rest within 10% |
| php-erechnung-toolkit | PHP | 0.23.1 → 0.24.1 (php-pdf-toolkit 0.33.0 → 0.34.0) | extraction 29.1 → 23.3 ms, as for mahdiabderraouf/facturx-php, whose version did not change: both run `pdfdetach` ([below](#libraries-whose-version-did-not-change)) |
| intragile/php-einvoicing | PHP | 1.0.2 → 1.3.0 | validation of the 13 KB XML 11.69 → 10.28 ms; score unchanged (100) |
| horstoeko/invoicesuite | PHP | 0.0.44 → 0.1.3 | extracts 92 of the 104 PDFs (88 before); writing the 13 KB XML 7.99 → 13.94 ms, the 19 KB XML 13.61 → 11.49 ms; validation +11 to +14%, embedding into the host with a classic xref table 3.37 → 3.78 ms |
| smalot/pdfparser (floor) | PHP | 2.13.1 → 2.14.0 | within 10% |

The Go libraries of the Go campaign (speedata, litho) are covered in [its analysis](../../go/results/2026-12-06/ANALYSIS.md#library-updates).

None of these updates changes a first place. Antiphon was the fastest C# extractor on 2026-11-22 (78.6 µs of CPU in the `resources` pass); International.EInvoicing (78.9 µs) now is. The `COVERAGE.md` note of each language describes the updated versions.

## Libraries whose version did not change

Median change of their times, per language, against 2026-11-22 (all the columns of the six timing tables):

| Language | Figures compared | Median | 10% of the figures below | 10% above |
|---|---|---|---|---|
| TypeScript | 79 | −0.3% | −3.3% | +3.5% |
| Python | 55 | −1.9% | −6.6% | +0.8% |
| Rust | 60 | −1.7% | −5.2% | +0.7% |
| Java | 46 | −0.5% | −5.2% | +8.1% |
| C# | 74 | −0.8% | −4.3% | +1.7% |
| C | 18 | −2.4% | −5.1% | 0.0% |
| C++ | 40 | −4.3% | −16.2% | −1.8% |
| PHP | 109 | −5.5% | −12.4% | −1.6% |

The moves above 15%:

- **qpdf (C++)** extracts the XML of the 149 KB PDF in 25.1 µs, against 53.6 µs on 2026-11-22, and **Kura (C++)** checks a PDF in 1.37 ms, against 2.84 ms. The figures of 2026-11-22 were outliers of that bench pass: its `resources` pass measured 26.6 µs of CPU for qpdf and 1.54 ms for Kura. Kura now checks a PDF as fast in a fresh process as in the bench pass.
- **mahdiabderraouf/facturx-php and php-erechnung-toolkit (PHP)** extract in 21.5 and 23.3 ms instead of 27.0 and 29.1 ms (−20%). Both run `pdfdetach` on every extraction, and poppler went from 26.11.0 to 26.12.0; almost all their time is in that child process.
- **Saxon-HE with the official XSLT (Java)** validates the 13 KB XML in 482 µs instead of 419 µs (+15%); its version did not change. einvoice-validator (Rust, 469 µs) now comes before it, and the fastest full EN 16931 validator after ZeRechnung takes 20 times as long as it, against 17 on 2026-11-22.
- **@conformo/toolkit (TypeScript)** embeds in 2.75 ms instead of 2.17 ms (+26%), **@lucaapp/zugferd-ts** into the host with a classic xref table in 2.45 ms instead of 2.04 ms (+20%), **Xerces-C (C++)** writes the 19 KB XML in 66.9 µs instead of 102 µs, **pugixml (C++)** the 13 KB XML in 3.1 µs instead of 3.7 µs. With pugixml at 3.1 µs, the floor and ZeRechnung (3.2 µs) are now level on writing.

In the `resources` pass, the peaks of the JVM vary from one run to the other with the size of the G1 heap: Saxon-HE peaks at 667 MiB on the 13 KB XML (341 MiB on 2026-11-22) and uses 218% of a core (399%), quittio/core (PHP) at 766 MiB on the 1.3 MB XML (1,173 MiB).

## Accuracy on the corpus

The surveys are those of 2026-11-22, except for two updated libraries:

- **horstoeko/invoicesuite** (PHP) extracts 92 of the 104 PDFs (88 before);
- **Paniolo** (Java) parses 23 of the 26 valid XML files into its model (24 before); it still flags the same 6 files as the reference.

ZeRechnung still flags the 6 valid files that the official schematrons flag (BR-CL-25 twice, CII-SR-465 four times) and extracts the 104 PDFs.

## Confidence by country

The conformance cases ran from 22:20 to 22:45, with ZeRechnung v0.3.0 (`724b388` on 2026-11-22) and the library versions of this campaign. Three rows changed ([tables](tables.md#confidence-germany-de)):

| Library | Germany | EN 16931, CII | EN 16931, UBL | XRechnung, CII | XRechnung, UBL | Valid accepted | Invalid rejected | Rule families that changed |
|---|---|---|---|---|---|---|---|---|
| ZeRechnung | 99 → **100** | 96 → 100 | 100 | 100 | 100 | 207 → 208/208 | 351/351 | — |
| Paniolo | 100 | 99 → 100 | 99 → 100 | 100 | 100 | 208/208 | 348 → 351/351 | BR-CL 20 → 22 |
| phive | 99 | 100 | 100 | 99 → 97 | 98 | 204/208 | 350/351 | VAT categories 76 → 74, CII-SR 5 → 4 |

- **ZeRechnung**: on 2026-11-22, it rejected the valid CII invoice with `TestIndicator`: its Factur-X EN16931 schema does not allow this element, and CII-SR-002 is only a warning for the reference. Since commit [`218a2f2`](https://github.com/ritoon/zerechnung/commit/218a2f2), a plain EN 16931 XML is checked against the full CII D16B schema, as in KoSIT; the XML of a Factur-X PDF keeps the schema of its profile. The score remains an upper bound: the mutation cases come from its tests.
- **Paniolo 1.4.0** (Java), which runs the KoSIT configuration, now rejects the three invalid EN 16931 cases it accepted, each time with the expected rule (351/351 expected rules raised, 348 before).
- **phive 13** (Java) runs its rules on another engine (phoxtrot instead of Saxon-HE) and raises three expected rules fewer under their identifier, on the XRechnung CII part; its score stays at 99.

The other scores did not change, including those of the updated libraries that validate (@ekwo-ai/factur-x, @fin.cx/einvoice, @stackforge-eu/factur-x, mcp-einvoicing-de, en16931 in Rust, Antiphon, Balsoft, pax.XRechnung.NET, atgp/factur-x, php-erechnung-toolkit, intragile/php-einvoicing, horstoeko/invoicesuite).

## Reproduce

See [Usage](../../README.md#usage) in the README: `./run.sh setup`, then `survey`, `bench`, `alloc`, `resources`, `cases` and `report`, which accept a list of languages (`./run.sh bench rust go`). The raw outputs of this campaign are in this folder: `bench_*` for the times, `alloc_*.jsonl` for the allocations, `resources_*.jsonl` for the CPU time and memory, `survey_*` for the accuracy, `cases_*.jsonl` for the conformance cases. Those of the earlier campaigns remain in [`../2026-11-22/`](../2026-11-22/tables.md) and [`../2026-11-17/`](../2026-11-17/tables.md) (v0.1.0).
