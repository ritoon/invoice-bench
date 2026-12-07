# Coverage: Go ecosystem

Go bench of [`go/`](README.md): one module per library, the shared harness in `harness/`, the campaign in `run.sh`.

These notes come from the coverage grid of the Factur-X standard that the ZeRechnung wiki keeps, in French ([Grille de la norme](https://github.com/ritoon/zerechnung/wiki/Grille-de-la-norme)). Each library was rated on the criteria of that grid, which its section "La grille de la norme" defines with their sources: X for the XML data (CII, EN 16931), P for the PDF/A-3 container, R and W for reading and writing, FR, DE and UK for the national rules, N for the non-functional criteria. The other languages follow the columns of [`PROTOCOL.md`](../PROTOCOL.md#coverage-of-the-standard) instead; the two meet in the [Enforced standards](../README.md#enforced-standards) table of the README and in [`site/standards.json`](../site/standards.json).

**A grid written by the author of one of the rated libraries.** The grid, the ratings and this repository come from the author of ZeRechnung. The grid lists what ZeRechnung was built to cover, the French rules in particular, so it favours ZeRechnung by construction; and ZeRechnung's column is its author's own assessment, not a reading of its code by the same method as the other libraries. That column is therefore placed last in each table of the [matrix](#coverage-matrix) and left out of its sort. The measurements of [`go/README.md`](README.md), the same for every library, do not depend on this grid.

The libraries were read in mid-November 2026 and the matrix was rated at those versions. speedata and litho were read again in December 2026, at the versions that commit `2437608` installed (v0.1.1 and v0.0.24), and their cells were updated; the twelve others are still at the versions read in November, which the campaigns of 2026-11-22 and 2026-12-06 measured. What the benches measured later is in [`go/README.md`](README.md): the accuracy on the corpus of each run in `results/<date>/tables.md`, the confidence score per country in [Confidence by country](README.md#confidence-by-country), the analysis of each campaign next to its results, the latest in [`results/2026-12-06/ANALYSIS.md`](results/2026-12-06/ANALYSIS.md).

These notes were first published on the ZeRechnung wiki and moved here, translated, when ZeRechnung stopped keeping comparisons with other libraries ([ritoon/zerechnung#223](https://github.com/ritoon/zerechnung/issues/223)).

## Method

- **Survey**: GitHub search by keywords (factur-x, facturx, zugferd, xrechnung, einvoice, en16931, cii, pdfa), pkg.go.dev, GitLab, Codeberg, awesome-go, and the reverse dependencies of pdfcpu. About sixty repositories were examined.
- **Rating**: static reading of the code of each repository at the given version, noting for each rating the file or function that justifies it. The libraries of the matrix were also built, one Go module per library, and run on the official corpus.
- **Second survey, 2026-12-07**: GitHub search again, and the repositories that the first survey had kept aside. Nine modules were added (audren, gobl.cii, gobl.peppol, gobl.xinvoice, jxsl13, xinv, surfeur, and the seehuhn and pdfkit floors); they are measured, not rated on the grid.

## Measured libraries

The abbreviations are the names used in the tables of `go/` and of the site, kept in [`../cases/golibs.go`](../cases/golibs.go); the module is the folder of [`libs/`](libs) that measures the library. In alphabetical order; ★ as of the version read.

| Abbr. | Module | Repository | License | Version read (date) | ★ | Scope |
|---|---|---|---|---|---|---|
| andee | `andeedotnet-go-xinvoice` | [andeedotnet/go-xinvoice](https://github.com/andeedotnet/go-xinvoice) + [go-xinvoice-pdf](https://github.com/andeedotnet/go-xinvoice-pdf) | MIT | v0.1.4 (2026-07-02) | 0 | Model, ~254 rules, PDF embedding through pdfcpu; geared to XRechnung |
| angelo | `angelodlfrtr-go-invoice-generator` | [angelodlfrtr/go-invoice-generator](https://github.com/angelodlfrtr/go-invoice-generator) (`facturx`) | Apache-2.0 | v0.8.0 (2026-11-06) | 149 | Invoice generator + Factur-X, 5 profiles, 26 BR-FR rules |
| audren | `audrenbdb-facturx` | [audrenbdb/facturx](https://github.com/audrenbdb/facturx) | MIT | v0.2.1 (2026-12-07) | 1 | Factur-X BASIC generator from its own model (XML and a new PDF/A-3), no reading, zero dependencies |
| DCNWS | `dcnws-invoicekit.go` | [DCNWS/invoicekit.go](https://github.com/DCNWS/invoicekit.go) | MIT | v0.2.13 (2026-11-10) | 0 | Full toolkit, zero dependencies, Go 1.27 |
| dotwave | `dotwavehq-go-einvoice` | [dotwavehq/go-einvoice](https://github.com/dotwavehq/go-einvoice) | AGPL-3.0 | v0.7.1 (2026-11-14) | 10 | Model, PDF embedding through pdfcpu, no built-in validation |
| fX | `solarpush-fx` | [solarpush/fX](https://github.com/solarpush/fX) | AGPL-3.0 | v1.4.0 (2026-07-04) | 12 | Application (CLI, server) generating PDFs through Typst |
| gobl.cii | `invopop-gobl.cii` | [invopop/gobl.cii](https://github.com/invopop/gobl.cii) | Apache-2.0 | v0.85.0 (2026-12-07) | 7 | Generic CII ↔ GOBL converter, validation through GOBL, no PDF |
| gobl.de | `invopop-gobl.de.xinvoice` | [invopop/gobl.de.xinvoice](https://github.com/invopop/gobl.de.xinvoice) | Apache-2.0 | v0.0.10 (2026-11-11) | 2 | GOBL ↔ CII conversion (ZUGFeRD, XRechnung), no PDF |
| gobl.peppol | `invopop-gobl.peppol` | [invopop/gobl.peppol](https://github.com/invopop/gobl.peppol) | Apache-2.0 | v0.0.5 (2026-12-07) | 0 | Peppol BIS 3 and PINT addons for GOBL, UBL and CII formats, no PDF |
| gobl.xinvoice | `invopop-gobl.xinvoice` | [invopop/gobl.xinvoice](https://github.com/invopop/gobl.xinvoice) | Apache-2.0 | v0.10.0 (2026-12-07) | 23 | Former GOBL ↔ XRechnung/ZUGFeRD converter, frozen on gobl.cii v0.9.0, no PDF |
| gopdfattach | `marlinkuhn-gopdfattach` | [MarlinKuhn/gopdfattach](https://github.com/MarlinKuhn/gopdfattach) | Apache-2.0 | v0.0.3 (2026-02-17) | 1 | Attaches an opaque XML to a PDF (pdfcpu + go-xmp) |
| jxsl13 | `jxsl13-einvoice` | [jxsl13/einvoice](https://github.com/jxsl13/einvoice) | BSD-3 | v0.2.0 (2026-12-07) | 0 | Fork of speedata/einvoice: CII/UBL model, EN 16931 and XRechnung 3.0.2 rule packs in Go with embedded schemas, no PDF API |
| kanjo | `cyprienbrisset-kanjo` | [cyprienbrisset/kanjo](https://github.com/cyprienbrisset/kanjo) | BSL 1.1 | v0.3.2 (2026-09-17) | 0 | Multi-format toolkit (CII, UBL, FatturaPA, EDIFACT) |
| litho | `gotenberg-litho` | [gotenberg/litho](https://github.com/gotenberg/litho) | AGPL-3.0 + CLA | v0.0.24 (2026-11-30) | 10 | Full PDF/A engine, remediation, Factur-X validation, Go 1.27.3 |
| papierleicht | `papierleicht-go-e-rechnung-validator` | [papierleicht/go-e-rechnung-validator](https://github.com/papierleicht/go-e-rechnung-validator) | MPL-2.0 | v0.1.0 (2026-11-15) | 1 | Validator: official XSD and schematrons run as XSLT in pure Go |
| pdf0 | `mgilbir-pdf0` | [mgilbir/pdf0](https://github.com/mgilbir/pdf0) + [formalis](https://github.com/mgilbir/formalis) | MIT | v0.9.1 / v0.3.1 (2026-11-08) | 0 | PDF engine with a native PDF/A validator, Factur-X validation, Go 1.27 |
| pdfcpu (floor) | `pdfcpu-pdfcpu` | [pdfcpu/pdfcpu](https://github.com/pdfcpu/pdfcpu) | Apache-2.0 | v0.16.4 (2026-10-27) | 8,910 | General PDF library, the base of most of the libraries above |
| pdfkit (floor) | `wudi-pdfkit` | [wudi/pdfkit](https://github.com/wudi/pdfkit) | MIT | v0.0.1 (2026-12-07) | 1 | General PDF library (experimental API); extraction only in this bench |
| seehuhn (floor) | `seehuhn-go-pdf` | [seehuhn/go-pdf](https://github.com/seehuhn/go-pdf) (seehuhn.de/go/pdf) | BSD-3 | v0.8.0 (2026-12-07) | 47 | General PDF reader and writer with incremental updates |
| speedata | `speedata-einvoice` | [speedata/einvoice](https://github.com/speedata/einvoice) | BSD-3 | v0.1.1 (2026-12-03) | 16 | CII/UBL model, EN 16931 validation in Go, no PDF |
| surfeur | `surfeur5-facturx-go` | [surfeur5/facturx-go](https://github.com/surfeur5/facturx-go) | MIT | v0.3.1 (2026-12-07) | 1 | CII writer from its own model, attachment into an existing PDF through pdfcpu; reading not implemented |
| taha | `tahayassine-facturx-go` | [tahayassine/facturx-go](https://github.com/tahayassine/facturx-go) | MIT | v0.1.0 (2026-05-08) | 0 | Rich model (168 BT/BG), generates a new PDF |
| xinv | `knieriem-xinv` | [knieriem/xinv](https://github.com/knieriem/xinv) | MIT | `7b2f526` (2026-12-07) | 0 | Factur-X creation from a GOBL model (gobl.cii, gopdf, pdfcpu), through forks |
| ZeRechnung | `ritoon-zerechnung` | [ritoon/zerechnung](https://github.com/ritoon/zerechnung) | MIT | v0.3.0 (2026-12-06) | 1 | Model, validation (EN 16931, Factur-X, national rules), PDF/A-3 container: extraction, embedding, check; by the author of this repository |

The standard library floor (`stdlib`, `encoding/xml` tokens and memory copy) completes the measured modules.

### Other relevant repositories

- **[invopop/gobl.fr.ctc](https://github.com/invopop/gobl.fr.ctc)** (Apache-2.0, v0.0.19): GOBL addons for the French reform (flows 2, 6 and 10, CDAR). It is the only repository that knows the EXTENDED-CTC-FR identifier (in pure CII and UBL) and the one that references the most BR-FR rules (28 of 59, plus 6 BR-FR-CDV for the lifecycle statuses). No PDF. Not measured: the cases are German. It runs on top of gobl.cii (blank import of `gobl.fr.ctc/cii`, or the `fr-ctc-flow2-v1` addon on any envelope).
- **[kOlapsis/gofact](https://github.com/kOlapsis/gofact)** (AGPL): application (MCP, SIRENE, submission to a PDP), not importable.
- **PDF generators with a Factur-X option** (they create the PDF, they do not ingest one): [boxesandglue/bagme](https://github.com/boxesandglue/bagme), [boxesandglue/boxesandglue](https://github.com/boxesandglue/boxesandglue), [speedata/xts](https://github.com/speedata/xts), [tim-riep/pdx](https://github.com/tim-riep/pdx), [ungerik/go-mx](https://github.com/ungerik/go-mx), [edragoev1/pdfjet](https://github.com/edragoev1/pdfjet), [carlos7ags/folio](https://github.com/carlos7ags/folio) (wrong BASIC URN), [speedata/publisher](https://github.com/speedata/publisher) (ZUGFeRD 1.0 XMP), [avdoseferovic/paper](https://github.com/avdoseferovic/paper), [Kiefer-Networks/invoice-generator](https://github.com/Kiefer-Networks/invoice-generator) (without XMP or OutputIntent).
- **PDF/A in Go**: [voidrab/gopdfrab](https://github.com/voidrab/gopdfrab) (AGPL, v1.7.0): verification and conversion for PDF/A-1b and 2b only, no function to extract or embed an attachment; PDF/A-2b requires every embedded file to be PDF/A itself, so a Factur-X PDF fails it. Not measured.

### Excluded

Abandoned, not buildable, without a license, unrelated, or delegating to Java, LibreOffice, qpdf or a remote service: jankstar/xrechnung-go (last commit in January 2024), SamyRai/invoiceformats (no `go.mod`, XML unreachable), ganeshdipdumbare/facturx (no license), jeschu/einvoice (no license), eaeaza-lab/lab-go-einvoice-validator (module path `example.com`, a CLI), dennisj86/gobl.cii-xrechnung (fork of gobl.cii), codeberg.org/lewdest/yuri (cryptocurrency payment requests, no e-invoicing format), mmuyakwa/ZUGFeRD-XML-Extractor (archived), sysrqio/zuginbox (Mustang through `java -jar`), tiny-frameworks/nexfact (LibreOffice + Mustang), johnnybravo-xyz/suchi (qpdf binary), LennardGeissler/xinvo (`internal` CLI), apayne185/en16931-toolkit (no license), the SDKs of remote services (factpulse, xingen, eleata, d0, Elyonar, go-choruspro…) and the applications (billingcat/crm, papierleicht/E-Rechnung-Studio).

## Coverage matrix

Legend: ✅ complete · 🟡 partial · ❌ missing · `·` outside the library's scope · `?` not evaluated. The columns use the abbreviations of the [table of libraries](#measured-libraries). The last column, **ZeRechnung (self-rated)**, is its author's rating of it on the 151 criteria of the grid (section "ZeRechnung face à la grille" of the wiki page), not a reading by the method above; it is left out of the sort. The libraries added on 2026-12-07 are not rated. The criteria added last (X18, X19, P11, P12, R8, W4 to W6, FR9 to FR20, DE4 to DE6, UK2, NL1 to NL3, IT1 to IT6, ES1 to ES7, PT1 to PT6, RO1 to RO4, SK1 to SK5, HR1 to HR4, CH1, AT1 to AT3, DK1 to DK3, IE1 to IE4, FI1 to FI3, GR1 to GR3, EE1, EE2, HU1, HU2, SI1 to SI3, PL1 to PL5, AL1, RS1, TR1 to TR4, MK1 and MD1) are not rated library by library; the FR6 row gives the count of BR-FR rules, which largely covers them.

In the first four tables, the columns of the libraries rated by reading their code are sorted by decreasing score, from left to right: ✅ counts +2, 🟡 +1, ❌ −1, `?` and `·` 0; for FR6, 59 rules count as ✅, 1 to 58 as 🟡 and 0 as ❌. At equal score, the library with the most ✅ comes first, then the one with the fewest ❌.

### XML data

| | litho | speedata | pdf0 | papierleicht | DCNWS | kanjo | angelo | gobl.de | taha | andee | fX | dotwave | ZeRechnung (self-rated) |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| X1 CII D22B/D16B | 🟡 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | 🟡 | ✅ | ✅ | ✅ | ✅ |
| X2 MINIMUM | ✅ | ✅ | ✅ | ❌ | 🟡 | 🟡 | ✅ | ? | 🟡 | ❌ | ❌ | ❌ | ✅ |
| X3 BASIC WL | ✅ | ✅ | ✅ | ❌ | 🟡 | 🟡 | ✅ | ? | 🟡 | ❌ | ❌ | ❌ | ✅ |
| X4 BASIC | ✅ | ✅ | ✅ | ✅ | 🟡 | 🟡 | ✅ | 🟡 | 🟡 | ❌ | ❌ | ❌ | ✅ |
| X5 EN 16931 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | 🟡 | ✅ |
| X6 EXTENDED | ✅ | 🟡 | ✅ | ✅ | 🟡 | 🟡 | ✅ | 🟡 | 🟡 | ❌ | 🟡 | ❌ | ✅ 1.09.2 |
| X7 EXTENDED-CTC-FR | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ |
| X8 XRECHNUNG | ✅ | 🟡 | 🟡 | ✅ | 🟡 | 🟡 | ? | 🟡 | ? | ✅ | ❌ | 🟡 | ✅ |
| X9 BT-24 and detection | 🟡 | ✅ | ✅ | 🟡 | 🟡 | 🟡 | ✅ | 🟡 | 🟡 | 🟡 | 🟡 | 🟡 | ✅ |
| X10 XSD per profile | ✅ | ❌ | ❌ | ✅ | 🟡 | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ 1.09.2, D16B, UBL 2.1 |
| X11 EN 16931 rules | ✅ official | 🟡 182/200 | ✅ | ✅ official | ✅ CEN | 🟡 | 🟡 | 🟡 28 | 🟡 60 | 🟡 ~254 | 🟡 | ❌ | ✅ CII and UBL, Factur-X 1.09.2 schematrons |
| X12 Restrictions per profile | ✅ | 🟡 | ✅ | ✅ | ❌ | ❌ | ? | ? | ❌ | ❌ | ? | ❌ | ✅ |
| X13 Code lists | ✅ | ✅ | ✅ | ✅ | ✅ | 🟡 | ? | ? | 🟡 | ✅ | 🟡 | 🟡 | ✅ |
| X14 Arithmetic | ✅ | ✅ | ✅ | ✅ | 🟡 float64 | ✅ | 🟡 | ✅ | 🟡 | 🟡 | 🟡 float64 | ✅ | ✅ |
| X15 Document types | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ? | ? | 🟡 | ✅ | 🟡 | 🟡 | ✅ |
| X16 UBL 2.1 | ❌ | ✅ | ? | 🟡 | ✅ | ✅ | ? | ✅ | 🟡 | ✅ | ❌ | 🟡 | ✅ |
| X17 Attachments BG-24 | 🟡 | ✅ | ? | ? | 🟡 | ✅ | ? | ✅ | ✅ | ✅ | ❌ | ❌ | ✅ |
| **Score** | **25** | **24** | **23** | **21** | **19** | **17** | **14** | **13** | **12** | **10** | **2** | **1** | **33** |

gopdfattach and pdfcpu treat the XML as an opaque file: the X criteria are outside their scope.

speedata checks the code lists since v0.1.0: the 23 BR-CL assertions of the CEN 1.3.16 CII schematron (pattern EN16931-Codes, generated into `rules/cii_codes.go`; 22 for UBL in `rules/ubl_codes.go`) run on the XML tree that the parser keeps, except on the EXTENDED profile (`parser_cii.go:128-137`). Its X11 count did not change: its Go code checks 182 of the 200 rules of `rules/en16931.go`.

### PDF container

| | litho | pdf0 | DCNWS | andee | angelo | dotwave | gopdfattach | kanjo | fX | taha | pdfcpu | speedata | ZeRechnung (self-rated) |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| P1 Embedding into an existing PDF | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ new PDF | ❌ new PDF | 🟡 low level | ❌ | ✅ |
| P2 File name | ✅ | 🟡 | 🟡 | 🟡 | 🟡 | 🟡 | 🟡 | 🟡 | ? | ? | 🟡 | ❌ | ✅ |
| P3 AFRelationship and `/AF` | ✅ | ✅ | ✅ | ✅ | 🟡 `/AF` replaced | 🟡 `/AF` overwritten | ✅ | ✅ | ✅ | ✅ | 🟡 | ❌ | ✅ |
| P4 FileSpec | 🟡 | ✅ | ✅ | ✅ | ✅ | ✅ | 🟡 wrong CheckSum | ✅ | 🟡 | ✅ | 🟡 | ❌ | ✅ |
| P5 XMP `fx:` | ✅ | ✅ | ✅ | 🟡 | ✅ | 🟡 | ✅ | ❌ | 🟡 | ✅ | 🟡 manual | ❌ | ✅ |
| P6 `pdfaid` | ✅ | ✅ | ✅ | 🟡 | ✅ | ✅ | 🟡 | ❌ | ✅ | ✅ | ❌ | ❌ | ✅ |
| P7 Other PDF/A-3 requirements | ✅ | 🟡 | 🟡 | 🟡 | 🟡 | 🟡 | ❌ | ❌ | 🟡 | ❌ | ❌ | ❌ | ✅ |
| P8 Conversion or rejection | ✅ | 🟡 | 🟡 | 🟡 | ? | ❌ | ❌ | ? | ? | ❌ | ❌ | ❌ | ✅ partial conversion, rejects the rest |
| P9 PDF/A validation | ✅ | ✅ | 🟡 | ❌ | ? | ❌ | ❌ | 🟡 external veraPDF | ? | ❌ | ❌ | ❌ | ✅ PDF/A-2 and PDF/A-3 (B), without rendering |
| P10 Incremental update | ✅ | ✅ | ❌ rewrites, overwrites `/Names` | 🟡 loses the object streams | ❌ | 🟡 | 🟡 | 🟡 loses the object streams | · | · | 🟡 | ❌ | ✅ |
| **Score** | **19** | **17** | **13** | **11** | **10** | **9** | **7** | **6** | **6** | **4** | **2** | **−10** | **20** |

gobl.de (no PDF) and papierleicht (validator) are outside the scope of P1 to P8. papierleicht does not validate PDF/A (P9 ❌).

litho keeps the ratings of v0.0.13: from v0.0.13 to v0.0.24, its Factur-X validation artifacts (`pkg/internal/compliance/cii_schemas` and `cii_schematron`) did not change, and on the Factur-X path the one change is that the embedded file is compressed with FlateDecode when that makes it smaller (`pkg/internal/mutations/attachments.go:185-213`). The P rows of speedata rate the library, which has no PDF code; the `einvoice validate` command of v0.1.1 checks the XMP, the file name and the `/AF` relationship of a PDF (`cmd/einvoice/hybrid.go`).

### Reading and writing

| | DCNWS | kanjo | andee | speedata | dotwave | angelo | fX | gobl.de | pdf0 | taha | litho | papierleicht | gopdfattach | pdfcpu | ZeRechnung (self-rated) |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R1 Extraction | ✅ | ✅ | ✅ | 🟡 through pdfdisassembler | ✅ | ✅ | ✅ | · | ✅ | 🟡 regex | ✅ | ✅ | 🟡 | ✅ | ✅ |
| R2 `/AF` and tree | 🟡 | 🟡 | 🟡 | 🟡 | 🟡 | 🟡 | 🟡 | · | ✅ | ❌ | ✅ | ✅ | 🟡 | 🟡 | ✅ |
| R3 XMP and consistency | ✅ | ❌ | ❌ | ❌ | ❌ | ? | ? | · | ✅ | ❌ | ✅ | ❌ | 🟡 | ❌ | ✅ |
| R4 Typed model | ✅ ~150 BT | ✅ | ✅ | ✅ ~150 BT | 🟡 ~45 BT | ? | 🟡 | 🟡 GOBL | ❌ | ✅ 168 BT | ❌ | ❌ | · | · | ✅ EN 16931 and EXTENDED |
| R5 ZUGFeRD 1.0 | 🟡 | ✅ | ❌ | ❌ | ❌ | ? | ? | ? | 🟡 | ? | 🟡 | ❌ | · | · | ✅ read, rewritten as Factur-X |
| R6 XML alone | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | 🟡 | ✅ | ❌ | ✅ | · | · | ✅ |
| R7 UBL reading | ✅ | ✅ | ✅ | ✅ | ✅ | ? | ? | ✅ | ? | 🟡 | ❌ | 🟡 | · | · | ✅ |
| W1 Model or builder | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | ❌ | · | · | · | ✅ |
| W2 CII according to the profile | 🟡 | 🟡 | ❌ | 🟡 | ❌ | ? | ? | ? | ❌ | ? | ❌ | · | · | · | ✅ |
| W3 Full Factur-X | ✅ | 🟡 | 🟡 | ❌ | 🟡 | 🟡 | ? | ❌ | 🟡 | ❌ | ✅ | · | 🟡 | ❌ | ✅ |
| **Score** | **17** | **14** | **9** | **8** | **8** | **8** | **8** | **6** | **6** | **5** | **4** | **4** | **4** | **1** | **20** |

### National rules

| | DCNWS | speedata | fX | kanjo | andee | angelo | taha | gobl.de | papierleicht | litho | pdf0 | dotwave | ZeRechnung (self-rated) |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| FR1 SIREN | ✅ | 🟡 | ✅ | ✅ | 🟡 | ✅ | 🟡 | · | ❌ | ❌ | ❌ | ❌ | ✅ |
| FR2/FR3 BT-23 billing framework | 🟡 | 🟡 | ✅ | ❌ | 🟡 | ✅ | 🟡 | · | ❌ | ❌ | ❌ | ❌ forced to Peppol | ✅ |
| FR4 VAT on debits | ❌ | 🟡 | ? | 🟡 | 🟡 | ? | ? | · | ❌ | ❌ | ❌ | ? | ✅ |
| FR5 Delivery | ✅ | ✅ | 🟡 wrong BT-72 | ✅ | ✅ | ? | ✅ | · | ❌ | ❌ | ❌ | 🟡 | ✅ |
| FR6 BR-FR rules (out of 59) | 0 | 0 | 4 | 1 | 0 | 26 | 3 | · | 0 | 0 | 0 | 0 | 59 |
| FR7 Profiles accepted in France | ❌ | ❌ | 🟡 | ? | ❌ | 🟡 | ? | · | ❌ | ❌ | ❌ | ❌ | ✅ |
| FR8 Chorus Pro | 🟡 | 🟡 | 🟡 | ? | ? | ? | 🟡 | · | ❌ | ❌ | ❌ | ? | ✅ |
| DE1 XRechnung 3.0.2 (BR-DE) | ✅ | 🟡 26/49 | ? | ❌ | 🟡 23/37 | ? | ? | 🟡 ~22 | ✅ 31 | ✅ | 🟡 31 | 🟡 | ✅ 52 CII, 57 UBL, XSD D16B |
| DE2 ZUGFeRD 2.4 to 2.5.2 | 🟡 | 🟡 | ? | 🟡 | ? | ? | ? | 🟡 | ✅ | 🟡 | ✅ | ? | ✅ 2.5.2 |
| DE3 Parity with KoSIT and Mustang | 🟡 | 🟡 | ❌ | 🟡 | 🟡 | ❌ | ❌ | 🟡 | ✅ proven in CI | 🟡 | 🟡 | ❌ | ✅ proven in CI |
| UK1 Peppol BIS 3.0 | ✅ | 🟡 20/84 | ? | 🟡 | 🟡 15/23 | ? | ? | ? | ❌ | 🟡 | ? | ? | ✅ 94 CII, 294 UBL |
| **Score** | **9** | **8** | **7** | **7** | **6** | **5** | **5** | **3** | **−2** | **−2** | **−3** | **−3** | **22** |

FR2/FR3 concern BT-23, the business process type, which carries the billing framework (*cadre de facturation*) of the French reform; FR4 is VAT on debits (*TVA sur les débits*), the option to pay VAT on invoicing rather than on payment.

The counts of speedata are the rules of the CII schematron that its Go code checks: 20 of the 84 rules of `rules/peppol.go` (Peppol BIS 3.0.19) for UK1, 9 before v0.1.0, and 26 of the 49 of `rules/xrechnung_cii.go` for DE1. v0.1.0 also checks nine Peppol rules that exist only in the UBL schematron, PEPPOL-EN16931-P0104 to P0112 (`rules/custom.go:87-134`).

The [conformance cases](README.md#confidence-by-country) of 2026-11-22, which run each library on the documents of [`../cases`](../cases/README.md), give another picture for two cells of the DE1 row: DCNWS raises none of the 31 expected BR-DE rules through `einvoice.Validate` and scores 63 to 64 on the XRechnung parts, while pdf0, called through `formalis.Detect`, which picks the XRechnung validator, raises all 31. The matrix is a reading of the code; the cases measure the call that the bench makes.

### Non-functional

| | speedata | andee | dotwave | gobl.de | angelo | papierleicht | DCNWS | pdf0 | litho | kanjo | taha | fX | gopdfattach | pdfcpu | ZeRechnung (self-rated) |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| N1 Pure Go | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | 🟡 optional veraPDF | ✅ | ❌ Typst | ✅ | ✅ | ✅ |
| N2 License | BSD-3 | MIT | AGPL-3.0 | Apache-2.0 | Apache-2.0 | MPL-2.0 | MIT | MIT | AGPL-3.0 + CLA | BSL 1.1 | MIT | AGPL-3.0 | Apache-2.0 | Apache-2.0 | MIT |
| N3 Tests on the official corpus | ✅ | ✅ | ? | ? | ? | ✅ | ✅ | ✅ | ✅ | ✅ | ? | ? | ✅ | ? | ✅ in CI |
| N6 Validation strategy | Go rules generated from the `.sch` | Go rules | none (external script) | GOBL addons | hand-written Go | official XSLT in pure Go | interpreted schematron (in-house XPath) | model generated from the schematrons | compiled schematron + native XSD | hand-written Go | hand-written Go | hand-written Go | · | · | Go rules, generated CEN catalog |

## Accuracy on the corpus

Corpus: [ZUGFeRD/corpus](https://github.com/ZUGFeRD/corpus) (Apache-2.0), 26 valid official CII XML files (folder `XML-Rechnung`, EN 16931 and XRECHNUNG) and 104 valid hybrid PDFs (ZUGFeRD 2.x, Factur-X and FNFE examples, folders `ZUGFeRDv2/correct` and `XML-Rechnung/FX`). The counts come from `TestSurvey` ([`go/README.md`](README.md#measured-operations)) and are in the "Accuracy on the corpus" table of each run, the latest in [`results/2026-12-06/tables.md`](results/2026-12-06/tables.md#accuracy-on-the-corpus). This section gives the rules behind them and their causes, as read on 2026-11-16; the runs of 2026-11-17 and 2026-11-22 give the same counts, and that of 2026-12-06 too except speedata v0.1.1, which flags 2/26 (BR-CL-25). The modules added on 2026-12-07 flag: jxsl13 1/26 (a resource limit of its bounded API on XRECHNUNG_Elektron), gobl.cii 20/26 (as gobl.de), gobl.xinvoice 25/26, gobl.peppol 26/26.

### Validation: valid invoices flagged as errors

The reference is papierleicht, which runs the official XSD and schematrons and whose parity with KoSIT and Mustang is checked in its continuous integration. It flags 6 of the 26 examples itself, probably because these examples are older than the current artifacts: FX-SCH-A-000571 on 2 invoices (electronic address; the FeRD schematron's recoding of BR-CL-25) and CII-SR-465 on the 4 XRECHNUNG ones.

| Library | Flagged | Rules involved | Reading |
|---|---|---|---|
| DCNWS | 2/26 | BR-CL-25 | The same 2 invoices as the reference |
| speedata | 2/26 | BR-CL-25 | The same 2 invoices as the reference; v0.0.23, which did not check the code lists, flagged none |
| papierleicht (reference) | 6/26 | FX-SCH-A-000571, CII-SR-465 | — |
| pdf0 / formalis | 6/26 | BR-CL-25, FX-DM-EN16931-0020/0094 | Exactly the same invoices as the reference |
| ZeRechnung | 6/26 | BR-CL-25, CII-SR-465 | Exactly the same invoices as the reference |
| angelo | 4/26 | recomputed totals, negative prepaid amount | False positives |
| kanjo (`en16931` set) | 9/26 | in-house rules | False positives; with the default set (which includes France), 26/26 |
| taha | 15/26 | BR-CO-13, BR-4, BR-31 | Amounts in whole cents: a one-cent gap is enough (5687 against 5686) |
| gobl.de | 20/26 | GOBL-DE-TAX-IDENTITY-01 | Rejects the VAT numbers of the examples |
| andee | 22/26 | BR-DE-1/2/15, PEPPOL-EN16931-R*, BR-CL-25 | German and Peppol rules applied unconditionally |
| fX | 26/26 | missing VAT breakdown, identifiers required | The parser loses the VAT breakdown (BG-23) |

dotwave, litho, gopdfattach and pdfcpu do not expose XML validation on its own.

### Parsing: CII XML files accepted

Every library that has a parser reads the 26 XML files (andee, angelo, DCNWS, dotwave, fX, gobl.de, kanjo, speedata, taha, ZeRechnung; since 2026-12-07 also gobl.cii, gobl.peppol, gobl.xinvoice and jxsl13). Reading is not understanding: fX loses the VAT breakdown, taha rounds the amounts.

### Extraction: PDFs whose XML is extracted

| Library | PDFs extracted | Failures |
|---|---|---|
| DCNWS, litho, papierleicht, pdf0, speedata (through pdfdisassembler), ZeRechnung; since 2026-12-07 jxsl13 (through pdfdisassembler) and the seehuhn and pdfkit floors | **104/104** | — |
| gopdfattach | 97/104 | The 7 FNFE examples in MINIMUM, BASIC WL and BASIC: `invalid date ModDate` |
| andee, angelo, dotwave, fX, kanjo, pdfcpu | 75/104 | The 29 ZUGFeRD 2.0 PDFs of intarsys: `AFRelationship unsupported in version 1.3` |
| taha | 48/104 | Regular-expression search on the raw bytes: fails as soon as the XML is compressed |

### Embedding: output PDF readable

Hosts: `EN16931_Einfach.pdf` with its attachment removed, in two variants valid for pdfcpu in strict mode (compressed xref streams, and a classic xref table). Results of 2026-11-16, on the hosts of that time:

| Library | Host with an xref stream | Host with a classic xref table |
|---|---|---|
| DCNWS, dotwave, gopdfattach, litho, pdf0, pdfcpu (low-level recipe), ZeRechnung | ✅ | ✅ |
| andee | ❌ `no entry for obj#20` | ✅ |
| kanjo | ❌ `missing xref entry for obj#20` | ✅ |

andee and kanjo rewrite the host and lose the objects stored in object streams: the file shrank from 144 KB to 25 KB and referenced missing objects. On the fixed hosts of 2026-11-22 ([`testdata/`](../testdata/README.md)), they still fail on the host with an xref stream, with a 23 to 25 KB PDF for a 136 KB host ([Known specifics](README.md#known-specifics)). Of the modules added on 2026-12-07, surfeur fails the same way (23 KB), xinv and the seehuhn floor (incremental update) embed into both hosts.

## Features beyond the standard

What the libraries offer beyond the standard:

| Library | Additional features |
|---|---|
| speedata | `validate` and `info` CLI with JSON output; check of the embedding in a PDF by `einvoice validate` (BR-HYBRID-02 to -15, BR-HYBRID-DE-01 and -02 of Factur-X 1.07.2, in the command only, `cmd/einvoice/hybrid.go`); UBL credit notes; Peppol detection; IBAN check; user rules (BR-USER); rule generators from the official `.sch` |
| andee | A test that checks the coverage of the rules; fuzzing tests; configurable embedding options (AFRelationship, profile) |
| dotwave | Reusable CII serializer; UBL reading |
| gobl.de / gobl.fr.ctc | GOBL pivot model (multi-country); XRechnung and VESID addons; CDAR lifecycle statuses; flows 2, 6 and 10 of the French reform |
| angelo | Full PDF invoice generator; visual "FX" stamp |
| papierleicht | CLI with JSON output; test helpers `validatortest.AssertValid`/`AssertInvalid`; official artifacts pinned by SHA-256; KoSIT and Mustang parity badges |
| DCNWS | `einv` CLI; WebAssembly build; GitHub Action; Factur-X audit (`facturx.Audit`); Peppol BIS 3.0.21 |
| pdf0 / formalis | PDF/UA, PDF/X, PDF/VT; PAdES signatures; encryption; HTML → PDF/A; Order-X; PDF repair |
| litho | PAdES signatures (TSA, OCSP, CRL, LTV); PDF/UA; AcroForm forms; Factur-X repair; aggressive PDF/A remediation; text extraction as Markdown (`pkg/pdf/markdown.go`) |
| kanjo | CII ↔ UBL conversion with a loss report; FatturaPA; EDIFACT; Order-X; CSV; diff; anonymization; SQLite storage; TUI and Studio interface; HTML export |
| taha | UBL generation; generation of an invoice PDF (not PDF/A) |
| fX | CLI; HTTP server with JWT and websocket; S3 storage; OpenAI client; Angular interface; Typst rendering |
| gopdfattach | Merge with the existing XMP (go-xmp) |
| pdfcpu | Every usual PDF operation (merge, split, watermark, encryption, forms…) |

Security and side effects: by default, pdfcpu writes a `config.yml` file and certificates into the user's configuration directory, which affects every library that uses it (andee, dotwave, angelo, kanjo, fX, gopdfattach): the caller has to turn it off with `model.ConfigPath = "disable"` (each module of this bench does, see [Known specifics](README.md#known-specifics); surfeur and xinv too). gopdfattach tries to do it in an `init()`, but with the value `"disabled"`, which pdfcpu does not recognize. litho calls the network for time stamps and OCSP and runs AcroForm JavaScript (outside the Factur-X path). fX adds a `license.txt` attachment "Powered by fX" to the PDF and writes into `./tmp`.
