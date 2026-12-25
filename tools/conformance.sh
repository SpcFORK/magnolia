#!/usr/bin/env bash
# conformance.sh -- run test/conformance/*.oak on every backend and diff
# each output against the native engine's recorded .expected file.
#
#   tools/conformance.sh [-m MAGNOLIA] [-b backends] [case ...]
#
# Backends: native, bytecode, js (node), go (go toolchain), c (gcc).
# A backend whose toolchain is missing is reported as SKIP, not FAIL.
# Known, documented divergences live in test/conformance/KNOWN
# ("case backend reason"); they print as KNOWN and do not fail the run.
# Regenerate expectations with: tools/conformance.sh --record
set -u
here=$(cd "$(dirname "$0")/.." && pwd)
dir="$here/test/conformance"
mg="${MAGNOLIA:-$here/magnolia}"
backends="native bytecode js go c"
record=0
cases=()
while [ $# -gt 0 ]; do
	case "$1" in
		-m) mg="$2"; shift 2 ;;
		-b) backends="$2"; shift 2 ;;
		--record) record=1; shift ;;
		*) cases+=("$1"); shift ;;
	esac
done
[ ${#cases[@]} -eq 0 ] && for f in "$dir"/*.oak; do cases+=("$(basename "$f" .oak)"); done

if [ $record -eq 1 ]; then
	for c in "${cases[@]}"; do "$mg" --no-hints "$dir/$c.oak" > "$dir/$c.expected" 2>&1; echo "recorded $c"; done
	exit 0
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
have() { command -v "$1" >/dev/null 2>&1; }
known() { grep -qE "^$1[[:space:]]+$2([[:space:]]|$)" "$dir/KNOWN" 2>/dev/null; }

run() { # backend case -> stdout of the program
	local b=$1 c=$2 src="$dir/$2.oak"
	case $b in
		native) "$mg" --no-hints "$src" 2>&1 ;;
		bytecode) "$mg" --no-hints -b "$src" 2>&1 ;;
		js) "$mg" --no-hints build --entry "$src" --output "$work/$c.js" --web >/dev/null 2>&1 && node "$work/$c.js" 2>&1 ;;
		go) mkdir -p "$work/go-$c" && "$mg" --no-hints build --entry "$src" --output "$work/go-$c/main.go" --go >/dev/null 2>&1 &&
			(cd "$work/go-$c" && { [ -f go.mod ] || go mod init conf >/dev/null 2>&1; } && go run . 2>&1) ;;
		c) "$mg" --no-hints build --entry "$src" --output "$work/$c.c" --c >/dev/null 2>&1 &&
			gcc -w -O1 -o "$work/$c.bin" "$work/$c.c" -lm 2>&1 && "$work/$c.bin" 2>&1 ;;
	esac
}

pass=0 fail=0 skip=0 kn=0
for b in $backends; do
	case $b in
		js) have node || { echo "SKIP $b (node not found)"; skip=$((skip + ${#cases[@]})); continue; } ;;
		go) have go || { echo "SKIP $b (go not found)"; skip=$((skip + ${#cases[@]})); continue; } ;;
		c) have gcc || { echo "SKIP $b (gcc not found)"; skip=$((skip + ${#cases[@]})); continue; } ;;
	esac
	for c in "${cases[@]}"; do
		got=$(run "$b" "$c")
		if [ "$got" = "$(cat "$dir/$c.expected")" ]; then
			pass=$((pass + 1)); printf 'ok    %-8s %s\n' "$b" "$c"
		elif known "$c" "$b"; then
			kn=$((kn + 1)); printf 'KNOWN %-8s %s\n' "$b" "$c"
		else
			fail=$((fail + 1)); printf 'FAIL  %-8s %s\n' "$b" "$c"
			diff <(cat "$dir/$c.expected") <(echo "$got") | head -10 | sed 's/^/      /'
		fi
	done
done
echo "conformance: $pass passed, $fail failed, $kn known, $skip skipped"
[ $fail -eq 0 ]
