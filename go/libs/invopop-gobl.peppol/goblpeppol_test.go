package goblpeppolbench

import (
	"errors"
	"testing"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl.peppol/addon/bis"
	peppolcii "github.com/invopop/gobl.peppol/cii"
	_ "github.com/invopop/gobl.peppol/ubl" // Peppol UBL formats, with gobl.ubl's base ones
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/convert"
	"github.com/ritoon/invoice-bench/go/harness"
)

// parse imports the XML, UBL or CII, through GOBL's convert register, as the
// README of gobl.peppol shows: the format is detected from the document's
// specification identifiers, among the Peppol formats and the base EN 16931
// ones of gobl.cii and gobl.ubl that they build on.
func parse(x []byte) (*gobl.Envelope, error) {
	res, err := convert.Import(x)
	if err != nil {
		return nil, err
	}
	return res.Envelope, nil
}

// faults declares the Peppol BIS Billing 3.0 addon on the invoice, which its
// formats do not add on import (they declare EN 16931 only), recalculates and
// runs the GOBL validation: GOBL's rules, the tax regime's, EN 16931's and
// the PEPPOL-EN16931 rules of the addon.
func faults(env *gobl.Envelope) (int, []string, error) {
	inv, ok := env.Extract().(*bill.Invoice)
	if !ok {
		return 0, nil, errors.New("not an invoice")
	}
	if !bis.V3.In(inv.GetAddons()...) {
		inv.SetAddons(append(inv.GetAddons(), bis.V3)...)
		if err := env.Calculate(); err != nil {
			return 0, nil, err
		}
	}
	err := env.Validate()
	if err == nil {
		return 0, nil, nil
	}
	var ge *gobl.Error
	if !errors.As(err, &ge) || ge.Faults() == nil {
		return 0, nil, err
	}
	var rules []string
	for _, f := range ge.Faults().List() {
		rules = append(rules, "["+string(f.Code())+"] "+f.Message())
	}
	return len(rules), rules, nil
}

func validate(x []byte) (int, error) {
	env, err := parse(x)
	if err != nil {
		return 0, err
	}
	n, _, err := faults(env)
	return n, err
}

// write exports the envelope as Peppol BIS Billing 3.0 CII.
func write(env *gobl.Envelope) ([]byte, error) {
	res, err := convert.Export(env, peppolcii.KeyBIS)
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

func BenchmarkParse_Small(b *testing.B)         { harness.Bytes(b, harness.XMLSmall(b), parse) }
func BenchmarkParse_Lines(b *testing.B)         { harness.Bytes(b, harness.XMLLines(b), parse) }
func BenchmarkParse_Large(b *testing.B)         { harness.Bytes(b, harness.XMLLarge(b), parse) }
func BenchmarkParseValidate_Small(b *testing.B) { harness.Bytes(b, harness.XMLSmall(b), validate) }
func BenchmarkParseValidate_Lines(b *testing.B) { harness.Bytes(b, harness.XMLLines(b), validate) }
func BenchmarkParseValidate_Large(b *testing.B) { harness.Bytes(b, harness.XMLLarge(b), validate) }
func BenchmarkWrite_Small(b *testing.B)         { harness.Write(b, harness.XMLSmall(b), parse, write) }
func BenchmarkWrite_Lines(b *testing.B)         { harness.Write(b, harness.XMLLines(b), parse, write) }

func TestSurvey(t *testing.T) {
	harness.SurveyValidate(t, validate)
	harness.SurveyParse(t, parse)
}

// TestCases validates the conformance cases (../../../cases) for the
// confidence scores: run by ./run.sh cases, which sets CASES_OUT.
func TestCases(t *testing.T) {
	harness.Cases(t, "invopop-gobl.peppol", "github.com/invopop/gobl.peppol", "convert.Import + addon peppol-bis-v3 + GOBL Envelope.Validate: one entry per fault, [code] message", func(x []byte) (int, []string, error) {
		env, err := parse(x)
		if err != nil {
			return 0, nil, err
		}
		return faults(env)
	})
}
