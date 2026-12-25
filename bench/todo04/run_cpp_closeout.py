#!/usr/bin/env python3
"""Fresh C++ comparison evidence for the closeout audit.

Times COMPLETE workload processes (not REPS header normalization). Historical
headers and language ports have differed in repetition counts. Every run must
match an independent oracle. Builds are fresh and live outside the checkout.
Goose/Rust measurements are not fabricated when their toolchains/ports are absent.
"""
import argparse
import csv
from pathlib import Path
import subprocess
import tempfile
import time

from run_m5 import EXPECTED, WORKLOADS, _checksum

HERE = Path(__file__).resolve().parent


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--runs", type=int, default=3)
    parser.add_argument("--cxx", default="g++")
    parser.add_argument("--output", type=Path, default=HERE / "results_cpp_closeout.csv")
    args = parser.parse_args()
    if args.runs < 1:
        parser.error("--runs must be positive")
    print(subprocess.check_output([args.cxx, "--version"], text=True).splitlines()[0])
    rows = []
    with tempfile.TemporaryDirectory(prefix="magnolia-cpp-closeout-") as directory:
        # Finish ALL compilation before measuring any program.
        for workload in WORKLOADS:
            subprocess.run([args.cxx, "-O3", "-march=native", "-std=c++20", "-o",
                            str(Path(directory) / workload), str(HERE / "cpp" / (workload + ".cpp"))], check=True)
        for workload in WORKLOADS:
            times = []
            for _ in range(args.runs):
                start = time.perf_counter()
                result = subprocess.run([str(Path(directory) / workload)], capture_output=True, text=True, check=True)
                times.append(time.perf_counter() - start)
                _checksum(result.stdout, "cpp", workload)
            rows.append({"workload": workload, "checksum": EXPECTED[workload],
                         "cpp_wall_seconds_min": f"{min(times):.9f}", "runs": args.runs,
                         "oracle_ok": True})
            print(workload, f"{min(times) * 1e6:.0f}us", "OK", flush=True)
    with args.output.open("w") as output:
        writer = csv.DictWriter(output, fieldnames=list(rows[0]), lineterminator="\n")
        writer.writeheader()
        writer.writerows(rows)


if __name__ == "__main__":
    main()
