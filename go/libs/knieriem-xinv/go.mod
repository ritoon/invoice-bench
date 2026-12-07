module github.com/ritoon/invoice-bench/go/libs/knieriem-xinv

go 1.26

require (
	github.com/knieriem/xinv v0.0.0-20260616080253-7b2f526c02fc
	github.com/pdfcpu/pdfcpu v0.13.0
	github.com/ritoon/invoice-bench/go/harness v0.0.0
)

require (
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/hhrutter/lzw v1.0.0 // indirect
	github.com/hhrutter/pkcs7 v0.2.2 // indirect
	github.com/hhrutter/tiff v1.0.3 // indirect
	github.com/mattn/go-runewidth v0.0.24 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	golang.org/x/crypto v0.52.0 // indirect
	golang.org/x/image v0.42.0 // indirect
	golang.org/x/text v0.38.0 // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
)

replace github.com/ritoon/invoice-bench/go/harness => ../../harness

// The replace directives of xinv's own go.mod, copied verbatim: xinv builds
// on forks of its author (pdfcpu "adjusted for deterministic output", gopdf
// "slightly adjusted to generate PDF/A-3 compliant font metadata", gobl.cii),
// and a replace directive only applies in the main module. Without them,
// package facturx does not build: ctx.Write.CreationDateOverride exists only
// in the pdfcpu fork.
replace github.com/signintech/gopdf v0.33.0 => github.com/knieriem/gopdf v0.0.0-20250924094535-bf364b20e7f7

replace github.com/pdfcpu/pdfcpu v0.13.0 => github.com/knieriem/pdfcpu v0.0.0-20260609213303-f9cf18c4bc96

replace github.com/invopop/gobl.cii v0.35.0 => github.com/knieriem/gobl.cii v0.0.0-20260607204932-f9568feb3b1d
