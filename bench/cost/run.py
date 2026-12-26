#!/usr/bin/env python3
"""Runtime/entity cost laboratory. See README.md for measurement boundaries.

Builds fresh test/AOT binaries before measurements, verifies independent
oracles, records repeated Go benchmark samples, inventory, provenance, and
optional pprof profiles. No Python timing or process-startup subtraction.
"""
import argparse
from datetime import datetime, timezone
import hashlib
import json
import math
import os
from pathlib import Path
import platform
import re
import statistics
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[2]
SCHEMA = 1
CONTRACT = "entity-cost-v1-n128-batch-including-control"


def run(command, log, *, env=None, timeout=600):
    result = subprocess.run([str(x) for x in command], cwd=ROOT, env=env,
                            stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                            text=True, timeout=timeout)
    log.write_text(result.stdout)
    if result.returncode:
        raise RuntimeError(f"command failed ({result.returncode}), see {log}: {command}")
    return result.stdout


def parse_benchmarks(text):
    """Parse standard Go benchmark records (including arbitrary custom units)."""
    records = []
    for line in text.splitlines():
        if not line.startswith("Benchmark"):
            continue
        fields = line.split()
        # Go may print a benchmark's name on a separate line before its result.
        if len(fields) == 1:
            continue
        if len(fields) < 4 or not fields[1].isdigit() or (len(fields) - 2) % 2:
            raise ValueError(f"malformed benchmark record: {line}")
        metrics = {}
        for value, unit in zip(fields[2::2], fields[3::2]):
            number = float(value)
            if not math.isfinite(number) or number < 0 or unit in metrics:
                raise ValueError(f"invalid benchmark metric: {line}")
            metrics[unit] = number
        if "ns/op" not in metrics or int(fields[1]) < 1:
            raise ValueError(f"missing timing/iterations: {line}")
        records.append({"benchmark": re.sub(r"-\d+$", "", fields[0]),
                        "iterations": int(fields[1]), "metrics": metrics})
    return records


def summarize(records):
    groups = {}
    for row in records:
        groups.setdefault(row["benchmark"], []).append(row)
    result = {}
    for name, samples in sorted(groups.items()):
        units = set(samples[0]["metrics"])
        if any(set(sample["metrics"]) != units for sample in samples):
            raise ValueError(f"metric set changed between repetitions: {name}")
        metrics = {}
        for unit in sorted(units):
            values = [sample["metrics"][unit] for sample in samples]
            median = statistics.median(values)
            metrics[unit] = {"median": median, "min": min(values), "max": max(values),
                             "mad": statistics.median(abs(x - median) for x in values)}
        # These are ratios of whole-batch allocation counts, not a heap census.
        if "entities/op" in metrics:
            count = metrics["entities/op"]["median"]
            if count <= 0 or any(sample["metrics"]["entities/op"] != count for sample in samples):
                raise ValueError(f"unstable entity denominator: {name}")
            for source, target in (("B/op", "B/entity"), ("allocs/op", "allocs/entity")):
                values = [sample["metrics"][source] / count for sample in samples]
                median = statistics.median(values)
                metrics[target] = {"median": median, "min": min(values), "max": max(values),
                                   "mad": statistics.median(abs(x - median) for x in values)}
        result[name] = {"samples": len(samples), "metrics": metrics}
    return result


def compare(current, baseline, threshold):
    """Descriptive alerts, never a statistical significance or parity claim."""
    if not current.get("summary") or not baseline.get("summary"):
        raise ValueError("empty benchmark report is not a baseline")
    if current["schema"] != baseline.get("schema") or current["contract"] != baseline.get("contract"):
        raise ValueError("baseline has incompatible schema or measurement contract")
    for key in ("go_version", "goos", "goarch", "cpu", "gomaxprocs", "aot_env", "go_env", "cpu_affinity"):
        if current["provenance"].get(key) != baseline.get("provenance", {}).get(key):
            raise ValueError(f"baseline environment differs: {key}")
    changes = []
    for name, row in current["summary"].items():
        old = baseline["summary"].get(name)
        if old is None:
            changes.append({"benchmark": name, "status": "added"})
            continue
        for metric in ("ns/op", "B/op", "allocs/op"):
            a, b = row["metrics"][metric]["median"], old["metrics"][metric]["median"]
            fraction = ((a - b) / b) if b else (None if a else 0)
            regression = a > b and (b == 0 or fraction > threshold)
            noisy = metric == "ns/op" and (row["metrics"][metric]["mad"] > a * 0.05 or old["metrics"][metric]["mad"] > b * 0.05)
            changes.append({"benchmark": name, "metric": metric, "before": b, "after": a,
                            "fraction": fraction, "regression_alert": regression,
                            "noisy": noisy, "statistical_significance": "not_tested"})
    for name in baseline["summary"].keys() - current["summary"].keys():
        changes.append({"benchmark": name, "status": "missing"})
    return changes


