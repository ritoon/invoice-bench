package cases

import "strings"

// GoLib is a module of go/libs: a Go library measured by the benches.
type GoLib struct {
	// Dir is the folder of go/libs, named after the module the library
	// publishes (github.com/owner/repo → owner-repo, lowercased). It names
	// the raw outputs of the Go benches (bench_<dir>.txt, survey_<dir>.txt,
	// cases_<dir>.jsonl) and is the lib of their records.
	Dir string
	// Name is the short name the tables and the site show (go/COVERAGE.md
	// lists them).
	Name string
	// Module is the module path of the library.
	Module string
	// Floor marks a generic PDF or XML library, wired in with a few lines,
	// that gives the minimum cost of an operation in Go.
	Floor bool
}

// GoLibs are the Go libraries of the benches, in no particular order: the
// tables sort them by their results or by name. The report tools and the
// site share this list, so that a library has the same name everywhere.
var GoLibs = []GoLib{
	{Dir: "andeedotnet-go-xinvoice", Name: "andee", Module: "github.com/andeedotnet/go-xinvoice"},
	{Dir: "angelodlfrtr-go-invoice-generator", Name: "angelo", Module: "github.com/angelodlfrtr/go-invoice-generator"},
	{Dir: "audrenbdb-facturx", Name: "audren", Module: "github.com/audrenbdb/facturx"},
	{Dir: "cyprienbrisset-kanjo", Name: "kanjo", Module: "github.com/cyprienbrisset/kanjo"},
	{Dir: "dcnws-invoicekit.go", Name: "DCNWS", Module: "github.com/DCNWS/invoicekit.go"},
	{Dir: "dotwavehq-go-einvoice", Name: "dotwave", Module: "github.com/dotwavehq/go-einvoice"},
	{Dir: "gotenberg-litho", Name: "litho", Module: "github.com/gotenberg/litho"},
	{Dir: "invopop-gobl.cii", Name: "gobl.cii", Module: "github.com/invopop/gobl.cii"},
	{Dir: "invopop-gobl.de.xinvoice", Name: "gobl.de", Module: "github.com/invopop/gobl.de.xinvoice"},
	{Dir: "invopop-gobl.peppol", Name: "gobl.peppol", Module: "github.com/invopop/gobl.peppol"},
	{Dir: "invopop-gobl.xinvoice", Name: "gobl.xinvoice", Module: "github.com/invopop/gobl.xinvoice"},
	{Dir: "jxsl13-einvoice", Name: "jxsl13", Module: "github.com/jxsl13/einvoice"},
	{Dir: "knieriem-xinv", Name: "xinv", Module: "github.com/knieriem/xinv"},
	{Dir: "marlinkuhn-gopdfattach", Name: "gopdfattach", Module: "github.com/MarlinKuhn/gopdfattach"},
	{Dir: "mgilbir-pdf0", Name: "pdf0", Module: "github.com/mgilbir/pdf0"},
	{Dir: "papierleicht-go-e-rechnung-validator", Name: "papierleicht", Module: "github.com/papierleicht/go-e-rechnung-validator"},
	{Dir: "pdfcpu-pdfcpu", Name: "pdfcpu", Module: "github.com/pdfcpu/pdfcpu", Floor: true},
	{Dir: "ritoon-zerechnung", Name: "ZeRechnung", Module: "github.com/ritoon/zerechnung"},
	{Dir: "seehuhn-go-pdf", Name: "seehuhn", Module: "seehuhn.de/go/pdf", Floor: true},
	{Dir: "solarpush-fx", Name: "fX", Module: "github.com/solarpush/fX"},
	{Dir: "speedata-einvoice", Name: "speedata", Module: "github.com/speedata/einvoice"},
	{Dir: "stdlib", Name: "encoding/xml", Module: "encoding/xml", Floor: true},
	{Dir: "surfeur5-facturx-go", Name: "surfeur", Module: "github.com/surfeur5/facturx-go"},
	{Dir: "tahayassine-facturx-go", Name: "taha", Module: "github.com/tahayassine/facturx-go"},
	{Dir: "wudi-pdfkit", Name: "pdfkit", Module: "github.com/wudi/pdfkit", Floor: true},
}

// OneCore is the suffix of the lib of a Go record measured a second time with
// GOMAXPROCS=1, in the resources pass ("speedata-einvoice, GOMAXPROCS=1").
const OneCore = ", GOMAXPROCS=1"

// LookupGo returns the Go library of the lib of a Go record: a folder of
// go/libs, possibly followed by OneCore, or a short name (the records of the
// campaigns before 2026-12-07 name ZeRechnung "ZeRechnung"). oneCore reports
// the OneCore suffix. A lib that is not in GoLibs comes back as its own
// folder and name.
func LookupGo(lib string) (l GoLib, oneCore bool) {
	base, oneCore := strings.CutSuffix(lib, OneCore)
	for _, g := range GoLibs {
		if g.Dir == base || g.Name == base {
			return g, oneCore
		}
	}
	return GoLib{Dir: base, Name: base}, oneCore
}
