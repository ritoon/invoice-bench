# Analysis of the Go campaign of 2026-11-22

> **Note (2026-12-07).** This analysis was written when these benches still took ZeRechnung as their subject, before the repository compared every library alike ([Impartiality](../../../README.md#impartiality)). Its sections on ZeRechnung are its author's notes, kept as a record; the figures are those of [`tables.md`](tables.md), and the summary of the latest run, written for every library alike, is in the [README](../../README.md).

Measured on 2026-11-22 on fourteen existing Go libraries and on ZeRechnung at commit [`3a3b11a`](https://github.com/ritoon/zerechnung/commit/3a3b11a2fcf31dc9ae320a86101b1a3e87fcc55b) (30 commits after [v0.1.0](https://github.com/ritoon/zerechnung/releases/tag/v0.1.0)), with the same harness and on the same machine: response time and, for the first time, allocations per call. The full tables are in [`tables.md`](tables.md), the raw outputs next to it; the harness, how each library is called and the known specifics are in [`go/README.md`](../../README.md). The libraries, their licenses and what they cover of the standard are in [`go/COVERAGE.md`](../../COVERAGE.md). The libraries of the eight other languages are compared in [`results/2026-11-22/ANALYSIS.md`](../../../results/2026-11-22/ANALYSIS.md).

Both embedding benchmarks were measured again the same day, after the host PDFs were fixed (see [Results of 2026-11-22](https://github.com/ritoon/invoice-bench/blob/6a86b023dd810dae8ca14fc484cf22a77ac6f4de/go/README.md#results-of-2026-11-22) in `go/README.md` as of that run): the embedding figures below are those of `tables.md`, from that second measurement. The other operations do not use the hosts.

Since these measurements, ZeRechnung has gained many formats and national rules (see its [README](https://github.com/ritoon/zerechnung#readme)). Its times were not measured again: the sentences below describe the package of 2026-11-22.

This analysis was first published in French on the ZeRechnung wiki (Benchmarks page) and moved here, translated, when ZeRechnung stopped keeping comparisons with other libraries ([ritoon/zerechnung#223](https://github.com/ritoon/zerechnung/issues/223)).

## Key points

- **ZeRechnung is the fastest on all six operations, without giving anything up on accuracy.** It extracts the XML in 30 µs, parses in 18 µs, validates in 25 µs, writes in 3.3 µs, embeds in 89 to 92 µs and checks a full PDF in 832 µs. Depending on the operation, that is 1.3 to 6.4 times faster than the best of the other libraries (details in [Objectives and results of ZeRechnung](#objectives-and-results-of-zerechnung)). It extracts the 104 PDFs of the corpus and flags exactly the 6 valid invoices that the official artifacts flag.
- **Its lead on the full check is down to 1.3 times** (832 µs against 1.11 ms for DCNWS), from 15 times on 2026-11-17. Since then, the check verifies the PDF/A requirements across the whole file: every object, the page content, the font programs. It is ten times slower than before (74.2 µs on 2026-11-17) and misses its objective of 300 µs.
- **The other libraries are held back by `encoding/xml`.** They read a 13 KB invoice in 116 to 244 µs (503 µs for gobl.de), when tokenization alone with `encoding/xml` already takes 96 µs. With its dedicated XML reader, ZeRechnung reads the same invoice into its Go model in 18.2 µs, five times less than that floor.
- **Among the others, the fastest validator that gives the right results is pdf0/formalis**: 128 µs for a 13 KB invoice, with exactly the same verdicts as the official artifacts. papierleicht, which runs these artifacts as XSLT, gives the same verdicts in 13.7 ms and allocates 66 MB per invoice. fX is slightly faster than pdf0, but rejects the 26 valid invoices of the corpus.
- **Extraction mostly depends on the PDF reader.** Lazy readers, which only read the objects they need, extract the XML of a 1.1 MB PDF in 33 µs (ZeRechnung), 153 µs (litho) or 237 µs (speedata through pdfdisassembler). pdfcpu parses and validates the whole file: 2.5 ms, sixteen times litho. It also fails on 29 of the 104 PDFs of the corpus.
- **Embedding costs 0.31 to 1.8 ms for most libraries, and 34 ms for litho**, which remediates and rewrites the whole PDF. ZeRechnung appends an incremental update and embeds in 89 to 92 µs on both host PDFs. Among the others, pdf0 is the fastest of the libraries that succeed on both hosts (416 and 486 µs), close to the low-level pdfcpu recipe written for this bench (413 and 426 µs). kanjo beats it on a PDF with a classic xref table (306 µs), but produces a broken PDF when the host uses object streams, like andee.
- **ZeRechnung also allocates the least**, on every operation. Reading a 13 KB invoice takes 104 allocations and 28 KB, against 1,165 and 53 KB for fX, the leanest of the others. Validating it takes 75 and 23 KB, against 1,462 and 67 KB for pdf0. Writing the XML takes a single allocation (details in [Allocations per call](#allocations-per-call)).
- **Since the campaign of 2026-11-17, the package does much more**, for a moderate cost outside the full check. It reads, writes and validates FatturaPA and Facturae, applies the Italian and Dutch rules, converts a PDF to PDF/A-3 and checks PDF/A in depth. On extraction, parsing, validation, writing and embedding, it is between 2% faster and 10% slower. Go went from 1.26.4 to 1.27.4: the `encoding/xml` floor gained 3 to 5%, and in the campaign pass the other libraries vary from −18 to +6% (median −4%).

## Method

The operations, the input files and the measurement rules are those of [`go/README.md`](../../README.md#measured-operations) and of the [common protocol](../../../PROTOCOL.md#input-files); the input files are the same bytes of the ZUGFeRD corpus (commit `84f8d8f`) and the two host PDFs of [`testdata/`](../../../testdata/README.md).

### Environment

| | |
|---|---|
| Machine | Apple M4 Pro, 14 cores, 24 GB of memory |
| System | macOS 26.6 (Darwin 25.6.0) |
| Power | on battery, high performance mode (`powermode 2`) |
| Go | 1.27.4 for every module (the most recent installed; it satisfies the minimum versions of DCNWS, pdf0 and litho) |
| Command | `go test -run xxx -bench . -benchmem -count 3 -benchtime 1s` |
| Reported value | median of the 3 runs |
| ZeRechnung | measured the same day, on the same machine, with `COUNT=6` (median of the 6 runs) |
| Allocations | bytes and number of allocations per call, counted by `-benchmem` (see [Allocations per call](#allocations-per-call)) |

Each benchmark uses `b.Loop()` and runs on a single goroutine. Parallel throughput is not measured. The versions of the libraries are in [How each library is called](../../README.md#how-each-library-is-called); litho moved from v0.0.13 to v0.0.18 since 2026-11-17, and the other libraries had not published a new version.

### Scope of the validations

The validations do not all have the same scope:

- pdf0/formalis, papierleicht and DCNWS apply the equivalent of the official schematrons;
- speedata applies about 180 business rules and 580 syntax checks;
- angelo and fX apply a few dozen checks;
- ZeRechnung applies its default rules: the schema of the profile, the 793 EN 16931 assertions of the CEN artifacts, the Factur-X profile rules, and the BR-DE rules for XRECHNUNG invoices. For a plain EN 16931 XML, these are the CEN rules, as in KoSIT. The Factur-X 1.09.2 schematron applies to the XML of a PDF, hence in the full check. The French BR-FR rules, an option, are measured separately (see [below](#objectives-and-results-of-zerechnung)).

The "Valid rejected" column gives how many of the 26 valid official invoices each validator rejects; the rules each one raises are in [Accuracy on the corpus](../../COVERAGE.md#accuracy-on-the-corpus) of `go/COVERAGE.md`.

## Floors

These measurements do no useful work. They give the limit that an approach based on `encoding/xml` cannot cross: tokenizing the 13 KB XML with `encoding/xml` (`RawToken`) takes 96.3 µs and 711 allocations, the 19 KB XML 150 µs, the 1.3 MB XML 6.93 ms; copying the 149 KB PDF in memory takes 1.8 µs ([table](tables.md#floors)).

ZeRechnung does not use `encoding/xml` and goes below these floors: it reads the 13 KB XML into its Go model in 18.2 µs (104 allocations), the 19 KB one in 32.4 µs and the 1.3 MB one in 1.11 ms.

## Results

The tables of each operation are in `tables.md`: the best time in bold, "×n" the gap with that best time, memory and allocations per operation as `go test -benchmem` gives them.

### Extraction of the XML

[Table](tables.md#extraction). The failures are those described in [`go/README.md`](../../README.md#known-specifics) and [`go/COVERAGE.md`](../../COVERAGE.md#extraction-pdfs-whose-xml-is-extracted):

- pdfcpu, and every library built on it, rejects `/AFRelationship` in a PDF 1.3;
- gopdfattach rejects the `ModDate` date of the FNFE examples;
- taha looks for the XML with a regular expression in the raw bytes, which does not work when the stream is compressed.

pdf0 does not expose extraction on its own: it only appears in the full check.

### Parsing XML → model

[Table](tables.md#parsing). pdf0, papierleicht and litho have no invoice model. A fast parse says nothing about its fidelity: fX loses the VAT breakdown, taha stores amounts as whole cents. ZeRechnung's parsing went up 4 to 9% since 2026-11-17: its model now also carries the data of FatturaPA and Facturae.

### Validation

[Table](tables.md#validation). ZeRechnung flags the same 6 files as papierleicht and pdf0: BR-CL-25 on two examples (electronic address under scheme 9958), CII-SR-465 on the four XRECHNUNG examples.

On the 1.3 MB XML, the time of the other libraries is almost entirely that of parsing the base64 attachment: they are all close to the `encoding/xml` floor (6.93 ms). ZeRechnung validates this file in 757 µs. Its validation works on the XML tree and checks the base64 without decoding it. That is why it takes less time than its parsing into the model (1.11 ms), which decodes the attachment.

### Writing XML

[Table](tables.md#writing). ZeRechnung writes the 13 KB invoice in 3.3 µs with a single 8 KB allocation; the next ones, fX and dotwave, take 20.3 and 20.4 µs.

### Embedding the XML into an existing PDF

[Table](tables.md#embedding). "Failed" on the host with an xref stream: andee and kanjo return a PDF without error, but this PDF cannot be read back. They rewrite the host and lose the objects stored in object streams: the file goes from 136 KB to 23–25 KB and references missing objects. litho does more than embed: it remediates the PDF to PDF/A and rewrites it entirely. ZeRechnung keeps the bytes of the host and appends an incremental update, which keeps an existing signature valid.

On the fixed hosts, ZeRechnung embeds in 89.4 µs (classic xref table) and 92.0 µs (xref stream), 3% more than on 2026-11-17 (86.7 and 89.2 µs, on the former hosts), with 359 allocations instead of 301 on the host with a classic xref table.

### Full check of a Factur-X PDF

[Table](tables.md#check). ZeRechnung's check went from 74.2 µs (2026-11-17) to 832 µs, and from 508 to 2,376 allocations. It now verifies the PDF/A requirements across the whole file (criterion P9 of the [ZeRechnung grid](https://github.com/ritoon/zerechnung/wiki/Grille-de-la-norme), [ritoon/zerechnung#73](https://github.com/ritoon/zerechnung/pull/73)): it reads every object, the page content and the font programs (CFF, TrueType, OpenType), and checks the JPEG 2000 images. These checks catch what veraPDF would reject and are always on. It remains the fastest of the five, but its lead over DCNWS is down to 1.3 times.

## Allocations per call

The [table](tables.md#allocations-per-call) gives, for one call of each operation, the bytes allocated and the number of allocations, as `go test -benchmem` counts them (median of the runs). It is all the memory the call requests, including what it frees before returning: the work left to the garbage collector. It is not the memory the process occupies, which also depends on the runtime and on the garbage collector settings.

- **ZeRechnung allocates the least on all seven operations, in bytes as in number of allocations.** Against the leanest of the other libraries, it makes from 1.4 times fewer allocations (extraction: 228 against 318 for speedata) to 175 times fewer (writing: 1 against 175 for fX).
- **Reading a 13 KB invoice takes 104 allocations and 28 KB.** The leanest of the others, fX, makes 1,165 for 53 KB. Tokenization alone with `encoding/xml` already makes 711: ZeRechnung's dedicated reader takes the texts as they are in the input and fills the model without reflection.
- **Validating the same invoice takes 75 allocations and 23 KB**, against 1,462 allocations and 67 KB for pdf0, the only other validator with exact verdicts, and 254,560 allocations and 65.6 MB for papierleicht, which runs the official XSLT. Validation makes fewer allocations than reading: it works on the XML tree without building the model.
- **Writing the XML takes a single 8 KB allocation**, the output buffer. fX makes 175, DCNWS 1,130.
- **Embedding takes 376 allocations and 226 KB** (host with an xref stream), against 3,762 and 1.5 MB for the pdfcpu recipe and 8,552 and 1.2 MB for pdf0: the incremental update only writes the new objects. litho, which rewrites the whole PDF, makes 383,412 for 34.0 MB.
- **The full check, now ten times slower than on 2026-11-17, stays lean in memory**: 2,376 allocations and 701 KB, against 24,617 allocations and 896 KB for DCNWS, and 7,536 allocations and 1.8 MB for pdf0.
- **On the 1.3 MB XML, ZeRechnung allocates 1.3 MB in 159 allocations**: the tree keeps the text of the file, but the base64 attachment is neither copied in pieces nor decoded. The others allocate 4.1 to 24.1 MB.

## Where the time goes

1. **`encoding/xml`.** Every other library that has a model goes through `encoding/xml` (Unmarshal or tokens). Their best parse (116 µs) is only 1.2 times above tokenization alone (96 µs): a better use of `encoding/xml` cannot do much better. ZeRechnung replaces it with a dedicated reader:
   - a single pass over the bytes, without intermediate tokens;
   - texts taken as they are in the input when they contain neither a reference nor a carriage return;
   - a model filled without reflection.

   This reader accepts exactly the documents that `encoding/xml` accepted and builds the same tree; differential fuzzing checks it (233 million executions without a difference).
2. **Reading the whole PDF.** pdfcpu reads, decodes and validates every object of the file before returning an attachment. Its time grows with the size of the PDF (329 µs for 149 KB, 2.5 ms for 1.1 MB). A lazy reader starts from the xref table and only resolves the Catalog, the names tree, `/AF` and the invoice stream: litho stays at 153 µs on 1.1 MB, ZeRechnung at 33 µs. ZeRechnung's full check, however, now reads the whole file to verify PDF/A: that is most of its 832 µs.
3. **Schematrons run on the fly.** papierleicht runs the official XSLT with an XSLT 3.0 engine written in Go: 255,000 allocations and 66 MB per invoice. DCNWS interprets the schematrons with its own XPath engine: it is 6 times slower than pdf0, which generates Go code from the same rules and gives the same verdicts in 128 µs. ZeRechnung also rewrites the rules in Go and evaluates them on the XML tree: same verdicts in 25 µs.
4. **Rewriting the whole PDF.** The libraries that rewrite the whole file to add an attachment pay the cost of serializing 136 KB and several thousand objects. An incremental update only writes the new or modified objects (FileSpec, invoice stream, names tree, Catalog, XMP) and a new xref section. That is what ZeRechnung does: 89 µs on the host with a classic xref table, 92 µs on the host with an xref stream.

## Objectives and results of ZeRechnung

ZeRechnung's own development objectives, kept as a record: they are not a criterion of this bench.

The objectives started from the best **correct** result measured for each operation among the other libraries. ZeRechnung is measured with the same harness, on the same machine, on the same day.

| Operation | Best of the others (correct) | Objective | ZeRechnung | Gain |
|---|---|---|---|---|
| Extraction, 149 KB PDF | 72.6 µs (speedata through pdfdisassembler) | ≤ 40 µs | **30.0 µs** | ×2.4 |
| Extraction, 1.1 MB PDF | 153 µs (litho) | ≤ 60 µs, whatever the size of the PDF | **32.8 µs** | ×4.7 |
| Parsing, 13 KB XML | 116 µs (angelo) | ≤ 50 µs | **18.2 µs** | ×6.4 |
| Validation EN 16931 + Factur-X + BR-FR, 13 KB XML | 128 µs (pdf0, without BR-FR) | ≤ 100 µs, with the 59 BR-FR rules | **38.4 µs** with BR-FR; 24.6 µs without | ×3.3 (×5.2 without BR-FR) |
| Writing, 13 KB XML | 20.3 µs (fX) | ≤ 15 µs | **3.3 µs** | ×6.2 |
| Embedding, 136 KB host PDF | 486 µs (pdf0, host with an xref stream) | ≤ 150 µs, incremental update | **92.0 µs** | ×5.3 |
| Full check, 149 KB PDF | 1.11 ms (DCNWS) | ≤ 300 µs | 832 µs, **not reached** | ×1.3 |

The time objectives are reached, except that of the full check: 832 µs for 300 µs aimed at, since the check verifies PDF/A across the whole file (it was 74.2 µs on 2026-11-17). Elsewhere, the margin goes from 1.3 times (extraction of the 149 KB PDF) to 4.5 times (writing). Validation with BR-FR is measured separately, with the same harness and `Rules: Default | France` (6 runs): 38.4 µs on the 13 KB XML (205 allocations, 35 KB), 61.7 µs on the 19 KB one, against 33.6 and 55.1 µs on 2026-11-17. The common bench uses the default rules; the BR-FR measurement was made by a temporary benchmark, outside the harness.

And without compromise on accuracy:

- **104 PDFs out of 104 extracted**: reached.
- **The same verdicts as the official artifacts on the 26 valid XML files**: reached, with the same 6 files flagged as papierleicht. The negative cases of the corpus are not compared by this bench; they are compared by ZeRechnung's CI, against KoSIT and Mustang, and by the [conformance cases](../../../cases/README.md) of this repository (score 99 for Germany, [Confidence by country](../../README.md#confidence-by-country)).
- **A correct embedding whatever the structure of the host PDF**: checked by the bench on a classic xref table and on a host with an xref stream and object streams. Hosts that already contain incremental updates are not covered by this bench.
- **No global lock**: the library has no mutex. Shared state is limited to `sync.Pool`s of decompression buffers, a table initialized once (`sync.Once`) and the interning cache of the XML reader, without a lock (atomic operations). Parallel throughput is not measured yet. Since [ritoon/zerechnung#151](https://github.com/ritoon/zerechnung/pull/151), `Check` stays lock-free; only the font cache of a `Checker`, optional, is protected by a mutex, and the tables of the schemas and rule sets are built on first use (`sync.OnceValue`).

## Since the campaign

ZeRechnung's issues [#94](https://github.com/ritoon/zerechnung/issues/94) and [#95](https://github.com/ritoon/zerechnung/issues/95) took up the costs this campaign brought to light ([ritoon/zerechnung#151](https://github.com/ritoon/zerechnung/pull/151), merged as [`cf8e8e4`](https://github.com/ritoon/zerechnung/commit/cf8e8e4fca571b450b7190227fd3ec28c2406e45)). The figures below come from ZeRechnung's own benchmarks (`go test -bench` in its repository, Apple M4 Pro, Go 1.27.4), not from this harness: they do not compare directly with the tables of this campaign. Before: commit [`9b9f489`](https://github.com/ritoon/zerechnung/commit/9b9f489), which already checked the 149 KB PDF in 567 µs instead of the 832 µs of the campaign, thanks to ritoon/zerechnung#91 and #112.

| Operation | Before (`9b9f489`) | After |
|---|---|---|
| Full check, 149 KB PDF | 567 µs · 173 KB · 1,461 allocations | 567 µs · 160 KB · 854 allocations |
| Full check with a `Checker`, same fonts | — (567 µs without cache) | **330 µs** (−42%) |
| `PDFABasic` check, 149 KB PDF | 81 µs · 582 allocations | 83 µs · 536 allocations |
| Extraction, 149 KB PDF | 25.1 µs · 39 KB · 229 allocations | **23.4 µs** · 36 KB · 187 allocations |
| Read and validate the 13 KB XML | 40 µs · 179 allocations (`cii.Parse` then `validate.XML`) | **30 µs** · 109 allocations (`validate.Parse`) |
| Read and check the 149 KB PDF, `PDFABasic` | 131 µs (`Read` then `Check`) | **87 µs** (`ReadAndCheck`) |
| Package import, standard library included | 2.9 MB · 25,654 allocations · 1.8 ms | **180 KB** · 1,262 allocations · 0.3 ms |
| Package import, packages of the module only | 2.8 MB · 25,384 allocations | **125 KB** · 995 allocations |

- **The font cache**: the invoices of one issuer embed the same fonts, and decompressing them takes half of the full check. A `Checker` keeps them, keyed by SHA-256: 34 µs to hash the three fonts, against 7 µs with `hash/maphash`, but no collision is possible, hence no wrong verdict. ZeRechnung's HTTP server shares one.
- **The Flate decompressor**: 777 MB/s on the fonts, 1.20 GB/s on the XML, 1.12 GB/s on the content streams, 819 MB/s on the object streams. The objective of 800 MB/s on the fonts is not reached: the time goes into the chain of table lookups, and larger primary tables cost more than they bring.
- **The import**: the tables are built on the first document of their format, which adds about 0.2 ms to the first invoice of each format in a fresh process.
- **The `zerechnung` command** is built with a CPU profile (PGO): −2.9% on the files of ZeRechnung's `testdata`, −1.4% on the corpus.
- **Allocation budgets** make ZeRechnung's tests fail if `Extract`, `Check`, `cii.Parse` or `validate.XML` allocates markedly more (see [Testing](https://github.com/ritoon/zerechnung/wiki/Testing#cost-budgets) on its wiki).
- **Still slow**: validating the `EN16931_Einfach` invoice in UBL (6 KB) takes 208 µs and 6,700 allocations, against 22 µs and 80 allocations for the same invoice in CII (13 KB). The paths of the UBL-CR syntax rules are split at every node of the document.

## Reproduce

From [`go/`](../../README.md#usage):

```bash
./run.sh setup     # ZUGFeRD corpus (sparse) and host PDFs in ../testdata, clone of solarpush/fX
./run.sh survey    # accuracy on the whole corpus
./run.sh bench     # benchmarks (COUNT=3, BENCHTIME=1s by default)
./run.sh report    # Markdown tables in results/<date>/tables.md
```

To measure ZeRechnung alone again, as for the figures of this page:

```bash
COUNT=6 ./run.sh bench ritoon-zerechnung
```

The `ritoon-zerechnung` module measures the ZeRechnung version its `go.mod` requires; `ZERECHNUNG_DIR` measures a local clone instead (see [Measured ZeRechnung version](../../../README.md#measured-zerechnung-version)). The output `bench_ritoon-zerechnung.txt` starts with the measured version.

The raw outputs of this campaign are in this folder: `bench_*.txt` for the times and allocations (6 runs for ZeRechnung), `survey_*.txt` for the accuracy, `cases_*.jsonl` for the conformance cases. Those of the previous campaigns remain in [`../2026-11-17/`](../2026-11-17/tables.md) (v0.1.0) and [`../2026-11-16/`](../2026-11-16/tables.md).