def checked_driver_values(fixture, n):
    """Reject fixture metadata that could alter generated Go source or paths."""
    name = fixture.get("name")
    want = fixture.get("expected")
    count = fixture.get("entities_per_batch")
    if not isinstance(name, str) or not re.fullmatch(r"[a-z][a-z0-9_]{0,63}", name):
        raise ValueError("invalid fixture name")
    if type(want) is not int or not -(1 << 63) <= want < (1 << 63):
        raise ValueError("invalid fixture expected value")
    if type(count) is not int or not 0 < count <= 1000000:
        raise ValueError("invalid fixture entity count")
    if type(n) is not int or not 0 < n <= 1000000:
        raise ValueError("invalid fixture batch size")
    return name, want, count


def validate_inventory(inventory, fixture_dir):
    """Check exporter metadata before it is used in paths or generated code."""
    if not isinstance(inventory, dict) or inventory.get("schema") != 1:
        raise ValueError("unsupported fixture inventory")
    fixtures = inventory.get("fixtures")
    if not isinstance(fixtures, list) or not fixtures:
        raise ValueError("fixture inventory is empty")
    root = fixture_dir.resolve(strict=True)
    names = set()
    for fixture in fixtures:
        if not isinstance(fixture, dict):
            raise ValueError("invalid fixture")
        name, _, _ = checked_driver_values(fixture, inventory.get("n"))
        if name in names:
            raise ValueError("duplicate fixture name")
        names.add(name)
        source = fixture.get("source")
        if not isinstance(source, str):
            raise ValueError("invalid fixture source")
        path = Path(source).resolve(strict=True)
        if path.parent != root or path.name != name + ".oak" or not path.is_file():
            raise ValueError("fixture source escapes its export directory")


def aot_driver(fixture, n):
    # Benchmark initialization, export lookup and validation are outside timer.
    name, want, count = checked_driver_values(fixture, n)
    return f'''package main
import "testing"
var entityCostAOTSink OakValue
func BenchmarkEntityCost(b *testing.B) {{
 main()
 var fn OakFn
 for _, module := range __Oak_Modules {{
  if obj, ok := module.(OakObject); ok {{
   if candidate, ok := obj["entityCostRun"].(OakFn); ok {{ fn = candidate; break }}
  }}
 }}
 if fn == nil {{ b.Fatal("missing entityCostRun export") }}
 b.Run("{name}/aot_go", func(b *testing.B) {{
  got := fn(int({n}))
  if !__oak_eq(got, int({want})) {{ b.Fatalf("oracle before timing: %v", got) }}
  b.ReportAllocs(); b.ResetTimer()
  for i:=0; i<b.N; i++ {{ got = fn(int({n})) }}
  b.StopTimer(); entityCostAOTSink = got
  if !__oak_eq(got, int({want})) {{ b.Fatalf("oracle after timing: %v", got) }}
  b.ReportMetric({count}, "entities/op")
  b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/{count}, "ns/entity")
 }})
}}
'''


def source_fingerprint():
    # HEAD/dirty alone cannot distinguish two pre-commit candidates.
    sources = sorted({p for pattern in ("*.go", "go.mod", "go.sum", "lib/**/*.oak", "cmd/**/*.oak") for p in ROOT.glob(pattern) if p.is_file()})
    digest = hashlib.sha256()
    for path in sources:
        digest.update(str(path.relative_to(ROOT)).encode() + b"\0" + path.read_bytes() + b"\0")
    return digest.hexdigest()


def provenance(go, env, aot_env):
    def output(command):
        return subprocess.check_output(command, cwd=ROOT, env=env, text=True).strip()
    cpu = platform.processor()
    if Path("/proc/cpuinfo").is_file():
        match = re.search(r"model name\s*:\s*(.+)", Path("/proc/cpuinfo").read_text())
        if match:
            cpu = match[1]
    return {"revision": output(["git", "rev-parse", "HEAD"]),
            "source_sha256": source_fingerprint(),
            "dirty": bool(output(["git", "status", "--porcelain"])),
            "go_version": output([go, "version"]),
            "goos": output([go, "env", "GOOS"]), "goarch": output([go, "env", "GOARCH"]),
            "cpu": cpu, "platform": platform.platform(), "gomaxprocs": 1,
            "cpu_affinity": sorted(os.sched_getaffinity(0)) if hasattr(os, "sched_getaffinity") else None,
            "aot_env": aot_env,
            "go_env": {k: env.get(k, "") for k in ("GOFLAGS", "GOEXPERIMENT", "GOAMD64", "GODEBUG", "GOGC", "GOMEMLIMIT")}}


