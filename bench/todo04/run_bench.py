#!/usr/bin/env python3
"""TODO-04 cross-language benchmark runner (plan §6.3, §11.1).

Compares, per workload:
  - magnolia -n   (baseline tree-walker engine)
  - magnolia -b   (Magnolia-Hyper bytecode engine)
  - goose         (aardappel/goose compiled to native C via gcc)
  - c++           (g++ -O3 -march=native)

M5 (TODO-28e, plan §19) adds the Magnolia-vs-Magnolia AOT columns:
  - magnolia --c  (codegen-c AOT bundle, gcc-compiled — run_m5.sh)
  - magnolia --go (the EXISTING lib/codegen-go.oak v2 Go-file builder:
                   build --go, then go build the emitted module)
Both reuse the same differential-oracle protocol. Use run_m5.py for the
M5 ledger (-b vs --c vs --go only; the full 4-language matrix stays
here).

Protocol: build once, run each variant N times, keep the MINIMUM wall time
and verify every repetition against a checked-in checksum. Results are
written as CSV to bench/todo04/results.csv and printed as a table. A minimum
is not a measure of variability; use a controlled paired experiment for claims.

Usage: python3 bench/todo04/run_bench.py [--runs 3] [--filter sieve --output results.csv]
"""

import argparse
import os
import re
import subprocess
import sys
import tempfile
import time

from run_m5 import EXPECTED

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))


def _env_executable(var_name, default_path, expected_basename):
    value = os.environ.get(var_name)
    if not value:
        return default_path
    resolved = os.path.realpath(value)
    if not os.path.isabs(resolved):
        raise SystemExit(f"{var_name} must be an absolute path, got: {value!r}")

    trusted_roots = [
        os.path.realpath("/tmp/ref"),
        os.path.realpath(REPO),
    ]
    if not any(os.path.commonpath([resolved, root]) == root for root in trusted_roots):
        raise SystemExit(
            f"{var_name} must be under one of {trusted_roots!r}, got: {resolved!r}"
        )

    trusted_root = os.path.realpath("/tmp/ref")
    if os.path.commonpath([trusted_root, resolved]) != trusted_root:
        raise SystemExit(
            f"{var_name} must be under trusted root {trusted_root!r}, got: {resolved!r}"
        )
    if os.path.basename(resolved) != expected_basename:
        raise SystemExit(
            f"{var_name} must point to '{expected_basename}', got: {resolved!r}"
        )
    if not os.path.isfile(resolved):
        raise SystemExit(f"{var_name} does not exist: {resolved!r}")
    if not os.access(resolved, os.X_OK):
        raise SystemExit(f"{var_name} is not executable: {resolved!r}")
    return resolved


MAGNOLIA = _env_executable("MAGNOLIA_BIN", "/tmp/ref/magnolia", "magnolia")
GOOSE = _env_executable("GOOSE_BIN", "/tmp/ref/goose/build/goose", "goose")
# M5 ledger knobs (--go column): the Go toolchain used to compile emitted
# modules. Defaults match the sandbox provisioning recipe.
GO_CMD = os.environ.get("GO_CMD", "go")
GOROOT = os.environ.get("GOROOT", "")

WORKLOADS = ["fib", "arith", "sieve", "lru", "records", "pipe", "computefuse", "particles_soa", "stride_jit"]


def run_command(args, **kw):
    # Paths and executable names may contain spaces or shell metacharacters.
    try:
        return subprocess.run(args, capture_output=True, text=True, **kw)
    except OSError as exc:
        raise SystemExit(f'cannot execute {args[0]!r}: {exc}') from exc


def build_all():
    # Magnolia binary (both engines are the same binary: -n / -b)
    if not os.path.exists(MAGNOLIA):
        env = dict(os.environ)
        env.setdefault("GOROOT", "/tmp/ref/go_bin/go")
        env.setdefault("GOPROXY", "direct")
        env.setdefault("GOSUMDB", "off")
        env["PATH"] = "/tmp/ref/go_bin/go/bin" + os.pathsep + env["PATH"]
        r = run_command(['go', 'build', '-o', MAGNOLIA, '.'], cwd=REPO, env=env)
        if r.returncode != 0:
            sys.exit(f"magnolia build failed:\n{r.stderr}")

    # Goose: compile each program to a native binary (skipped gracefully when
    # the goose compiler is unavailable — column reported as '-')
    goose_ok = os.path.exists(GOOSE)
    if not goose_ok:
        print(f"goose compiler not found at {GOOSE}: skipping goose column")
    for w in (WORKLOADS if goose_ok else []):
        src = os.path.join(HERE, "goose", f"{w}.goose")
        dst = os.path.join(HERE, "goose", w)
        if not os.path.exists(dst):
            r = run_command([GOOSE, 'build', src])
            if r.returncode != 0:
                sys.exit(f"goose build {w} failed:\n{r.stdout}\n{r.stderr}")
            # goose writes the binary next to the source as `<name>` (no ext)
            built = os.path.join(HERE, "goose", w)
            if not os.path.exists(built):
                # some versions drop it beside the compiler cwd; move it
                cand = os.path.join("/tmp/ref", w)
                if os.path.exists(cand):
                    os.rename(cand, built)
                else:
                    sys.exit(f"goose build {w}: binary not found")

    # C++: g++ -O3 -march=native
    for w in WORKLOADS:
        src = os.path.join(HERE, "cpp", f"{w}.cpp")
        dst = os.path.join(HERE, "cpp", w)
        if not os.path.exists(dst):
            r = run_command(['g++', '-O3', '-march=native', '-std=c++20', '-o', dst, src])
            if r.returncode != 0:
                sys.exit(f"g++ build {w} failed:\n{r.stderr}")


