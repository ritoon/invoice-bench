package goblxinvoicebench

import (
	"errors"
	"fmt"
	"sort"
	"testing"

	"github.com/invopop/gobl"
	xinvoice "github.com/invopop/gobl.xinvoice"
	"github.com/invopop/gobl/addons/de/zugferd"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/validation"
	"github.com/ritoon/invoice-bench/go/harness"
)

// gobl.xinvoice v0.10.0 is frozen on gobl v0.213.2 and gobl.cii v0.9.0: its
// go.mod decides these versions, this module does not raise them.

func parse(x []byte) (*gobl.Envelope, error) { return xinvoice.ConvertToGOBL(x) }

// faults runs the GOBL validation of the envelope. The GOBL of v0.213.2 has
// no rule codes: its errors are a tree of field errors, flattened here into
// one "path: message" entry per leaf.
func faults(env *gobl.Envelope) (int, []string, error) {
	err := env.Validate()
	if err == nil {
		return 0, nil, nil
	}
	var ge *gobl.Error
	if !errors.As(err, &ge) || ge.Fields() == nil {
		if ge != nil && ge.Is(gobl.ErrValidation) {
			return 1, []string{err.Error()}, nil
		}
		return 0, nil, err
	}
	var out []string
	flatten("", ge.Fields(), &out)
	sort.Strings(out)
	return len(out), out, nil
}

func flatten(path string, err error, out *[]string) {
	var m map[string]error
	switch e := err.(type) {
	case gobl.FieldErrors:
		m = e
	case validation.Errors:
		m = e
	}
	if m == nil {
		*out = append(*out, fmt.Sprintf("%s: %v", path, err))
		return
	}
	for k, v := range m {
		p := k
		if path != "" {
			p = path + "." + k
		}
		flatten(p, v, out)
	}
}

func validate(x []byte) (int, error) {
	env, err := parse(x)
	if err != nil {
		return 0, err
	}
	n, _, err := faults(env)
	return n, err
}

// parseZUGFeRD prepares the envelope for ConvertToZUGFeRD, which requires
// the invoice to declare the ZUGFeRD addon: the library's own tests add it
// and recalculate (addInvoiceAddon in examples_test.go). Done once, outside
// the measurement.
func parseZUGFeRD(x []byte) (*gobl.Envelope, error) {
	env, err := parse(x)
	if err != nil {
		return nil, err
	}
	inv, ok := env.Extract().(*bill.Invoice)
	if !ok {
		return nil, errors.New("not an invoice")
	}
	inv.Addons.List = append(inv.Addons.List, zugferd.V2)
	if err := env.Calculate(); err != nil {
		return nil, err
	}
	return env, nil
}

func write(env *gobl.Envelope) ([]byte, error) { return xinvoice.ConvertToZUGFeRD(env) }

func BenchmarkParse_Small(b *testing.B)         { harness.Bytes(b, harness.XMLSmall(b), parse) }
func BenchmarkParse_Lines(b *testing.B)         { harness.Bytes(b, harness.XMLLines(b), parse) }
func BenchmarkParse_Large(b *testing.B)         { harness.Bytes(b, harness.XMLLarge(b), parse) }
func BenchmarkParseValidate_Small(b *testing.B) { harness.Bytes(b, harness.XMLSmall(b), validate) }
func BenchmarkParseValidate_Lines(b *testing.B) { harness.Bytes(b, harness.XMLLines(b), validate) }
func BenchmarkParseValidate_Large(b *testing.B) { harness.Bytes(b, harness.XMLLarge(b), validate) }
func BenchmarkWrite_Small(b *testing.B)         { harness.Write(b, harness.XMLSmall(b), parseZUGFeRD, write) }
func BenchmarkWrite_Lines(b *testing.B)         { harness.Write(b, harness.XMLLines(b), parseZUGFeRD, write) }

func TestSurvey(t *testing.T) {
	harness.SurveyValidate(t, validate)
	harness.SurveyParse(t, parse)
}

// TestCases validates the conformance cases (../../../cases) for the
// confidence scores: run by ./run.sh cases, which sets CASES_OUT.
func TestCases(t *testing.T) {
	harness.Cases(t, "invopop-gobl.xinvoice", "github.com/invopop/gobl.xinvoice", "xinvoice.ConvertToGOBL + GOBL Envelope.Validate (gobl v0.213.2, no rule codes): one entry per field error, path: message", func(x []byte) (int, []string, error) {
		env, err := parse(x)
		if err != nil {
			return 0, nil, err
		}
		return faults(env)
	})
}
