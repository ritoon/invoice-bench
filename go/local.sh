# Sourced by run.sh and ../run.sh.
#
# Each module of libs/ measures the version of its library that its go.mod
# requires. GO_LOCAL measures local clones instead (a branch before it is
# merged, a fix to try), for any library: a space-separated list of
# module=dir pairs. local_goflags then writes local.mod in each module of
# libs/ that requires one of these modules, a copy of its go.mod with replace
# directives to the clones, and prints GOFLAGS that make the go command read
# it.
#
#   GO_LOCAL="github.com/speedata/einvoice=$HOME/src/einvoice" ./run.sh bench speedata-einvoice
#   GOFLAGS=$(local_goflags path/to/libs/<module>) go test …

for pair in ${GO_LOCAL:-}; do
	mod=${pair%%=*} dir=${pair#*=}
	if [ "$mod" = "$pair" ] || ! grep -qs "^module $mod\$" "$dir/go.mod"; then
		echo "GO_LOCAL: $pair is not module=dir, with dir a clone of the module" >&2
		exit 2
	fi
done

# local_goflags prints the GOFLAGS of the module of libs/ in $1: the exported
# ones, plus -modfile=local.mod when GO_LOCAL replaces one of its
# requirements.
local_goflags() {
	local dir flags=${GOFLAGS:-} pair mod src replaced=
	dir=$(cd "$1" && pwd)
	for pair in ${GO_LOCAL:-}; do
		mod=${pair%%=*}
		src=$(cd "${pair#*=}" && pwd)
		grep -qsE "^[[:space:]]*(require[[:space:]]+)?$mod[[:space:]]" "$dir/go.mod" || continue
		if [ -z "$replaced" ]; then
			cp "$dir/go.mod" "$dir/local.mod"
			cp "$dir/go.sum" "$dir/local.sum" 2>/dev/null || : >"$dir/local.sum"
			replaced=1
		fi
		go mod edit -replace "$mod=$src" "$dir/local.mod"
	done
	[ -n "$replaced" ] && flags="${flags:+$flags }-modfile=$dir/local.mod"
	echo "$flags"
}

# lib_versions prints the libraries that the module of libs/ in $1 measures:
# its direct requirements but the shared harness, with their version and the
# local clone that replaces them, if any. Each bench_<module>.txt starts with
# these lines.
lib_versions() {
	local flags
	flags=$(local_goflags "$1")
	(cd "$1" && GOFLAGS=$flags go list -m -f '{{if and (not .Main) (not .Indirect)}}{{.Path}} {{.Version}}{{with .Replace}} => {{.Path}}{{with .Version}} {{.}}{{end}}{{end}}{{end}}' all |
		grep -v '^github.com/ritoon/invoice-bench/' || true)
}
