package goblciibench

import (
	"errors"
	"testing"

	"github.com/invopop/gobl"
	cii "github.com/invopop/gobl.cii"
	"github.com/ritoon/invoice-bench/go/harness"
)

// parse decodes the CII XML and imports it into a GOBL envelope, in the
// format found from its guideline (EN 16931, or the generic "cii" key, with
// no addon, for any other guideline such as XRechnung's).
func parse(x []byte) (*gobl.Envelope, error) {
	doc, err := cii.Decode(x)
	if err != nil {
		return nil, err
	}
	return cii.Import(doc)
}

// faults runs the GOBL validation of the envelope: GOBL's own rules, the tax
// regime's and those of the addons the format declared (EN 16931).
func faults(env *gobl.Envelope) (int, []string, error) {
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

func write(env *gobl.Envelope) ([]byte, error) {
	doc, err := cii.Export(env) // EN 16931 format by default
	if err != nil {
		return nil, err
	}
	return cii.Encode(doc)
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
	harness.Cases(t, "invopop-gobl.cii", "github.com/invopop/gobl.cii", "cii.Decode + cii.Import + GOBL Envelope.Validate: one entry per fault, [code] message", func(x []byte) (int, []string, error) {
		env, err := parse(x)
		if err != nil {
			return 0, nil, err
		}
		return faults(env)
	})
}