def write_report(report, output):
    (output / "report.json").write_text(json.dumps(report, indent=2, allow_nan=False) + "\n")
    lines = ["# Magnolia entity-cost report", "", "Whole-batch costs amortized per logical entity; control/setup costs are NOT subtracted.",
             "Native references are typed lower-bound implementations, not generated-code parity.", "",
             "| Benchmark | ns/batch (median) | ns/entity | B/batch | allocs/batch | samples |", "|---|---:|---:|---:|---:|---:|"]
    for name, row in report["summary"].items():
        m = row["metrics"]
        entity = f'{m["ns/entity"]["median"]:.2f}' if "ns/entity" in m else "—"
        lines.append(f'| {name} | {m["ns/op"]["median"]:.2f} | {entity} | {m["B/op"]["median"]:g} | {m["allocs/op"]["median"]:g} | {row["samples"]} |')
    lines += ["", "Raw samples, MAD/range, provenance and optional baseline alerts are in report.json.",
              "pprof profiles, when requested, come from separate instrumented runs."]
    (output / "report.md").write_text("\n".join(lines) + "\n")


def valid_benchtime(value):
    """Validate Go's supported positive benchtime forms in linear time.

    Keep the historical CLI grammar: ASCII digits, no leading zero on a
    nonzero integer part, a nonempty fractional part, and a known unit.
    """
    unit = next((unit for unit in ("ns", "us", "ms", "s", "m", "x")
                 if value.endswith(unit)), None)
    if unit is None:
        return False
    number = value[:-len(unit)]
    parts = number.split(".")
    if len(parts) > 2 or not parts[0] or any(c < "0" or c > "9" for c in parts[0]):
        return False
    integer = parts[0]
    if integer != "0" and integer[0] == "0":
        return False
    if len(parts) == 1:
        return integer != "0"
    fraction = parts[1]
    if not fraction or any(c < "0" or c > "9" for c in fraction):
        return False
    return integer != "0" or any(c != "0" for c in fraction)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True, help="new artifact directory (never overwritten)")
    parser.add_argument("--go", default="go")
    parser.add_argument("--count", type=int, default=5)
    parser.add_argument("--benchtime", default="200ms")
    parser.add_argument("--filter", default="", help="case-name substring")
    parser.add_argument("--aot-go", action="store_true", help="compile and benchmark generated Go for each selected fixture")
    parser.add_argument("--aot-env", action="append", default=[], metavar="NAME=VALUE", help="explicit MGO_* ablation option")
    parser.add_argument("--profiles", action="store_true", help="separate CPU/alloc pprof run of selected host/VM benchmarks")
    parser.add_argument("--baseline", type=Path, help="previous report.json")
    parser.add_argument("--regression-threshold", type=float, default=0.10)
    parser.add_argument("--fail-on-regression", action="store_true", help="policy alerts, NOT statistical significance")
    args = parser.parse_args()
    if args.fail_on_regression and not args.baseline:
        parser.error("--fail-on-regression requires --baseline")
    if args.count < 1 or not valid_benchtime(args.benchtime):
        parser.error("positive --count and --benchtime duration/iteration count required")
    if not math.isfinite(args.regression_threshold) or args.regression_threshold < 0:
        parser.error("--regression-threshold must be finite and nonnegative")
    aot_env = {}
    for item in args.aot_env:
        if "=" not in item or not re.fullmatch(r"MGO_[A-Z0-9_]+", item.split("=", 1)[0]):
            parser.error("--aot-env accepts explicit MGO_NAME=VALUE options only")
        k, v = item.split("=", 1)
        aot_env[k] = v
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    env = dict(os.environ, GOMAXPROCS="1")
    # Inherited ablation settings would make a supposedly default run misleading.
    for key in list(env):
        if key.startswith("MGO_"):
            del env[key]
    metadata = provenance(args.go, env, aot_env)
    testbin, magnolia = output / "host.test", output / "magnolia"
    run([args.go, "test", "-c", "-o", testbin, "."], output / "build-host.log", env=env)
    export_env = dict(env, MAGNOLIA_ENTITY_EXPORT=str(output / "fixtures"))
    run([testbin, "-test.run=^TestEntityCost(Oracles|Export)$", "-test.count=1"], output / "oracles.log", env=export_env)
    inventory = json.loads((output / "fixtures/inventory.json").read_text())
    validate_inventory(inventory, output / "fixtures")
    fixtures = [f for f in inventory["fixtures"] if args.filter in f["name"]]
    # No profiles or timed benchmarks until every requested backend has built.
    executables = []
    if args.aot_go:
        run([args.go, "build", "-o", magnolia, "."], output / "build-magnolia.log", env=env)
        for fixture in fixtures:
            name = fixture["name"]
            directory = output / "aot" / name
            directory.mkdir(parents=True)
            source = directory / "bundle.go"
            run([magnolia, "build", "--entry", fixture["source"], "--output", source, "--go"],
                directory / "transpile.log", env=dict(env, **aot_env))
            driver = directory / "cost_test.go"
            driver.write_text(aot_driver(fixture, inventory["n"]))
            binary = directory / "aot.test"
            run([args.go, "test", "-c", "-o", binary, source, driver], directory / "compile.log", env=env)
            executables.append((binary, directory / "timing.log"))
    pattern = "^BenchmarkEntity(Cost|Runtime|Frontend)$"
    if args.filter:
        pattern += "/.*" + re.escape(args.filter) + ".*"
    flags = ["-test.run=^$", f"-test.benchtime={args.benchtime}", f"-test.count={args.count}", "-test.cpu=1", "-test.benchmem"]
    records = parse_benchmarks(run([testbin, "-test.bench=" + pattern, *flags], output / "timing.log", env=env))
    for binary, log in executables:
        records += parse_benchmarks(run([binary, "-test.bench=^BenchmarkEntityCost$", *flags], log, env=env))
    if not records:
        raise RuntimeError("no benchmarks matched; no result generated")
    summary = summarize(records)
    expected = {f"BenchmarkEntityCost/{f['name']}/{backend}" for f in fixtures
                for backend in (["tree", "vm", "native_reference", "aot_go"] if args.aot_go else ["tree", "vm", "native_reference"])}
    if not expected.issubset(summary):
        raise RuntimeError(f"missing requested benchmark groups: {sorted(expected - summary.keys())}")
    if any(row["samples"] != args.count for row in summary.values()):
        raise RuntimeError("missing or duplicate benchmark repetitions")
    # Include source hashes to diagnose fixture changes, rather than hiding them.
    fixture_hash = hashlib.sha256(json.dumps([{k: f[k] for k in ("name", "body", "entities_per_batch", "expected")} for f in inventory["fixtures"]], sort_keys=True).encode()).hexdigest()
    report = {"schema": SCHEMA, "contract": CONTRACT, "fixture_sha256": fixture_hash,
              "host_timestamp_utc": datetime.now(timezone.utc).isoformat(), "provenance": metadata,
              "options": {"count": args.count, "benchtime": args.benchtime, "filter": args.filter, "aot_go": args.aot_go},
              "inventory": inventory, "samples": records, "summary": summary}
    if args.baseline:
        baseline = json.loads(args.baseline.read_text())
        if baseline.get("fixture_sha256") != fixture_hash:
            raise ValueError("baseline fixture definitions changed")
        report["comparison"] = compare(report, baseline, args.regression_threshold)
    if source_fingerprint() != metadata["source_sha256"]:
        raise RuntimeError("compiler/runtime sources changed while measuring; discard this run")
    write_report(report, output)
    if args.profiles:
        profile_flags = ["-test.bench=" + pattern, "-test.run=^$", "-test.benchtime=1s", "-test.count=1", "-test.cpu=1"]
        # CPU attribution must not be dominated by allocation sampling itself.
        run([testbin, *profile_flags, f"-test.cpuprofile={output / 'cpu.pprof'}"],
            output / "cpu-profile-run.log", env=env)
        run([testbin, *profile_flags, f"-test.memprofile={output / 'allocs.pprof'}", "-test.memprofilerate=1"],
            output / "alloc-profile-run.log", env=env)
        for sample, extra in (("cpu", []), ("alloc_space", ["-sample_index=alloc_space"]), ("alloc_objects", ["-sample_index=alloc_objects"])):
            profile = output / ("cpu.pprof" if sample == "cpu" else "allocs.pprof")
            run([args.go, "tool", "pprof", "-top", *extra, testbin, profile], output / (sample + "-top.txt"), env=env)
    print(f'{len(summary)} benchmark groups, {len(records)} samples; {output / "report.md"}')
    alerts = report.get("comparison", [])
    if args.fail_on_regression and any(r.get("regression_alert") or r.get("status") == "missing" for r in alerts):
        print("Regression policy alert (not a significance test)", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, subprocess.SubprocessError, RuntimeError, ValueError) as exc:
        print(f"entity-cost: {exc}", file=sys.stderr)
        sys.exit(1)