def reps_of(kind, w):
    if kind in ("magnolia-n", "magnolia-b"):
        f = os.path.join(HERE, "oak", f"{w}.oak")
    elif kind == "goose":
        f = os.path.join(HERE, "goose", f"{w}.goose")
    else:
        f = os.path.join(HERE, "cpp", f"{w}.cpp")
    with open(f, encoding="utf-8") as source:
        m = re.search(r"REPS=(\d+)", source.read())
    return int(m.group(1)) if m else 1


def run_variant(kind, w):
    """Run one variant once; return (checksum_line, per-rep seconds)."""
    if kind in ("magnolia-n", "magnolia-b"):
        flag = "-n" if kind == "magnolia-n" else "-b"
        cmd = [MAGNOLIA, flag, os.path.join(HERE, "oak", f"{w}.oak")]
    elif kind == "goose":
        cmd = [os.path.join(HERE, "goose", w)]
    else:
        cmd = [os.path.join(HERE, "cpp", w)]
    t0 = time.perf_counter()
    r = subprocess.run(cmd, capture_output=True, text=True)
    dt = (time.perf_counter() - t0) / reps_of(kind, w)
    if r.returncode != 0:
        raise RuntimeError(f"{kind}/{w} rc={r.returncode}: {r.stderr[:400]}")
    m = re.search(r"(\w+)=(\-?\d+)", r.stdout)
    if not m:
        raise RuntimeError(f"{kind}/{w}: no checksum in output {r.stdout!r}")
    return m.group(1) + "=" + m.group(2), dt


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--runs", type=int, default=3)
    ap.add_argument("--filter", default="")
    ap.add_argument("--output", help="CSV path (required for filtered runs)")
    args = ap.parse_args()
    if args.runs < 1:
        ap.error("--runs must be positive")
    if args.filter and not args.output:
        ap.error("filtered runs require --output, to preserve the complete ledger")
    workloads = [w for w in WORKLOADS if args.filter in w]
    if not workloads:
        ap.error("no workloads matched --filter")
    if any(w not in EXPECTED for w in workloads):
        ap.error("missing independent checksum oracle")
    build_all()
    kinds = ["magnolia-n", "magnolia-b", "goose", "cpp"]
    if not os.path.exists(GOOSE):
        kinds.remove("goose")

    rows = []
    for w in workloads:
        entry = {"workload": w}
        checksums = set()
        for kind in kinds:
            best, csum = None, None
            for _ in range(args.runs):
                csum, dt = run_variant(kind, w)
                checksums.add(csum)
                if best is None or dt < best:
                    best = dt
            entry[kind] = best
        for kind in ("goose",):
            if kind not in kinds:
                entry[kind] = None
        entry["oracle_ok"] = checksums == {EXPECTED[w]}
        entry["checksum"] = EXPECTED[w]
        entry["observed"] = sorted(checksums)
        rows.append(entry)

    # report
    print()
    hdr = f"{'workload':<10} {'checksum':<16} {'magnolia -n':>12} {'magnolia -b':>12} {'goose':>12} {'c++ -O3':>12}  oracle"
    print(hdr)
    print("-" * len(hdr))
    print("(values are per-rep wall time; each engine's REPS is normalized out)")
    csv_lines = ["workload,checksum,magnolia_n,magnolia_b,goose,cpp,oracle_ok"]
    for e in rows:
        goose_s = f"{e['goose']*1e6:>11.0f}us" if e['goose'] is not None else f"{'skip':>12}"
        goose_v = f"{e['goose']:.4f}" if e['goose'] is not None else "-"
        print(f"{e['workload']:<10} {e['checksum']:<16} "
              f"{e['magnolia-n']*1e6:>11.0f}us {e['magnolia-b']*1e6:>11.0f}us "
              f"{goose_s} {e['cpp']*1e6:>11.0f}us  "
              f"{'OK' if e['oracle_ok'] else 'MISMATCH'}")
        csv_lines.append(f"{e['workload']},{e['checksum']},{e['magnolia-n']:.4f},"
                         f"{e['magnolia-b']:.4f},{goose_v},{e['cpp']:.4f},{e['oracle_ok']}")
        if not e['oracle_ok']:
            print(f"  expected {e['checksum']!r}; observed {e['observed']!r}")

    out = args.output or os.path.join(HERE, "results.csv")
    with open(out, "w") as f:
        f.write("\n".join(csv_lines) + "\n")
    print(f"\nresults written to {out}")
    return 0 if all(e["oracle_ok"] for e in rows) else 1


if __name__ == "__main__":
    sys.exit(main())
