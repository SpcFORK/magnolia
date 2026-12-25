#!/usr/bin/env bash
# gen-spec.sh -- regenerate docs/spec/: one API doc (<lib>.md, `build --doc`)
# and one module dependency graph (<lib>.mmd, `build --graph`) per lib/*.oak.
#
#   tools/gen-spec.sh [-m MAGNOLIA] [lib ...]
#
# Output paths are made repo-relative (no machine-specific absolute paths),
# so a regeneration on another checkout produces the same files.
# A lib whose generation fails keeps its previous file and is reported.
set -u
here=$(cd "$(dirname "$0")/.." && pwd)
mg="${MAGNOLIA:-$here/magnolia}"
libs=()
while [ $# -gt 0 ]; do
	case "$1" in
		-m) mg="$2"; shift 2 ;;
		*) libs+=("$1"); shift ;;
	esac
done
[ ${#libs[@]} -eq 0 ] && for f in "$here"/lib/*.oak; do libs+=("$(basename "$f" .oak)"); done

out="$here/docs/spec"
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# absolute repo root as it appears in module headers and graph node ids
abs="$here/"
absId=$(printf '%s' "$abs" | sed 's/[^A-Za-z0-9]/_/g')

# stable_graph sorts each contiguous run of node lines and of edge lines:
# the graph renderer walks a hash map, so raw order changes run to run and
# every regeneration would otherwise churn the diff
stable_graph() {
	awk '
		function flush() { if (n > 0) { cmd = "LC_ALL=C sort"; for (i = 1; i <= n; i++) print buf[i] | cmd; close(cmd); n = 0 } kind = "" }
		{
			k = ""
			if ($0 ~ /^        [A-Za-z0-9_]+[[(]/) k = "node"
			else if ($0 ~ /^    [A-Za-z0-9_]+ -->/) k = "edge"
			if (k != kind) flush()
			if (k == "") { print; next }
			kind = k; buf[++n] = $0
		}
		END { flush() }
	'
}
cd "$here" || exit 1
ok=0; failed=()
for lib in "${libs[@]}"; do
	good=1
	for kind in doc graph; do
		ext=md; [ "$kind" = graph ] && ext=mmd
		dst="$out/$lib.$ext"
		if "$mg" --no-hints build --entry "lib/$lib.oak" --output "$tmp/$lib.$ext" --"$kind" > "$tmp/log" 2>&1 \
			&& [ -s "$tmp/$lib.$ext" ] && ! grep -q "Runtime Error" "$tmp/log"; then
			sed -e "s|$abs||g" -e "s|$absId||g" "$tmp/$lib.$ext" > "$tmp/clean"
			if [ "$ext" = mmd ]; then stable_graph < "$tmp/clean" > "$dst"; else cp "$tmp/clean" "$dst"; fi
		else
			good=0
		fi
	done
	if [ $good -eq 1 ]; then ok=$((ok + 1)); else failed+=("$lib"); fi
done
echo "gen-spec: $ok libs regenerated, ${#failed[@]} failed"
[ ${#failed[@]} -gt 0 ] && printf '  failed: %s\n' "${failed[@]}"
[ ${#failed[@]} -eq 0 ]
