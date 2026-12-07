#!/usr/bin/env bash
# TypeScript / JavaScript bench of the Factur-X / ZUGFeRD / EN 16931 libraries.
# See ../PROTOCOL.md and COVERAGE.md.
#
#   ./run.sh setup               frozen dependencies (npm ci --ignore-scripts)
#   ./run.sh survey    [lib…]    correctness surveys   -> $OUT/survey_typescript.jsonl
#   ./run.sh cases     [lib…]    conformance cases (../cases) -> $OUT/cases_typescript.jsonl
#   ./run.sh bench     [lib…]    benchmarks            -> $OUT/bench_typescript.jsonl
#   ./run.sh resources [lib…]    CPU and peak memory   -> $OUT/resources_typescript.jsonl
#   ./run.sh alloc     [lib…]    bytes allocated per call -> $OUT/alloc_typescript.jsonl
#   ./run.sh outdated            direct dependencies with a newer release (npm outdated)
#
# Variables: OUT (../results/<date>), COUNT (3), BENCHTIME (1, seconds).
# Libraries (all by default): node adapters/index.mjs
set -euo pipefail
cd "$(dirname "$0")"
here=$(pwd)

OUT=${OUT:-../results/$(date +%F)}
# outdated writes no results: no results folder for it.
if [ "${1:-}" != outdated ]; then
	mkdir -p "$OUT"
	OUT=$(cd "$OUT" && pwd)
fi
export OUT COUNT=${COUNT:-3} BENCHTIME=${BENCHTIME:-1}
PARTS=$OUT/typescript-parts
RES_PARTS=$OUT/typescript-res-parts
# One-line progress display of a bench_typescript.jsonl line.
SHOW='let s="";process.stdin.on("data",d=>s+=d).on("end",()=>{const r=JSON.parse(s);const ns=r.ns_per_op.length?Math.min(...r.ns_per_op):null;console.log(`   ${r.bench.padEnd(20)} ${r.status.padEnd(11)} ${ns==null?"":(ns/1e3).toFixed(1)+" µs/op"}`)})'
# Same for a resources_typescript.jsonl line: median ns/op, median CPU ns/op, peak RSS.
SHOW_RES='let s="";process.stdin.on("data",d=>s+=d).on("end",()=>{const r=JSON.parse(s);const med=(a)=>[...a].sort((x,y)=>x-y)[a.length>>1];const ok=r.status==="ok"&&r.ns_per_op.length>0;console.log(`   ${r.bench.padEnd(20)} ${r.status.padEnd(11)} ${ok?med(r.ns_per_op).toFixed(0).padStart(12)+" ns/op "+med(r.cpu_ns_per_op).toFixed(0).padStart(12)+" cpu-ns/op "+(r.max_rss_bytes/1048576).toFixed(1).padStart(8)+" MiB":""}`)})'

setup() {
	# No install script runs (also pinned in .npmrc): none of the benchmarked
	# packages needs one. (Since 11.3.2, @fin.cx/einvoice no longer downloads
	# its unpinned Schematron files at postinstall but in an explicit
	# download-schematron script, which is not run either.)
	npm ci --ignore-scripts --no-audit --no-fund
	[ -d ../testdata/corpus/XML-Rechnung ] || echo "corpus missing: run ../go/run.sh setup" >&2
	[ -f ../testdata/host.pdf ] || echo "host.pdf missing: run ../go/run.sh setup" >&2
	echo "== node $(node --version), $(node -p "Object.keys(require('./package.json').dependencies).length") frozen packages"
}

need() {
	[ -d node_modules/@attestwire/en16931 ] || setup
}

