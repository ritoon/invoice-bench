# Go e-invoicing libraries benchmarks

This folder measures the Go libraries for Factur-X, ZUGFeRD, XRechnung and EN 16931 on the official ZUGFeRD corpus: response time, memory, and accuracy (extraction, parsing, validation, writing, embedding into a PDF, checking a hybrid PDF). Every library goes through the same harness, the same input files and the same protocol. The libraries, their licenses and what they cover of the standard are in [`COVERAGE.md`](COVERAGE.md). The analysis of each campaign sits next to its results, in `results/<date>/ANALYSIS.md` (latest: [2026-12-07](results/2026-12-07/ANALYSIS.md)).

Each folder of `libs/` is an independent Go module, named after the module it measures: the module path without the host, lowercased, with `/` replaced by `-` (`speedata-einvoice` measures github.com/speedata/einvoice). It measures the version of the library that its `go.mod` requires, or a local clone (see `GO_LOCAL` below). There are 25 modules: 21 e-invoicing libraries and 4 floors, generic PDF or XML libraries that give the minimum cost of an operation in Go (pdfcpu, seehuhn.de/go/pdf, wudi/pdfkit and the standard library).

The repository is maintained by the author of one of the measured libraries, ZeRechnung (`libs/ritoon-zerechnung`). It is measured like the others, and the [Impartiality](../README.md#impartiality) section of the main README lists the rules that limit this bias.

## Requirements

- Go 1.26 or newer. With `GOTOOLCHAIN=auto` (set by the script), Go downloads the version a module requires: 1.26.6 for jxsl13, 1.27.0 for DCNWS and pdf0, 1.27.2 for seehuhn, 1.27.3 for litho.
- git and network access, to fetch the corpus, the dependencies and the clone of solarpush/fX.
- For wudi/pdfkit, a C compiler, pkg-config and the jbig2dec library (`brew install jbig2dec pkg-config`, or `libjbig2dec0-dev` on Debian and Ubuntu): its `filters` package links jbig2dec through cgo, as `go get` builds it by default. With `CGO_ENABLED=0` it builds a pure Go stub without JBIG2 decoding instead.

## Usage

```bash
./run.sh setup     # ZUGFeRD corpus (sparse) and host PDFs in ../testdata, clone of solarpush/fX, KoSIT test suite (../cases/fetch.sh)
./run.sh survey    # accuracy on the whole corpus
./run.sh cases     # conformance cases of ../cases: confidence score per country
./run.sh bench     # benchmarks (COUNT=3, BENCHTIME=1s by default)
./run.sh report    # Markdown tables in results/<date>/tables.md
./run.sh all       # all five in a row
./run.sh outdated  # direct requirements of each module that have a newer release (nothing is changed)
./run.sh list      # the modules, one per line
```

Each command accepts a list of modules, the folder names of `libs/` (`./run.sh bench mgilbir-pdf0 gotenberg-litho`). Without a list, the modules run in alphabetical order. The `OUT`, `COUNT` and `BENCHTIME` variables change the output folder, the number of runs and the duration of each benchmark. A full run of the 25 modules of 2026-12-07 took about thirteen minutes on an Apple M4 Pro.

`GO_LOCAL` measures local clones instead of the versions that the `go.mod` files require, for any library: a space-separated list of `module=dir` pairs, for example a branch before it is merged:

```bash
GO_LOCAL="github.com/speedata/einvoice=$HOME/src/einvoice" ./run.sh bench speedata-einvoice
```

[`local.sh`](local.sh) then writes `libs/<module>/local.mod` in each module that requires one of these modules, a copy of its `go.mod` with a `replace` directive pointing to the clone, and passes it to the go command with `-modfile`. Each `bench_<module>.txt` starts with the versions it measured, as `go list -m` prints them, with the `replace` directives. To measure a newly released version: `cd libs/<module> && go get <module path>@<version>`.

## Layout

| Folder | Contents |
|---|---|
| `harness/` | Shared input files and measurement functions (`Extract`, `Bytes`, `Write`, `Embed`, `Survey*`, `Cases`) |
| `libs/<module>/` | One module per library: benchmarks, `TestSurvey`, `TestCases` for the libraries that validate, sometimes `TestDetail` |
| `libs/stdlib/` | The standard library floor: tokenization with `encoding/xml`, memory copy |
| `report/` | Tool that builds the Markdown tables (`results/<date>/tables.md`) from the raw outputs |
| `local.sh` | Local clones of the measured libraries (`GO_LOCAL`), shared with the cross-language campaign (`../run.sh`) |
| `results/<date>/` | Raw outputs (`bench_<module>.txt`, `survey_<module>.txt`, `cases_<module>.jsonl`), tables (`tables.md`) and, since 2026-11-22, the analysis of the run (`ANALYSIS.md`) |
| `COVERAGE.md` | The libraries surveyed, measured or excluded, and what each one covers of the standard (coverage matrix, rules behind the accuracy surveys, features beyond the standard) |
| `.deps/` | Clone of solarpush/fX, fetched by `./run.sh setup`, not versioned |

The corpus and the host PDFs are shared with the other languages: `./run.sh setup` writes them to [`../testdata`](../testdata), and `FX_TESTDATA` (or `FX_CORPUS` for the corpus alone) points the harness elsewhere.

A single module for all the libraries is impossible: pdfcpu broke its API between versions 0.11 and 0.16, and these libraries use different versions of it.

The raw outputs of the earlier runs were renamed after these folders in ritoon/invoice-bench#4 (`bench_andee.txt` became `bench_andeedotnet-go-xinvoice.txt`). Their content did not change, including the module paths they print, except the `lib` field of the `cases_*.jsonl` records, which names the module (`andee` became `andeedotnet-go-xinvoice`). The tables use the short names of [`../cases/golibs.go`](../cases/golibs.go), listed in [`COVERAGE.md`](COVERAGE.md#measured-libraries) (andee, taha, DCNWS…).

## Measured operations

| Benchmark | Measures |
|---|---|
| `Extract_*` | PDF → invoice XML |
| `Parse_*` | XML → Go model |
| `ParseValidate_*` | XML → parsing and full validation |
| `Write_*` | Go model → CII XML (parsing done once, outside the measurement) |
| `Embed_Small` | host PDF with xref stream + XML → Factur-X PDF, then the result is read back |
| `EmbedClassic_Small` | same with the host with a classic xref table |
| `CheckPDF_*` | full check of a Factur-X PDF |

Each measurement first checks the result (the extracted XML is indeed a CII, the produced PDF can be read back). If the library cannot do the operation, the benchmark is skipped; if it returns a wrong result, the benchmark fails.

The accuracy surveys (`TestSurvey`) cover 26 valid CII XML files (`XML-Rechnung/CII`) and 104 valid hybrid PDFs (`ZUGFeRDv2/correct` and `XML-Rechnung/FX`).

The conformance cases (`TestCases`, `./run.sh cases`) run each validating library on the 561 documents of [`../cases`](../cases/README.md), valid and invalid, CII and UBL, whose verdict and expected rules come from the KoSIT validator, and give it a confidence score per country. The validation call is the one of `ParseValidate_*`, rule identifiers read as in `TestDetail`; pdf0 is called through `formalis.Detect`, which picks the validator of the document (EN 16931 or XRechnung, CII or UBL), where the bench uses the Factur-X EN16931 profile. Each finding of the library is reported as one entry, so that its rule identifiers are read one by one. Without `CASES_OUT`, which `run.sh` sets, `TestCases` is skipped.

## How each library is called

| Module | Library | Calls |
|---|---|---|
| `andeedotnet-go-xinvoice` | andeedotnet/go-xinvoice + go-xinvoice-pdf v0.1.4 | `xinvoicepdf.ExtractXML`, `xinvoice.ParseXML`, `xinvoice.Validate`, `inv.ToXML`, `xinvoicepdf.Embed` |
| `angelodlfrtr-go-invoice-generator` | angelodlfrtr/go-invoice-generator v0.8.0 | `facturx.Extract`, `facturx.Parse`, `Parsed.Verify` |
| `audrenbdb-facturx` | audrenbdb/facturx v0.2.1 | `facturx.GenerateXMLOnly` (hand-built model) |
| `cyprienbrisset-kanjo` | cyprienbrisset/kanjo v0.3.2 | `pdfa.ExtractInvoiceXML`, `read.ReadBytes`, `rules.Validate(doc, "en16931")`, `write.WriteBytes`, `pdfa.EmbedXML` |
| `dcnws-invoicekit.go` | DCNWS/invoicekit.go v0.2.13 | `facturx.Extract`, `einvoice.Parse`, `einvoice.Validate`, `einvoice.GenerateCII`, `facturx.Embed`, `hybrid.Check` |
| `dotwavehq-go-einvoice` | dotwavehq/go-einvoice v0.7.1 | `zugferd.ExtractXML`, `einvoice.Parse`, `cii.NewSerializer().Serialize`, `zugferd.EmbedXML` (through temporary files) |
| `gotenberg-litho` | gotenberg/litho v0.0.24 | `pdf.Open` + `EmbeddedFiles`, `ValidateFacturXReport`, `Writer.RemediateFacturX` |
| `invopop-gobl.cii` | invopop/gobl.cii v0.85.0 (gobl v0.512.0) | `cii.Decode` + `cii.Import`, `Envelope.Validate`, `cii.Export` + `cii.Encode` |
| `invopop-gobl.de.xinvoice` | invopop/gobl.de.xinvoice v0.0.10 | `xinvoice.Parse`, `Envelope.Validate`, `xinvoice.Convert` |
| `invopop-gobl.peppol` | invopop/gobl.peppol v0.0.5 (gobl.cii v0.85.0, gobl.ubl v0.102.0) | `convert.Import`, addon `peppol-bis-v3` + `Envelope.Calculate` + `Envelope.Validate`, `convert.Export(env, "cii+peppol+bis-v3")` |
| `invopop-gobl.xinvoice` | invopop/gobl.xinvoice v0.10.0 (gobl v0.213.2) | `xinvoice.ConvertToGOBL`, `Envelope.Validate`, `xinvoice.ConvertToZUGFeRD` |
| `jxsl13-einvoice` | jxsl13/einvoice v0.2.0 + pdfdisassembler v0.0.7 | `einvoice.ParseReader`, `validator.Validate` (rule pack `xrechnung-3.0.2-2026-01-31`, then `bootstrap-0` on `ErrorUnsupportedProfile`), `inv.Write`; extraction through `pdf.Open` → `EmbeddedFiles`, as its CLI does |
| `knieriem-xinv` | knieriem/xinv `7b2f526`, with its forks of pdfcpu, gopdf and gobl.cii | `facturx.WriteDoc` |
| `marlinkuhn-gopdfattach` | MarlinKuhn/gopdfattach v0.0.3 | `gopdfattach.Extract`, `gopdfattach.AttachFacturX` |
| `mgilbir-pdf0` | mgilbir/pdf0 v0.9.1 + formalis v0.3.1 | `pdf0.Read` + `pdf0.ValidateFacturX`, `formalis.Validate`, `pdf0.EmbedFacturX` + `Document.Write` |
| `papierleicht-go-e-rechnung-validator` | papierleicht/go-e-rechnung-validator v0.1.0 | `validator.ExtractXML`, `Validator.Validate`, `Validator.ValidatePDF` |
| `pdfcpu-pdfcpu` (floor) | pdfcpu v0.16.4 | `api.ExtractAttachmentsRaw`; embedding through a low-level recipe written for this bench (FileSpec, `/AF`, XMP) |
| `ritoon-zerechnung` | ritoon/zerechnung v0.3.0 | `facturx.Extract`, `cii.Parse`, `validate.XML`, `cii.Marshal`, `facturx.Embed`, `facturx.Check` |
| `seehuhn-go-pdf` (floor) | seehuhn.de/go/pdf v0.8.0 | `pdf.NewReader` → `nametree.ExtractFromFile` and `/AF`; embedding through an incremental update written for this bench (`pdf.NewUpdaterTo`, FileSpec, `/AF`, XMP) |
| `solarpush-fx` | solarpush/fX v1.4.0 + 6 commits (`1314f3d`) | `pdf.ExtractXML`, `cii.Parse`, `invoice.ValidateReport`, `cii.Generate` |
| `speedata-einvoice` | speedata/einvoice v0.1.1 + pdfdisassembler v0.0.9 | `einvoice.ParseReader`, `inv.Validate`, `inv.Write`; extraction through `pdf.Open` → `EmbeddedFiles` |
| `stdlib` (floor) | the standard library | `encoding/xml` tokens (`RawToken`), memory copy of the PDF |
| `surfeur5-facturx-go` | surfeur5/facturx-go v0.3.1 (pdfcpu v0.13.0) | `facturx.Generate` (hand-built model), `facturx.Attach`; read back with pdfcpu `api.ExtractAttachmentsRaw` |
| `tahayassine-facturx-go` | tahayassine/facturx-go v0.1.0 | `facturx.ExtractXML`, `cii.Decode`, `en16931.Validate`, `cii.Encode` |
| `wudi-pdfkit` (floor) | wudi/pdfkit v0.0.1 | `ir.NewDefault().Parse` → `extractor.New` → `ExtractEmbeddedFiles`, as its `cmd/extract` does |

## Known specifics

- **`Embed_Small` fails for andee, kanjo and surfeur, on purpose.** On the host with object streams, these libraries return a 23 to 25 KB PDF that cannot be read back (the host is 136 KB): they read it with pdfcpu and write it back without validating it in between, which loses the objects stored in object streams. `TestEmbedOutputSize` prints the input and output sizes. The script carries on and records the rest of the measurements.
- **Hand-built models** for `Write_Small` when the library cannot parse CII: audren and surfeur. Their `Write_Lines` is not measured, and their `Write_Small` is not comparable with the writes that start from a parsed invoice. audren writes BASIC only, with a single VAT rate per invoice (both lines at 19%), and requires a 14-digit SIRET (the bench uses the library's test value). surfeur computes nothing: the VAT breakdown and the totals are passed in.
- **xinv is built with the `replace` directives of its own `go.mod`**, copied into `libs/knieriem-xinv/go.mod`: they point to the author's forks of pdfcpu, gopdf and gobl.cii, without which its package `facturx` does not build. It only embeds; the invoice number, date and supplier name of its XMP are passed separately (those of EN16931_Einfach).
- **jxsl13 validates in two passes for a non-XRechnung document.** Its XRechnung 3.0.2 rule pack runs the embedded schema check, then refuses any other profile (`ErrorUnsupportedProfile`); the document is then validated again with its default pack (EN 16931 rules, no schema). Both packs refuse the Extension and CVD documents ("fail closed"), 30 of the 36 valid cases it rejects. `ParseValidate_Large` is skipped: the 1.1 MB base64 attachment of the file exceeds the 1 MB per text node limit of its bounded API. The simpler path of its CLI (`einvoice.ParseReader` + `inv.Validate()`, no schema check) scores 78 instead of 77 for Germany on the cases.
- **The GOBL libraries** (gobl.cii, gobl.de, gobl.peppol, gobl.xinvoice) validate the GOBL envelope they import, with GOBL's rules (`GOBL-…` codes), which reject the test VAT identifiers of the corpus and of the cases. gobl.cii imports an XRechnung CII under its generic format, without the German addons of gobl.de. gobl.peppol declares the `peppol-bis-v3` addon by hand (its formats only declare EN 16931 on import); its rules R010 and R020 (electronic address) fire on almost every document of the cases, whose addresses use the EAS code `EM`. gobl.xinvoice, frozen on an old GOBL without rule codes, reports one `path: message` per error, refuses UBL credit notes and panics on 3 cases (recorded as errors).
- **gobl.de reports one entry per GOBL fault since 2026-12-07.** Its `TestCases` used to join all the faults of a document into one message. A valid EN 16931 CII case rejected with GOBL faults and BR-CO-25 (which the reference does not check) then counted as tolerated, the GOBL faults having no identifier the scoring reads. Reported one by one, as for the other libraries, these faults count against it: on the cases of 2026-12-06 and with the same version, its score for Germany goes from 24 to 11 (EN 16931, CII: 73 to 20).
- **fX is built from a local clone.** `go get` rejects the module archive of solarpush/fX (a file name contains a carriage return); `run.sh setup` clones the repository into `.deps/` and `libs/solarpush-fx/go.mod` references it with `replace`.
- **pdf0 does not expose extraction on its own.** The XML is only reachable through `ValidateFacturX`, which checks the whole PDF: pdf0 therefore appears in `CheckPDF`, not in `Extract`.
- **kanjo is restricted to the `en16931` rule set.** The default set includes the French rules and rejects the 26 German examples.
- **pdfcpu writes a `config.yml`** and certificates into the user's configuration directory (`~/Library/Application Support/pdfcpu` on macOS), unless `model.ConfigPath = "disable"`. Each module that depends on pdfcpu sets it in an `init()` (`noconfig_test.go`). gopdfattach tries to do it itself, but with the value `"disabled"`, which pdfcpu does not recognize.
- **papierleicht compiles its rules on the first call** (about one second) into a temporary cache folder; the benchmark creates the validator only once.
- **The floors.** seehuhn's typed layer refuses `/AFRelationship` and the catalog's `/AF` below PDF 2.0: the recipe writes these dictionaries by hand for the PDF 1.7 hosts. pdfkit decodes every stream of the file, images included, in parallel over `GOMAXPROCS` goroutines before it extracts: its CPU time is about 2.7 times its wall-clock time. Like the pdfcpu recipe, both replace the XMP with a minimal template.
- `TestDetail` (in several modules) lists the rules that reject valid XML files.
- **What the conformance cases show** ([`../cases`](../cases/README.md)): andee applies the BR-DE rules to every document, so it rejects every plain EN 16931 invoice; kanjo has no XRechnung rule set (`cius.fr`, `en16931`, `kanjo`, `orderx`); papierleicht answers `UNSUPPORTED` for a plain EN 16931 UBL invoice; taha and angelo read CII only; fX rejects any document without a Factur-X profile (`PROFILE REQUIRED`); the GOBL libraries reject the test VAT identifiers of the cases (`GOBL-DE-TAX-IDENTITY-01`).

## Results of 2026-12-07

One full run of the campaign on 2026-12-07 (local time, UTC+1), with the 25 modules of `libs/`: surveys and conformance cases at 19:49, timings from 19:49 to 20:02, in alphabetical order. Apple M4 Pro on mains power, high performance mode (`powermode 2`), Go 1.27.4 for every module, load average between 1.4 and 4.2 during the timings (Docker and Chrome closed). The sixteen modules of 2026-12-06 measure the same versions as then; the nine modules added on 2026-12-07 are measured for the first time: audren v0.2.1, gobl.cii v0.85.0 and gobl.peppol v0.0.5 (GOBL v0.512.0), gobl.xinvoice v0.10.0 (GOBL v0.213.2), jxsl13 v0.2.0, xinv at commit `7b2f526` (with the author's pdfcpu fork), surfeur v0.3.1, and the seehuhn.de/go/pdf v0.8.0 and wudi/pdfkit v0.0.1 floors. Every module is measured over 3 runs. The tables are in [`results/2026-12-07/tables.md`](results/2026-12-07/tables.md), with, for each operation, the bytes and the number of allocations of one call (`go test -benchmem`).

- On each operation, the fastest library and the one that allocates the least is ZeRechnung. The next ones: extraction of the 149 KB PDF, jxsl13 72.2 µs (×3.0) and speedata 73.3 µs, which read the PDF with the same speedata/pdfdisassembler package (401 KB in 318 allocations for both); parsing 13 KB, angelo 111 µs (×6.4) and fX 119 µs; validation of 13 KB, fX 121 µs (×4.5, but it rejects the 26 valid files) and pdf0 126 µs (×4.7); writing 13 KB, audren 4.4 µs (×1.3) and surfeur 16.3 µs from hand-built models (not comparable, see [Known specifics](#known-specifics)), then fX 20.2 µs (×6.1) and gobl.xinvoice 20.8 µs; embedding, the seehuhn floor 268 and 276 µs (×2.9 and ×2.8), kanjo 301 µs into the host with a classic xref table, pdf0 470 µs into the host with an xref stream; checking the 149 KB PDF, DCNWS 1.16 ms (×1.9) and pdf0 2.22 ms.
- **The nine new modules.** jxsl13 parses 13 KB in 264 µs, validates it in 872 µs (one valid file flagged out of 26) and writes it in 24.7 µs. The GOBL libraries parse 13 KB in 199 µs (gobl.xinvoice) to 564 µs (gobl.peppol) and validate it in 0.40 to 1.87 ms; their GOBL rules flag 20 (gobl.cii), 25 (gobl.xinvoice) and 26 (gobl.peppol) of the 26 valid files, on the test VAT identifiers of the corpus. xinv embeds in 1.13 and 1.20 ms, surfeur in 811 µs into the host with a classic xref table (it fails on the other, like andee and kanjo). The pdfkit floor extracts in 998 µs, decoding every stream of the file first.
- **The sixteen modules of 2026-12-06** moved by −11 to +14% (median +1.1%) on the 151 benchmarks they share with that run, at the same versions.

### Confidence by country

Conformance cases of [`../cases`](../cases/README.md), run on 2026-12-07 at 19:49 with the module versions of this campaign. Score out of 100: 100 × √(S × D), S the share of valid cases accepted, D the mean detection of the expected rules (1 raised, 0.5 rejected otherwise, 0 accepted); Germany is the mean of four parts, EN 16931 and XRechnung 3.0.2, each in CII and UBL. Reference: KoSIT validator 1.6.3 with the XRechnung 3.0.2 configuration of 2026-08-31. Details, rules raised by family: [`results/2026-12-07/tables.md`](results/2026-12-07/tables.md).

| Library | Germany | EN 16931, CII | EN 16931, UBL | XRechnung, CII | XRechnung, UBL | Valid accepted | Invalid rejected |
|---|---|---|---|---|---|---|---|
| ZeRechnung ‡ | 100 | 100 | 100 | 100 | 100 | 208/208 | 351/351 |
| pdf0 | 93 | 92 | 93 | 92 | 95 | 204/208 | 301/351 |
| DCNWS | 81 | 98 | 100 | 64 | 63 | 193/208 | 236/351 |
| jxsl13 | 77 | 84 | 63 | 85 | 75 | 172/208 | 299/351 |
| papierleicht | 63 | 83 | 0 | 88 | 82 | 153/208 | 348/351 |
| kanjo | 61 | 91 | 58 | 47 | 47 | 163/208 | 193/351 |
| andee | 37 | 0 | 0 | 74 | 74 | 164/208 | 265/351 |
| taha | 20 | 39 | 0 | 40 | 0 | 82/208 | 209/351 |
| angelo | 11 | 0 | 0 | 43 | 0 | 29/208 | 350/351 |
| gobl.de | 11 | 20 | 0 | 11 | 13 | 6/208 | 341/351 |
| gobl.cii | 7 | 19 | 0 | 10 | 0 | 3/208 | 344/351 |
| gobl.xinvoice | 4 | 17 | 0 | 0 | 0 | 1/208 | 339/351 |
| fX | 0 | 0 | 0 | 0 | 0 | 0/208 | 351/351 |
| gobl.peppol | 0 | 0 | 0 | 0 | 0 | 0/208 | 351/351 |

‡ The mutation cases come from ZeRechnung's own tests (the [selection bias](../cases/README.md#limits)): it was written against them, the other libraries were not. Its score is an upper bound, not comparable with the others. The cases come from its commit `9b9f489`; the KoSIT test suite, written independently, makes up 86 of the 208 valid cases.

- **Since 2026-12-06, one score changed**, gobl.de's (24 → 11), at the same version: its adapter now reports one entry per GOBL fault, as for the other libraries (see [Known specifics](#known-specifics)). The other scores are the same.
- **jxsl13** raises the BR-DE and Peppol rules (24 of 31 and 22 of 22) and most VAT category rules, but few BR-CL and BR-DEC rules (6 of 22, 1 of 18); both its rule packs refuse the Extension and CVD documents, 30 of the 36 valid cases it rejects.
- **The GOBL libraries** reject almost every valid case on GOBL's own rules (test VAT identifiers, and for gobl.peppol the electronic address rules R010 and R020); speedata, whose module has no `TestCases`, and litho, which only checks a whole PDF, are not rated, nor are audren, surfeur and xinv, which do not validate.
- **pdf0** (formalis) runs the official rules for each syntax and CIUS and raises the BR-DE and Peppol rules; it misses part of the BR-CO and BR-CL rules. **DCNWS** applies EN 16931 in both syntaxes almost like the reference, but no BR-DE rule: it scores 63 to 64 on XRechnung.
- kanjo, gobl.de and gobl.cii reject 13, 1 and 1 valid EN 16931 CII cases under BR-CO-25 alone, which no CEN artifact checks; these rejections are not counted against them (see [`../cases`](../cases/README.md#the-score)).

The analysis of this run, [`results/2026-12-07/ANALYSIS.md`](results/2026-12-07/ANALYSIS.md), describes the nine new modules and what changed since 2026-12-06. The run of 2026-12-06 remains as history: [`results/2026-12-06/tables.md`](results/2026-12-06/tables.md), with its [analysis](results/2026-12-06/ANALYSIS.md).

## Results of 2026-11-16

The `bench_*.txt` files in `results/2026-11-16/` were produced before the harness moved into the ZeRechnung repository: the module path they print is `example.local/fxbench/…`, the measured code is the same. The `survey_*.txt` files were regenerated from this folder and give the same figures. For angelo, kanjo, fX and gopdfattach, the measurements predate turning off pdfcpu's `config.yml`; a new measurement of `Extract_Small` after the fix differs by less than 7%, without changing the ranking.

The `bench_ritoon-zerechnung.txt` and `survey_ritoon-zerechnung.txt` files measure the first version of ZeRechnung, on the same machine (Apple M4 Pro) and the same day. Its validator applies by default the schema, the EN 16931 rules and the Factur-X profile rules, without the French rules; the 6 XML files it rejects are the ones papierleicht also rejects, which runs the official schematrons (CEN and KoSIT): BR-CL-25 twice, CII-SR-465 four times (on the XRECHNUNG examples).

## Adding a library

1. Create `libs/<module>/`, named after the module the library publishes (github.com/owner/repo → `owner-repo`, lowercased), with a `go.mod` whose module path is `github.com/ritoon/invoice-bench/go/libs/<module>` and that depends on `github.com/ritoon/invoice-bench/go/harness` through `replace … => ../../harness`.
2. Write `extract`, `parse`, `validate`, `write` or `embed` functions according to what the library can do, through its documented API and with the most complete rule set it has offline, and pass them to the functions of `harness`. A validation reports each finding of the library as one entry.
3. Add a `TestSurvey`, then the folder name to `MODULES` in `run.sh` (alphabetical order), and the library to `GoLibs` in [`../cases/golibs.go`](../cases/golibs.go): folder, short name, module path, and whether it is a floor. Both report tools and the site read this list.
4. Describe the library in [`COVERAGE.md`](COVERAGE.md): a row in the table of measured libraries, and its call in the table above.

Library authors are welcome to correct how their library is called: an issue or a pull request on the module is enough.

## Licenses

The code in this folder is under the MIT license, like the repository. The modules download third-party libraries under their own licenses, including AGPL-3.0 (dotwave, litho, fX), BSL 1.1 (kanjo) and MPL-2.0 (papierleicht); the others are under MIT, BSD-3-Clause or Apache-2.0 ([`COVERAGE.md`](COVERAGE.md#measured-libraries)). They are only used by these benchmarks. The ZUGFeRD corpus (Apache-2.0) is downloaded, not versioned here.
