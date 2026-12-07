// Command report merges the results of the Go libraries (bench_<module>.txt,
// survey_<module>.txt, produced by go/run.sh, one pair per module of
// ../go/libs) with the results of the other languages (bench_<lang>.jsonl,
// survey_<lang>.jsonl: TypeScript, Python, Rust, Java, C#, C, C++, PHP) into
// Markdown comparison tables. It adds the allocations of one call when the
// alloc pass ran (alloc_<lang>.jsonl: TypeScript, Python, Rust; Go from the
// benchmarks), and the CPU time and peak memory tables when the resources
// pass ran (resources_<lang>.jsonl, Go included), and the confidence scores
// by country when the cases pass ran (cases_<lang>.jsonl, cases_<module>.jsonl
// for Go; the cases are read from ../cases, or CASES_DIR). The Go campaign of
// the same date (../go/results/<date>) completes the Go libraries that dir
// has no output of: until 2026-12-06, the cross-language campaign measured
// one Go library and the Go campaign of the same run all of them. Every
// library is treated alike: the ratios of the tables are relative to the
// best value of the column.
//
// Usage: go run . ../results/2026-11-17 > ../results/2026-11-17/tables.md
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/ritoon/invoice-bench/cases"
)

// result is one library on one benchmark.
type result struct {
	lib, lang, version string
	status             string  // ok, unsupported, fail
	ns                 float64 // median ns/op
	first              float64 // first call in the process, 0 if unknown
	note               string
}

type key struct{ lib, lang string }

// resource is one library on one benchmark in the resources pass: a process
// that ran that benchmark only.
type resource struct {
	status string
	ns     float64 // median wall ns/op of the pass
	cpu    float64 // median CPU ns/op over the same series
	rss    float64 // peak resident set size of the process, bytes
	child  bool    // the library runs child processes, not counted
}

// goName is the name of a Go library in the tables, from the lib of a Go
// record or the module of a raw output (cases.LookupGo); the second round of
// the resources pass, at GOMAXPROCS=1, keeps its suffix.
func goName(lib string) string {
	l, oneCore := cases.LookupGo(lib)
	if oneCore {
		return l.Name + cases.OneCore
	}
	return l.Name
}

// goDir is the module of ../go/libs of a Go library named as in the tables:
// the lib of its records in the cases files.
func goDir(name string) string {
	l, _ := cases.LookupGo(name)
	return l.Dir
}

type group struct {
	title   string
	benches []string
	labels  []string
	survey  string // survey column shown after the name ("validate" or "")
}

var groups = []group{
	{"Extraction", []string{"Extract_Small", "Extract_Large", "Extract_Minimum", "Extract_Extended"},
		[]string{"EN 16931, 149 KB", "EN 16931, 1.1 MB", "MINIMUM FNFE, 89 KB", "EXTENDED ZF 2.0, 157 KB"}, ""},
	{"Parsing XML → model", []string{"Parse_Small", "Parse_Lines", "Parse_Large"},
		[]string{"13 KB", "19 KB", "1.3 MB"}, ""},
	{"Parsing and validation", []string{"ParseValidate_Small", "ParseValidate_Lines", "ParseValidate_Large"},
		[]string{"13 KB", "19 KB", "1.3 MB"}, "validate"},
	{"Writing model → XML", []string{"Write_Small", "Write_Lines"},
		[]string{"13 KB", "19 KB"}, ""},
	{"Embedding into a PDF", []string{"EmbedClassic_Small", "Embed_Small"},
		[]string{"classic xref host", "xref-stream host"}, ""},
	{"Hybrid PDF check", []string{"CheckPDF_Small", "CheckPDF_Large"},
		[]string{"149 KB", "1.1 MB"}, ""},
}

var (
	goBench  = regexp.MustCompile(`^Benchmark(\S+?)-\d+\s+\d+\s+([\d.]+) ns/op`)
	goSurvey = regexp.MustCompile(`SURVEY (validate|extract|parse): (\d+)/(\d+)`)
	goVer    = regexp.MustCompile(`^go version (go\S+)`)
)

var langNames = map[string]string{
	"go": "Go", "typescript": "TypeScript", "python": "Python", "rust": "Rust",
	"java": "Java", "csharp": "C#", "c": "C", "cpp": "C++", "php": "PHP",
}

