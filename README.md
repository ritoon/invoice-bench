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

On an Apple M4 Pro, in the run of 2026-12-06, which measured one Go library in this campaign, the accuracy surveys took about ten minutes, the conformance cases about 25 minutes (19 minutes for TypeScript, @lucaapp/zugferd-ts taking 1.7 s per document), the timing measurements about 1 h 28 min (including 18 minutes for PHP and 16 for TypeScript, because of the slow validators), the allocations about 5 minutes and the CPU and memory pass about 52 minutes; the Go campaign took about ten minutes. Run the measurements on an idle machine, on mains power or in high performance mode, lid open (`run.sh` prevents idle sleep with `caffeinate -i`, not lid-closed sleep): another process that keeps a core busy, or a sleep, skews the times.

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

## Results of 2026-12-06

The results site, **[ritoon.github.io/invoice-bench](https://ritoon.github.io/invoice-bench/)**, shows the latest run on two pages, CPU time and memory, and compliance (confidence for Germany, accuracy on the corpus, enforced standards); it is rebuilt from the committed records on every push to `main` ([`site/`](site)).

The latest run of each campaign is described here and in [`go/README.md`](go/README.md#results-of-2026-12-06); `results/<date>/` and `go/results/<date>/` hold the raw outputs and the full tables, confidence by country included. The analysis of each campaign sits next to its results and says what changed since 2026-11-22: [`go/results/2026-12-06/ANALYSIS.md`](go/results/2026-12-06/ANALYSIS.md) for the Go libraries, [`results/2026-12-06/ANALYSIS.md`](results/2026-12-06/ANALYSIS.md) for the libraries of the eight other languages. Both were written while these benches still took ZeRechnung as their subject, as a note at their top says. The sections below cover the nine languages.

One full run of both campaigns, on 2026-12-06 from 19:34 to 22:45 (local time, UTC+1), with every library at its latest release (commit `2437608`). Apple M4 Pro on mains power, high performance mode (`powermode 2`). Go 1.27.4, Node 22.15.0, CPython 3.13.18, rustc 1.93.1, OpenJDK 27.0.1.1, .NET 11.0.0, Apple clang 21, PHP 8.6.0 without OPcache or JIT; full versions in [`results/2026-12-06/env.txt`](results/2026-12-06/env.txt). Full tables: [`results/2026-12-06/tables.md`](results/2026-12-06/tables.md).

**Go in this run.** The cross-language campaign of 2026-12-06 measured one Go library, ZeRechnung, in all its passes; the 15 other Go modules of that date ran in the Go campaign of the same evening, on the same machine and with the same harness. The tables of `results/2026-12-06/tables.md` and those below merge both campaigns, except the CPU time and memory pass, which only covers ZeRechnung in Go. Since 2026-12-07, `run.sh` measures every Go module in every pass, and nine Go modules were added; they are not in this run.

The passes ran one after the other: the Go campaign (surveys and timings) from 19:34 to 19:45, the accuracy surveys of the eight other languages until 19:54, the timings from 19:55 to 21:23, the allocations until 21:28, the CPU time and memory pass from 21:28 to 22:20, then the conformance cases of both campaigns until 22:45. The machine was not idle at the start: Spotlight was indexing the new dependencies, and Docker and Chrome were running (load average around 8). Docker and Chrome were closed some time before 22:03, so part of the timings may have run with them in the background. The CPU and memory pass ran with a load average around 2.5; in each language, its median wall-clock time is within 3% of that of the timing pass.

The earlier runs remain as history: [`results/2026-11-22/`](results/2026-11-22/tables.md) (nine languages, two runs of the same day combined, with its [analysis](results/2026-11-22/ANALYSIS.md)) and [`results/2026-11-17/`](results/2026-11-17/tables.md) (Go, TypeScript, Python and Rust).

### Response time

For each operation, the three fastest libraries, all languages together, with their ratio to the fastest; then the fastest floor (generic PDF or XML library), which gives the minimum cost of the operation in its language.

| Operation | Fastest libraries | Fastest floor |
|---|---|---|
| XML extraction (149 KB PDF) | ZeRechnung (Go) 23.2 µs; Kura (C++) 27.5 µs (×1.2); einvoice-validator (Rust) 32.3 µs (×1.4) | qpdf (C++) 25.1 µs |
| XML extraction (1.1 MB PDF) | ZeRechnung (Go) 26.2 µs; Kura (C++) 32.8 µs (×1.3); einvoice-validator (Rust) 41.7 µs (×1.6) | qpdf (C) 32.0 µs |
| Parsing XML → model (13 KB) | ZeRechnung (Go) 16.6 µs; zugferd-rs (Rust) 24.3 µs (×1.5); pdf-invoice (Rust) 25.5 µs (×1.5) | pugixml (C++, DOM tree without an invoice model) 5.1 µs |
| Parsing XML → model (1.3 MB, base64 attachment) | john-wink/en16931-php (PHP) 627 µs; tiime/cross-industry-invoice (PHP) 672 µs (×1.07); mcp-einvoicing-de (Python) 690 µs (×1.1) | pugixml (C++) 229 µs |
| Validation, all libraries (13 KB) | ZeRechnung (Go) 23.8 µs; pdf-invoice (Rust) 26.2 µs (×1.1), 14 rules, 20 false positives out of 26; Balsoft (C#) 30.3 µs (×1.3) | System.Xml.Schema (C#, XSD only) 30.4 µs |
| Full EN 16931 validation (13 KB) | ZeRechnung (Go) 23.8 µs; pdf0 (Go) 130 µs (×5.5); einvoice-validator (Rust, CEN XSLT run in Rust) 469 µs (×20) | Saxon-HE + official CEN and KoSIT XSLT (Java) 482 µs |
| Writing model → XML (13 KB) | ZeRechnung (Go) 3.2 µs; zugferd-rs (Rust) 6.9 µs (×2.2); Balsoft (C#) 9.9 µs (×3.1) | pugixml (C++) 3.1 µs |
| Embedding into a PDF with a classic xref table | pat-o-dev/factur-x (PHP) 17.3 µs, by incremental update; pdfa (Rust) 85.3 µs (×4.9); ZeRechnung (Go) 86.8 µs (×5.0). The first two fail on a host with an xref stream | MuPDF (C) 109 µs |
| Embedding into a PDF with an xref stream | ZeRechnung (Go) 89.5 µs; pdf-invoice (Rust) 168 µs (×1.9); zugferd-rs (Rust) 208 µs (×2.3) | MuPDF (C) 117 µs |
| Check of a hybrid PDF (149 KB) | zugferd-pdf (Python) 212 µs; OfficeIMO (C#) 254 µs (×1.2); @attestwire/en16931 (TS) 358 µs (×1.7). The checks differ in depth (below) | — |

Full EN 16931 validation (CEN schematrons, with or without KoSIT), the fastest library in each language, on the 13 KB XML:

| Language | Library | Time | First call | Valid flagged /26 |
|---|---|---|---|---|
| Go | ZeRechnung, compiled rules | 23.8 µs | — | 6 |
| Rust | einvoice-validator (CEN XSLT run in Rust) | 469 µs (×20) | 22 ms | 2 |
| Java | Saxon-HE + official XSLT | 482 µs (×20) | 642 ms | 6 |
| C# | SaxonCS-HE + official XSLT | 529 µs (×22) | 693 ms | 6 |
| C++ | SaxonC-HE + official XSLT | 826 µs (×35) | 255 ms | 6 |
| TypeScript | @sweberdev/summand | 827 µs (×35) | 16 ms | 6 |
| Python | saxonche + official XSLT | 917 µs (×38) | 129 ms | 6 |
| PHP | dealerweb/einvoice (CEN XSLT compiled to PHP) | 7.54 ms (×316) | 27 ms | 6 |

- **Fastest library per column**, out of 16 columns: ZeRechnung (Go) on 8 (extraction of the 149 KB and 1.1 MB PDFs, parsing 13 and 19 KB, validation of 13 KB, writing 13 and 19 KB, embedding into the host with an xref stream); pat-o-dev/factur-x (PHP) on 2 (validation of 1.3 MB, with a few hand-written rules; embedding into the host with a classic xref table); zugferd-pdf (Python) on 2 (check of both PDFs, container only); pdfa (Rust, the MINIMUM PDF, by byte search), Kura (C++, the EXTENDED PDF), john-wink/en16931-php (PHP, parsing 1.3 MB) and pdf-invoice (Rust, validation of 19 KB, 14 rules) on 1 each.
- **Floors**: pugixml (C++) parses faster than every library, since it only builds a DOM tree; on writing, it is level with the fastest library (3.1 µs against 3.2 µs on 13 KB, 5.4 µs against 5.2 µs on 19 KB). qpdf (C++ and C) extracts the EXTENDED PDF faster than every library (24.1 and 26.1 µs, against 27.0 µs for Kura); on the three other PDFs, ZeRechnung, and pdfa on the MINIMUM PDF, are faster than every floor.
- **Parsing the 1.3 MB XML**: the libraries that keep the base64 attachment as text are the fastest (john-wink/en16931-php, mcp-einvoicing-de with lxml); ZeRechnung, which decodes it (3.5 MB allocated per parse), takes 1.07 ms.
- **The PDF checks differ in depth.** zugferd-pdf (Python, 212 and 269 µs) only checks the container; @attestwire/en16931 (TS, 358 and 396 µs) and en16931 (Rust, 487 and 817 µs) check the container and the XML without reading the page content or the fonts; OfficeIMO (C#, 254 µs) checks the container, the XMP, the OutputIntent and the fonts, without validating the XML; ZeRechnung (Go, 543 and 597 µs) checks the container, the PDF/A requirements across the whole file (page content, fonts) and the XML; in Go, DCNWS takes 1.10 ms and pdf0 2.21 ms; Paniolo (Java), which hands the PDF/A check to veraPDF, 11 ms.
- The validators that run the official schematron cost from 0.5 ms to 99 ms per invoice, except @lucaapp/zugferd-ts (from 2.8 to 8.9 s). The slowest: mustang (Java) 11 ms, erechnung-validator (Rust) 31 ms, securibox (C#) 39 ms, @kontor-mcp/core (TS) 46 ms, vampire-php (PHP) 58 ms, @conformo/toolkit (TS) 71 ms, mcp-einvoicing-de (Python) 99 ms, which recompiles its XSLT on every call. Their first call compiles the stylesheets: from 16 ms (summand) to 2.0 s (KoSIT validator).
- Embedding: Mustang (Java) takes 5.1 ms (classic xref) and 5.5 ms (xref stream) (`ZUGFeRDExporterFromPDFA`, PDF saved without compression), Kura (C++) 11.4 ms on both hosts (conversion to PDF/A-3b), Paniolo (Java) 12.9 and 12.7 ms (revalidation of the output PDF by veraPDF included).

### Allocations per call

Bytes allocated · number of allocations, for the library of each language that allocates the least among those that succeed (TypeScript: bytes only; Java, C#, C, C++ and PHP: no counter yet; Go: the libraries of both campaigns):

| Operation | Go | TypeScript | Python | Rust |
|---|---|---|---|---|
| Extraction (149 KB PDF) | ZeRechnung 36 KB · 187 | @sweberdev/summand 235 KB | mcp-einvoicing-de 186 KB · 1,553 | pdfa 36 KB · 18, byte search |
| Parsing (13 KB) | ZeRechnung 29 KB · 104 | @ekwo-ai/factur-x 164 KB | pycheval 374 KB · 3,302 | zugferd-rs 81 KB · 77 |
| Full EN 16931 validation (13 KB) | ZeRechnung 23 KB · 75 | @sweberdev/summand 3.1 MB | saxonche 322 KB · 752, GraalVM heap not counted | einvoice-validator 397 KB · 7,188 |
| Writing (13 KB) | ZeRechnung 8 KB · 1 | @stackforge-eu/factur-x 44 KB | pycheval 122 KB · 1,254 | core-invoice 24 KB · 396 |
| Embedding (host with xref stream) | ZeRechnung 219 KB · 328 | @ekwo-ai/factur-x 966 KB | mcp-einvoicing-de 3.3 MB · 4,851 | pdf-invoice 930 KB · 569 |
| Check (149 KB PDF) | ZeRechnung 154 KB · 818 | @attestwire/en16931 755 KB | zugferd-pdf 466 KB · 4,008, container only | en16931 1.5 MB · 3,832 |

- ZeRechnung (Go) allocates the fewest bytes on all six operations. On extraction, pdfa (Rust) allocates about as much (37 KB against 36 KB) in 18 allocations instead of 187, but fails on 72 of the 104 PDFs. In Go, the next ones are DCNWS on extraction (184 KB · 4,926) and the check (896 KB · 24,617), fX on parsing (53 KB · 1,165) and writing (32 KB · 175), pdf0 on validation (67 KB · 1,462) and embedding (1.2 MB · 8,552).
- pdf-invoice (64) and zugferd-rs (77) make fewer allocations than ZeRechnung to parse (104), but for nearly three times as many bytes (82 and 81 KB against 29 KB).
- Python and TypeScript allocate far more for the same operation: parsing 13 KB costs from 374 KB to 2.2 MB in Python, in thousands of allocations, and from 164 KB to 7.4 MB in TypeScript. The heaviest full validators allocate 151 MB (erechnung-validator, 850,719 allocations), at least 60.9 MB (@conformo/toolkit) and at least 13.2 GB (@lucaapp/zugferd-ts) per 13 KB invoice.

### CPU time and memory

`resources` pass, from 21:28 to 22:20, with a load average around 2.5: one process per library and per benchmark, one series of one second. In each language, the median wall-clock time of this pass is within 3% of that of the timing pass. Full tables per operation in `tables.md` ("CPU time: …" and "Peak memory: …"). In Go, this pass measured one library, ZeRechnung.

| Language | Libraries | Processes | Peak memory min. | median | max. | CPU / wall time median | max. |
|---|---|---|---|---|---|---|---|
| Go | 1 | 16 | 22.5 MiB | 25.9 MiB | 31.9 MiB | 153% | 195% |
| TypeScript | 13 | 119 | 65.5 MiB | 180 MiB | 454 MiB | 103% | 438% |
| Python | 8 | 69 | 40.8 MiB | 59.2 MiB | 383 MiB | 100% | 100% |
| Rust | 11 | 76 | 1.9 MiB | 7.1 MiB | 503 MiB | 100% | 113% |
| Java | 10 | 65 | 219 MiB | 559 MiB | 2,097 MiB | 124% | 259% |
| C# | 13 | 111 | 70.6 MiB | 91.0 MiB | 552 MiB | 100% | 455% |
| C | 3 | 18 | 2.2 MiB | 5.8 MiB | 11.6 MiB | 100% | 100% |
| C++ | 7 | 40 | 1.7 MiB | 9.1 MiB | 248 MiB | 100% | 100% |
| PHP | 19 | 138 | 31.6 MiB | 42.9 MiB | 766 MiB | 100% | 100% |

Without the Go series at `GOMAXPROCS=1` or the two PHP libraries that spawn child processes. Peak memory: maximum resident set size (max RSS) of the process, runtime included. CPU / wall time: 100% = one core busy during the timed series.

Per operation, the fastest Factur-X library of each language in this pass (a floor if there is none; in Go, the only library measured); for validation, the fastest one that applies the full EN 16931 schematron. In each cell: CPU time per operation, its share of wall-clock time, peak memory of the process.

| Language | Extraction (149 KB) | Parsing XML → model (13 KB) | Full EN 16931 validation (13 KB) | Embedding (host with xref stream) | PDF check (149 KB) |
|---|---|---|---|---|---|
| Go | ZeRechnung: 35.2 µs (151%), 25.7 MiB | ZeRechnung: 25.2 µs (154%), 24.5 MiB | ZeRechnung: 30.6 µs (130%), 24.5 MiB | ZeRechnung: 157 µs (188%), 28.4 MiB | ZeRechnung: 599 µs (111%), 27.3 MiB |
| Go, `GOMAXPROCS=1` | ZeRechnung: 27.4 µs (99%), 23.3 MiB | ZeRechnung: 22.6 µs (99%), 22.0 MiB | ZeRechnung: 29.4 µs (100%), 22.3 MiB | ZeRechnung: 99.3 µs (99%), 23.0 MiB | ZeRechnung: 582 µs (100%), 26.4 MiB |
| TypeScript | @attestwire/en16931: 177 µs (102%), 140 MiB | @ekwo-ai/factur-x: 69.6 µs (100%), 101 MiB | @sweberdev/summand: 962 µs (114%), 154 MiB | @fin.cx/einvoice: 602 µs (116%), 236 MiB | @attestwire/en16931: 368 µs (102%), 155 MiB |
| Python | zugferd-pdf: 79.1 µs (100%), 41.5 MiB | pycheval: 225 µs (100%), 45.3 MiB | saxonche + XSLT: 910 µs (100%), 216 MiB | mcp-einvoicing-de: 616 µs (100%), 98.0 MiB | zugferd-pdf: 212 µs (100%), 41.5 MiB |
| Rust | einvoice-validator: 32.3 µs (100%), 3.2 MiB | zugferd-rs: 24.2 µs (100%), 6.6 MiB | einvoice-validator: 470 µs (100%), 26.6 MiB | pdf-invoice: 175 µs (104%), 9.0 MiB | en16931: 485 µs (100%), 5.7 MiB |
| Java | Paniolo: 115 µs (102%), 363 MiB | imixs-e-invoice: 72.3 µs (100%), 545 MiB | Saxon-HE + XSLT: 1.06 ms (218%), 667 MiB | Mustang: 8.59 ms (158%), 314 MiB | Paniolo: 19.09 ms (168%), 601 MiB |
| C# | International.EInvoicing: 78.9 µs (100%), 89.8 MiB | Balsoft: 27.9 µs (100%), 78.6 MiB | SaxonCS-HE + XSLT: 621 µs (100%), 142 MiB | Balsoft: 663 µs (128%), 88.3 MiB | OfficeIMO: 228 µs (100%), 97.9 MiB |
| C | qpdf (floor): 26.8 µs (100%), 3.5 MiB | libxml2 (floor): 51.5 µs (100%), 2.6 MiB | — | MuPDF (floor): 117 µs (100%), 11.1 MiB | — |
| C++ | Kura: 27.3 µs (100%), 4.4 MiB | pugixml (floor): 5.1 µs (100%), 1.7 MiB | SaxonC-HE + XSLT: 809 µs (100%), 200 MiB | Kura: 11.35 ms (100%), 11.2 MiB | Kura: 1.37 ms (100%), 4.7 MiB |
| PHP | quittio/core: 72.0 µs (100%), 37.8 MiB | tiime/cross-industry-invoice: 224 µs (100%), 41.0 MiB | dealerweb/einvoice: 7.43 ms (100%), 53.1 MiB | intragile/php-einvoicing: 630 µs (100%), 39.8 MiB | — |

- **Go uses more than one core**: ZeRechnung, the only Go library of this pass, uses from 110 to 195% of wall-clock time, 153% median. The measured thread is alone, but Go's concurrent garbage collector works on other cores (`GOMAXPROCS` is 14 on this machine). Limited to one core, it uses 0 to 39% less CPU for a wall-clock time 6 to 49% longer: 27 µs per extraction, 23 µs per parse, 29 µs per validation, 4.3 µs per write, 99 µs per embedding.
- **Single-threaded runtimes stay at 100%**: Python, PHP, C, C++ and Rust; in Rust, lopdf keeps a rayon thread next to the measured thread (up to 113% for zugferd-rs and pdf-invoice).
- **JVM**: 124% median, up to 259% (imixs-e-invoice on a parse of the 19 KB XML; 231% for Mustang and 218% for Saxon-HE on validation). In a fresh JVM, JIT compilation and the G1 garbage collector are still running during the one-second series; in the `bench` pass, with a warm JVM, PDFBox is at 101 or 102%.
- **.NET**: 100% median. ZUGFeRD-csharp goes up to 445 and 455% on embedding: on every call, about twenty threads of the .NET pool look for fonts in the system folders.
- **Node**: 103% median; @stafyniaksacha/facturx goes up to 420 and 438% on writing, with the V8 threads.
- **Peak memory in Go (ZeRechnung): 22 to 32 MiB** depending on the operation, runtime included (21 to 30 MiB on one core); 3 to 6.5 MiB more than on 2026-11-22, for the same bytes allocated per call (see the [analysis](results/2026-12-06/ANALYSIS.md#peak-memory-of-zerechnung)). It is 2 to 14 times that of Rust, C and C++ (1.7 to 12 MiB, excluding validators and the 1.3 MB XML), less than Python (at least 41 MiB, 59 median) and PHP (at least 32 MiB, 43 median), and far less than Node (66 to 454 MiB), .NET (71 to 552 MiB) and the JVM (219 MiB to 2.0 GiB).
- **Java**: the peak mostly measures the size of the G1 heap, not the live data. With the default options, the maximum heap is a quarter of the machine's memory (6 GiB here) and G1 grows it under allocation pressure: PDFBox keeps about 2 MB live and peaks at 477 MiB on an extraction. The KoSIT validator reaches 2.0 GiB on the 1.3 MB XML, Mustang 1.8 GiB on extraction and on a parse.
- **Validating with the official XSLT costs 142 to 216 MiB** in C#, C++ and Python (Saxon), and 667 MiB in Java, where the G1 heap grows; einvoice-validator (Rust) takes 27 MiB and ZeRechnung (Go) 25 MiB.
- **Other peaks**: quittio/core (PHP) 766 MiB when parsing the 1.3 MB XML, En16931 (C#) 552 MiB on the same file, erechnung-validator (Rust) 503 MiB, @stafyniaksacha/facturx (TS) 454 MiB, mcp-einvoicing-de (Python) 383 MiB.
- **Child processes**: mahdiabderraouf/facturx-php and php-erechnung-toolkit run `pdfdetach` (poppler) on every extraction; a call takes about 21 and 23 ms, almost all of it in the child process, whose CPU and memory are not counted (marked † in `tables.md`).
- **A fresh process does not always run at the same speed** as the `bench` pass: in .NET, several libraries are 2 to 4 times slower in a one-second process (tiered compilation not finished); Paniolo, alone in its process, parses the 1.3 MB XML twice as fast (2.8 ms against 5.6 ms).

### Accuracy on the corpus

Of the 26 valid CII XML files of the corpus, the official schematrons (CEN EN 16931 1.3.17 and KoSIT XRechnung) flag 6: BR-CL-25 twice, CII-SR-465 four times on the XRECHNUNG examples. CII-SR-465 is a warning in the CEN artifacts; the KoSIT configuration raises it to an error. A validator faithful to CEN alone therefore flags 2. These counts are the same as on 2026-11-22.

| Flagged | Libraries |
|---|---|
| 6, like the reference | Go: papierleicht, pdf0, ZeRechnung; TypeScript: @conformo/toolkit, @sweberdev/summand, en16931 (without telling warnings from errors); Python: saxonche + official XSLT; getafix too, but through 6 parsing exceptions; Rust: erechnung-validator; Java: KoSIT validator, Saxon-HE + official XSLT, Paniolo; C#: SaxonCS-HE + official XSLT, pax.XRechnung.NET and Securibox, but for other reasons (pax.XRechnung.NET: a FeRD rule on 2 files and the rejection of the 4 XRECHNUNG files; Securibox: CII-SR-465 and code list checks instead of BR-CL-25); C++: SaxonC-HE; PHP: dealerweb/einvoice, intragile/php-einvoicing, vampire-php, quittio/core |
| 2, like CEN alone | DCNWS and speedata (Go), @attestwire/en16931, @kontor-mcp/core, mcp-einvoicing-de, einvoice-validator, en16931 (Rust), Mustang, phive, International.EInvoicing, Antiphon, En16931 (C#), pat-o-dev/factur-x |
| 1 to 5 | php-erechnung-toolkit (1), @ekwo-ai/factur-x (3, IBAN keys), ZUGFeRD-csharp (3), angelo (Go, 4), atgp/factur-x, tiime/factur-x and facturx-php (4, Factur-X XSD only), Balsoft (5) |
| 7 to 26, false positives | core-invoice (7), zugferd-rs (7), @lucaapp/zugferd-ts (8), kanjo (Go, 9), @stafyniaksacha/facturx (12), FacturXDotNet (15), taha (Go, 15), factur-x Rust (17), factur-x-kit (18), gobl.de (Go, 20), pdf-invoice (20), andee (Go, 22), OfficeIMO (23), fX (Go, 26), invoice4j (26) |
| 0 | @stackforge-eu/factur-x, @fin.cx/einvoice, factur-x (Python), drafthorse, ph-cii, horstoeko/zugferd, horstoeko/invoicesuite, easybill/zugferd-php, john-wink/en16931-php, stann/factur-x, pn-invoice; the XSD floors (System.Xml.Schema, libxml2, Xerces-C, ext-dom) |

All 104 hybrid PDFs are extracted by most of the libraries that can extract, floors included. The others: ZUGFeRD-csharp and MuPDF 103, pdf-invoice 101, @stafyniaksacha/facturx, atgp/factur-x and facturx-php 100, gopdfattach (Go) 97, horstoeko/invoicesuite 92 (88 on 2026-11-22), andee, angelo, dotwave, fX, kanjo and the pdfcpu floor (Go) 75 (they refuse the 29 ZUGFeRD 2.0 PDFs of intarsys), Securibox 74, FacturXDotNet and tiime/factur-x 70, pycheval 65, taha (Go) 48, pdfa 32, pat-o-dev/factur-x 1.

### Confidence by country

Conformance cases of [`cases`](cases/README.md), run on 2026-12-06 from 22:20 to 22:45, all nine languages, with the library versions of this campaign. Each library validates 561 documents (EN 16931 and XRechnung 3.0.2, CII and UBL) with the adapter and rule set of the survey; the expected verdicts and rules are those of the KoSIT validator 1.6.3 with the XRechnung 3.0.2 configuration of 2026-08-31. Score out of 100: 100 × √(S × D), S the share of the 208 valid cases accepted, D the mean detection of the 247 expected rules (1 raised, 0.5 rejected otherwise, 0 accepted); Germany is the mean of the four parts. Per part, counts and rules raised by family: [`results/2026-12-06/tables.md`](results/2026-12-06/tables.md).

| Germany | Libraries |
|---|---|
| 100 | KoSIT validator (the reference), Paniolo (Java); dealerweb/einvoice, intragile/php-einvoicing, vampire-php (PHP); Saxon with the official XSLT in Java, Python, C# and C++; ZeRechnung (Go) ‡ |
| 90 to 99 | @conformo/toolkit, @kontor-mcp/core, phive (99); @sweberdev/summand (95); erechnung-validator, pdf0 (Go) (93); International.EInvoicing, mcp-einvoicing-de, Mustang (92) |
| 70 to 89 | en16931 (Rust, 88), einvoice-validator (82), DCNWS (Go, 81), john-wink/en16931-php (79), @attestwire/en16931 (78), en16931 (TS, 73) |
| 50 to 69 | Balsoft (67), En16931 (C#) and papierleicht (Go) (63), kanjo (Go, 61), Antiphon (55), core-invoice and pn-invoice (53), OfficeIMO (51) |
| 20 to 49 | @lucaapp/zugferd-ts (45), quittio/core (40), andee (Go, 37), zugferd-rs (32), @fin.cx/einvoice (27), gobl.de (Go) †, horstoeko/invoicesuite and ZUGFeRD-csharp (24), pat-o-dev/factur-x (22), Securibox, taha (Go) and the ext-dom floor (20) |
| 1 to 19 | the libraries that stop at the schema: factur-x (Python, 18), @stackforge-eu/factur-x, drafthorse, easybill/zugferd-php (14), stann/factur-x (15), atgp/factur-x, tiime/factur-x, facturx-php (7), and the XSD floors (System.Xml.Schema 12, libxml2 and Xerces-C 11); getafix (17), horstoeko/zugferd and @ekwo-ai/factur-x (15), factur-x (Rust, 13), angelo (Go, 11), FacturXDotNet (10), php-erechnung-toolkit and pdf-invoice (8), @stafyniaksacha/facturx (6), ph-cii (5) |
| 0 | factur-x-kit, fX (Go), invoice4j, pax.XRechnung.NET: they reject every valid case |

‡ All the invalid cases, and 122 of the 208 valid ones, are mutation cases from ZeRechnung's own tests: it was written against them, the other libraries were not. Its score is an upper bound, not comparable with the others ([selection bias](cases/README.md#limits)).

† 24 with the adapter of this run, which joined the faults of a document into one message; 11 with one entry per fault, as for the other libraries, the adapter since 2026-12-07 ([`go/README.md`](go/README.md#known-specifics)).

- **Since 2026-11-22, one score changed**, ZeRechnung's (99 → 100). Paniolo 1.4.0 now rejects the 351 invalid cases (348 before) and phive 13 raises two VAT category rules and one CII-SR rule fewer, without changing their rounded score (details in the [analysis](results/2026-12-06/ANALYSIS.md#confidence-by-country)).
- **The official rules, run whole, score 100**: the KoSIT validator, Paniolo (KoSIT configuration), the Saxon floors (official XSLT and the KoSIT levels), and three PHP libraries that bring the same artifacts to PHP: dealerweb/einvoice (XSLT compiled to PHP), intragile/php-einvoicing (schematron precompiled to PHP), vampire-php (its own XPath 2.0 interpreter). The Saxon floors, which have no schema check, accept 17 of the 63 schema-only cases and still round to 100: the schema counts as one rule of each part.
- **The most downloaded libraries stop at the schema** and score 7 to 18: @stackforge-eu/factur-x, factur-x (Python), atgp/factur-x, drafthorse, horstoeko/zugferd; atgp/factur-x, tiime/factur-x and facturx-php also refuse the XRechnung identifier (BT-24), hence 0 on both XRechnung parts.
- **A syntax the library does not read counts 0**: the libraries that read CII only (Factur-X and ZUGFeRD libraries, getafix, Securibox, FacturXDotNet, taha and angelo in Go…) are capped near 50; Antiphon validates UBL in separate packages, not measured (16 and 10 on the UBL parts).
- **National rules applied to every document**: quittio/core runs its German VAT law checks (DE-USTG) on plain EN 16931 invoices and rejects most of the valid ones (23 and 0 on the EN 16931 parts); andee (Go) applies the BR-DE rules to every document (0 on both EN 16931 parts); Securibox rejects every valid XRechnung CII case on its code lists.
- **BR-CO-25**, which no CEN artifact checks, is applied by @kontor-mcp/core, en16931 (Rust), john-wink/en16931-php, quittio/core, pat-o-dev/factur-x, getafix, and kanjo and gobl.de in Go: they reject the valid EN 16931 CII cases, whose base document has a positive amount due without due date or payment terms. These rejections are not counted against them (see [`cases`](cases/README.md#the-score)).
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
