#!/usr/bin/env python3
"""M5 ledger runner (TODO-28e, plan §19): MG-H bytecode vs the M2 AOT backends.

Per workload, builds and times (min of N runs, per-rep wall normalized by REPS):
  - magnolia -b    MG-H bytecode engine (the M5 target)
  - magnolia --c   codegen-c AOT bundle, gcc -O2 (M2 backend #1)
  - magnolia --go  the EXISTING lib/codegen-go.oak v2 Go-file builder:
                   `magnolia build --entry W.oak --output W.go --go` then
                   `go build` the emitted module (M2 backend #2)

Differential oracle: every column must print the same checksum line, else the
row is marked MISMATCH. Gate: -b <= min(--c, --go) per workload.

Usage: python3 bench/todo04/run_m5.py [--runs 3] [--filter sieve] [--skip-go]
Env: MAGNOLIA_BIN, GO_CMD, GOROOT (defaults match the sandbox provisioning).
"""

import argparse
import os
import re
import shutil
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))


def _validated_exec_path(value, default):
    if not value:
        return default  # Missing optional tools are reported per backend.
    candidate_real = os.path.realpath(value)
    if not os.path.isabs(candidate_real):
        raise RuntimeError(f"executable path must be absolute: {candidate_real!r}")
    allowed_root = os.path.realpath("/tmp/ref")
    try:
        common = os.path.commonpath([allowed_root, candidate_real])
    except ValueError:
        common = ""
    if common != allowed_root:
        raise RuntimeError(
            f"executable path must be under {allowed_root!r}: {candidate_real!r}"
        )

    # Rebuild a trusted path anchored at allowed_root after containment check.
    rel = os.path.relpath(candidate_real, allowed_root)
    trusted_exec = os.path.realpath(os.path.join(allowed_root, rel))

    if not os.path.isfile(trusted_exec) or not os.access(trusted_exec, os.X_OK):
        raise RuntimeError(f"executable is missing or not executable: {candidate_real!r}")
    return trusted_exec


def _validated_exec_cmd(value, default):
    if not value:
        return default  # Preserve PATH/GOROOT lookup at execution time.
    candidate = value
    if os.path.isabs(candidate):
        canonical = os.path.realpath(candidate)
        if not os.path.isabs(canonical):
            raise RuntimeError(f"command path must be absolute: {canonical!r}")

        allowed_root = os.path.realpath("/tmp/ref")
        try:
            common = os.path.commonpath([allowed_root, canonical])
        except ValueError:
            common = ""
        if common != allowed_root:
            raise RuntimeError(
                f"command path must be under {allowed_root!r}: {canonical!r}"
            )

        rel = os.path.relpath(canonical, allowed_root)
        trusted_cmd = os.path.realpath(os.path.join(allowed_root, rel))

        if not os.path.isfile(trusted_cmd) or not os.access(trusted_cmd, os.X_OK):
            raise RuntimeError(f"command is missing or not executable: {candidate!r}")
        return trusted_cmd
    if os.path.sep in candidate or (os.path.altsep and os.path.altsep in candidate):
        raise RuntimeError(f"command name must not contain path separators: {candidate!r}")
    resolved = shutil.which(candidate)
    if not resolved:
        raise RuntimeError(f"command not found on PATH: {candidate!r}")
    return resolved


MAGNOLIA = _validated_exec_path(os.environ.get("MAGNOLIA_BIN"), "/tmp/ref/magnolia")
GO_CMD = _validated_exec_cmd(os.environ.get("GO_CMD"), "go")
GOROOT = os.environ.get("GOROOT", "")

WORKLOADS = ["fib", "fib35", "arith", "sieve", "records", "pipe",
             "computefuse", "particles_soa", "lru", "stride_jit"]

# Independent, checked-in oracles: backend agreement alone is insufficient.
EXPECTED = {
    "fib": "fib=503283", "fib35": "fib35=9227465",
    "arith": "arith=500000500042", "sieve": "sieve=9592",
    "records": "records=30005", "pipe": "pipe=133346667",
    "computefuse": "computefuse=50", "particles_soa": "particles=201088676",
    "lru": "lru=14968", "stride_jit": "stride=125035100",
}

