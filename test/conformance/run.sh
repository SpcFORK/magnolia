#!/usr/bin/env bash
# conformance.sh -- run test/conformance/*.oak on every backend and diff
# each output against the native engine's recorded .expected file.
#
#   test/conformance/run.sh [-m MAGNOLIA] [-b backends] [case ...]
#
# Backends: native, bytecode, js (node), go (go toolchain), c (gcc).
# A backend whose toolchain is missing is reported as SKIP, not FAIL.
# Known divergences are listed in test/conformance/KNOWN ("case backend
# reason") and must match case.backend.expected exactly. Matching divergences
# print as KNOWN; any other output or a nonzero exit fails.
# Regenerate expectations with: test/conformance/run.sh --record
set -u
# Diagnostics remain visible even while each program output is captured.
exec 3>&2
here=$(cd "$(dirname "$0")/../.." && pwd)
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
for b in $backends; do
	case $b in
		native|bytecode|js|go|c) ;;
		*) echo "unknown backend: $b" >&2; exit 2 ;;
	esac
done
known() { grep -qE "^$1[[:space:]]+$2([[:space:]]|$)" "$dir/KNOWN" 2>/dev/null; }
for c in "${cases[@]}"; do
	if [[ ! "$c" =~ ^[a-zA-Z0-9_-]+$ ]] || [ ! -f "$dir/$c.oak" ]; then
		echo "unknown conformance case: $c" >&2; exit 2
	fi
	if [ $record -eq 0 ]; then
		if [ ! -f "$dir/$c.expected" ]; then
			echo "missing expectation for $c" >&2; exit 2
		fi
		for b in $backends; do
			if known "$c" "$b" && [ ! -f "$dir/$c.$b.expected" ]; then
				echo "missing known-divergence expectation for $c $b" >&2; exit 2
			fi
		done
	fi
done

work=$(mktemp -d) || exit 1
trap 'rm -rf "$work"' EXIT
# The interpreter emits automatic hints on stderr before executing a case.
# Show those diagnostics without treating them as program output. Any other
# stderr is an error, rather than silently weakening an exact-output oracle.
run_interpreter() {
	local log=$1 status
	shift
	if "$@" 2> "$log"; then status=0; else status=$?; fi
	cat "$log" >&3
	awk '
		/^\[hints\]/ { hint = 1; next }
		hint && /^    => / { hint = 0; next }
		{ hint = 0; print }
	' "$log" > "$log.unexpected"
	if [ -s "$log.unexpected" ]; then
		echo 'unexpected interpreter stderr:'
		cat "$log.unexpected"
		[ "$status" -ne 0 ] || status=1
	fi
	return "$status"
}
if [ $record -eq 1 ]; then
	# Do not replace any checked-in oracle unless every selected run succeeds.
	for c in "${cases[@]}"; do
		if ! run_interpreter "$work/$c.record.stderr" "$mg" "$dir/$c.oak" > "$work/$c.expected" 2>&1; then
			echo "record failed: $c" >&2
			cat "$work/$c.expected" >&2
			exit 1
		fi
	done
	for c in "${cases[@]}"; do
		cp "$work/$c.expected" "$dir/$c.expected" || exit 1
		echo "recorded $c"
	done
	exit 0
fi
have() { command -v "$1" >/dev/null 2>&1; }
# Quiet successful setup/build output without hiding useful failure diagnostics.
run_build() {
	local log=$1 status
	shift
	if "$@" > "$log" 2>&1; then
		return 0
	else
		status=$?
		cat "$log" >&2
		return "$status"
	fi
}

run() { # backend case -> program output; interpreter hints remain visible on stderr
	local b=$1 c=$2 src="$dir/$2.oak"
	case $b in
		native) run_interpreter "$work/$c.native.stderr" "$mg" "$src" ;;
		bytecode) run_interpreter "$work/$c.bytecode.stderr" "$mg" -b "$src" ;;
		js) run_build "$work/$c.js.build" "$mg" build --entry "$src" --output "$work/$c.js" --web && node "$work/$c.js" 2>&1 ;;
		go) mkdir -p "$work/go-$c" && run_build "$work/$c.go.build" "$mg" build --entry "$src" --output "$work/go-$c/main.go" --go &&
			(cd "$work/go-$c" && { [ -f go.mod ] || run_build "$work/$c.go.mod-init" go mod init conf; } && go run . 2>&1) ;;
		c) run_build "$work/$c.c.build" "$mg" build --entry "$src" --output "$work/$c.c" --c &&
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
		out="$work/$c.$b.out"
		if run "$b" "$c" > "$out" 2>&1; then status=0; else status=$?; fi
		if [ "$status" -ne 0 ]; then
			# Even matching output or a KNOWN mismatch cannot excuse a failed
			# builder, compiler, or runtime process.
			fail=$((fail + 1)); printf 'FAIL  %-8s %s (exit %s)\n' "$b" "$c" "$status"
			head -10 "$out" | sed 's/^/      /'
		elif cmp -s "$dir/$c.expected" "$out"; then
			pass=$((pass + 1)); printf 'ok    %-8s %s\n' "$b" "$c"
		elif known "$c" "$b" && cmp -s "$dir/$c.$b.expected" "$out"; then
			kn=$((kn + 1)); printf 'KNOWN %-8s %s\n' "$b" "$c"
		else
			fail=$((fail + 1)); printf 'FAIL  %-8s %s\n' "$b" "$c"
			if known "$c" "$b"; then expected="$dir/$c.$b.expected"; else expected="$dir/$c.expected"; fi
			diff -u "$expected" "$out" | head -12 | sed 's/^/      /'
		fi
	done
done
echo "conformance: $pass passed, $fail failed, $kn known, $skip skipped"
[ $fail -eq 0 ]
