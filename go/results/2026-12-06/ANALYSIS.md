# Analysis of the Go campaign of 2026-12-06

> **Note (2026-12-07).** This analysis was written when these benches still took ZeRechnung as their subject, before the repository compared every library alike ([Impartiality](../../../README.md#impartiality)). Its sections on ZeRechnung are its author's notes, kept as a record; the figures are those of [`tables.md`](tables.md), and the summary of the run, written for every library alike, is in the [README](../../README.md#results-of-2026-12-06).

Measured on 2026-12-06 on fourteen existing Go libraries and on ZeRechnung [v0.3.0](https://github.com/ritoon/zerechnung/releases/tag/v0.3.0), with the same harness and on the same machine as on 2026-11-22: response time, allocations per call, accuracy on the corpus and conformance cases. Every library is at its latest release (commit `2437608`). The full tables are in [`tables.md`](tables.md), the raw outputs next to it; the harness, how each library is called and the known specifics are in [`go/README.md`](../../README.md). The libraries of the eight other languages, and the CPU time and peak memory of ZeRechnung, are covered in [`results/2026-12-06/ANALYSIS.md`](../../../results/2026-12-06/ANALYSIS.md).

This page says what changed since the campaign of 2026-11-22 ([analysis](../2026-11-22/ANALYSIS.md), [tables](../2026-11-22/tables.md)) and why. Where the time goes in the other libraries (`encoding/xml`, reading the whole PDF, schematrons run on the fly, rewriting the whole PDF) has not changed: see [that analysis](../2026-11-22/ANALYSIS.md#where-the-time-goes).

## Key points

- **ZeRechnung is the fastest on all six operations and allocates the least on each one.** It extracts the XML in 23 µs, parses in 18.5 µs, validates in 26 µs, writes in 3.3 µs, embeds in 90 µs and checks a full PDF in 579 µs: 1.9 to 6.1 times faster than the best of the other libraries (1.3 to 6.4 on 2026-11-22; details in [Objectives and results of ZeRechnung](#objectives-and-results-of-zerechnung)). It extracts the 104 PDFs of the corpus and flags exactly the 6 valid invoices that the official artifacts flag.
- **The full check takes 579 µs instead of 832 µs (−30%)** and allocates 154 KB in 818 allocations instead of 701 KB in 2,376. It still verifies PDF/A across the whole file; ritoon/zerechnung#91, #112 and #151 made this reading cheaper. Its lead over DCNWS (1.10 ms) goes from 1.3 to 1.9 times; the objective of 300 µs is still not reached.
- **Extraction takes 23.3 µs instead of 30.0 µs (−22%)** on the 149 KB PDF, with 187 allocations instead of 228 (ritoon/zerechnung#151). The figures that ZeRechnung's own benchmarks gave after #151 (23.4 µs, 187 allocations; [previous analysis](../2026-11-22/ANALYSIS.md#since-the-campaign)) are confirmed by this harness.
- **Parsing, validation, writing and embedding moved by −2 to +6%**, within the variation between runs.
- **ZeRechnung now scores 100 for Germany** (99 on 2026-11-22): it accepts the valid CII case with `TestIndicator` (commit [`218a2f2`](https://github.com/ritoon/zerechnung/commit/218a2f2)).
- **speedata v0.1.1 checks the EN 16931 code lists**: it now flags the 2 valid invoices that break BR-CL-25, like the CEN artifacts, and validates the 13 KB XML in 1.87 ms instead of 1.06 ms. **litho v0.0.24** embeds into the host with an xref stream in 38.54 ms instead of 34.63 ms.
- **The twelve libraries whose version did not change moved by −9.5 to +7.6%** (median −1.1%); their confidence scores did not change.

## Method

The operations, the input files and the measurement rules are those of [`go/README.md`](../../README.md#measured-operations) and of the [common protocol](../../../PROTOCOL.md#input-files); the input files are the same bytes of the ZUGFeRD corpus (commit `84f8d8f`) and the two host PDFs of [`testdata/`](../../../testdata/README.md), fixed on 2026-11-22.

### Environment

| | |
|---|---|
| Machine | Apple M4 Pro, 14 cores, 24 GB of memory |
| System | macOS 26.6 (Darwin 25.6.0) |
| Power | on mains power, high performance mode (`powermode 2`) |
| Go | 1.27.4 for every module |
| Command | `go test -run xxx -bench . -benchmem -count 3 -benchtime 1s` |
| Reported value | median of the 3 runs, ZeRechnung included (6 runs on 2026-11-22) |
| Allocations | bytes and number of allocations per call, counted by `-benchmem` |
| When | surveys from 19:34 to 19:35, timings from 19:35 to 19:45, conformance cases at 22:20 (local time, UTC+1) |

The campaign ran first in the evening, before the cross-language campaign. Spotlight was indexing the dependencies installed for the new versions, and Docker and Chrome were running: the load average was around 8. The libraries whose version did not change moved by a median of −1.1% against 2026-11-22: this load did not shift the campaign as a whole.

Each benchmark uses `b.Loop()` and runs on a single goroutine. Parallel throughput is not measured. The versions of the libraries are in [How each library is called](../../README.md#how-each-library-is-called).

### Scope of the validations

Unchanged since 2026-11-22, except speedata, which now also checks the EN 16931 code lists ([below](#library-updates)):

- pdf0/formalis, papierleicht and DCNWS apply the equivalent of the official schematrons;
- speedata applies its business rules, its syntax checks and, since v0.1.0, the code list rules BR-CL-01 to BR-CL-26 generated from the CEN schematron;
- angelo and fX apply a few dozen checks;
- ZeRechnung applies its default rules: the schema of the profile, the 793 EN 16931 assertions of the CEN artifacts, the Factur-X profile rules, and the BR-DE rules for XRECHNUNG invoices. The French BR-FR rules, an option, were not measured in this run.

## Floors

Tokenizing the 13 KB XML with `encoding/xml` (`RawToken`) takes 97.3 µs and 711 allocations (96.3 µs on 2026-11-22), the 19 KB XML 154 µs, the 1.3 MB XML 7.46 ms (6.93 ms); copying the 149 KB PDF in memory takes 1.8 µs ([table](tables.md#floors)). ZeRechnung does not use `encoding/xml` and reads the 13 KB XML into its Go model in 18.5 µs (104 allocations), five times less than this floor. The other libraries that have a model read it in 113 to 236 µs (490 µs for gobl.de).

## Results

The tables of each operation are in `tables.md`: the best time in bold, "×n" the gap with that best time, memory and allocations per operation as `go test -benchmem` gives them.

| Operation | ZeRechnung | Best of the others | Gap |
|---|---|---|---|
| [Extraction](tables.md#extraction), 149 KB PDF | 23.3 µs | speedata 73.6 µs | ×3.2 |
| Extraction, 1.1 MB PDF | 26.1 µs | litho 149 µs | ×5.7 |
| [Parsing](tables.md#parsing), 13 KB XML | 18.5 µs | angelo 113 µs, fX 114 µs | ×6.1 |
| [Validation](tables.md#validation), 13 KB XML | 26.1 µs | fX 115 µs (rejects the 26 valid files), pdf0 130 µs (exact verdicts) | ×4.4; ×5.0 |
| [Writing](tables.md#writing), 13 KB XML | 3.3 µs | fX 20.0 µs, dotwave 20.9 µs | ×6.1 |
| [Embedding](tables.md#embedding), host with a classic xref table | 89.7 µs | kanjo 293 µs (broken PDF on the other host), pdf0 392 µs | ×3.3; ×4.4 |
| Embedding, host with an xref stream | 90.2 µs | pdfcpu recipe of this bench 423 µs, pdf0 459 µs | ×4.7; ×5.1 |
| [Full check](tables.md#check), 149 KB PDF | 579 µs | DCNWS 1.10 ms | ×1.9 |

- **Extraction** still mostly depends on the PDF reader. The lazy readers extract the XML of the 1.1 MB PDF in 26.1 µs (ZeRechnung), 149 µs (litho) or 244 µs (speedata through pdfdisassembler); pdfcpu, which parses and validates the whole file, takes 2.52 ms and fails on 29 of the 104 PDFs.
- **Validation**: ZeRechnung, pdf0 and papierleicht flag the same 6 files (BR-CL-25 on two examples, CII-SR-465 on the four XRECHNUNG examples); speedata and DCNWS flag the 2 files that break BR-CL-25, like the CEN artifacts without the KoSIT configuration. papierleicht, which runs the official XSLT, takes 13.45 ms and allocates 65.6 MB per invoice. On the 1.3 MB XML, ZeRechnung validates in 795 µs, less than its parse into the model (1.14 ms): its validation checks the base64 attachment without decoding it.
- **Embedding** costs 0.29 to 1.62 ms for most libraries and 34 to 39 ms for litho, which remediates and rewrites the whole PDF. ZeRechnung appends an incremental update.
- **Full check**: ZeRechnung (579 µs) is followed by DCNWS (1.10 ms), pdf0 (2.21 ms), papierleicht (13.91 ms) and litho (19.93 ms).

## Allocations per call

The [table](tables.md#allocations-per-call) gives, for one call of each operation, the bytes allocated and the number of allocations (median of the runs): all the memory the call requests, including what it frees before returning.

- **ZeRechnung allocates the least on all seven operations, in bytes as in number of allocations.** Against the leanest of the other libraries, it makes from 1.7 times fewer allocations (extraction: 187 against 318 for speedata) to 175 times fewer (writing: 1 against 175 for fX).
- **Reading a 13 KB invoice takes 104 allocations and 29 KB**, against 1,165 and 53 KB for fX; tokenization alone with `encoding/xml` makes 711.
- **Validating it takes 75 allocations and 23 KB**, against 1,462 and 67 KB for pdf0, the only other validator with exact verdicts, and 254,560 and 65.6 MB for papierleicht.
- **Writing the XML takes a single 8 KB allocation**, the output buffer.
- **Embedding takes 328 allocations and 219 KB** (host with an xref stream), against 3,762 and 1.4 MB for the pdfcpu recipe and 8,552 and 1.2 MB for pdf0. litho makes 383,541 for 35.3 MB.
- **The full check takes 818 allocations and 154 KB**, against 24,617 and 896 KB for DCNWS and 7,536 and 1.8 MB for pdf0. On 2026-11-22, it took 2,376 and 701 KB.
- **On the 1.3 MB XML, ZeRechnung allocates 1.3 MB in 398 allocations**: the tree keeps the text of the file, without copying or decoding the base64 attachment. The others allocate 4.1 to 24.1 MB.

## Changes since 2026-11-22

### ZeRechnung v0.3.0

On 2026-11-22, this campaign measured ZeRechnung at commit [`3a3b11a`](https://github.com/ritoon/zerechnung/commit/3a3b11a) (6 runs) and ran the conformance cases at commit [`724b388`](https://github.com/ritoon/zerechnung/commit/724b388).

| Operation | 2026-11-22 | 2026-12-06 | Change |
|---|---|---|---|
| Extraction, 149 KB PDF | 30.0 µs · 39 KB · 228 | 23.3 µs · 36 KB · 187 | −22% |
| Extraction, 1.1 MB PDF | 32.8 µs | 26.1 µs | −20% |
| Extraction, MINIMUM PDF | 11.2 µs | 11.5 µs | +3% |
| Extraction, EXTENDED PDF | 36.7 µs | 31.3 µs | −15% |
| Parsing, 13 KB XML | 18.2 µs · 28 KB · 104 | 18.5 µs · 29 KB · 104 | +2% |
| Parsing, 1.3 MB XML | 1.11 ms | 1.14 ms | +3% |
| Validation, 13 KB XML | 24.6 µs · 23 KB · 75 | 26.1 µs · 23 KB · 75 | +6% |
| Validation, 19 KB XML | 44.1 µs | 43.4 µs | −2% |
| Validation, 1.3 MB XML | 757 µs · 1.3 MB · 159 | 795 µs · 1.3 MB · 398 | +5% |
| Writing, 13 KB XML | 3.3 µs · 8 KB · 1 | 3.3 µs · 8 KB · 1 | 0% |
| Embedding, host with a classic xref table | 89.4 µs · 231 KB · 359 | 89.7 µs · 223 KB · 310 | 0% |
| Embedding, host with an xref stream | 92.0 µs · 226 KB · 376 | 90.2 µs · 219 KB · 328 | −2% |
| Full check, 149 KB PDF | 832 µs · 701 KB · 2,376 | 579 µs · 154 KB · 818 | −30% |
| Full check, 1.1 MB PDF | 860 µs | 649 µs | −25% |

- **Full check.** Since [ritoon/zerechnung#73](https://github.com/ritoon/zerechnung/pull/73), already in `3a3b11a`, `Check` verifies the PDF/A requirements across the whole file. [ritoon/zerechnung#91](https://github.com/ritoon/zerechnung/pull/91) and [#112](https://github.com/ritoon/zerechnung/pull/112) (2026-11-22) lightened the reading of the fonts and of the XMP; ZeRechnung's own benchmarks measured 567 µs after them. [ritoon/zerechnung#151](https://github.com/ritoon/zerechnung/pull/151) (2026-11-23) reads the operands of the content streams as typed values, replaces regular expressions with hand-written code and reads the XMP in blocks (854 allocations), and commit [`8c1b3a9`](https://github.com/ritoon/zerechnung/commit/8c1b3a9) brought each operand from 128 to 32 bytes. The bench calls `zerechnung.Check`, without the font cache of a `zerechnung.Checker`: with that cache, ZeRechnung's own benchmarks measured 330 µs when the same fonts come back.
- **Extraction.** ritoon/zerechnung#151 sped up `Extract` (−22% on the 149 KB PDF, −20% on the 1.1 MB PDF, −15% on the EXTENDED PDF). The MINIMUM PDF did not gain (+3%).
- **Allocations.** The number of allocations of a call no longer depends on the process ([ritoon/zerechnung#216](https://github.com/ritoon/zerechnung/pull/216)): the interning table of the XML reader, indexed by a hash whose seed is drawn at the start of each process, was direct-mapped, and depending on the seed two strings of the same invoice could evict each other. On 2026-11-22, the cross-language campaign counted 111 and 82 allocations for the parse and the validation that this campaign counted 104 and 75; both now count 104 and 75. The 159 allocations of the 1.3 MB validation were a favorable draw: the same code, run again in a new process, gives 408; v0.3.0 gives 398 in both campaigns.
- **Other operations.** Parsing, validation, writing and embedding moved by −2 to +6%. The cross-language campaign of the same evening measured the same operations 2 to 9% faster than on 2026-11-22: these gaps are within the variation between runs.
- **Peak memory**, measured by the cross-language campaign only: 3 to 6.5 MiB more per process for the same bytes per call, because the binary grew with the formats and national rules of v0.3.0 (see [Peak memory of ZeRechnung](../../../results/2026-12-06/ANALYSIS.md#peak-memory-of-zerechnung)).

### Library updates

- **speedata/einvoice v0.0.23 → v0.1.1** (pdfdisassembler v0.0.9 unchanged). v0.1.0 added the validation of the EN 16931 code lists (BR-CL-01 to BR-CL-26) on the XML tree of the parsed invoice, generated from the CEN schematron, and more Peppol BIS 3 rules (speedata/einvoice#208 and #203, according to its changelog). In this bench:
  - validation flags 2 of the 26 valid files (0 before): BR-CL-25 on `EN16931_ElektronischeAdresse` and `EN16931_RechnungsUebertragung`, the two files that the CEN artifacts flag (electronic address under scheme 9958);
  - validation takes 1.87 ms instead of 1.06 ms on the 13 KB XML, 3.48 ms instead of 1.94 ms on the 19 KB XML, 9.48 ms instead of 8.35 ms on the 1.3 MB XML, and allocates 3.7 MB in 87,642 allocations instead of 1.9 MB in 46,459 (13 KB XML);
  - parsing takes 206 µs (207 µs), with 4,571 allocations instead of 4,531; writing 27.5 µs (27.1 µs); extraction 73.6 µs (72.6 µs).
- **gotenberg/litho v0.0.18 → v0.0.24**: embedding into the host with an xref stream takes 38.54 ms instead of 34.63 ms (+11%) and allocates 35.3 MB instead of 34.0 MB (383,541 allocations instead of 383,412); into the host with a classic xref table, 34.37 ms (34.42 ms). Extraction (105 and 149 µs) and the full check (19.93 ms) moved by less than 3%.

### Libraries whose version did not change

The twelve others moved by −9.5 to +7.6% over the 111 figures compared, median −1.1%. The largest moves: DCNWS embeds into the host with an xref stream in 1.62 ms instead of 1.79 ms (−9.5%), papierleicht extracts the XML of the 1.1 MB PDF in 2.54 ms instead of 2.36 ms (+7.6%). Their allocations per call changed by at most 5.

## Objectives and results of ZeRechnung

ZeRechnung's own development objectives, kept as a record: they are not a criterion of this bench.

The objectives started from the best **correct** result measured for each operation among the other libraries. ZeRechnung is measured with the same harness, on the same machine, on the same day.

| Operation | Best of the others (correct) | Objective | ZeRechnung | Gain |
|---|---|---|---|---|
| Extraction, 149 KB PDF | 73.6 µs (speedata through pdfdisassembler) | ≤ 40 µs | **23.3 µs** | ×3.2 |
| Extraction, 1.1 MB PDF | 149 µs (litho) | ≤ 60 µs, whatever the size of the PDF | **26.1 µs** | ×5.7 |
| Parsing, 13 KB XML | 113 µs (angelo) | ≤ 50 µs | **18.5 µs** | ×6.1 |
| Validation EN 16931 + Factur-X + BR-FR, 13 KB XML | 130 µs (pdf0, without BR-FR) | ≤ 100 µs, with the 59 BR-FR rules | **26.1 µs** without BR-FR; with BR-FR not measured in this run (38.4 µs on 2026-11-22) | ×5.0 without BR-FR |
| Writing, 13 KB XML | 20.0 µs (fX) | ≤ 15 µs | **3.3 µs** | ×6.1 |
| Embedding, 136 KB host PDF | 459 µs (pdf0, host with an xref stream) | ≤ 150 µs, incremental update | **90.2 µs** | ×5.1 |
| Full check, 149 KB PDF | 1.10 ms (DCNWS) | ≤ 300 µs | 579 µs, **not reached** | ×1.9 |

The time objectives are reached, except that of the full check: 579 µs for 300 µs aimed at, against 832 µs on 2026-11-22. Elsewhere, the margin goes from 1.7 times (embedding, extraction of the 149 KB PDF) to 4.5 times (writing).

And without compromise on accuracy:

- **104 PDFs out of 104 extracted**: reached.
- **The same verdicts as the official artifacts on the 26 valid XML files**: reached, with the same 6 files flagged as papierleicht and pdf0.
- **The conformance cases** of this repository: score 100 for Germany, an upper bound since the mutation cases come from ZeRechnung's tests ([below](#confidence-by-country)).
- **A correct embedding whatever the structure of the host PDF**: checked by the bench on a classic xref table and on a host with an xref stream and object streams. Hosts that already contain incremental updates are not covered by this bench.

## Confidence by country

Conformance cases of [`../../../cases`](../../../cases/README.md), run on 2026-12-06 at 22:20 with ZeRechnung v0.3.0 and the module versions of this campaign ([table](tables.md#confidence-germany-de)). Only ZeRechnung's row changed:

| Library | Germany | EN 16931, CII | EN 16931, UBL | XRechnung, CII | XRechnung, UBL | Valid accepted | Invalid rejected |
|---|---|---|---|---|---|---|---|
| ZeRechnung, 2026-11-22 (`724b388`) | 99 | 96 | 100 | 100 | 100 | 207/208 | 351/351 |
| ZeRechnung, 2026-12-06 (v0.3.0) | **100** | 100 | 100 | 100 | 100 | 208/208 | 351/351 |

On 2026-11-22, ZeRechnung rejected a valid CII invoice with `TestIndicator`: its Factur-X EN16931 schema does not allow this element, and CII-SR-002 is only a warning for the reference. Since commit [`218a2f2`](https://github.com/ritoon/zerechnung/commit/218a2f2), a plain EN 16931 XML is checked against the full CII D16B schema, as in KoSIT; the XML of a Factur-X PDF keeps the schema of its profile.

The other scores did not change: pdf0 93, DCNWS 81, papierleicht 63, kanjo 61, andee 37, gobl.de 24, taha 20, angelo 11, fX 0. speedata (no `TestCases` in its module) and litho (which only checks a whole PDF) are not rated.

## Reproduce

From [`go/`](../../README.md#usage):

```bash
./run.sh setup     # ZUGFeRD corpus (sparse) and host PDFs in ../testdata, clone of solarpush/fX, KoSIT test suite
./run.sh survey    # accuracy on the whole corpus
./run.sh cases     # conformance cases of ../cases
./run.sh bench     # benchmarks (COUNT=3, BENCHTIME=1s by default)
./run.sh report    # Markdown tables in results/<date>/tables.md
```

The `ritoon-zerechnung` module measures the ZeRechnung version its `go.mod` requires (v0.3.0); `ZERECHNUNG_DIR` measures a local clone instead (see [Measured ZeRechnung version](../../../README.md#measured-zerechnung-version)). The output `bench_ritoon-zerechnung.txt` starts with the measured version.

The raw outputs of this campaign are in this folder: `bench_*.txt` for the times and allocations (3 runs for every module), `survey_*.txt` for the accuracy, `cases_*.jsonl` for the conformance cases. Those of the previous campaigns remain in [`../2026-11-22/`](../2026-11-22/tables.md), [`../2026-11-17/`](../2026-11-17/tables.md) (v0.1.0) and [`../2026-11-16/`](../2026-11-16/tables.md).