BUILD_TMP = "/tmp/m5_ledger"


def run_command(args, cwd=None, env=None):
    # Executable and path options are data, never shell source.
    try:
        return subprocess.run(args, capture_output=True, text=True, cwd=cwd, env=env)
    except OSError as exc:
        raise RuntimeError(f'cannot execute {args[0]!r}: {exc}') from exc


def go_env():
    e = dict(os.environ)
    if GOROOT:
        e["GOROOT"] = GOROOT
        e["PATH"] = os.path.join(GOROOT, "bin") + os.pathsep + e.get("PATH", "")
    e.setdefault("GOPROXY", "direct")
    e.setdefault("GOSUMDB", "off")
    return e


def reps_of(w):
    f = os.path.join(HERE, "oak", w + ".oak")
    with open(f, encoding="utf-8") as source:
        m = re.search(r"REPS=(\d+)", source.read())
    return int(m.group(1)) if m else 1


def _checksum(out, kind, w):
    m = re.search(r"(\w+)=(-?\d+)", out)
    if not m:
        raise RuntimeError(f"{kind}/{w}: no checksum in {out!r}")
    actual = m.group(0)
    if actual != EXPECTED[w]:
        raise RuntimeError(f"{kind}/{w}: checksum {actual!r}, expected {EXPECTED[w]!r}")
    return actual


