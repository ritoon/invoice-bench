package goblpeppolbench

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ritoon/invoice-bench/go/harness"
)

// TestDetail lists the faults raised on the valid CII samples.
func TestDetail(t *testing.T) {
	for _, f := range harness.CIIFiles(t) {
		data, _ := os.ReadFile(f)
		env, err := parse(data)
		if err != nil {
			t.Logf("%s: parse: %v", filepath.Base(f), err)
			continue
		}
		if n, rules, err := faults(env); n > 0 || err != nil {
			t.Logf("%s: %d faults %v, err=%v", filepath.Base(f), n, rules, err)
		}
	}
}
