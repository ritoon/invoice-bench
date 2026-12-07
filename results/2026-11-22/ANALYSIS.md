# Analysis of the cross-language campaign of 2026-11-22: TypeScript, Python and Rust

> **Note (2026-12-07).** This analysis was written when these benches still took ZeRechnung as their subject, before the repository compared every library alike ([Impartiality](../../README.md#impartiality)). Its sections on ZeRechnung are its author's notes, kept as a record; the figures are those of [`tables.md`](tables.md), and the summary of the latest run, written for every library alike, is in the [README](../../README.md).

Measured on 2026-11-22 on 32 TypeScript, Python and Rust libraries and on ZeRechnung at commit [`3a3b11a`](https://github.com/ritoon/zerechnung/commit/3a3b11a2fcf31dc9ae320a86101b1a3e87fcc55b) (30 commits after [v0.1.0](https://github.com/ritoon/zerechnung/releases/tag/v0.1.0)): response time and, for the first time, allocations per call. The protocol is that of the Go campaign ([analysis](../../go/results/2026-11-22/ANALYSIS.md)): the same files of the official ZUGFeRD corpus, the same operations, the result checked before each measurement ([`PROTOCOL.md`](../../PROTOCOL.md)).

This analysis covers the first run of the day, the one of the TypeScript, Python and Rust libraries. The Java, C#, C, C++ and PHP libraries, measured in a second run, the CPU time and peak memory of all nine languages, and the confidence scores per country are described in the [README as of that run](https://github.com/ritoon/invoice-bench/blob/6a86b023dd810dae8ca14fc484cf22a77ac6f4de/README.md#results-of-2026-11-22); the full tables of every language are in [`tables.md`](tables.md). Both embedding benchmarks were measured again the same day, after the host PDFs were fixed (see "Known specifics" in the README): the embedding figures below are those of `tables.md`, from that second measurement.

This analysis was first published in French on the ZeRechnung wiki (Benchmarks autres langages page) and moved here, translated, when ZeRechnung stopped keeping comparisons with other libraries ([ritoon/zerechnung#223](https://github.com/ritoon/zerechnung/issues/223)).

## Key points

- **ZeRechnung remains the fastest in 10 columns out of 16**, against 13 TypeScript, 8 Python and 11 Rust libraries. It was in 13 on 2026-11-17. Two of the three new exceptions come from the full check, which went from 75 to 811 µs since it verifies PDF/A across the whole file. The third is embedding into a host with a classic xref table, where pdfa (Rust) takes 7% less time. The six exceptions are detailed [below](#the-six-columns-where-zerechnung-is-not-first).
- **Rust is the only ecosystem that comes close.** None of the following libraries applies the full EN 16931 schematron:
  - einvoice-validator extracts the XML in 32.8 µs (×1.0);
  - zugferd-rs reads a 13 KB invoice in 24.5 µs (×1.4) and writes it in 7.0 µs (×2.1);
  - pdfa embeds in 84.7 µs, 7% less than ZeRechnung, but refuses hosts with an xref stream.
- **Validating with the whole EN 16931 schematron costs 0.5 to 100 ms elsewhere.** einvoice-validator (Rust) takes 483 µs, @sweberdev/summand (TypeScript) 854 µs, saxonche with the official XSLT (Python) 900 µs, and the others up to 101 ms. ZeRechnung applies the 793 assertions of the CEN in 24.8 µs, with the same verdicts as the official reference. The first call of these validators compiles the stylesheets (from 23 to 285 ms); ZeRechnung's rules are compiled code, there is nothing to load.
- **ZeRechnung also allocates the least on 4 of the 7 measured operations**: reading, validation, writing and embedding. It reads a 13 KB invoice allocating 28 KB, against 81 KB for zugferd-rs and pdf-invoice (Rust), which nevertheless make fewer allocations (77 and 64 against 111). The TypeScript and Python libraries allocate far more: from 164 KB to 7.4 MB for the same read, and thousands of allocations in Python, where every value is an object. Details in [Allocations per call](#allocations-per-call).
- **The most downloaded libraries do not validate the business rules.** Offline, @stackforge-eu/factur-x (TypeScript, 94,000 downloads a week) and Akretion's factur-x (Python, 411,000 a month) stop at the XSD schema; @e-invoice-eu/core and node-zugferd only generate.
- **Only six libraries give the verdicts of the reference** on the 26 valid XML files of the corpus: ZeRechnung, @conformo/toolkit, @sweberdev/summand, en16931 (TypeScript), saxonche with the official XSLT and erechnung-validator. Eight others wrongly flag 3 to 20 valid invoices.
- **ZeRechnung aside, Rust is ahead of the Go libraries everywhere, except for full validation.** There, pdf0 (Go, 128 µs) remains, all languages together, the fastest validator faithful to the reference after ZeRechnung.
- **TypeScript reads faster than the existing Go libraries** (70.8 µs against 116 µs), but extracts, embeds and validates more slowly.
- **Python is behind, except on two points.** To read the 1.3 MB XML, lxml (written in C) beats everyone, ZeRechnung included. To check a PDF, zugferd-pdf is the fastest (213 µs), but it only checks the container.

## The best of each language

For each operation, the fastest library of each language among those that succeed. In bold, the best time of the row.

| Operation | ZeRechnung (Go) | Other Go libraries | TypeScript | Python | Rust |
|---|---|---|---|---|---|
| Extraction, 149 KB PDF | **31.5 µs** | 72.6 µs (speedata) | 180 µs (@attestwire/en16931) | 79.5 µs (mcp-einvoicing-de) | 32.8 µs (einvoice-validator) |
| Reading, 13 KB XML | **18.1 µs** | 116 µs (angelo) | 70.8 µs (@ekwo-ai/factur-x) | 224 µs (pycheval, 7 XML files read out of 26) | 24.5 µs (zugferd-rs) |
| Reading, 1.3 MB XML | 1.17 ms | 6.61 ms (dotwave) | 1.71 ms (@conformo/toolkit) | **704 µs** (mcp-einvoicing-de) | 1.72 ms (pdf-invoice) |
| Full EN 16931 validation, 13 KB XML | **24.8 µs** | 128 µs (pdf0) | 854 µs (@sweberdev/summand) | 900 µs (saxonche + official XSLT) | 483 µs (einvoice-validator) |
| Writing, 13 KB XML | **3.3 µs** | 20.3 µs (fX) | 11.1 µs (@ekwo-ai/factur-x, hand-built model) | 77.3 µs (pycheval) | 7.0 µs (zugferd-rs) |
| Embedding, host with a classic xref table | 91.5 µs | 306 µs (kanjo, broken PDF on a host with an xref stream) | 540 µs (@fin.cx/einvoice) | 792 µs (mcp-einvoicing-de) | **84.7 µs** (pdfa, refuses a host with an xref stream) |
| Embedding, host with an xref stream | **93.1 µs** | 426 µs (the bench's pdfcpu recipe), 486 µs (pdf0) | 550 µs (@fin.cx/einvoice) | 624 µs (mcp-einvoicing-de) | 174 µs (pdf-invoice) |
| Full check, 149 KB PDF | 811 µs | 1.11 ms (DCNWS) | 368 µs (@attestwire/en16931) | **213 µs** (zugferd-pdf, container only) | 489 µs (en16931) |

- "Full EN 16931 validation" only keeps the validators that apply the whole CEN schematron, through the official XSLT or a complete rewrite. More partial validators are faster: pdf-invoice (Rust, 14 rules) validates in 26.3 µs but flags 20 of the 26 valid invoices; en16931 (Rust, part of the CII-SR and CII-DT rules) validates in 77.6 µs.
- The figures of the other Go libraries come from the [Go campaign](../../go/results/2026-11-22/ANALYSIS.md) of the same day, on the same machine and with the same protocol. Those of ZeRechnung come from this campaign, in 3 series; the Go campaign keeps 6, and the gap between the two measurements is at most 5% (embedding: 91.5 and 93.1 µs here, 89.4 and 92.0 µs there).
- ZeRechnung's full check (811 µs) verifies, since [ritoon/zerechnung#73](https://github.com/ritoon/zerechnung/pull/73), the PDF/A requirements across the whole file: every object, the page content, the font programs and the JPEG 2000 images. For an EN 16931 invoice in a PDF, it also applies the Factur-X 1.09.2 schematron. It took 75.0 µs on 2026-11-17. None of the faster checks reads the page content or the fonts.
- Since the hosts were fixed, the TypeScript embedders are much faster: @fin.cx/einvoice and @ekwo-ai/factur-x went from 1.9–2.5 ms to 0.54–0.61 ms, ahead of @stackforge-eu/factur-x (1.16 ms), the fastest before.

### The six columns where ZeRechnung is not first

- **Extraction of the MINIMUM PDF (89 KB)**: pdfa (Rust) takes the first `/EmbeddedFile` stream found in the bytes, without reading the structure of the PDF. That works on this file (504 ns against 11.1 µs), but not on 72 of the 104 PDFs of the corpus.
- **Reading the 1.3 MB XML**: the Python readers based on lxml (libxml2, written in C) keep the base64 attachment as text. mcp-einvoicing-de reads this file in 704 µs, ZeRechnung in 1.17 ms: it decodes the attachment.
- **Validation of the 19 KB XML**: pdf-invoice (Rust) comes first (40.1 µs against 45.4 µs) with 14 rules, against the 793 CEN assertions for ZeRechnung, and flags 20 of the 26 valid invoices.
- **Embedding into a host with a classic xref table**: pdfa (Rust) embeds in 84.7 µs against 91.5 µs, but fails on the host with an xref stream. On 2026-11-17, on the former hosts, ZeRechnung embedded in 84.6 µs.
- **Full check, 149 KB and 1.1 MB PDFs**: zugferd-pdf (Python, 213 and 269 µs) only checks the container; @attestwire/en16931 (TypeScript, 368 and 403 µs) and en16931 (Rust, 489 and 817 µs) check the container and the XML, without reading the page content or the fonts. ZeRechnung takes 811 and 856 µs.

## Method

The input files, the operations, the timing and the allocation counters are those of [`PROTOCOL.md`](../../PROTOCOL.md): the same bytes of the ZUGFeRD corpus (commit `84f8d8f`), the same two host PDFs, the same benchmark names as the Go campaign. The timing reproduces `go test -bench . -count 3 -benchtime 1s` ([timing method](../../PROTOCOL.md#timing-method)), and each language counts its allocations its own way ([allocations](../../PROTOCOL.md#allocations)).

| | |
|---|---|
| Machine | Apple M4 Pro, 14 cores, 24 GB of memory |
| System | macOS 26.6 (Darwin 25.6.0) |
| Power | on battery, high performance mode (`powermode 2`) |
| Go | 1.27.4, ZeRechnung at commit `3a3b11a` |
| TypeScript | Node 22.15.0, without options |
| Python | CPython 3.13.18 |
| Rust | rustc 1.93.1, default `release` profile, without CPU options |
| Command | `./run.sh bench` (`COUNT=3`, `BENCHTIME=1`), then `./run.sh alloc` |
| Reported value | median of the 3 series |

The "First call" column of the tables gives the duration of the very first call in the process: lazy loading, compilation of the schematrons. In TypeScript and Python, each benchmark runs in its own process, so this first call is a cold call; in Rust, one process serves a whole library. It is not measured for Go.

Common rules: check before measuring (the extracted XML must be a CII, the PDF produced by an embedding must be read back; a wrong result or an exception is recorded as "failed" and not measured); validation with the most complete rule set the library applies offline, without French rules (the corpus is German); writing from a model built once outside the measurement, by the library's reader or, failing that, by hand from the content of `EN16931_Einfach`. Remote API clients, libraries that require Java and empty packages are left out; the reason is in each language's notes: [TypeScript](../../typescript/COVERAGE.md), [Python](../../python/COVERAGE.md), [Rust](../../rust/COVERAGE.md).

The measured versions are in the `bench_*.jsonl` records of this folder and in each `COVERAGE.md`. Five libraries changed version since 2026-11-17: @ekwo-ai/factur-x 0.27.0 (0.25.2), @stackforge-eu/factur-x 1.4.7 (1.4.6), factur-x 7.10 (7.9) in Python, mcp-einvoicing-de 0.11.4 with mcp-einvoicing-core 1.36.0, and pdf-invoice 1.5.0 (1.4.0). lopdf 0.47.0 is the Rust floor: an extraction written by hand, not a Factur-X library.

## Accuracy on the corpus

Of the 26 valid CII XML files of the corpus, the official schematrons (CEN EN 16931 1.3.17 and KoSIT XRechnung) flag 6: BR-CL-25 twice, CII-SR-465 four times on the XRECHNUNG examples. CII-SR-465 is a warning in the CEN artifacts, and the KoSIT configuration raises it to an error. A validator faithful to CEN alone therefore flags 2. The surveys of this campaign are identical to those of the previous one.

Among the TypeScript, Python and Rust libraries:

- **6, like the reference**: @conformo/toolkit, @sweberdev/summand, en16931 (TypeScript, without telling warnings from errors), saxonche + official XSLT, erechnung-validator; getafix too, but through 6 parsing exceptions and not through rules.
- **2, like CEN alone**: @attestwire/en16931, @kontor-mcp/core, mcp-einvoicing-de, einvoice-validator, en16931 (Rust).
- **3 to 20, false positives**: @ekwo-ai/factur-x (3, IBAN keys), core-invoice (7), zugferd-rs (7), @lucaapp/zugferd-ts (8), @stafyniaksacha/facturx (12), factur-x Rust (17), factur-x-kit (18), pdf-invoice (20).
- **0**: @stackforge-eu/factur-x, @fin.cx/einvoice, factur-x (Python), drafthorse: XSD schema only, or rules too partial.

The 104 hybrid PDFs are all extracted by ZeRechnung and by 15 of the 19 other libraries that can extract (and by lopdf, the Rust floor). The others: @stafyniaksacha/facturx 100, pdf-invoice 101, pycheval 65, pdfa 32. Per library, with the five other languages: [`tables.md`](tables.md#accuracy-on-the-corpus) and the [README](../../README.md#accuracy-on-the-corpus).

## Results

In each table of `tables.md`, the best time of the column is in bold and "(×n)" relates the time to that of ZeRechnung; "failed" is a wrong result or an exception, "—" an operation the library does not offer. The calls measured for each library and the specifics of each harness are in the [harness notes](tables.md#harness-notes).

- [Extraction](tables.md#extraction): einvoice-validator (Rust) ties with ZeRechnung on the 149 KB PDF (32.8 against 31.5 µs); @conformo/toolkit and @sweberdev/summand take 10 and 21 ms on the 1.1 MB PDF.
- [Reading XML → model](tables.md#parsing-xml--model): zugferd-rs and pdf-invoice (Rust) read the 13 KB invoice in 24.5 and 25.6 µs, the first TypeScript library in 70.8 µs (@ekwo-ai/factur-x), the first Python library in 224 µs (pycheval, which reads 7 of the 26 XML files).
- [Reading and validation](tables.md#parsing-and-validation): from 26.3 µs (pdf-invoice, 14 rules) to 2.7 s (@lucaapp/zugferd-ts) for the 13 KB invoice.
- [Writing model → XML](tables.md#writing-model--xml): zugferd-rs (7.0 µs) and core-invoice (10.7 µs) come after ZeRechnung (3.3 µs); @e-invoice-eu/core takes 40 ms.
- [Embedding into a PDF](tables.md#embedding-into-a-pdf): pdfa (Rust) is the fastest on the host with a classic xref table and fails on the other; @stafyniaksacha/facturx fails on both hosts (their trailer has an `/ID`).
- [Hybrid PDF check](tables.md#hybrid-pdf-check): zugferd-pdf, @attestwire/en16931 and en16931 are faster than ZeRechnung, without reading the page content or the fonts; erechnung-validator and @conformo/toolkit take 33 and 75 ms.

## Allocations per call

Bytes allocated · number of allocations, for one call ([table](tables.md#allocations-per-call), [method](../../PROTOCOL.md#allocations)). "≥": a garbage collection ran during the series (TypeScript), the value is a minimum.

- **ZeRechnung allocates the least on reading, validation, writing and embedding.** Reading a 13 KB invoice takes 28 KB, validating it 23 KB, writing it a single 8 KB allocation (the output buffer), embedding it 226 KB. The leanest of the others are in Rust: pdf-invoice and zugferd-rs allocate 81 to 84 KB to read or validate, zugferd-rs 28 KB in 196 allocations to write, pdf-invoice 930 KB to embed.
- **In number of allocations, two Rust libraries do better on reading**: 64 for pdf-invoice and 77 for zugferd-rs, against 111 for ZeRechnung, but for three times as many bytes. They allocate larger blocks; ZeRechnung takes its texts as they are in the input.
- **Three columns have another winner, each time a library that does less.** For extraction, pdfa (36 KB) searches the bytes for the stream without reading the PDF and fails on 72 of the 104 PDFs of the corpus; ZeRechnung allocates 39 KB. For the validation of the 1.3 MB XML, pdf-invoice (102 KB, 14 rules) and @stackforge-eu/factur-x (120 KB, XSD schema only) do not keep the text of the file; ZeRechnung allocates 1.3 MB, the XML tree of that text, without copying or decoding the base64 attachment. For the check, zugferd-pdf (466 KB) only checks the container; ZeRechnung allocates 700 KB, in 2,383 allocations against 4,008.
- **Python and TypeScript allocate far more** for the same operation. Reading the 13 KB invoice costs from 374 KB (pycheval) to 2.2 MB (factur-x) and from 3,302 to 24,916 allocations in Python, where every value is an object. In TypeScript, the same read costs from 164 KB (@ekwo-ai/factur-x) to 7.4 MB (@fin.cx/einvoice).
- **The full validators also stand apart in memory.** To validate the 13 KB invoice, einvoice-validator (Rust) allocates 397 KB in 7,188 allocations, @sweberdev/summand (TypeScript) 3.1 MB, erechnung-validator (Rust) 151 MB in 850,719 allocations, @conformo/toolkit at least 60.9 MB and @lucaapp/zugferd-ts at least 13.2 GB. saxonche shows 321 KB, but its GraalVM heap escapes the counter.

## Enforced standards

The standards each library enforces, surveyed in their code, are in the [README](../../README.md#enforced-standards), for the nine languages: no TypeScript, Python or Rust library combines the full EN 16931 rules, the Factur-X profile rules, the French rules, the German rules, Peppol in CII and the container check. The two closest of these three languages:

- **@conformo/toolkit** (TypeScript): CEN, KoSIT and BR-FR, UBL, PDF/A-3 creation. It does not have the Factur-X profile schematron, applies Peppol in UBL only and depends on SaxonJS (Saxonica license). A validation takes it 72 ms.
- **erechnung-validator** (Rust): CEN, KoSIT and the Factur-X schematrons of the 5 profiles. It has no BR-FR, no Peppol, no container check and no reading into a model. A validation takes it 32 ms.

## Reproduce

See [Usage](../../README.md#usage) in the README: `./run.sh setup`, then `survey`, `bench`, `alloc` and `report`, which accept a list of languages (`./run.sh bench rust go`). The raw outputs of this campaign are in this folder: `bench_*` for the times, `alloc_*.jsonl` for the allocations, `survey_*` for the accuracy. Those of the campaign of 2026-11-17 (v0.1.0) remain in [`../2026-11-17/`](../2026-11-17/tables.md).
