#!/bin/bash
# rebuild-toolchain.sh — reproducible Go bootstrap chain for restricted egress.
# golang/go publishes no modern release assets on GitHub, so we build from
# codeload.github.com source tags (allowed host), bootstrapping:
#   go1.4 (C-built, -Werror and PIE patched out) -> go1.19.13 -> go1.22.12
#   -> go1.26.0 -> $GO_INSTALL
# /tmp is not reliably persisted in this sandbox, so every stage re-creates
# whatever it needs; the FINAL artifact worth persisting is the magnolia
# binary copied into the workspace root (fits the workspace snapshot cap).
# Usage: rebuild-toolchain.sh <stage>   stage in {1.4, 1.19, 1.22, 1.26, magnolia}
set -u
REFSRC=/tmp/refsrc
GO_INSTALL=/tmp/ref/go_pkg/go
DL() { # DL <tag> <out>
	[ -f "$REFSRC/$2.tar.gz" ] && { echo "have $2.tar.gz"; return 0; }
	mkdir -p "$REFSRC"
	curl -sSL -o "$REFSRC/$2.tar.gz" "https://codeload.github.com/golang/go/tar.gz/refs/tags/$1" \
		&& echo "fetched $2: $(stat -c %s "$REFSRC/$2.tar.gz") bytes"
}
UN() { # UN <out>
	[ -x "$REFSRC/$1/bin/go" ] && { echo "have $REFSRC/$1"; return 0; }
	rm -rf "$REFSRC/$1"; mkdir -p "$REFSRC/$1"
	tar xzf "$REFSRC/$1.tar.gz" -C "$REFSRC/$1" --strip-components=1
}

case "${1:-}" in
1.4)
	DL go1.4 go1.4 && UN go1.4
	# modern gcc: -Werror fatal on 2014 C; -r conflicts with default PIE in cgo
	grep -rl '\-Werror' "$REFSRC/go1.4/src" "$REFSRC/go1.4/include" 2>/dev/null | \
		while read -r f; do sed -i 's/-Werror/-Wno-error/g' "$f"; done
	cd "$REFSRC/go1.4/src" && CGO_ENABLED=0 GOROOT_FINAL=$REFSRC/go1.4 ./make.bash > /tmp/goboot14.log 2>&1
	rc=$?; tail -2 /tmp/goboot14.log; "$REFSRC/go1.4/bin/go" version; exit $rc
	;;
1.19)
	DL go1.19.13 go1.19 && UN go1.19
	cd "$REFSRC/go1.19/src" && GOROOT_BOOTSTRAP=$REFSRC/go1.4 ./make.bash > /tmp/goboot119.log 2>&1
	rc=$?; tail -2 /tmp/goboot119.log; "$REFSRC/go1.19/bin/go" version; exit $rc
	;;
1.20)
	DL go1.20.6 go1.20 && UN go1.20
	cd "$REFSRC/go1.20/src" && GOROOT_BOOTSTRAP=$REFSRC/go1.19 ./make.bash > /tmp/goboot120.log 2>&1
	rc=$?; tail -2 /tmp/goboot120.log; "$REFSRC/go1.20/bin/go" version; exit $rc
	;;
1.22)
	DL go1.22.12 go1.22 && UN go1.22
	cd "$REFSRC/go1.22/src" && GOROOT_BOOTSTRAP=$REFSRC/go1.20 ./make.bash > /tmp/goboot122.log 2>&1
	rc=$?; tail -2 /tmp/goboot122.log; "$REFSRC/go1.22/bin/go" version; exit $rc
	;;
1.24)
	DL go1.24.6 go1.24 && UN go1.24
	cd "$REFSRC/go1.24/src" && GOROOT_BOOTSTRAP=$REFSRC/go1.22 ./make.bash > /tmp/goboot124.log 2>&1
	rc=$?; tail -2 /tmp/goboot124.log; "$REFSRC/go1.24/bin/go" version; exit $rc
	;;
1.26)
	if [ -x "$GO_INSTALL/bin/go" ]; then "$GO_INSTALL/bin/go" version; exit 0; fi
	DL go1.26.0 go1.26 && UN go1.26
	mkdir -p "$(dirname "$GO_INSTALL")"
	cd "$REFSRC/go1.26/src" && GOROOT_BOOTSTRAP=$REFSRC/go1.24 GOROOT_FINAL=$GO_INSTALL ./make.bash > /tmp/goboot126.log 2>&1
	rc=$?
	# make.bash builds in-place; GOROOT_FINAL only stamps recorded paths.
	# Relocate the built tree to the canonical install location.
	if [ $rc -eq 0 ]; then
		rm -rf "$GO_INSTALL"
		mv "$REFSRC/go1.26" "$GO_INSTALL"
	fi
	tail -2 /tmp/goboot126.log; "$GO_INSTALL/bin/go" version; exit $rc
	;;
magnolia)
	cd /home/user/magnolia || exit 1
	export PATH=$GO_INSTALL/bin:$PATH
	export GOROOT=$GO_INSTALL GOPROXY=direct GOSUMDB=off CGO_ENABLED=1
	go build -o /home/user/magnolia/magnolia . && echo MAGNOLIA-BUILT && ls -la /home/user/magnolia/magnolia
	;;
*)
	echo "stage must be one of: 1.4 1.19 1.22 1.26 magnolia"; exit 2
	;;
esac
