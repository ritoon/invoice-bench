# invoice-bench

Benchmarks and a conformance comparison of Factur-X / ZUGFeRD / EN 16931 e-invoicing libraries, in nine languages: Go, TypeScript, Python, Rust, Java, C#, C, C++ and PHP. The aim is to compare the languages, and the libraries each language offers, on the same files from the official ZUGFeRD corpus and with the same protocol: response time, CPU time and memory, allocations per call, accuracy on the corpus, and the standards each library actually enforces. The conformance cases then say which rules of a country each library enforces, as a **confidence score per country** (Germany first: EN 16931 and XRechnung, CII and UBL).

## Impartiality

This repository is maintained by the author of one of the measured libraries, [ZeRechnung](https://github.com/ritoon/zerechnung) (Go); these benches lived in its repository until 2026-11-22 (see [History](#history)). To keep the comparison fair:

- **Same treatment for every library.** Same input files, same harness per language, same protocol ([`PROTOCOL.md`](PROTOCOL.md)); each adapter calls the library's documented API with the most complete rule set it has offline. ZeRechnung goes through the same Go harness as the other 24 Go modules.
- **No library is the reference** of the tables: they are sorted by result or by name, and their ratios are relative to the best value of each column. The reference of the conformance cases is the official validator of the country (KoSIT for Germany). The campaigns run the libraries in alphabetical order.
- **Known biases are marked where they apply.** The invalid conformance cases come from ZeRechnung's own tests: its score is an upper bound, marked ‡ in every table ([selection bias](cases/README.md#limits)). The coverage grid of [`go/COVERAGE.md`](go/COVERAGE.md) is ZeRechnung's, and ZeRechnung's ratings in it and in the [Enforced standards](#enforced-standards) table are its author's own: they are marked "self-rated" and kept apart.
- **Corrections are welcome**, from library authors first: an adapter that misuses a library, a missing library, a better rule set, independent test cases. An issue or a pull request is enough.

## Layout

One folder per language, then one folder or adapter per library, named after the library (for Go, after the module it measures):

| Folder | Contents |
|---|---|
| [`go/`](go) | 25 Go modules, one per library (21 libraries and 4 floors), with a campaign of their own as well: response time, memory and accuracy for extraction, parsing, validation, writing, embedding into a PDF and checking a hybrid PDF; library notes and coverage matrix in [`go/COVERAGE.md`](go/COVERAGE.md) |
| [`typescript/`](typescript) | 13 npm libraries, Node 22, `.mjs` harness; library notes in [`typescript/COVERAGE.md`](typescript/COVERAGE.md) |
| [`python/`](python) | 8 PyPI libraries, CPython 3.13; library notes in [`python/COVERAGE.md`](python/COVERAGE.md) |
| [`rust/`](rust) | 11 crates, rustc 1.93, one binary per crate; library notes in [`rust/COVERAGE.md`](rust/COVERAGE.md) |
| [`java/`](java) | 10 Maven Central libraries (including Saxon-HE with the official XSLT and the PDFBox floor), OpenJDK 27, one Maven module and one JVM per library; library notes in [`java/COVERAGE.md`](java/COVERAGE.md) |
| [`csharp/`](csharp) | 13 NuGet packages (including SaxonCS-HE with the official XSLT and three floors), .NET 11, one project per library; library notes in [`csharp/COVERAGE.md`](csharp/COVERAGE.md) |
| [`c/`](c) | no dedicated C library: 4 floors (MuPDF, qpdf, libxml2, libxslt), CMake, Apple clang 21; library notes in [`c/COVERAGE.md`](c/COVERAGE.md) |
| [`cpp/`](cpp) | Kura (PDF/A container only), SaxonC-HE with the official XSLT, 5 floors (qpdf, PoDoFo, poppler-cpp, Xerces-C, pugixml); library notes in [`cpp/COVERAGE.md`](cpp/COVERAGE.md) |
| [`php/`](php) | 19 Packagist packages (including the smalot/pdfparser and ext-dom floors), PHP 8.6 CLI, one process per benchmark; library notes in [`php/COVERAGE.md`](php/COVERAGE.md) |
| [`cases/`](cases) | Conformance cases: 561 valid and invalid documents whose verdict and rules come from the reference validator (KoSIT for Germany), the scoring and its limits ([`cases/README.md`](cases/README.md)) |
| [`PROTOCOL.md`](PROTOCOL.md) | Common protocol: input files, operations, timing, conformance cases, output format |
| [`run.sh`](run.sh) | Cross-language campaign: the libraries of the nine languages |
| [`report/`](report) | Tool that merges the outputs of the cross-language campaign into Markdown tables |
| [`results/<date>/`](results) | Raw outputs of the cross-language campaign (`bench_*`, `resources_*`, `alloc_*`, `survey_*`, `cases_*`), environment (`env.txt`), tables (`tables.md`) and, since 2026-11-22, the analysis of the run (`ANALYSIS.md`) |
| [`site/`](site) | The results site published on GitHub Pages, [ritoon.github.io/invoice-bench](https://ritoon.github.io/invoice-bench/): CPU time and memory, and compliance, built from the committed records |
| [`testdata/`](testdata) | Inputs shared by every language: the ZUGFeRD corpus and the two host PDFs, fetched or generated by `go/run.sh setup`, not versioned |

## Usage

```bash
./run.sh setup     # corpus, host PDFs and KoSIT test suite (through go/run.sh), npm ci, venv, cargo, Maven, dotnet, CMake, Composer, official artifacts
./run.sh survey    # accuracy on the corpus, all nine languages
./run.sh cases     # conformance cases (cases/): confidence score per country, all nine languages
./run.sh bench     # benchmarks, one language after the other
./run.sh alloc     # allocations per call (TypeScript, Python, Rust; Go reports them with bench)
./run.sh resources # CPU time and peak memory, one process per library and per benchmark
./run.sh report    # results/<date>/tables.md and env.txt
./run.sh all       # all seven in a row
./run.sh outdated  # pinned dependencies that have a newer release, all nine languages (nothing is changed)
```

The Go libraries also have a campaign of their own, with the Go tables:

```bash
cd go && ./run.sh all   # corpus, surveys, conformance cases, measurements, tables (requirements in go/README.md)
```

`survey`, `cases`, `bench`, `alloc` and `resources` accept a list of languages (`./run.sh bench rust go`); each language folder also has its own `run.sh`, which accepts a list of libraries. Variables: `OUT`, `COUNT` (3), `BENCHTIME` (1, in seconds), for `resources` `RES_COUNT` (1) and `RES_BENCHTIME` (1). In Go, every module of `go/libs` is measured; `GO_MODULES` restricts the list (folder names of `go/libs`, space-separated) and `GO_LOCAL` measures local clones (see [Measuring a local clone](#measuring-a-local-clone)).

Requirements:

- Go 1.27, Node 22 and npm, Python 3.13 (Homebrew) and a C compiler for its allocation counter, Rust 1.93, for zugferd-rs `libxml2` and `libclang`, and for wudi/pdfkit (Go) `jbig2dec` and pkg-config;
- Java: JDK 21 or newer (measured with Homebrew's OpenJDK 27; `/usr/bin/java` is only a stub on macOS, `java/run.sh` uses `JAVA_HOME` or `/opt/homebrew/opt/openjdk`) and Maven 3;
- C#: .NET 11 SDK (`brew install dotnet`); no Java;
- C and C++: CMake, Ninja, pkg-config and `brew install mupdf qpdf libxml2 libxslt podofo poppler xerces-c pugixml freetype openjpeg jpeg-turbo little-cms2`; SaxonC-HE (official binary) and Kura (sources) are downloaded and pinned by `cpp/run.sh`, for macOS arm64 only;
- PHP: PHP 8.4 or newer as CLI, with the extensions listed in [`php/COVERAGE.md`](php/COVERAGE.md), Composer 2, and `pdfdetach` (poppler);
- curl, unzip, shasum and network access during `setup`.

On an Apple M4 Pro, in the run of 2026-12-07, which measured the 25 Go modules in every pass, the accuracy surveys took about ten minutes, the conformance cases about 25 minutes (18 minutes for TypeScript, @lucaapp/zugferd-ts taking 1.7 s per document), the timing measurements about 1 h 36 min (including 18 minutes for PHP, 16 for TypeScript, because of the slow validators, and 12 for Go), the allocations about 5 minutes and the CPU and memory pass about an hour; the Go campaign took about thirteen minutes. Run the measurements on an idle machine, on mains power or in high performance mode, lid open (`run.sh` prevents idle sleep with `caffeinate -i`, not lid-closed sleep): another process that keeps a core busy, or a sleep, skews the times.

## Measuring a local clone

Each library is measured at the version its bench pins (`go.mod`, `package.json`, `Cargo.toml`…). For Go, `GO_LOCAL` measures local clones instead, for any library, in both campaigns: a space-separated list of `module=dir` pairs, for example a branch before it is merged ([`go/local.sh`](go/local.sh)):

```bash
GO_LOCAL="github.com/speedata/einvoice=$HOME/src/einvoice" ./go/run.sh bench speedata-einvoice
```

## Method

The operations, the input files and the measurement rules are those of the Go bench: same bytes of the ZUGFeRD corpus (commit `84f8d8f`), same benchmark names (`Extract_*`, `Parse_*`, `ParseValidate_*`, `Write_*`, `Embed_*`, `CheckPDF_*`), result checked before any measurement.

The timing reproduces `go test -bench . -count 3 -benchtime 1s`: N grows in steps 1, 2, 5, 10… until a series lasts 1 s, then 3 series of N calls; the reported value is the median. Measurements run in process, on a single thread, with each language's monotonic clock. The "First call" column gives the duration of the very first call: lazy loading, compilation of the schematrons.

A separate pass, `resources`, measures the **CPU time** per operation (user + system, all threads of the process, over the same window as the timer) and the **peak resident memory** of a process that loads one library and runs one benchmark only, runtime included (details in [`PROTOCOL.md`](PROTOCOL.md)).

Allocations are counted separately (`./run.sh alloc`): after the same result check and a warm-up, a series of about 0.2 s gives the bytes allocated and the number of allocations of one call. Go takes them from `go test -benchmem`; Rust from a counting global allocator; Python from a `malloc` counter injected into the process ([`python/alloccount.c`](python/alloccount.c), with `PYTHONMALLOC=malloc`); TypeScript from the growth of the V8 heap, without a number of allocations, which V8 does not count. The Java, C#, C, C++ and PHP harnesses do not have a counter yet. The details are in [`PROTOCOL.md`](PROTOCOL.md#allocations).

For validation, each library applies the most complete rule set it has offline, without French rules (the corpus is German). Remote API clients, libraries that require a JVM outside the Java bench, and empty packages are left out; the reason is given in each `COVERAGE.md`.

The **conformance cases** ([`cases`](cases/README.md)) run each validating library, with the same adapter and rule set, on 561 valid and invalid documents, CII and UBL, whose expected verdict and rules come from a reference validator (the KoSIT validator for Germany), and give it a confidence score per country: 100 × √(S × D), S the share of valid cases accepted, D the mean detection of the expected rules. The rules of the harnesses are in [`PROTOCOL.md`](PROTOCOL.md#conformance-cases).

A **floor** is a generic library (PDF or XML) that knows nothing about Factur-X, wired in with a few lines in the adapter: it gives the minimum cost of an operation in the language. In C, there are only floors.

## Results of 2026-12-07

The results site, **[ritoon.github.io/invoice-bench](https://ritoon.github.io/invoice-bench/)**, shows the latest run on two pages, CPU time and memory, and compliance (confidence for Germany, accuracy on the corpus, enforced standards); it is rebuilt from the committed records on every push to `main` ([`site/`](site)).

The latest run of each campaign is described here and in [`go/README.md`](go/README.md#results-of-2026-12-07); `results/<date>/` and `go/results/<date>/` hold the raw outputs and the full tables, confidence by country included. The analysis of each campaign sits next to its results and says what changed since 2026-12-06: [`go/results/2026-12-07/ANALYSIS.md`](go/results/2026-12-07/ANALYSIS.md) for the Go campaign and its nine new modules, [`results/2026-12-07/ANALYSIS.md`](results/2026-12-07/ANALYSIS.md) for the cross-language campaign (variation between two runs at the same versions, CPU time and memory of the Go modules). The analyses of 2026-12-06 were written while these benches still took ZeRechnung as their subject, as a note at their top says. The sections below cover the nine languages.

One full run of both campaigns, on 2026-12-07 from 19:49 to 23:21 (local time, UTC+1), then a second measurement of three timing passes and of the CPU time and memory pass, from 23:25 to 01:12 (below). Every library is at the version of 2026-12-06 (commit `2437608`), and the nine Go modules added on 2026-12-07 are measured for the first time. Apple M4 Pro on mains power, high performance mode (`powermode 2`), Docker and Chrome closed. Go 1.27.4, Node 22.15.0, CPython 3.13.18, rustc 1.93.1, OpenJDK 27.0.1.1, .NET 11.0.0, Apple clang 21, PHP 8.6.0 without OPcache or JIT; full versions in [`results/2026-12-07/env.txt`](results/2026-12-07/env.txt). Full tables: [`results/2026-12-07/tables.md`](results/2026-12-07/tables.md).

**Go in this run.** Since 2026-12-07, the cross-language campaign measures every module of `go/libs` in every pass: the 25 Go modules (21 libraries and 4 floors) are in all the tables below, CPU time and memory included. The Go campaign of the same evening (`go/run.sh all`, 19:49 to 20:02) measured them too, for the Go tables of [`go/results/2026-12-07/tables.md`](go/results/2026-12-07/tables.md); per module, the timings of both campaigns differ by −6 to +11% (geometric mean of the benchmarks).

**Order of the passes, load, and what was measured again.** The Go campaign ran first, then the cross-language campaign: accuracy surveys from 20:02 to 20:12, conformance cases until 20:37, timings from 20:37 to 22:13, allocations until 22:18, CPU time and memory until 23:21. Bursts of load from other processes disturbed part of it: a load average up to 28 from 20:46 to 20:54, during the Go and TypeScript timings, and up to 19 from 22:40 to 22:57, during the CPU time and memory pass. Compared with 2026-12-06 at the same versions, five Go modules were up to 2.7 times slower (ZeRechnung 1.5 times on average), five TypeScript libraries up to 4.8 times, and, in the CPU time and memory pass, the Java libraries up to 8 times and the Rust ones up to 1.5 times on average. These outputs were set aside (they are not committed) and measured again into the same folder: the timings of Go, TypeScript and PHP from 23:25 to 00:11 (load average 2.5 to 5.5, except 10 to 12.5 from 23:59 to 00:02, during the PHP timings, when macOS ran its media analysis, `mediaanalysisd`), then the CPU time and memory pass of the nine languages from 00:11 to 01:12 (load average 2.8 median, 1.1 to 7.1). The timings of Python, Rust, Java, C#, C and C++ are those of the first pass, from 21:06 to 21:55 (load average 2.9 median, 9.0 at 21:09). In the end, every library is within 15% of 2026-12-06 on average over its benchmarks (in Go, of the Go campaign of 2026-12-06), except mahdiabderraouf/facturx-php (PHP, +21%, which runs a child process on every call) and two TypeScript writers measured on one benchmark, whose series are scattered (node-zugferd +40%, @e-invoice-eu/core +21%). The accuracy surveys and the conformance cases do not depend on the load.

The earlier runs remain as history: [`results/2026-12-06/`](results/2026-12-06/tables.md) (nine languages, one Go library in this campaign, with its [analysis](results/2026-12-06/ANALYSIS.md)), [`results/2026-11-22/`](results/2026-11-22/tables.md) (nine languages, two runs of the same day combined, with its [analysis](results/2026-11-22/ANALYSIS.md)) and [`results/2026-11-17/`](results/2026-11-17/tables.md) (Go, TypeScript, Python and Rust).

### Response time

For each operation, the three fastest libraries, all languages together, with their ratio to the fastest; then the fastest floor (generic PDF or XML library), which gives the minimum cost of the operation in its language.

| Operation | Fastest libraries | Fastest floor |
|---|---|---|
| XML extraction (149 KB PDF) | ZeRechnung (Go) 23.4 µs; Kura (C++) 27.6 µs (×1.2); einvoice-validator (Rust) 32.3 µs (×1.4) | qpdf (C++) 24.7 µs |
| XML extraction (1.1 MB PDF) | ZeRechnung (Go) 26.6 µs; Kura (C++) 32.7 µs (×1.2); einvoice-validator (Rust) 41.2 µs (×1.5) | qpdf (C) 32.6 µs |
| Parsing XML → model (13 KB) | ZeRechnung (Go) 17.9 µs; zugferd-rs (Rust) 25.0 µs (×1.4); pdf-invoice (Rust) 26.8 µs (×1.5) | pugixml (C++, DOM tree without an invoice model) 5.4 µs |
| Parsing XML → model (1.3 MB, base64 attachment) | john-wink/en16931-php (PHP) 637 µs; mcp-einvoicing-de (Python) and tiime/cross-industry-invoice (PHP) 690 µs (×1.1) | pugixml (C++) 237 µs |
| Validation, all libraries (13 KB) | ZeRechnung (Go) 24.5 µs; pdf-invoice (Rust) 27.0 µs (×1.1), 14 rules, 20 false positives out of 26; Balsoft (C#) 29.6 µs (×1.2) | System.Xml.Schema (C#, XSD only) 32.1 µs |
| Full EN 16931 validation (13 KB) | ZeRechnung (Go) 24.5 µs; pdf0 (Go) 131 µs (×5.3); einvoice-validator (Rust, CEN XSLT run in Rust) 485 µs (×20) | Saxon-HE + official CEN and KoSIT XSLT (Java) 482 µs |
| Writing model → XML (13 KB) | ZeRechnung (Go) 3.2 µs; audren (Go) 4.5 µs (×1.4), from a hand-built BASIC model; zugferd-rs (Rust) 7.2 µs (×2.2) | pugixml (C++) 3.2 µs |
| Embedding into a PDF with a classic xref table | pat-o-dev/factur-x (PHP) 17.3 µs, by incremental update; ZeRechnung (Go) 87.3 µs (×5.0); pdfa (Rust) 89.2 µs (×5.2). The first and the third fail on a host with an xref stream | MuPDF (C) 111 µs |
| Embedding into a PDF with an xref stream | ZeRechnung (Go) 89.8 µs; pdf-invoice (Rust) 175 µs (×1.9); zugferd-rs (Rust) 220 µs (×2.4) | MuPDF (C) 123 µs |
| Check of a hybrid PDF (149 KB) | zugferd-pdf (Python) 211 µs; OfficeIMO (C#) 261 µs (×1.2); @attestwire/en16931 (TS) 366 µs (×1.7). The checks differ in depth (below) | — |

Full EN 16931 validation (CEN schematrons, with or without KoSIT), the fastest library in each language, on the 13 KB XML:

| Language | Library | Time | First call | Valid flagged /26 |
|---|---|---|---|---|
| Go | ZeRechnung, compiled rules | 24.5 µs | — | 6 |
| Java | Saxon-HE + official XSLT | 482 µs (×20) | 616 ms | 6 |
| Rust | einvoice-validator (CEN XSLT run in Rust) | 485 µs (×20) | 24 ms | 2 |
| C# | SaxonCS-HE + official XSLT | 532 µs (×22) | 715 ms | 6 |
| TypeScript | @sweberdev/summand | 843 µs (×34) | 17 ms | 6 |
| C++ | SaxonC-HE + official XSLT | 862 µs (×35) | 270 ms | 6 |
| Python | saxonche + official XSLT | 906 µs (×37) | 132 ms | 6 |
| PHP | dealerweb/einvoice (CEN XSLT compiled to PHP) | 9.07 ms (×370) | 26 ms | 6 |

- **Fastest library per column**, out of 16 columns: ZeRechnung (Go) on 8 (extraction of the 149 KB and 1.1 MB PDFs, parsing 13 and 19 KB, validation of 13 KB, writing 13 and 19 KB, embedding into the host with an xref stream); pat-o-dev/factur-x (PHP) on 2 (validation of 1.3 MB, with a few hand-written rules; embedding into the host with a classic xref table); zugferd-pdf (Python) on 2 (check of both PDFs, container only); pdfa (Rust, the MINIMUM PDF, by byte search), Kura (C++, the EXTENDED PDF), john-wink/en16931-php (PHP, parsing 1.3 MB) and pdf-invoice (Rust, validation of 19 KB, 14 rules) on 1 each.
- **Floors**: pugixml (C++) parses faster than every library, since it only builds a DOM tree; on writing, it is level with the fastest library on 13 KB (3.2 µs) and slower on 19 KB (5.7 µs against 5.2 µs). qpdf (C++ and C) extracts the EXTENDED PDF faster than every library (23.8 and 26.3 µs, against 27.1 µs for Kura); on the three other PDFs, ZeRechnung, and pdfa on the MINIMUM PDF, are faster than every floor.
- **The Go modules added on 2026-12-07** enter no top three, except audren on writing, from a hand-built model (not comparable with the writes that start from a parsed invoice). jxsl13 comes fourth on the extraction of the 149 KB PDF (73.1 µs); the seehuhn floor embeds in 250 and 285 µs, after MuPDF among the floors.
- **Parsing the 1.3 MB XML**: the libraries that keep the base64 attachment as text are the fastest (john-wink/en16931-php, mcp-einvoicing-de with lxml); ZeRechnung, which decodes it (3.6 MB allocated per parse), takes 1.09 ms.
- **The PDF checks differ in depth.** zugferd-pdf (Python, 211 and 270 µs) only checks the container; @attestwire/en16931 (TS, 366 and 398 µs) and en16931 (Rust, 487 and 817 µs) check the container and the XML without reading the page content or the fonts; OfficeIMO (C#, 261 µs) checks the container, the XMP, the OutputIntent and the fonts, without validating the XML; ZeRechnung (Go, 553 and 658 µs) checks the container, the PDF/A requirements across the whole file (page content, fonts) and the XML; in Go, DCNWS takes 1.15 ms and pdf0 2.43 ms; Paniolo (Java), which hands the PDF/A check to veraPDF, 12.7 ms.
- The validators that run the official schematron cost from 0.5 ms to 99 ms per invoice, except @lucaapp/zugferd-ts (from 2.8 to 8.5 s). The slowest: mustang (Java) 12 ms, erechnung-validator (Rust) 33 ms, securibox (C#) 39 ms, @kontor-mcp/core (TS) 50 ms, vampire-php (PHP) 59 ms, @conformo/toolkit (TS) 72 ms, mcp-einvoicing-de (Python) 99 ms, which recompiles its XSLT on every call. Their first call compiles the stylesheets: from 17 ms (summand) to 2.1 s (KoSIT validator).
- Embedding: Mustang (Java) takes 5.3 ms (classic xref) and 5.4 ms (xref stream) (`ZUGFeRDExporterFromPDFA`, PDF saved without compression), Kura (C++) 11.4 and 11.3 ms (conversion to PDF/A-3b), Paniolo (Java) 14.1 and 13.2 ms (revalidation of the output PDF by veraPDF included).

### Allocations per call

Bytes allocated · number of allocations, for the library of each language that allocates the least among those that succeed (TypeScript: bytes only; Java, C#, C, C++ and PHP: no counter yet; Go: the 25 modules):

| Operation | Go | TypeScript | Python | Rust |
|---|---|---|---|---|
| Extraction (149 KB PDF) | ZeRechnung 36 KB · 187 | @sweberdev/summand 235 KB | mcp-einvoicing-de 186 KB · 1,553 | pdfa 36 KB · 18, byte search |
| Parsing (13 KB) | ZeRechnung 29 KB · 104 | @ekwo-ai/factur-x 164 KB | pycheval 374 KB · 3,302 | zugferd-rs 81 KB · 77 |
| Full EN 16931 validation (13 KB) | ZeRechnung 23 KB · 75 | @sweberdev/summand 3.1 MB | saxonche 322 KB · 752, GraalVM heap not counted | einvoice-validator 397 KB · 7,188 |
| Writing (13 KB) | ZeRechnung 8 KB · 1 | @stackforge-eu/factur-x 44 KB | pycheval 122 KB · 1,254 | core-invoice 24 KB · 396 |
| Embedding (host with xref stream) | ZeRechnung 219 KB · 328 | @ekwo-ai/factur-x 966 KB | mcp-einvoicing-de 3.3 MB · 4,854 | pdf-invoice 930 KB · 569 |
| Check (149 KB PDF) | ZeRechnung 154 KB · 818 | @attestwire/en16931 755 KB | zugferd-pdf 466 KB · 4,008, container only | en16931 1.5 MB · 3,832 |

- ZeRechnung (Go) allocates the fewest bytes on all six operations. On extraction, pdfa (Rust) allocates about as much (36 KB) in 18 allocations instead of 187, but fails on 72 of the 104 PDFs. In Go, the next ones are DCNWS on extraction (184 KB · 4,926) and the check (896 KB · 24,617), fX on parsing (53 KB · 1,165), gobl.xinvoice on writing from a parsed invoice (28 KB · 137; audren and surfeur, from hand-built models, 15 KB · 91 and 22 KB · 74), pdf0 on validation (67 KB · 1,462) and embedding (1.2 MB · 8,552, after the seehuhn floor, 969 KB · 992).
- pdf-invoice (64) and zugferd-rs (77) make fewer allocations than ZeRechnung to parse (104), but for nearly three times as many bytes (82 and 81 KB against 29 KB).
- Python and TypeScript allocate far more for the same operation: parsing 13 KB costs from 374 KB to 2.2 MB in Python, in thousands of allocations, and from 164 KB to 7.4 MB in TypeScript. The heaviest full validators allocate 151 MB (erechnung-validator, 850,719 allocations), at least 60.9 MB (@conformo/toolkit) and at least 13.2 GB (@lucaapp/zugferd-ts) per 13 KB invoice.

### CPU time and memory

`resources` pass, measured again from 00:11 to 01:12 on 2026-12-08, with a load average of 2.8 median (1.1 to 7.1): one process per library and per benchmark, one series of one second. In each language, the median wall-clock time of this pass is within 6% of that of the timing pass (−6% in PHP to +3% in Python). Full tables per operation in `tables.md` ("CPU time: …" and "Peak memory: …"). In Go, this pass now measures every module.

| Language | Libraries | Processes | Peak memory min. | median | max. | CPU / wall time median | max. |
|---|---|---|---|---|---|---|---|
| Go | 23 | 181 | 9.9 MiB | 25.2 MiB | 88.2 MiB | 129% | 319% |
| TypeScript | 13 | 119 | 64.8 MiB | 188 MiB | 514 MiB | 103% | 439% |
| Python | 8 | 69 | 40.7 MiB | 59.0 MiB | 385 MiB | 100% | 100% |
| Rust | 11 | 76 | 1.9 MiB | 7.4 MiB | 504 MiB | 100% | 112% |
| Java | 10 | 65 | 236 MiB | 571 MiB | 2,044 MiB | 125% | 348% |
| C# | 13 | 111 | 70.9 MiB | 91.4 MiB | 510 MiB | 100% | 444% |
| C | 3 | 18 | 2.2 MiB | 5.8 MiB | 11.6 MiB | 100% | 100% |
| C++ | 7 | 40 | 1.7 MiB | 9.1 MiB | 279 MiB | 100% | 100% |
| PHP | 19 | 138 | 31.8 MiB | 42.8 MiB | 1,155 MiB | 100% | 100% |

Without the Go series at `GOMAXPROCS=1` or the two PHP libraries that spawn child processes; in Go, without speedata, the extractions and one embedding of pdfcpu, and the `encoding/xml` floor, whose benchmarks do not report a CPU time (see [Known specifics](#known-specifics)). Peak memory: maximum resident set size (max RSS) of the process, runtime included. CPU / wall time: 100% = one core busy during the timed series.

Per operation, the fastest Factur-X library of each language in this pass (a floor if there is none); for validation, the fastest one that applies the full EN 16931 schematron. In each cell: CPU time per operation, its share of wall-clock time, peak memory of the process.

| Language | Extraction (149 KB) | Parsing XML → model (13 KB) | Full EN 16931 validation (13 KB) | Embedding (host with xref stream) | PDF check (149 KB) |
|---|---|---|---|---|---|
| Go | ZeRechnung: 37.1 µs (151%), 26.2 MiB | ZeRechnung: 25.1 µs (152%), 24.1 MiB | ZeRechnung: 30.8 µs (129%), 25.0 MiB | ZeRechnung: 158 µs (188%), 28.7 MiB | ZeRechnung: 615 µs (111%), 27.5 MiB |
| Go, `GOMAXPROCS=1` | ZeRechnung: 28.0 µs (99%), 23.0 MiB | ZeRechnung: 22.7 µs (99%), 22.1 MiB | ZeRechnung: 30.0 µs (100%), 22.1 MiB | ZeRechnung: 108 µs (98%), 23.5 MiB | ZeRechnung: 621 µs (100%), 26.2 MiB |
| TypeScript | @attestwire/en16931: 190 µs (101%), 141 MiB | @ekwo-ai/factur-x: 74.4 µs (99%), 101 MiB | @sweberdev/summand: 1.12 ms (115%), 154 MiB | @fin.cx/einvoice: 628 µs (115%), 294 MiB | @attestwire/en16931: 405 µs (102%), 147 MiB |
| Python | mcp-einvoicing-de: 80.3 µs (100%), 96.1 MiB | pycheval: 239 µs (100%), 43.8 MiB | saxonche + XSLT: 1.07 ms (96%), 215 MiB | mcp-einvoicing-de: 633 µs (100%), 98.3 MiB | zugferd-pdf: 218 µs (99%), 41.6 MiB |
| Rust | einvoice-validator: 34.3 µs (100%), 3.1 MiB | zugferd-rs: 24.7 µs (100%), 6.7 MiB | einvoice-validator: 487 µs (100%), 27.0 MiB | pdf-invoice: 177 µs (104%), 9.1 MiB | en16931: 511 µs (100%), 5.9 MiB |
| Java | Paniolo: 114 µs (101%), 350 MiB | imixs-e-invoice: 70.5 µs (100%), 543 MiB | Saxon-HE + XSLT: 1.71 ms (348%), 589 MiB | Mustang: 8.51 ms (159%), 326 MiB | Paniolo: 18.7 ms (170%), 621 MiB |
| C# | Balsoft: 78.4 µs (100%), 75.9 MiB | Balsoft: 27.9 µs (100%), 78.6 MiB | SaxonCS-HE + XSLT: 523 µs (100%), 142 MiB | Balsoft: 877 µs (109%), 86.5 MiB | OfficeIMO: 225 µs (100%), 98.2 MiB |
| C | qpdf (floor): 26.7 µs (100%), 3.5 MiB | libxml2 (floor): 52.2 µs (100%), 2.7 MiB | — | MuPDF (floor): 115 µs (100%), 11.3 MiB | — |
| C++ | Kura: 27.2 µs (100%), 4.4 MiB | pugixml (floor): 5.1 µs (100%), 1.7 MiB | SaxonC-HE + XSLT: 809 µs (100%), 223 MiB | Kura: 11.3 ms (100%), 10.3 MiB | Kura: 1.36 ms (100%), 4.7 MiB |
| PHP | quittio/core: 70.5 µs (100%), 37.7 MiB | tiime/cross-industry-invoice: 223 µs (100%), 41.2 MiB | dealerweb/einvoice: 7.43 ms (100%), 53.3 MiB | intragile/php-einvoicing: 624 µs (100%), 40.0 MiB | — |

- **Go uses more than one core**: 129% of wall-clock time median over the Go processes, up to 319% for the pdfkit floor, which decodes the streams of the PDF in parallel (papierleicht 302%, litho 283%). The measured thread is alone, but Go's concurrent garbage collector works on other cores (`GOMAXPROCS` is 14 on this machine). ZeRechnung uses from 109 to 193%, 152% median; limited to one core, it uses up to 35% less CPU (3% more on the check of the 1.1 MB PDF) for a wall-clock time 13 to 54% longer: 28 µs per extraction, 23 µs per parse, 30 µs per validation, 4.5 µs per write, 108 µs per embedding.
- **Single-threaded runtimes stay at 100%**: Python, PHP, C, C++ and Rust; in Rust, lopdf keeps a rayon thread next to the measured thread (up to 112% for pdf-invoice and zugferd-rs).
- **JVM**: 125% median, up to 348% (Saxon-HE on a validation of the 13 KB XML; 241% for imixs-e-invoice on a parse of the 19 KB XML, 223% for Mustang on validation). In a fresh JVM, JIT compilation and the G1 garbage collector are still running during the one-second series; in the `bench` pass, with a warm JVM, PDFBox is at 101 or 102%.
- **.NET**: 100% median. ZUGFeRD-csharp goes up to 444% on embedding: on every call, about twenty threads of the .NET pool look for fonts in the system folders.
- **Node**: 103% median; @stafyniaksacha/facturx goes up to 420 and 439% on writing, with the V8 threads.
- **Peak memory in Go: 9.9 to 88 MiB**, 25 MiB median, runtime included: from taha on the extraction of the MINIMUM PDF to papierleicht on the validation of the 1.3 MB XML. ZeRechnung takes 23 to 32 MiB depending on the operation (21 to 30 MiB on one core). Go stands above Rust, C and C++ (1.7 to 13 MiB, excluding validators and the 1.3 MB XML), below Python (at least 41 MiB, 59 median) and PHP (at least 32 MiB, 43 median), and far below Node (65 to 514 MiB), .NET (71 to 510 MiB) and the JVM (236 MiB to 2.0 GiB).
- **Java**: the peak mostly measures the size of the G1 heap, not the live data. With the default options, the maximum heap is a quarter of the machine's memory (6 GiB here) and G1 grows it under allocation pressure: PDFBox keeps about 2 MB live and peaks at 589 MiB on an extraction. The KoSIT validator reaches 2.0 GiB on the 1.3 MB XML, Mustang 1.8 GiB on extraction and on a parse.
- **Validating with the official XSLT costs 142 to 223 MiB** in C#, Python and C++ (Saxon), and 589 MiB in Java, where the G1 heap grows; einvoice-validator (Rust) takes 27 MiB and ZeRechnung (Go) 25 MiB.
- **Other peaks**: quittio/core (PHP) 1.1 GiB when parsing the 1.3 MB XML (766 MiB on 2026-12-06: this peak varies from one run to the next, 1.1 GiB too in the set-aside pass), @stafyniaksacha/facturx (TS) 514 MiB, En16931 (C#) 510 MiB on the 1.3 MB XML, erechnung-validator (Rust) 504 MiB, mcp-einvoicing-de (Python) 385 MiB.
- **Child processes**: mahdiabderraouf/facturx-php and php-erechnung-toolkit run `pdfdetach` (poppler) on every extraction; a call takes about 21 and 23 ms, almost all of it in the child process, whose CPU and memory are not counted (marked † in `tables.md`).
- **A fresh process does not always run at the same speed** as the `bench` pass: in .NET, several libraries are 2 to 3.4 times slower in a one-second process (tiered compilation not finished); Paniolo, alone in its process, parses the 1.3 MB XML twice as fast (2.8 ms against 6.0 ms).

### Accuracy on the corpus

Of the 26 valid CII XML files of the corpus, the official schematrons (CEN EN 16931 1.3.17 and KoSIT XRechnung) flag 6: BR-CL-25 twice, CII-SR-465 four times on the XRECHNUNG examples. CII-SR-465 is a warning in the CEN artifacts; the KoSIT configuration raises it to an error. A validator faithful to CEN alone therefore flags 2. These counts are the same as on 2026-11-22.

| Flagged | Libraries |
|---|---|
| 6, like the reference | Go: papierleicht, pdf0, ZeRechnung; TypeScript: @conformo/toolkit, @sweberdev/summand, en16931 (without telling warnings from errors); Python: saxonche + official XSLT; getafix too, but through 6 parsing exceptions; Rust: erechnung-validator; Java: KoSIT validator, Saxon-HE + official XSLT, Paniolo; C#: SaxonCS-HE + official XSLT, pax.XRechnung.NET and Securibox, but for other reasons (pax.XRechnung.NET: a FeRD rule on 2 files and the rejection of the 4 XRECHNUNG files; Securibox: CII-SR-465 and code list checks instead of BR-CL-25); C++: SaxonC-HE; PHP: dealerweb/einvoice, intragile/php-einvoicing, vampire-php, quittio/core |
| 2, like CEN alone | DCNWS and speedata (Go), @attestwire/en16931, @kontor-mcp/core, mcp-einvoicing-de, einvoice-validator, en16931 (Rust), Mustang, phive, International.EInvoicing, Antiphon, En16931 (C#), pat-o-dev/factur-x |
| 1 to 5 | php-erechnung-toolkit and jxsl13 (Go) (1), @ekwo-ai/factur-x (3, IBAN keys), ZUGFeRD-csharp (3), angelo (Go, 4), atgp/factur-x, tiime/factur-x and facturx-php (4, Factur-X XSD only), Balsoft (5) |
| 7 to 26, false positives | core-invoice (7), zugferd-rs (7), @lucaapp/zugferd-ts (8), kanjo (Go, 9), @stafyniaksacha/facturx (12), FacturXDotNet (15), taha (Go, 15), factur-x Rust (17), factur-x-kit (18), gobl.cii and gobl.de (Go, 20), pdf-invoice (20), andee (Go, 22), OfficeIMO (23), gobl.xinvoice (Go, 25), fX and gobl.peppol (Go, 26), invoice4j (26) |
| 0 | @stackforge-eu/factur-x, @fin.cx/einvoice, factur-x (Python), drafthorse, ph-cii, horstoeko/zugferd, horstoeko/invoicesuite, easybill/zugferd-php, john-wink/en16931-php, stann/factur-x, pn-invoice; the XSD floors (System.Xml.Schema, libxml2, Xerces-C, ext-dom) |

All 104 hybrid PDFs are extracted by most of the libraries that can extract, floors included. The others: ZUGFeRD-csharp and MuPDF 103, pdf-invoice 101, @stafyniaksacha/facturx, atgp/factur-x and facturx-php 100, gopdfattach (Go) 97, horstoeko/invoicesuite 92 (88 on 2026-11-22), andee, angelo, dotwave, fX, kanjo and the pdfcpu floor (Go) 75 (they refuse the 29 ZUGFeRD 2.0 PDFs of intarsys), Securibox 74, FacturXDotNet and tiime/factur-x 70, pycheval 65, taha (Go) 48, pdfa 32, pat-o-dev/factur-x 1.

### Confidence by country

Conformance cases of [`cases`](cases/README.md), run on 2026-12-07 from 20:12 to 20:37, all nine languages, with the library versions of this campaign. Each library validates 561 documents (EN 16931 and XRechnung 3.0.2, CII and UBL) with the adapter and rule set of the survey; the expected verdicts and rules are those of the KoSIT validator 1.6.3 with the XRechnung 3.0.2 configuration of 2026-08-31. Score out of 100: 100 × √(S × D), S the share of the 208 valid cases accepted, D the mean detection of the 247 expected rules (1 raised, 0.5 rejected otherwise, 0 accepted); Germany is the mean of the four parts. Per part, counts and rules raised by family: [`results/2026-12-07/tables.md`](results/2026-12-07/tables.md).

| Germany | Libraries |
|---|---|
| 100 | KoSIT validator (the reference), Paniolo (Java); dealerweb/einvoice, intragile/php-einvoicing, vampire-php (PHP); Saxon with the official XSLT in Java, Python, C# and C++; ZeRechnung (Go) ‡ |
| 90 to 99 | @conformo/toolkit, @kontor-mcp/core, phive (99); @sweberdev/summand (95); erechnung-validator, pdf0 (Go) (93); International.EInvoicing, mcp-einvoicing-de, Mustang (92) |
| 70 to 89 | en16931 (Rust, 88), einvoice-validator (82), DCNWS (Go, 81), john-wink/en16931-php (79), @attestwire/en16931 (78), jxsl13 (Go, 77), en16931 (TS, 73) |
| 50 to 69 | Balsoft (67), En16931 (C#) and papierleicht (Go) (63), kanjo (Go, 61), Antiphon (55), core-invoice and pn-invoice (53), OfficeIMO (51) |
| 20 to 49 | @lucaapp/zugferd-ts (45), quittio/core (40), andee (Go, 37), zugferd-rs (32), @fin.cx/einvoice (27), horstoeko/invoicesuite and ZUGFeRD-csharp (24), pat-o-dev/factur-x (22), Securibox, taha (Go) and the ext-dom floor (20) |
| 1 to 19 | the libraries that stop at the schema: factur-x (Python, 18), @stackforge-eu/factur-x, drafthorse, easybill/zugferd-php (14), stann/factur-x (15), atgp/factur-x, tiime/factur-x, facturx-php (7), and the XSD floors (System.Xml.Schema 12, libxml2 and Xerces-C 11); getafix (17), horstoeko/zugferd and @ekwo-ai/factur-x (15), factur-x (Rust, 13), angelo and gobl.de (Go, 11), FacturXDotNet (10), php-erechnung-toolkit and pdf-invoice (8), gobl.cii (Go, 7), @stafyniaksacha/facturx (6), ph-cii (5), gobl.xinvoice (Go, 4) |
| 0 | factur-x-kit, fX and gobl.peppol (Go), invoice4j, pax.XRechnung.NET: they reject every valid case |

‡ All the invalid cases, and 122 of the 208 valid ones, are mutation cases from ZeRechnung's own tests: it was written against them, the other libraries were not. Its score is an upper bound, not comparable with the others ([selection bias](cases/README.md#limits)).

- **Since 2026-12-06, one score changed**, gobl.de's (24 → 11), at the same version: its adapter now reports one entry per GOBL fault, as for the other libraries, instead of joining them into one message ([`go/README.md`](go/README.md#known-specifics)). Every other library kept its version and its score.
- **The Go libraries added on 2026-12-07**: jxsl13 scores 77 (EN 16931: 84 in CII, 63 in UBL; XRechnung: 85 and 75); it raises the BR-DE and Peppol rules but few BR-CL and BR-DEC rules, and both its rule packs refuse the Extension and CVD documents. The GOBL libraries apply GOBL's own rules, which reject the test VAT identifiers of the cases: gobl.cii 7, gobl.xinvoice 4, gobl.peppol 0. audren, surfeur and xinv do not validate, and the seehuhn and pdfkit floors only read and write PDF.
- **The official rules, run whole, score 100**: the KoSIT validator, Paniolo (KoSIT configuration), the Saxon floors (official XSLT and the KoSIT levels), and three PHP libraries that bring the same artifacts to PHP: dealerweb/einvoice (XSLT compiled to PHP), intragile/php-einvoicing (schematron precompiled to PHP), vampire-php (its own XPath 2.0 interpreter). The Saxon floors, which have no schema check, accept 17 of the 63 schema-only cases and still round to 100: the schema counts as one rule of each part.
- **The most downloaded libraries stop at the schema** and score 7 to 18: @stackforge-eu/factur-x, factur-x (Python), atgp/factur-x, drafthorse, horstoeko/zugferd; atgp/factur-x, tiime/factur-x and facturx-php also refuse the XRechnung identifier (BT-24), hence 0 on both XRechnung parts.
- **A syntax the library does not read counts 0**: the libraries that read CII only (Factur-X and ZUGFeRD libraries, getafix, Securibox, FacturXDotNet, taha and angelo in Go…) are capped near 50; Antiphon validates UBL in separate packages, not measured (16 and 10 on the UBL parts).
- **National rules applied to every document**: quittio/core runs its German VAT law checks (DE-USTG) on plain EN 16931 invoices and rejects most of the valid ones (23 and 0 on the EN 16931 parts); andee (Go) applies the BR-DE rules to every document (0 on both EN 16931 parts); Securibox rejects every valid XRechnung CII case on its code lists.
- **BR-CO-25**, which no CEN artifact checks, is applied by @kontor-mcp/core, en16931 (Rust), john-wink/en16931-php, quittio/core, pat-o-dev/factur-x, getafix, and kanjo, gobl.de and gobl.cii in Go: they reject the valid EN 16931 CII cases, whose base document has a positive amount due without due date or payment terms. These rejections are not counted against them (see [`cases`](cases/README.md#the-score)).
- The adapters of en16931 (TS), @lucaapp/zugferd-ts, einvoice-validator, zugferd-rs, intragile/php-einvoicing, phive, of the Saxon floors and of the XSD floors send a UBL document to the library's UBL rules; the CII path the benchmarks time is unchanged (notes in each `COVERAGE.md`).

### Enforced standards

Surveyed in the libraries' code, not in their README (files and lines in each `COVERAGE.md`). A selection: the most downloaded and the most complete in each language. The last row, ZeRechnung, is its author's own rating, not a reading of its code by someone else; the Go libraries are rated by reading their code in [`go/COVERAGE.md`](go/COVERAGE.md#coverage-matrix), on another grid.

| Library | Language | XSD | EN 16931 (CII) | Factur-X profiles | BR-FR | BR-DE (XRechnung) | Peppol BIS 3 in CII | PDF/A-3 container | UBL |
|---|---|---|---|---|---|---|---|---|---|
| @stackforge-eu/factur-x (94,000/week) | TS | Factur-X 1.09 | no | XSD only | no | no | no | no | no |
| @e-invoice-eu/core (63,000/week) | TS | no | no (generation) | generation | no | generation | no | no | writing |
| @conformo/toolkit | TS | yes | CEN 1.3.17 (SaxonJS) | XSD only | Flux 2, if `country: "FR"` | KoSIT 3.0.2 | UBL only | partial | yes |
| @sweberdev/summand | TS | yes | CEN 1.3.16 | XMP compared with BT-24 | no | KoSIT 2.6.0 | no | partial | validation |
| @stafyniaksacha/facturx | TS | Factur-X 1.09 | through the Factur-X 1.09 schematron (SaxonJS) | yes, without severities | no | no | no | no | no |
| factur-x, Akretion (411,000/month) | Python | Factur-X 1.09 | only through a Saxon HTTP server | XSD; schematron through a server | 124 rules, through a server | no | no | no | parsing, writing |
| drafthorse (157,000/month) | Python | Factur-X 1.0.07 | no | XSD only | no | no | no | no | no |
| mcp-einvoicing-de | Python | no | FeRD 1.09.2 or CEN 1.3.16 (saxonche) | yes (saxonche) | no | KoSIT 3.0.2 | no | no | yes |
| en16931 + en16931-formats (9,700 downloads) | Rust | no | CEN 1.3.17 rewritten, 447 of the 522 CII-SR and CII-DT | partial | no | KoSIT 2.6.0 | yes, 3.1.0 | partial | yes |
| einvoice-validator | Rust | yes | CEN 1.3.17 XSLT run in Rust | only with the `fetch` feature (download) | same | same | same | no | validation |
| erechnung-validator | Rust | yes | CEN 1.3.16 | Factur-X 1.09.2, 5 profiles | no | KoSIT 3.0.2 | no | no | validation |
| zugferd-rs | Rust | Factur-X 1.09.2 | partial (XPath 1.0) | XSD | no | no | no | 21 veraPDF rules | yes |
| Mustang (Java) | Java | Factur-X 1.09.2 | through the Factur-X EN16931 schematron | 5 profiles (Factur-X 1.09.2) | Flux 2 1.3.0, between French companies | KoSIT 2.4.0 | no | veraPDF, XMP, attachment | parsing |
| phive + phive-rules | Java | CII D16B, Factur-X 1.09.2 | CEN 1.3.17 XSLT (phoxtrot) | 5 profiles (ZUGFeRD 2.5.2) | separate package | KoSIT 2.6.0, phive's own levels | separate package | no | validation |
| KoSIT validator | Java | CII D16B | CEN 1.3.16 XSLT | no | no | KoSIT 2.6.0, KoSIT levels | no | no | validation |
| Paniolo | Java | CII D16B, Factur-X 1.09.2 | CEN 1.3.16 XSLT (KoSIT configuration) | 5 profiles | EXTENDED-CTC-FR profile only | KoSIT XRechnung 3.0.2 configuration | no | veraPDF, XMP, relationship | parsing, writing |
| ZUGFeRD-csharp (1.8 M downloads) | C# | no | totals recomputed | parsing and writing, without rules | no | no | no | no | XRechnung UBL |
| International.EInvoicing | C# | CII D16B | CEN 1.3.16, in-house engine | not offline | not loaded | partial (52 assertions) | separate package | no | yes |
| Antiphon (commercial) | C# | CII D16B | CEN 1.3.17 precompiled | generation only | no | KoSIT 2.6.0, without levels | separate package | no | separate packages |
| Kura | C++ | no | no | profile inferred for the XMP | no | no | no | partial (payload, /AF, XMP) | no |
| horstoeko/zugferd (1.25 M/month) | PHP | Factur-X, 5 profiles | not offline (KoSIT through Java) | XSD only | no | KoSIT through Java only | no | veraPDF through Java only | no |
| dealerweb/einvoice | PHP | CII D16B, UBL | CEN 1.3.16 XSLT compiled to PHP | FeRD 1.09.2 schematron | FNFE-MPE 1.4.0 (option) | XRechnung 3.0.2, KoSIT levels | BIS 3.0.21 rewritten | no | yes |
| intragile/php-einvoicing | PHP | CII D16B | CEN 1.3.16 schematron precompiled to PHP | Factur-X 1.09.2 schematron | FNFE-MPE 1.4.0.04, not installed | XRechnung 2.6.0, KoSIT levels | not installed | no | yes |
| ZeRechnung (self-rated) | Go | Factur-X 1.09.2, CII D16B (XRECHNUNG), UBL 2.1 | 793 assertions, CEN 1.3.17 | 544 rules (schematrons 1.09 and 1.09.2) | FNFE-MPE 1.4.0.04 | KoSIT 3.0.2, Leitweg-ID and GEBA | 3.0.21 (90 assertions) | 69 container checks, page content and fonts read; partial conversion | parsing, writing, EN 16931, BR-FR, BR-DE, Peppol validation |

Among the libraries rated by reading their code, none combines the full EN 16931 rules, the Factur-X profile rules, the French rules, the German rules, Peppol in CII and the container check; ZeRechnung's author rates it as covering all of them. The closest, in the eight languages other than Go:

- **dealerweb/einvoice** (PHP): CEN, FeRD, KoSIT, BR-FR as an option, Peppol rewritten, UBL; no PDF container check; 7.5 ms per validation.
- **Paniolo** (Java): CEN, KoSIT, Factur-X schematrons, veraPDF for the container; BR-FR for the EXTENDED-CTC-FR profile only, no Peppol; 0.8 ms per validation, 11 ms per PDF check.
- **@conformo/toolkit** (TS): CEN, KoSIT and BR-FR, UBL, PDF/A-3 creation; no Factur-X profile schematron, Peppol in UBL only, depends on SaxonJS (Saxonica license); 71 ms per validation.
- **erechnung-validator** (Rust): CEN, KoSIT and Factur-X schematrons for the 5 profiles; no BR-FR, no Peppol, no container, no parsing into a model; 31 ms.

The most downloaded libraries do not validate the business rules: @stackforge-eu/factur-x, factur-x (Python), atgp/factur-x and horstoeko/zugferd offline stop at the XSD; ZUGFeRD-csharp recomputes the totals; @e-invoice-eu/core and node-zugferd only generate.

**PDF/A-3 conversion** of the host PDF is done by zugferd-rs, @lucaapp/zugferd-ts, @conformo/toolkit and Kura (mcp-einvoicing-de adds an sRGB OutputIntent), and in Go by litho (remediation) and ZeRechnung (partial, it rejects what would require a PDF engine, such as embedding a font); the bench does not measure it. Mustang and Paniolo hand the PDF/A check to **veraPDF**, the reference tool; litho, pdf0 and ZeRechnung, in Go, have their own checks. Several libraries parse, write and validate the **UBL** syntax too (@conformo/toolkit, en16931, zugferd-rs, mcp-einvoicing-de, @lucaapp/zugferd-ts, and in Go DCNWS, kanjo, speedata, ZeRechnung…); the benchmarks only measure CII, the conformance cases also UBL.

## Known specifics

- **pdfa (Rust)** extracts by byte search: 494 ns on the MINIMUM PDF, 36 KB in 18 allocations on the 149 KB PDF, but only 32 PDFs out of 104.
- **Securibox (C#)** fails on `Extract_Extended` in the `bench` pass ("Schema namespace URI and prefix mismatch", XMP exception) but succeeds in the `resources` pass, alone in its process: the failure depends on the benchmarks already run in the process.
- **erechnung-validator** appears in `CheckPDF` with `beide_pdf`, its own function, which extracts and validates the XML without checking the container.
- **@stafyniaksacha/facturx** fails on any host whose trailer has an `/ID`, like both hosts of the bench. **OfficeIMO (C#)** and the PHP embedders, except dealerweb/einvoice and intragile/php-einvoicing, fail on the host with an xref stream, like pdfa (Rust); andee, kanjo and surfeur (Go) return a PDF that cannot be read back from that host. **FacturXDotNet** fails on both hosts: its CII reader rejects the Small XML (`schemeID` of the seller's tax identifier).
- **Hand-built models** for `Write_Small` when the library cannot parse CII: @stackforge-eu/factur-x, @e-invoice-eu/core, node-zugferd, @ekwo-ai/factur-x, zugferd-pdf, erechnung, zugferd (Rust), audren and surfeur (Go). Their `Write_Lines` is not measured.
- **One process per benchmark** in TypeScript, Python and PHP: "First call" there is a cold call. In Rust, Java, C#, C and C++, one process per library: in Java and C#, the first call therefore includes class loading and JIT compilation.
- **CPU time in Go**: the benchmarks of speedata, the three extractions and the embedding into the host with an xref stream of pdfcpu, and the `encoding/xml` floor do not call the CPU helper of the Go harness (`FX_CPU`, [`go/harness`](go/harness/harness.go)): the `resources` pass runs them, but they report no CPU time and are missing from the CPU time and peak memory tables (23 of the 25 Go modules, 181 processes).
- **Go modules added on 2026-12-07**: jxsl13 does not run `ParseValidate_Large` (the 1.1 MB base64 attachment exceeds the 1 MB per text node limit of its bounded API); gobl.xinvoice panics on 3 conformance cases, recorded as errors; surfeur, like andee and kanjo, fails `Embed_Small` (above). Details in [`go/README.md`](go/README.md#known-specifics).
- **The host PDFs were fixed on 2026-11-22.** `host.pdf` and `host_classic.pdf` (written by `TestMakeHost` and `TestMakeHostClassic` in `go/libs/pdfcpu-pdfcpu`) had lost their `/EmbeddedFiles` tree, but their catalog kept in `/AF` the file specification of the old `factur-x.xml`, with its stream, and their XMP the Factur-X schema. Paniolo (Java), en16931 (Rust), intragile/php-einvoicing and pat-o-dev/factur-x (PHP) refused to embed a second invoice into them; Mustang (Java) and Kura (C++) left two in `/AF`. They are now PDF/A-3 documents with no attachment, no `/AF` and no Factur-X XMP, which `TestHostsStrict` checks, and both embedding benchmarks were measured again in every language. Effects:
  - Paniolo, en16931 and intragile/php-einvoicing embed into both hosts, pat-o-dev/factur-x into the host with a classic xref table (it does not read xref streams);
  - Mustang and Kura produce a single `factur-x.xml`; Kura's PDF still has no `/Params /ModDate` on the attachment stream, and neither has pat-o-dev/factur-x's (the outputs were inspected with ZeRechnung's check, which flags them PDF-18, and PDF-08 for pat-o-dev/factur-x);
  - several embedders are much faster on these hosts: @ekwo-ai/factur-x and @fin.cx/einvoice go from 1.9–2.5 ms to 0.54–0.61 ms, Kura from 25 to 12.4 ms on the host with a classic xref table; ZeRechnung (Go) allocates 226 KB in 376 allocations instead of 245 KB in 456 on the host with an xref stream, for a slightly shorter time (93.1 µs against 96.7 µs; 91.5 µs against 96.2 µs on the host with a classic xref table);
  - the PoDoFo harness assumed an `/AF` in the host; it was fixed.

  Like the Small PDF they come from, the hosts have no OutputIntent: the PDFs produced by the embedders that do not add one have none either (a warning for PDF/A checkers).
- **Java**: Mustang's `Extract` includes parsing into the model (no raw extraction API). Mustang and phive apply their own severity levels and leave CII-SR-465 as a warning. No JVM options: the 512 MiB stack comes from a thread created by the harness.
- **C#**: the programs run through `dotnet <dll>` (the apphost does not find a Homebrew .NET without `DOTNET_ROOT`); invariant culture set in the code (`InvariantGlobalization` breaks SaxonCS); 256 MiB stack for the official XSLT. Antiphon is closed commercial software, measured under an evaluation license.
- **C and C++**: `CLOCK_UPTIME_RAW` clock on macOS (the one behind `Instant` in Rust), because `CLOCK_MONOTONIC` advances there in steps of 1 µs. The floors do not add an OutputIntent and do not convert to PDF/A; Kura converts to PDF/A-3b, hence its 11.4 ms per embedding on both hosts. libxslt only does XSLT 1.0: the official XSLT (XSLT 2.0) do not compile with it.
- **PHP**: PHP CLI as installed, OPcache off (`opcache.enable_cli=0`), hence no JIT; `memory_limit=4G` and `zend.assertions=-1` passed through `PHP_OPTS`. No XSLT 2.0 engine is usable in PHP 8.6 (ext-xsl is XSLT 1.0, the SaxonC 13.1.1 extension does not compile with PHP 8.6): the full validators are rewrites in PHP. FPDI's free parser does not read xref streams, hence the `Embed_Small` failures of the FPDI or mPDF embedders. The installation passes `--no-scripts --no-plugins`.
- **Installation**: `npm ci --ignore-scripts` (the postinstall of @fin.cx/einvoice downloads unpinned schematrons), Python wheels only (except `tagic`, pure Python, reviewed), `cargo build --ignore-rust-version` for einvoice-validator, `RAYON_NUM_THREADS=1` for lopdf.
- **Allocations**: the Python counter does not see the memory that a library manages itself through `mmap`, like the GraalVM heap of saxonche, whose figures are underestimated. In TypeScript, "≥" means that a garbage collection ran during the series: the `ArrayBuffer`s it freed are missing, the value is a minimum.

## History

These benches lived in the ZeRechnung repository, under `bench/`, until 2026-11-22 (ritoon/zerechnung#114). Their git history was kept, and the pull request numbers in the old commit messages refer to ritoon/zerechnung. The raw outputs produced before the move show the module paths `github.com/ritoon/zerechnung/bench/…`; the report tools still read these outputs. The harness notes in the committed multi-language records were written in French and were translated into English afterwards, without touching the measurements; all the tables were regenerated from these records.

Until ritoon/invoice-bench#4, the Go bench lived in `ecosystem/` and the eight other languages in `polyglot/`, with the protocol, the campaign script, the report tool and the results.

The analysis of the campaigns of 2026-11-22 and the notes on the Go libraries (list, coverage matrix, rules behind the accuracy surveys) were published on the ZeRechnung wiki, in French, until ritoon/zerechnung#223. They were translated into [`go/results/2026-11-22/ANALYSIS.md`](go/results/2026-11-22/ANALYSIS.md), [`results/2026-11-22/ANALYSIS.md`](results/2026-11-22/ANALYSIS.md) and [`go/COVERAGE.md`](go/COVERAGE.md); the wiki pages now point here.

## Licenses

The code in this repository is under the MIT license ([LICENSE](LICENSE)). The benches download third-party libraries under their own licenses; they are installed by `run.sh setup` and only used by the benches. The Go libraries are listed in the Licenses section of [`go/README.md`](go/README.md#licenses). In the other languages, some have restrictive licenses:

- AGPL-3.0: pdf-invoice (Rust), MuPDF (C), Kura (C++), php-erechnung-toolkit and php-pdf-toolkit (PHP);
- GPL: poppler (C++), vampire-php (PHP), veraPDF (GPL-3.0 or MPL-2.0, pulled in by Mustang and Paniolo in Java);
- LGPL: PoDoFo (C++), smalot/pdfparser (PHP);
- EUPL-1.2: @stackforge-eu/factur-x, En16931 (C#), intragile/einvoicing-rules-en16931 (PHP), CEN artifacts;
- MPL-2.0: saxonche, Saxon-HE (Java), SaxonCS-HE (C#), SaxonC-HE (C++); Saxonica license: SaxonJS, used by @conformo, @kontor-mcp and @stafyniaksacha;
- closed commercial license: Antiphon (C#), measured under an evaluation license (free, no key, "to evaluate before purchase"); the C# bench pins PDFsharp 6.2.4 and 7.0.0-preview-1 (International.EInvoicing, Balsoft, Antiphon, Securibox, floor), MIT versions: PDFsharp 6.5.0 and later, and 7.0.0-preview-2, are AGPL-3.0;
- no declared license: stann/factur-x (PHP).

The ZUGFeRD corpus (Apache-2.0) and the official artifacts downloaded by the Python, Java, C# and C++ benches (CEN 1.3.17, KoSIT schematron 2.6.0 and XRechnung configuration) are downloaded and verified, not versioned.