libs() { if [ $# -gt 0 ]; then echo "$@"; else node adapters/index.mjs; fi; }

# merge <kind> [parts dir]: survey_typescript.jsonl / bench_typescript.jsonl /
# resources_typescript.jsonl are the per-library parts concatenated in
# campaign order, so that rerunning one library replaces its lines and keeps
# the others.
merge() {
	local kind=$1 parts=${2:-$PARTS} out=$OUT/${1}_typescript.jsonl
	: >"$out.tmp"
	for id in $(node adapters/index.mjs); do
		[ -f "$parts/${kind}_$id.jsonl" ] && cat "$parts/${kind}_$id.jsonl" >>"$out.tmp"
	done
	mv "$out.tmp" "$out"
	echo "== $out ($(wc -l <"$out" | tr -d ' ') lines)"
}

survey() {
	mkdir -p "$PARTS"
	for id in $(libs "$@"); do
		echo "== survey $id"
		node survey.mjs "$id" >"$PARTS/survey_$id.jsonl.tmp"
		mv "$PARTS/survey_$id.jsonl.tmp" "$PARTS/survey_$id.jsonl"
	done
	merge survey
}

cases() {
	mkdir -p "$PARTS"
	for id in $(libs "$@"); do
		echo "== cases $id"
		node cases.mjs "$id" >"$PARTS/cases_$id.jsonl.tmp"
		mv "$PARTS/cases_$id.jsonl.tmp" "$PARTS/cases_$id.jsonl"
	done
	merge cases
}

bench() {
	mkdir -p "$PARTS"
	local benches
	benches=$(node bench.mjs --list)
	for id in $(libs "$@"); do
		echo "== bench $id"
		: >"$PARTS/bench_$id.jsonl.tmp"
		for b in $benches; do
			# One process per benchmark: first_call_ns is a cold first call. A
			# process that dies without its line still leaves a "fail" line.
			line=$(node bench.mjs "$id" "$b") || true
			[ -n "$line" ] || line=$(node bench.mjs --failed "$id" "$b" "node process ended without a result")
			echo "$line" >>"$PARTS/bench_$id.jsonl.tmp"
			echo "$line" | node -e "$SHOW"
		done
		mv "$PARTS/bench_$id.jsonl.tmp" "$PARTS/bench_$id.jsonl"
	done
	merge bench
}

# resources: the same processes as bench, node started directly (no npm or
# npx in between), each reporting its CPU time per series and, at the end,
# its own peak RSS (bench.mjs --resources). COUNT and BENCHTIME as for bench
# (../run.sh resources sets 1 and 1).
resources() {
	mkdir -p "$RES_PARTS"
	local benches
	benches=$(node bench.mjs --list)
	for id in $(libs "$@"); do
		echo "== resources $id"
		: >"$RES_PARTS/resources_$id.jsonl.tmp"
		for b in $benches; do
			line=$(node bench.mjs --resources "$id" "$b") || true
			[ -n "$line" ] || line=$(node bench.mjs --failed "$id" "$b" "node process ended without a result")
			echo "$line" >>"$RES_PARTS/resources_$id.jsonl.tmp"
			echo "$line" | node -e "$SHOW_RES"
		done
		mv "$RES_PARTS/resources_$id.jsonl.tmp" "$RES_PARTS/resources_$id.jsonl"
	done
	merge resources "$RES_PARTS"
}

# Bytes allocated per call: one process per benchmark, with gc() exposed and
# a young generation of 64 MB, so that the counted series fits without the
# garbage collector running (see lib/harness.mjs).
ALLOC_FLAGS=(--expose-gc --min-semi-space-size=64 --max-semi-space-size=64)
SHOWALLOC='let s="";process.stdin.on("data",d=>s+=d).on("end",()=>{const r=JSON.parse(s);console.log(`   ${r.bench.padEnd(20)} ${r.status.padEnd(11)} ${r.bytes==null?"":r.bytes+" B/op (N="+r.calls+(r.gcs?", GC "+r.gcs:"")+")"}`)})'

alloc() {
	mkdir -p "$PARTS"
	local benches
	benches=$(node bench.mjs --list)
	for id in $(libs "$@"); do
		echo "== alloc $id"
		: >"$PARTS/alloc_$id.jsonl.tmp"
		for b in $benches; do
			line=$(node "${ALLOC_FLAGS[@]}" bench.mjs --alloc "$id" "$b") || true
			[ -n "$line" ] || line=$(node bench.mjs --failed "$id" "$b" "node process ended without a result")
			echo "$line" >>"$PARTS/alloc_$id.jsonl.tmp"
			echo "$line" | node -e "$SHOWALLOC"
		done
		mv "$PARTS/alloc_$id.jsonl.tmp" "$PARTS/alloc_$id.jsonl"
	done
	merge alloc
}

# outdated: the direct dependencies that have a newer release (npm outdated,
# which exits with 1 when it lists one; package.json and package-lock.json are
# not changed). node-zugferd stays on 0.1.1-beta.1, the version tagged latest
# on npm: its 1.0.0 is still in beta.
outdated() {
	npm outdated || true
}

cmd=${1:-}
shift || true
case "$cmd" in
setup) setup ;;
survey)
	need
	survey "$@"
	;;
cases)
	need
	cases "$@"
	;;
bench)
	need
	bench "$@"
	;;
resources)
	need
	resources "$@"
	;;
alloc)
	need
	alloc "$@"
	;;
outdated)
	need
	outdated
	;;
*)
	sed -n '2,14p' "$0"
	exit 2
	;;
esac
cd "$here"
