# Analysis of the Go campaign of 2026-12-07

Measured on 2026-12-07 on the 25 modules of `go/libs`: 21 libraries and 4 floors, with the same harness and on the same machine as on 2026-12-06. The campaign covers response time, allocations per call, accuracy on the corpus and conformance cases. Nine modules are measured for the first time:

- audren v0.2.1;
- gobl.cii v0.85.0 and gobl.peppol v0.0.5 (GOBL v0.512.0);
- gobl.xinvoice v0.10.0 (GOBL v0.213.2);
- jxsl13 v0.2.0;
- xinv at commit `7b2f526`;
- surfeur v0.3.1;
- the seehuhn.de/go/pdf v0.8.0 and wudi/pdfkit v0.0.1 floors.

The sixteen other modules are at the versions of 2026-12-06 (commit `2437608`).

The full tables are in [`tables.md`](tables.md), the raw outputs next to it. How each library is called and the known specifics are in [`go/README.md`](../../README.md). The CPU time and peak memory of the Go modules, measured by the cross-language campaign of the same evening, are in [`results/2026-12-07/ANALYSIS.md`](../../../results/2026-12-07/ANALYSIS.md#cpu-time-and-memory-of-the-go-modules).

This page says what the new modules bring and what changed since the campaign of 2026-12-06 ([analysis](../2026-12-06/ANALYSIS.md), [tables](../2026-12-06/tables.md)).

## Key points

- **ZeRechnung is the fastest on each operation, and the module that allocates the least.** The second and third places go to different modules from one operation to the next ([Results by operation](#results-by-operation)).
- **Three of the new modules enter a second place**:
  - jxsl13, on the extraction of the 149 KB PDF (72.2 µs);
  - audren, on writing (4.4 µs, from a hand-built BASIC model, not comparable with writes from a parsed invoice);
  - the seehuhn floor, on both embeddings (268 and 276 µs), ahead of every library but ZeRechnung.
- **jxsl13 scores 77 for Germany**, fourth of the 14 rated modules. It is ahead of papierleicht (63) and kanjo (61) and behind ZeRechnung ‡ (100), pdf0 (93) and DCNWS (81).
- **The GOBL libraries reject most valid documents** on GOBL's own rules (test VAT identifiers; electronic address rules for gobl.peppol). Of the 26 valid files, they flag 20 (gobl.cii), 25 (gobl.xinvoice) and 26 (gobl.peppol), and they score 7, 4 and 0.
- **The sixteen modules of 2026-12-06 moved by −11 to +14%** (median +1.1%) on the 151 benchmarks they share with that run. Their allocations per call changed by at most 6.
- **One score changed, gobl.de's (24 → 11), at the same version.** Its adapter now reports one entry per GOBL fault, as for the other libraries.

## Method

The operations, the input files and the measurement rules are those of [`go/README.md`](../../README.md#measured-operations) and of the [common protocol](../../../PROTOCOL.md#input-files). The input files are the same bytes of the ZUGFeRD corpus (commit `84f8d8f`) and the two host PDFs of [`testdata/`](../../../testdata/README.md).

| | |
|---|---|
| Machine | Apple M4 Pro, 14 cores, 24 GB of memory |
| System | macOS 26.6 (Darwin 25.6.0) |
| Power | on mains power, high performance mode (`powermode 2`); Docker and Chrome closed |
| Go | 1.27.4 for every module |
| Command | `go test -run xxx -bench . -benchmem -count 3 -benchtime 1s` |
| Reported value | median of the 3 runs |
| Allocations | bytes and number of allocations per call, counted by `-benchmem` |
| When | surveys and conformance cases at 19:49, timings from 19:49 to 20:02, in alphabetical order (local time, UTC+1) |
| Load average | 1.4 to 4.2 during the timings |

The campaign ran first in the evening, before the cross-language campaign. The bursts of load that disturbed part of the cross-language campaign came later, from 20:46. In that campaign, the 25 Go modules were measured again from 23:25. Per module, its timings differ from those of this campaign by −6 to +11% on average over the benchmarks.

Each benchmark uses `b.Loop()` and runs on a single goroutine. Parallel throughput is not measured.

## The nine new modules

| Module | What it does in this bench | Results |
|---|---|---|
| jxsl13 | extraction (pdfdisassembler), parsing, validation (XRechnung 3.0.2 rule pack, then its default pack for another profile), writing | extracts the 149 KB PDF in 72.2 µs and the 104 PDFs; parses 13 KB in 264 µs, validates in 872 µs, writes in 24.7 µs; flags 1 valid file out of 26; 77 for Germany |
| gobl.cii | CII → GOBL import, GOBL validation, GOBL → CII export | parses 13 KB in 477 µs, validates in 1.69 ms, writes in 26.6 µs; flags 20 of the 26 valid files; 7 |
| gobl.peppol | same, with the `peppol-bis-v3` addon | parses in 564 µs, validates in 1.87 ms, writes in 48.5 µs; flags 26 of 26; 0 |
| gobl.xinvoice | same, on GOBL v0.213.2 | parses in 199 µs, validates in 401 µs, writes in 20.8 µs; flags 25 of 26; 4; panics on 3 cases |
| audren | writing from a hand-built BASIC model | 4.4 µs, 15 KB in 91 allocations |
| surfeur | writing from a hand-built model, embedding through pdfcpu v0.13.0 | writes in 16.3 µs; embeds into the host with a classic xref table in 811 µs, fails on the host with an xref stream |
| xinv | embedding only, through the author's forks of pdfcpu and gopdf | 1.13 and 1.20 ms, 5.2 MB in 8,529 to 8,585 allocations |
| seehuhn (floor) | extraction through the name tree and `/AF`, embedding by incremental update written for this bench | extracts in 136 µs (104 PDFs); embeds in 268 and 276 µs, 885 to 986 KB in 920 to 993 allocations |
| pdfkit (floor) | extraction after a full parse of the file | 998 µs on the 149 KB PDF, 3.2 MB in 2,163 allocations; 104 PDFs |

- **jxsl13 and speedata read the PDF with the same pdfdisassembler package**, and extract in the same time (72.2 and 73.3 µs), with the same 401 KB in 318 allocations.
- **jxsl13 validates in two passes for a non-XRechnung document.** Its XRechnung pack refuses the profile, then its default pack (EN 16931 rules, no schema) validates the document again. On the 13 KB XML, this takes 872 µs, 1.2 MB and 18,272 allocations. The only valid file it flags, `XRECHNUNG_Elektron.cii.xml` (1.3 MB), is one of the 6 that the official artifacts flag, but jxsl13 refuses it on a resource limit (`max_text_bytes`), with no rule. On the 5 others, it raises none of the rules of the official artifacts (BR-CL-25 on two files, CII-SR-465 on the four XRECHNUNG files). `ParseValidate_Large` is skipped for the same limit: the 1.1 MB base64 attachment exceeds 1 MB per text node.
- **The GOBL libraries** convert the CII into a GOBL envelope before they validate it. Parsing 13 KB costs 136 KB to 279 KB and 2,768 to 5,342 allocations, against 29 KB to 209 KB and 104 to 2,079 for most libraries that read CII into their own model (speedata 334 KB · 4,571, jxsl13 483 KB · 7,903). Their validation takes 0.40 to 1.87 ms and 548 KB to 1.1 MB.
- **audren and surfeur** write from models built by hand ([`go/README.md`](../../README.md#known-specifics)). audren writes BASIC only, with a single VAT rate. surfeur computes nothing: the totals are passed in.
- **surfeur fails on the host with an xref stream**, like andee and kanjo: it reads the host with pdfcpu and writes it back without the objects stored in object streams. xinv, which also goes through a fork of pdfcpu, succeeds on both hosts.
- **The floors.** seehuhn embeds 1.6 times faster than the pdfcpu recipe on both hosts. pdfkit decodes every stream of the file, images included, before it extracts. It is the slowest extractor of the bench except taha on the MINIMUM PDF.

## Results by operation

| Operation | Fastest | Second and third | Floors |
|---|---|---|---|
| [Extraction](tables.md#extraction), 149 KB PDF | ZeRechnung 24.0 µs | jxsl13 72.2 µs (×3.0), speedata 73.3 µs (×3.1) | seehuhn 136 µs, pdfcpu 336 µs, pdfkit 998 µs |
| Extraction, 1.1 MB PDF | ZeRechnung 27.0 µs | litho 152 µs (×5.6), jxsl13 228 µs (×8.4) | seehuhn 169 µs |
| [Parsing](tables.md#parsing), 13 KB XML | ZeRechnung 17.3 µs | angelo 111 µs (×6.4), fX 119 µs (×6.9) | `encoding/xml` tokens 94.8 µs |
| [Validation](tables.md#validation), 13 KB XML | ZeRechnung 26.8 µs | fX 121 µs (×4.5, rejects the 26 valid files), pdf0 126 µs (×4.7) | — |
| [Writing](tables.md#writing), 13 KB XML | ZeRechnung 3.3 µs | audren 4.4 µs (×1.3) and surfeur 16.3 µs from hand-built models; from a parsed invoice, fX 20.2 µs (×6.1), gobl.xinvoice 20.8 µs (×6.2) | — |
| [Embedding](tables.md#embedding), host with a classic xref table | ZeRechnung 92.9 µs | kanjo 301 µs (×3.2), pdf0 397 µs (×4.3) | seehuhn 268 µs, pdfcpu 444 µs |
| Embedding, host with an xref stream | ZeRechnung 98.4 µs | pdf0 470 µs (×4.8), gopdfattach 1.05 ms (×10.7) | seehuhn 276 µs, pdfcpu 437 µs |
| [Check](tables.md#check), 149 KB PDF | ZeRechnung 599 µs | DCNWS 1.16 ms (×1.9), pdf0 2.22 ms (×3.7) | — |

- **Validation verdicts on the 26 valid files**: ZeRechnung, pdf0 and papierleicht flag the 6 files that the official artifacts flag with the KoSIT configuration. speedata and DCNWS flag the 2 that the CEN artifacts alone flag (BR-CL-25). angelo flags 4, kanjo 9, taha 15, andee 22, fX 26 (it requires a Factur-X profile). jxsl13 flags 1 (a resource limit), and the GOBL libraries 20 to 26.
- **Validation of the 1.3 MB XML**: ZeRechnung 815 µs, then 6.59 to 9.83 ms for most validators, 13.81 ms for kanjo, 15.10 ms for papierleicht and 24.60 ms for gobl.de and gobl.peppol.
- **Embedding** costs 0.27 to 1.68 ms for most modules, and 35 to 37 ms for litho, which remediates and rewrites the whole PDF.

## Allocations per call

The [table](tables.md#allocations-per-call) gives the bytes and the number of allocations of one call (median of the runs), including what the call frees before returning.

- **ZeRechnung allocates the fewest bytes on all seven operations.** The next ones:
  - extraction: DCNWS 184 KB · 4,926, seehuhn 196 KB · 1,496, jxsl13 and speedata 401 KB · 318;
  - parsing: fX 53 KB · 1,165;
  - validation: fX 58 KB · 1,224, pdf0 67 KB · 1,462;
  - writing: audren 15 KB · 91 and surfeur 22 KB · 74 from hand-built models, then gobl.xinvoice 28 KB · 137;
  - embedding: seehuhn 986 KB · 993, pdf0 1.2 MB · 8,552;
  - check: DCNWS 896 KB · 24,617.
- **pdfkit allocates 3.2 MB per extraction**, the most of all extractors: it decodes the streams of the whole file.
- **On the 1.3 MB XML**, the validators allocate 1.3 MB (ZeRechnung, without decoding the base64 attachment) to 24.1 MB (papierleicht). The GOBL libraries allocate 4.7 MB (gobl.xinvoice) to 11.3 MB (gobl.peppol).

## Changes since 2026-12-06

### The sixteen modules whose version did not change

Over the 151 benchmarks they share with 2026-12-06, the times moved by −11 to +14%, median +1.1%. Per module, the average change goes from −4% (andee) to +7% (gobl.de, papierleicht). The largest moves:

- andee parses the 13 KB XML 11% faster;
- papierleicht extracts and validates 10 to 11% more slowly;
- fX parses the 1.3 MB XML 13% more slowly;
- the memory copy of the floor takes 2.0 µs instead of 1.8 µs (+14%).

The allocations per call changed by at most 6: gobl.de validates the 19 KB XML in 25,550 allocations instead of 25,544. Among these sixteen modules, the first two of each operation are those of 2026-12-06; the new modules take the second place on the extraction of the 149 KB PDF (jxsl13), on writing (audren) and on both embeddings (the seehuhn floor).

### gobl.de

Its `TestCases` used to join all the GOBL faults of a document into one message. On 2026-12-06, a valid EN 16931 CII case rejected with GOBL faults and BR-CO-25, which the reference does not check, counted as accepted: the joined GOBL faults carried no identifier the scoring reads. Since 2026-12-07, the adapter reports one entry per fault, as for the other libraries, so these faults count against it. Its score for Germany goes from 24 to 11 (EN 16931, CII: 73 to 20; valid cases accepted: 19 to 6), at the same version.

## Confidence by country

Conformance cases of [`../../../cases`](../../../cases/README.md), run on 2026-12-07 at 19:49 with the versions of this campaign ([table](tables.md#confidence-germany-de)):

| Library | Germany | EN 16931, CII | EN 16931, UBL | XRechnung, CII | XRechnung, UBL | Valid accepted | Invalid rejected |
|---|---|---|---|---|---|---|---|
| gobl.de, 2026-12-06 | 24 | 73 | 0 | 11 | 13 | 19/208 | 341/351 |
| gobl.de, 2026-12-07 | **11** | 20 | 0 | 11 | 13 | 6/208 | 341/351 |
| jxsl13 (new) | 77 | 84 | 63 | 85 | 75 | 172/208 | 299/351 |
| gobl.cii (new) | 7 | 19 | 0 | 10 | 0 | 3/208 | 344/351 |
| gobl.xinvoice (new) | 4 | 17 | 0 | 0 | 0 | 1/208 | 339/351 |
| gobl.peppol (new) | 0 | 0 | 0 | 0 | 0 | 0/208 | 351/351 |

- **jxsl13** raises the BR-DE and Peppol rules (24 of 31, 22 of 22), 51 of the 76 VAT category rules and 20 of the 26 BR rules, but few BR-CL and BR-DEC rules (6 of 22, 1 of 18). Its two rule packs refuse the Extension and CVD documents, which make 30 of the 36 valid cases it rejects. It rejects 299 of the 351 invalid cases.
- **gobl.cii** imports an XRechnung CII under its generic format, without the German addons of gobl.de. **gobl.peppol** raises Peppol rules (5 of 22), but its rules R010 and R020 (electronic address) fire on almost every case, whose addresses use the EAS code `EM`: it accepts none of the 208 valid cases. **gobl.xinvoice** reports no rule codes and refuses UBL credit notes.
- kanjo, gobl.de and gobl.cii reject 13, 1 and 1 valid EN 16931 CII cases under BR-CO-25 alone. No CEN artifact checks this rule, so these rejections are not counted against them ([`../../../cases`](../../../cases/README.md#the-score)).
- The other scores did not change: ZeRechnung ‡ 100, pdf0 93, DCNWS 81, papierleicht 63, kanjo 61, andee 37, taha 20, angelo 11, fX 0. ‡ The mutation cases come from ZeRechnung's own tests ([selection bias](../../../cases/README.md#limits)): its score is an upper bound. speedata (no `TestCases` in its module), litho (which only checks a whole PDF), audren, surfeur and xinv (which do not validate) are not rated.

## Reproduce

From [`go/`](../../README.md#usage):

```bash
./run.sh setup     # ZUGFeRD corpus (sparse) and host PDFs in ../testdata, clone of solarpush/fX, KoSIT test suite
./run.sh survey    # accuracy on the whole corpus
./run.sh cases     # conformance cases of ../cases
./run.sh bench     # benchmarks (COUNT=3, BENCHTIME=1s by default)
./run.sh report    # Markdown tables in results/<date>/tables.md
```

`GO_MODULES` restricts the run to some modules (folder names of `go/libs`); wudi/pdfkit needs `jbig2dec` and pkg-config (requirements in [`go/README.md`](../../README.md#requirements)). The raw outputs of this campaign are in this folder: `bench_*.txt` for the times and allocations (3 runs for every module), `survey_*.txt` for the accuracy, `cases_*.jsonl` for the conformance cases. Those of the previous campaigns remain in [`../2026-12-06/`](../2026-12-06/tables.md), [`../2026-11-22/`](../2026-11-22/tables.md), [`../2026-11-17/`](../2026-11-17/tables.md) and [`../2026-11-16/`](../2026-11-16/tables.md).