// langs is the order of the languages in every table.
var langs = []string{"go", "typescript", "python", "rust", "java", "csharp", "c", "cpp", "php"}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: report <results dir>")
		os.Exit(2)
	}
	dir := os.Args[1]
	res := map[string]map[key]result{} // bench -> lib -> result
	surveys := map[key]map[string]string{}
	notes := map[key]map[string][]string{} // lib -> note -> benches

	// A campaign of the cases alone has no bench_<module>.txt.
	if err := loadGo(dir, res, surveys); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "bench_*.jsonl"))
	for _, f := range files {
		if err := loadJSONBench(f, res, notes); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	files, _ = filepath.Glob(filepath.Join(dir, "survey_*.jsonl"))
	for _, f := range files {
		if err := loadJSONSurvey(f, surveys); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	if gc := goCampaign(dir); gc != "" {
		fmt.Printf("<!-- Generated by report from %s, Go libraries completed from go/results/%s -->\n", filepath.Base(dir), filepath.Base(gc))
	} else {
		fmt.Printf("<!-- Generated by report from %s -->\n", filepath.Base(dir))
	}
	if len(surveys) > 0 {
		printSurveys(surveys)
	}
	if err := printCases(dir, res); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(res) > 0 {
		for _, g := range groups {
			printGroup(g, res, surveys)
		}
		printAllocs(loadAllocs(dir))
	}

	rs := map[string]map[key]resource{}
	files, _ = filepath.Glob(filepath.Join(dir, "resources_*.jsonl"))
	for _, f := range files {
		if err := loadResources(f, rs); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if len(rs) > 0 {
		printResourcesByLang(rs)
		for _, g := range groups {
			printResGroup(g, rs, "cpu")
		}
		for _, g := range groups {
			printResGroup(g, rs, "mem")
		}
	}
	printNotes(notes)
}

// opFamilies are the operations of the Operations column of the confidence
// tables, by benchmark prefix (validation is what the cases measure).
var opFamilies = []struct{ prefix, name string }{
	{"Extract_", "extract"}, {"Parse_", "parse"}, {"Write_", "write"}, {"Embed", "embed"}, {"CheckPDF_", "check PDF"},
}

// printCases writes the confidence tables from the cases_*.jsonl files of
// dir. The Operations column comes from the bench pass of dir or, when dir
// has none (a campaign of the cases alone), of the latest campaign before it.
func printCases(dir string, res map[string]map[key]result) error {
	runs, err := cases.LoadRuns(dir)
	if err != nil {
		return err
	}
	if gc := goCampaign(dir); gc != "" {
		more, err := cases.LoadRuns(gc)
		if err != nil {
			return err
		}
		have := map[string]bool{}
		for _, r := range runs {
			if r.Lang == "go" {
				have[goName(r.Lib)] = true
			}
		}
		for _, r := range more {
			if r.Lang == "go" && !have[goName(r.Lib)] {
				runs = append(runs, r)
			}
		}
	}
	if len(runs) == 0 {
		return nil
	}
	cdir := os.Getenv("CASES_DIR")
	if cdir == "" {
		cdir = filepath.Join("..", "cases")
	}
	idx, err := cases.LoadIndex(cdir)
	if err != nil {
		return err
	}
	source := "the bench pass of the same campaign"
	if len(res) == 0 || onlyGo(res) {
		if prev := previousCampaign(dir); prev != "" {
			res = map[string]map[key]result{}
			loadGo(prev, res, map[key]map[string]string{})
			files, _ := filepath.Glob(filepath.Join(prev, "bench_*.jsonl"))
			for _, f := range files {
				if err := loadJSONBench(f, res, map[key]map[string][]string{}); err != nil {
					return err
				}
			}
			source = "the bench pass of " + filepath.Base(prev)
		}
	}
	// Libraries and their successful operations, keyed lang/lib as in the
	// cases files (a Go library runs as its module of ../go/libs).
	ops := map[string][]string{}
	validates := map[key]bool{}
	all := map[key]bool{}
	for b, m := range res {
		for k, r := range m {
			all[k] = true
			if strings.HasPrefix(b, "ParseValidate_") && r.status != "unsupported" {
				validates[k] = true
			}
		}
	}
	for k := range all {
		lib := k.lib
		if k.lang == "go" {
			lib = goDir(k.lib)
		}
		var list []string
		for _, f := range opFamilies {
			for b, m := range res {
				if strings.HasPrefix(b, f.prefix) && !strings.HasPrefix(b, "ParseValidate_") && m[k].status == "ok" {
					list = append(list, f.name)
					break
				}
			}
		}
		ops[k.lang+"/"+lib] = list
	}
	rated := map[string]bool{}
	for _, r := range runs {
		rated[r.Key()] = true
	}
	var unrated []key
	for k := range all {
		lib := k.lib
		if k.lang == "go" {
			lib = goDir(k.lib)
		}
		if !validates[k] && !rated[k.lang+"/"+lib] {
			unrated = append(unrated, k)
		}
	}
	sort.Slice(unrated, func(i, j int) bool { return less(unrated[i], unrated[j]) })
	var names []string
	for _, k := range unrated {
		names = append(names, fmt.Sprintf("%s (%s)", k.lib, langNames[k.lang]))
	}
	cases.Markdown(os.Stdout, idx, runs, cases.Options{
		Name: func(lang, lib string) string {
			if lang == "go" {
				return goName(lib)
			}
			return lib
		},
		Lang:      func(l string) string { return langNames[l] },
		Ops:       ops,
		OpsSource: source,
		Unrated:   names,
		Link:      "../../cases/README.md",
	})
	return nil
}

// onlyGo reports whether res holds Go libraries alone (no other bench file).
func onlyGo(res map[string]map[key]result) bool {
	for _, m := range res {
		for k := range m {
			if k.lang != "go" {
				return false
			}
		}
	}
	return true
}

// previousCampaign returns the latest results directory before dir that has
// bench files, "" if none.
func previousCampaign(dir string) string {
	abs, _ := filepath.Abs(dir)
	sibs, _ := filepath.Glob(filepath.Join(filepath.Dir(abs), "*"))
	sort.Sort(sort.Reverse(sort.StringSlice(sibs)))
	for _, d := range sibs {
		if d >= abs {
			continue
		}
		if m, _ := filepath.Glob(filepath.Join(d, "bench_*.jsonl")); len(m) > 0 {
			return d
		}
	}
	return ""
}

// alloc is what one call of one benchmark allocates.
type alloc struct {
	status string  // ok, unsupported, fail
	bytes  float64 // bytes allocated
	allocs float64 // number of allocations, -1 when the language does not count them
	lower  bool    // a garbage collection ran during the count: bytes is a lower bound
}

// allocColumns are the columns of the allocation table, as in the Go report.
var allocColumns = []struct{ bench, label string }{
	{"Extract_Small", "Extraction, 149 KB PDF"},
	{"Parse_Small", "Parsing, 13 KB XML"},
	{"ParseValidate_Small", "Validation, 13 KB XML"},
	{"ParseValidate_Large", "Validation, 1.3 MB XML"},
	{"Write_Small", "Writing, 13 KB XML"},
	{"Embed_Small", "Embedding, xref-stream host"},
	{"CheckPDF_Small", "Check, 149 KB PDF"},
}

var goMem = regexp.MustCompile(`^Benchmark(\S+?)-\d+\s+\d+\s+[\d.]+ ns/op(?:\s+[\d.]+ MB/s)?\s+(\d+) B/op\s+(\d+) allocs/op`)

// loadAllocs reads the allocations of the Go libraries from their
// bench_<module>.txt (go test -benchmem) and those of the other languages
// from alloc_<lang>.jsonl.
func loadAllocs(dir string) map[key]map[string]alloc {
	out := map[key]map[string]alloc{}
	put := func(k key, bench string, a alloc) {
		if out[k] == nil {
			out[k] = map[string]alloc{}
		}
		out[k][bench] = a
	}
	for _, f := range goFiles(dir, "bench_*.txt") {
		k := key{goName(goModuleOf(f)), "go"}
		bytes, allocs := map[string][]float64{}, map[string][]float64{}
		eachLine(f, func(line string) {
			if m := goMem.FindStringSubmatch(line); m != nil {
				b, _ := strconv.ParseFloat(m[2], 64)
				n, _ := strconv.ParseFloat(m[3], 64)
				bytes[m[1]] = append(bytes[m[1]], b)
				allocs[m[1]] = append(allocs[m[1]], n)
			}
		})
		for b := range bytes {
			put(k, b, alloc{"ok", median(bytes[b]), median(allocs[b]), false})
		}
	}
	files, _ := filepath.Glob(filepath.Join(dir, "alloc_*.jsonl"))
	for _, f := range files {
		eachLine(f, func(line string) {
			var r struct {
				Lang, Lib, Bench, Status string
				Bytes                    float64
				Allocs                   *float64
				Gcs                      int
			}
			if strings.TrimSpace(line) == "" || json.Unmarshal([]byte(line), &r) != nil {
				return
			}
			a := alloc{status: r.Status, bytes: r.Bytes, allocs: -1, lower: r.Gcs > 0}
			if r.Allocs != nil {
				a.allocs = *r.Allocs
			}
			put(key{r.Lib, r.Lang}, r.Bench, a)
		})
	}
	return out
}

func printAllocs(m map[key]map[string]alloc) {
	best := map[string]float64{}
	var order []key
	for k, runs := range m {
		shown := false
		for _, c := range allocColumns {
			if r, ok := runs[c.bench]; ok && r.status == "ok" {
				shown = true
				if v, ok := best[c.bench]; !ok || r.bytes < v {
					best[c.bench] = r.bytes
				}
			}
		}
		if shown {
			order = append(order, k)
		}
	}
	if len(order) == 0 {
		return
	}
	sort.Slice(order, func(i, j int) bool { return less(order[i], order[j]) })
	fmt.Print("\n#### Allocations per call\n\n")
	head := []string{"Library", "Language"}
	for _, c := range allocColumns {
		head = append(head, c.label)
	}
	fmt.Println("| " + strings.Join(head, " | ") + " |")
	fmt.Println("|" + strings.Repeat("---|", len(head)))
	for _, k := range order {
		row := []string{name(k), langNames[k.lang]}
		for _, c := range allocColumns {
			r, ok := m[k][c.bench]
			switch {
			case !ok || r.status == "unsupported":
				row = append(row, "—")
			case r.status != "ok":
				row = append(row, "failed")
			default:
				v := fmtBytes(r.bytes)
				if r.lower {
					v = "≥ " + v
				}
				if r.allocs >= 0 {
					v += " · " + decimal(r.allocs, 0)
				}
				if r.bytes <= best[c.bench] {
					v = "**" + v + "**"
				}
				row = append(row, v)
			}
		}
		fmt.Println("| " + strings.Join(row, " | ") + " |")
	}
	fmt.Println("\nBytes allocated · number of allocations, for one call, after the same result check and a warm-up. Go: `go test -benchmem`, median of the runs. Rust: the harness's global allocator, which counts every `alloc` and `realloc`. Python: `PYTHONMALLOC=malloc` and a counter injected into the process, which counts every `malloc`, Python objects and C extensions included (libxml2, qpdf). TypeScript: growth of the V8 heap and of the ArrayBuffers during the series of calls; V8 does not count its allocations, hence no count, and \"≥\" when a garbage collection ran during the series. In bold: fewest bytes allocated in the column.")
}

// fmtBytes formats a size in KB and MB (powers of 1024), as in the Go tables.
func fmtBytes(b float64) string {
	switch {
	case b >= 1000<<20:
		return decimal(b/(1<<30), 1) + " GB"
	case b >= 1000<<10:
		return decimal(b/(1<<20), 1) + " MB"
	case b >= 1<<10:
		return decimal(b/(1<<10), 0) + " KB"
	default:
		return decimal(b, 0) + " B"
	}
}

// goModuleOf is the module of ../go/libs that a raw Go output belongs to:
// bench_<module>.txt or survey_<module>.txt.
func goModuleOf(path string) string {
	base := strings.TrimSuffix(filepath.Base(path), ".txt")
	_, m, _ := strings.Cut(base, "_")
	return m
}

// goCampaign returns the results directory of the Go campaign of the same
// date as dir (../go/results/<date>), "" if there is none.
func goCampaign(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	d := filepath.Join(filepath.Dir(filepath.Dir(abs)), "go", "results", filepath.Base(abs))
	if st, err := os.Stat(d); err != nil || !st.IsDir() || d == abs {
		return ""
	}
	return d
}

// goFiles returns the raw Go outputs of dir that match pattern (bench_*.txt,
// survey_*.txt), then those of the Go campaign of the same date for the
// libraries that dir has no output of.
func goFiles(dir, pattern string) []string {
	files, _ := filepath.Glob(filepath.Join(dir, pattern))
	gc := goCampaign(dir)
	if gc == "" {
		return files
	}
	have := map[string]bool{}
	for _, f := range files {
		have[goName(goModuleOf(f))] = true
	}
	more, _ := filepath.Glob(filepath.Join(gc, pattern))
	for _, f := range more {
		if !have[goName(goModuleOf(f))] {
			files = append(files, f)
		}
	}
	return files
}

// loadGo reads the raw outputs of the Go libraries of dir: every
// bench_<module>.txt and survey_<module>.txt that go/run.sh wrote there,
// completed by the Go campaign of the same date (goFiles).
// A benchmark that a module skipped (UNSUPPORTED) or that failed has no
// result line and does not appear.
func loadGo(dir string, res map[string]map[key]result, surveys map[key]map[string]string) error {
	for _, f := range goFiles(dir, "bench_*.txt") {
		k := key{goName(goModuleOf(f)), "go"}
		raw := map[string][]float64{}
		version := ""
		err := eachLine(f, func(line string) {
			if m := goVer.FindStringSubmatch(line); m != nil {
				version = m[1]
			}
			if m := goBench.FindStringSubmatch(line); m != nil {
				ns, _ := strconv.ParseFloat(m[2], 64)
				raw[m[1]] = append(raw[m[1]], ns)
			}
		})
		if err != nil {
			return err
		}
		for b, v := range raw {
			put(res, b, k, result{lib: k.lib, lang: "go", version: version, status: "ok", ns: median(v)})
		}
	}
	for _, f := range goFiles(dir, "survey_*.txt") {
		k := key{goName(goModuleOf(f)), "go"}
		eachLine(f, func(line string) {
			if m := goSurvey.FindStringSubmatch(line); m != nil {
				if surveys[k] == nil {
					surveys[k] = map[string]string{}
				}
				surveys[k][m[1]] = m[2] + "/" + m[3]
			}
		})
	}
	return nil
}

func loadJSONBench(path string, res map[string]map[key]result, notes map[key]map[string][]string) error {
	return eachLine(path, func(line string) {
		var r struct {
			Lang, Lib, Version, Bench, Status, Note string
			NsPerOp                                 []float64 `json:"ns_per_op"`
			FirstCallNs                             float64   `json:"first_call_ns"`
		}
		if strings.TrimSpace(line) == "" || json.Unmarshal([]byte(line), &r) != nil {
			return
		}
		k := key{r.Lib, r.Lang}
		out := result{lib: r.Lib, lang: r.Lang, version: r.Version, status: r.Status, first: r.FirstCallNs, note: r.Note}
		if r.Status == "ok" && len(r.NsPerOp) > 0 {
			out.ns = median(r.NsPerOp)
		}
		put(res, r.Bench, k, out)
		// Notes of unsupported operations only say why; keep the others.
		if r.Note != "" && r.Status != "unsupported" {
			if notes[k] == nil {
				notes[k] = map[string][]string{}
			}
			notes[k][r.Note] = append(notes[k][r.Note], r.Bench)
		}
	})
}

func loadJSONSurvey(path string, surveys map[key]map[string]string) error {
	return eachLine(path, func(line string) {
		var r struct {
			Lang, Lib, Op string
			Ok, Total     int
		}
		if strings.TrimSpace(line) == "" || json.Unmarshal([]byte(line), &r) != nil {
			return
		}
		k := key{r.Lib, r.Lang}
		if surveys[k] == nil {
			surveys[k] = map[string]string{}
		}
		surveys[k][r.Op] = fmt.Sprintf("%d/%d", r.Ok, r.Total)
	})
}

func loadResources(path string, rs map[string]map[key]resource) error {
	return eachLine(path, func(line string) {
		var r struct {
			Lang, Lib, Bench, Status, Note string
			NsPerOp                        []float64 `json:"ns_per_op"`
			CPUNsPerOp                     []float64 `json:"cpu_ns_per_op"`
			MaxRSSBytes                    float64   `json:"max_rss_bytes"`
		}
		if strings.TrimSpace(line) == "" || json.Unmarshal([]byte(line), &r) != nil {
			return
		}
		out := resource{status: r.Status, rss: r.MaxRSSBytes, child: strings.Contains(r.Note, "child process")}
		if r.Status == "ok" && len(r.NsPerOp) > 0 && len(r.CPUNsPerOp) > 0 {
			out.ns, out.cpu = median(r.NsPerOp), median(r.CPUNsPerOp)
		} else if r.Status == "ok" {
			out.status = "fail"
		}
		k := key{r.Lib, r.Lang}
		if r.Lang == "go" {
			k.lib = goName(r.Lib)
		}
		if rs[r.Bench] == nil {
			rs[r.Bench] = map[key]resource{}
		}
		rs[r.Bench][k] = out
	})
}

func put(res map[string]map[key]result, bench string, k key, r result) {
	if res[bench] == nil {
		res[bench] = map[key]result{}
	}
	res[bench][k] = r
}

func printSurveys(s map[key]map[string]string) {
	fmt.Print("\n#### Accuracy on the corpus\n\n")
	fmt.Println("Reference: the official schematrons (CEN EN 16931 and KoSIT) flag 6 of the 26 \"valid\" XML files of the corpus (BR-CL-25 twice, CII-SR-465 four times).")
	fmt.Println()
	fmt.Println("| Library | Language | Valid XML flagged | XML parsed | PDF extracted |")
	fmt.Println("|---|---|---|---|---|")
	ks := make([]key, 0, len(s))
	for k := range s {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool { return less(ks[i], ks[j]) })
	for _, k := range ks {
		fmt.Printf("| %s | %s | %s | %s | %s |\n", name(k), langNames[k.lang], orDash(s[k]["validate"]), orDash(s[k]["parse"]), orDash(s[k]["extract"]))
	}
}

func printGroup(g group, res map[string]map[key]result, surveys map[key]map[string]string) {
	libs := map[key]bool{}
	best := map[string]float64{}
	for _, b := range g.benches {
		for k, r := range res[b] {
			if r.status == "unsupported" {
				continue
			}
			libs[k] = true
			if r.status == "ok" {
				if v, ok := best[b]; !ok || r.ns < v {
					best[b] = r.ns
				}
			}
		}
	}
	if len(libs) == 0 {
		return
	}
	first := g.benches[0]
	okNs := func(k key) (float64, bool) {
		r, ok := res[first][k]
		return r.ns, ok && r.status == "ok"
	}
	order := make([]key, 0, len(libs))
	for k := range libs {
		order = append(order, k)
	}
	sort.Slice(order, func(i, j int) bool {
		a, aok := okNs(order[i])
		b, bok := okNs(order[j])
		switch {
		case aok && bok:
			return a < b
		case aok != bok:
			return aok
		default:
			return less(order[i], order[j])
		}
	})

	fmt.Printf("\n#### %s\n\n", g.title)
	head := []string{"Library", "Language"}
	if g.survey != "" {
		head = append(head, "Valid flagged /26")
	}
	head = append(head, g.labels...)
	head = append(head, "First call")
	fmt.Println("| " + strings.Join(head, " | ") + " |")
	fmt.Println("|" + strings.Repeat("---|", len(head)))
	for _, k := range order {
		row := []string{name(k), langNames[k.lang]}
		if g.survey != "" {
			row = append(row, orDash(surveys[k][g.survey]))
		}
		for _, b := range g.benches {
			r, ok := res[b][k]
			switch {
			case !ok || r.status == "unsupported":
				row = append(row, "—")
			case r.status != "ok":
				row = append(row, "failed")
			default:
				cell := fmtNs(r.ns)
				if r.ns <= best[b]*1.0001 {
					cell = "**" + cell + "**"
				} else {
					cell += fmt.Sprintf(" (×%s)", ratio(r.ns/best[b]))
				}
				row = append(row, cell)
			}
		}
		if r, ok := res[first][k]; ok && r.status == "ok" && r.first > 0 {
			row = append(row, fmtNs(r.first))
		} else {
			row = append(row, "—")
		}
		fmt.Println("| " + strings.Join(row, " | ") + " |")
	}
	fmt.Printf("\nIn bold: fastest in the column. (×n): time relative to the fastest in the column. Sorted on the \"%s\" column; \"First call\": duration of the first call in the process, same column (not measured for Go).\n", g.labels[0])
}

// printResourcesByLang summarises the resources pass per language: spread of
// the peak memory and of the CPU / wall ratio over all the processes.
func printResourcesByLang(rs map[string]map[key]resource) {
	rss := map[string][]float64{}
	use := map[string][]float64{}
	libs := map[string]map[string]bool{}
	for _, m := range rs {
		for k, r := range m {
			if r.status != "ok" || r.rss <= 0 || r.child || strings.HasSuffix(k.lib, cases.OneCore) {
				continue
			}
			rss[k.lang] = append(rss[k.lang], r.rss)
			if r.ns > 0 {
				use[k.lang] = append(use[k.lang], r.cpu/r.ns)
			}
			if libs[k.lang] == nil {
				libs[k.lang] = map[string]bool{}
			}
			libs[k.lang][k.lib] = true
		}
	}
	fmt.Print("\n#### Resources per language\n\n")
	fmt.Println("| Language | Libraries | Processes | Peak memory min. | median | max. | CPU / wall time median | max. |")
	fmt.Println("|---|---|---|---|---|---|---|---|")
	for _, l := range langs {
		v := rss[l]
		if len(v) == 0 {
			continue
		}
		u := use[l]
		fmt.Printf("| %s | %d | %d | %s | %s | %s | %s | %s |\n", langNames[l], len(libs[l]), len(v),
			fmtMiB(slices.Min(v)), fmtMiB(median(v)), fmtMiB(slices.Max(v)), pct(median(u)), pct(slices.Max(u)))
	}
	fmt.Println("\nOne process per library and per benchmark (`resources` pass), without the Go series at `GOMAXPROCS=1` or the libraries that spawn child processes: loading the library, check, first call, calibration and timed series. Peak memory: maximum resident set size (max RSS) of the process, runtime included; 1 MiB = 1,048,576 bytes. CPU / wall time: CPU time of the process (user + system, all threads) relative to wall-clock time over the timed series; 100% = one busy core, more = parallel work (garbage collector, JIT).")
}

// printResGroup prints the CPU ("cpu") or peak memory ("mem") table of a group.
func printResGroup(g group, rs map[string]map[key]resource, kind string) {
	val := func(r resource) float64 {
		if kind == "cpu" {
			return r.cpu
		}
		return r.rss
	}
	libs := map[key]bool{}
	best := map[string]float64{}
	for _, b := range g.benches {
		for k, r := range rs[b] {
			if r.status == "unsupported" {
				continue
			}
			libs[k] = true
			if r.status == "ok" && val(r) > 0 && !r.child {
				if v, ok := best[b]; !ok || val(r) < v {
					best[b] = val(r)
				}
			}
		}
	}
	if len(libs) == 0 {
		return
	}
	first := g.benches[0]
	okVal := func(k key) (float64, bool) {
		r, ok := rs[first][k]
		return val(r), ok && r.status == "ok" && val(r) > 0
	}
	order := make([]key, 0, len(libs))
	for k := range libs {
		order = append(order, k)
	}
	sort.Slice(order, func(i, j int) bool {
		a, aok := okVal(order[i])
		b, bok := okVal(order[j])
		switch {
		case aok && bok:
			return a < b
		case aok != bok:
			return aok
		default:
			return less(order[i], order[j])
		}
	})

	title := "CPU time"
	if kind == "mem" {
		title = "Peak memory"
	}
	fmt.Printf("\n#### %s: %s\n\n", title, g.title)
	head := append([]string{"Library", "Language"}, g.labels...)
	fmt.Println("| " + strings.Join(head, " | ") + " |")
	fmt.Println("|" + strings.Repeat("---|", len(head)))
	for _, k := range order {
		row := []string{name(k), langNames[k.lang]}
		for _, b := range g.benches {
			r, ok := rs[b][k]
			switch {
			case !ok || r.status == "unsupported":
				row = append(row, "—")
			case r.status != "ok" || val(r) <= 0:
				row = append(row, "failed")
			case kind == "cpu":
				cell := fmtNs(r.cpu)
				if r.cpu <= best[b]*1.0001 {
					cell = "**" + cell + "**"
				}
				row = append(row, cell+" ("+pct(r.cpu/r.ns)+")"+dagger(r))
			default:
				cell := fmtMiB(r.rss)
				if r.rss <= best[b]*1.0001 {
					cell = "**" + cell + "**"
				} else {
					cell += fmt.Sprintf(" (×%s)", ratio(r.rss/best[b]))
				}
				row = append(row, cell+dagger(r))
			}
		}
		fmt.Println("| " + strings.Join(row, " | ") + " |")
	}
	fmt.Printf("\n\"%s\": a Go library measured a second time limited to one core; its garbage collector then shares the core of the measured thread. †: the library spawns child processes on every call, whose CPU and memory are not counted.\n", strings.TrimPrefix(cases.OneCore, ", "))
	if kind == "cpu" {
		fmt.Printf("CPU time per operation (user + system, all threads of the process) over the timed series; in parentheses, relative to the wall-clock time of the same series (100%% = one core). In bold: lowest in the column. Sorted on the \"%s\" column.\n", g.labels[0])
	} else {
		fmt.Printf("Peak resident memory of the process that ran this benchmark only, runtime included. In bold: lowest in the column. (×n): relative to the lowest in the column. Sorted on the \"%s\" column.\n", g.labels[0])
	}
}

func printNotes(notes map[key]map[string][]string) {
	if len(notes) == 0 {
		return
	}
	fmt.Print("\n#### Harness notes\n\nMeasured calls and specifics, for operations that succeeded or failed (the reasons for unsupported operations are in the `COVERAGE.md` files).\n\n")
	ks := make([]key, 0, len(notes))
	for k := range notes {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool { return less(ks[i], ks[j]) })
	for _, k := range ks {
		texts := make([]string, 0, len(notes[k]))
		for t := range notes[k] {
			texts = append(texts, t)
		}
		sort.Strings(texts)
		parts := make([]string, len(texts))
		for i, t := range texts {
			parts[i] = fmt.Sprintf("%s [%s]", t, strings.Join(notes[k][t], ", "))
		}
		fmt.Printf("- **%s** (%s): %s\n", name(k), langNames[k.lang], strings.Join(parts, "; "))
	}
}

func less(a, b key) bool {
	if a.lang != b.lang {
		return langOrder(a.lang) < langOrder(b.lang)
	}
	return strings.ToLower(a.lib) < strings.ToLower(b.lib)
}

func langOrder(l string) int {
	if i := slices.Index(langs, l); i >= 0 {
		return i
	}
	return len(langs)
}

func name(k key) string { return k.lib }

func eachLine(path string, fn func(string)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		fn(sc.Text())
	}
	return sc.Err()
}

func median(v []float64) float64 {
	v = slices.Clone(v)
	slices.Sort(v)
	n := len(v)
	if n%2 == 1 {
		return v[n/2]
	}
	return (v[n/2-1] + v[n/2]) / 2
}

func fmtNs(ns float64) string {
	switch {
	case ns >= 1e9:
		return decimal(ns/1e9, 2) + " s"
	case ns >= 1e6:
		return decimal(ns/1e6, 2) + " ms"
	case ns >= 1e5:
		return decimal(ns/1e3, 0) + " µs"
	case ns >= 1e3:
		return decimal(ns/1e3, 1) + " µs"
	default:
		return decimal(ns, 0) + " ns"
	}
}

func fmtMiB(b float64) string {
	v := b / (1 << 20)
	switch {
	case v >= 100:
		return decimal(v, 0) + " MiB"
	case v >= 1:
		return decimal(v, 1) + " MiB"
	default:
		return decimal(v, 2) + " MiB"
	}
}

func dagger(r resource) string {
	if r.child {
		return " †"
	}
	return ""
}

// pct formats a CPU / wall ratio as a percentage of one core.
func pct(r float64) string {
	return decimal(r*100, 0) + "%"
}

func ratio(r float64) string {
	if r >= 10 {
		return decimal(r, 0)
	}
	return decimal(r, 1)
}

// decimal formats v with prec decimals and a decimal point, and groups the
// thousands of large integer parts with a comma.
func decimal(v float64, prec int) string {
	s := strconv.FormatFloat(v, 'f', prec, 64)
	intPart, frac, hasFrac := strings.Cut(s, ".")
	if len(intPart) > 3 {
		var b strings.Builder
		for i, c := range intPart {
			if i > 0 && (len(intPart)-i)%3 == 0 {
				b.WriteString(",")
			}
			b.WriteRune(c)
		}
		intPart = b.String()
	}
	if hasFrac {
		return intPart + "." + frac
	}
	return intPart
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