def run_kind(w, kind):
    """Run ONE backend variant once. Returns (checksum, seconds).

    Per-kind isolation: a build failure in one backend raises here and the
    caller's per-kind containment preserves the other backends' datapoints.
    """
    oak = os.path.join(HERE, "oak", w + ".oak")

    if kind == "magnolia-b":
        t0 = time.perf_counter()
        r = run_command([MAGNOLIA, "-b", oak])
        dt = (time.perf_counter() - t0) / reps_of(w)
        if r.returncode != 0:
            raise RuntimeError(f"{kind}/{w} rc={r.returncode}: {r.stderr[:300]}")
        return _checksum(r.stdout, kind, w), dt

    if kind == "magnolia-c":
        csrc = os.path.join(BUILD_TMP, w + ".c")
        cbin = os.path.join(BUILD_TMP, w + "_c")
        r = run_command([MAGNOLIA, 'build', '--entry', oak, '--output', csrc, '--c'])
        if r.returncode != 0:
            raise RuntimeError(f"--c/{w} transpile failed: {r.stderr[-300:]}")
        r = run_command(['gcc', '-O2', '-w', '-o', cbin, csrc, '-lm'])
        if r.returncode != 0:
            raise RuntimeError(f"--c/{w} gcc failed: {r.stderr[-300:]}")
        t0 = time.perf_counter()
        r = run_command([cbin])
        dt = (time.perf_counter() - t0) / reps_of(w)
        if r.returncode != 0:
            raise RuntimeError(f"{kind}/{w} rc={r.returncode}: {r.stderr[:300]}")
        return _checksum(r.stdout, kind, w), dt

    if kind == "magnolia-go":
        gsrc = os.path.join(BUILD_TMP, w + ".go")
        gbin = os.path.join(BUILD_TMP, w + "_go")
        r = run_command([MAGNOLIA, 'build', '--entry', oak, '--output', gsrc, '--go'])
        if r.returncode != 0:
            raise RuntimeError(f"--go/{w} transpile failed: {r.stderr[-300:]}")
        gdir = os.path.dirname(gsrc)
        gname = os.path.basename(gsrc)
        r = run_command([GO_CMD, 'build', '-o', gbin, gname], cwd=gdir, env=go_env())
        if r.returncode != 0:
            raise RuntimeError(f"--go/{w} go build failed: {r.stderr[-300:]}")
        t0 = time.perf_counter()
        r = run_command([gbin])
        dt = (time.perf_counter() - t0) / reps_of(w)
        if r.returncode != 0:
            raise RuntimeError(f"{kind}/{w} rc={r.returncode}: {r.stderr[:300]}")
        return _checksum(r.stdout, kind, w), dt

    raise RuntimeError(f"unknown kind {kind}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--runs", type=int, default=3)
    ap.add_argument("--filter", default="")
    ap.add_argument("--skip-go", action="store_true",
                    help="drop the --go column (go toolchain unavailable)")
    ap.add_argument("--output", default=None, help="CSV path (required for filtered runs)")
    args = ap.parse_args()
    if args.runs < 1:
        ap.error("--runs must be positive")
    if args.filter and not args.output:
        ap.error("filtered runs require --output, to preserve the complete ledger")

    os.makedirs(BUILD_TMP, exist_ok=True)
    workloads = [w for w in WORKLOADS if args.filter in w]
    kinds = ["magnolia-b", "magnolia-c"]
    if not args.skip_go:
        # Default requests all backends. An absent compiler must be a failed
        # backend, not silently removed from the oracle requirements.
        kinds.append("magnolia-go")

    rows = []
    for w in workloads:
        entry = {"workload": w}
        checksums = set()
        # per-kind containment: one backend's build failure (e.g. a
        # codegen emission bug) must not kill the whole ledger row
        for kind in kinds:
            best, csum = None, None
            try:
                for _ in range(args.runs):
                    csum, dt = run_kind(w, kind)
                    # Check EVERY repetition, not just the last one's output.
                    if csum != EXPECTED[w]:
                        raise RuntimeError(f"checksum {csum!r}, expected {EXPECTED[w]!r}")
                    if best is None or dt < best:
                        best = dt
                entry[kind] = best
                checksums.add(csum)
            except RuntimeError as e:
                print(f"{w}/{kind}: FAILED ({e})")
                entry[kind + "-err"] = str(e)
        for kind in ("magnolia-b", "magnolia-c", "magnolia-go"):
            entry.setdefault(kind, None)
        entry["oracle_ok"] = checksums == {EXPECTED[w]} and all(entry.get(k) is not None for k in kinds)
        entry["checksum"] = sorted(checksums)[0] if checksums else "?"
        rows.append(entry)

    print()
    cols = [k for k in ("magnolia-b", "magnolia-c", "magnolia-go")
            if any(e.get(k) is not None for e in rows)]
    hdr = f"{'workload':<14} {'checksum':<24} " + " ".join(f"{k:>14}" for k in cols) + "  oracle  M5 gate"
    print(hdr)
    print("-" * len(hdr))
    csv_lines = ["workload,checksum," + ",".join(cols) + ",oracle_ok"]
    for e in rows:
        cells = []
        for k in cols:
            v = e.get(k)
            cells.append(f"{v*1e6:>13.0f}us" if v is not None else f"{'FAIL':>14}")
        target = e.get("magnolia-b")
        beat = None
        if target is not None and e["oracle_ok"] and all(e.get(k) is not None for k in ("magnolia-c", "magnolia-go")):
            others = [e[k] for k in ("magnolia-c", "magnolia-go") if e.get(k) is not None]
            beat = all(target <= o for o in others) if others else None
        gate = "?" if beat is None else ("PASS" if beat else "gap")
        oks = "OK" if e["oracle_ok"] else "MISMATCH"
        print(f"{e['workload']:<14} {e['checksum']:<24} " + " ".join(cells) +
              f"  {oks:>6}  {gate}")
        csv_lines.append(e["workload"] + "," + e["checksum"] + "," +
                         ",".join(f"{e[k]:.4f}" if e.get(k) is not None else "" for k in cols) +
                         "," + str(e["oracle_ok"]))

    out = args.output or os.path.join(HERE, "results_m5.csv")
    with open(out, "w") as f:
        f.write("\n".join(csv_lines) + "\n")
    print(f"\nresults written to {out}")
    return 0 if rows and all(e["oracle_ok"] for e in rows) else 1


if __name__ == "__main__":
    sys.exit(main())
