# Sandbox environment recipe (Go + Magnolia)

The CI/dev sandbox has **no system Go** and only three allowlisted outbound
hosts: `github.com`, `pypi.org`/`files.pythonhosted.org`,
`registry.npmjs.org`. Installing Go via `apt` or `golang.org/dl` is NOT
possible. This recipe is the proven path.

## 1. Provision the Go toolchain (from PyPI)

The `go_bin` pip wheel ships the whole Go toolchain as a zip:

```bash
pip download go_bin==1.27.4 --no-deps --only-binary :all: -d /tmp/gw
cd /tmp && unzip -q /tmp/gw/go_bin-*.whl -d go_pkg_extract
mkdir -p /tmp/ref/go_pkg && mv go_pkg_extract/go /tmp/ref/go_pkg/go
chmod +x /tmp/ref/go_pkg/go/bin/* /tmp/ref/go_pkg/go/pkg/tool/linux_amd64/*
export PATH=/tmp/ref/go_pkg/go/bin:$PATH GOROOT=/tmp/ref/go_pkg/go \
           GOPROXY=direct GOSUMDB=off
go version   # -> go1.27.4 linux/amd64
```

- `GOPROXY=direct GOSUMDB=off`: module fetches go straight to github.com
  (allowlisted) and skip the sumdb.
- PATH and GOROOT must be exported **in the same shell** as every `go` and
  `go build` call — fresh shells lose them.
- The wheel filename varies (`py3-none-manylinux_2_17_x86_64` vs
  `py3-none-any`); glob `go_bin-*.whl`.

**NOTE: `/tmp` is wiped at every session-turn boundary.** Re-run this
recipe (~25 s including the magnolia build below) at the start of every
turn before any build/test/bench.

## 2. Build Magnolia

The repo root is a Go module (`github.com/spcfork/magnolia`):

```bash
cd /home/user/magnolia
go build -o /tmp/ref/magnolia .    # grep stderr: go build can exit 0 on errors
```

## 3. Magnolia CLI surface

| command | what it does |
|---|---|
| `magnolia -n file.oak` | tree-walking interpreter |
| `magnolia -b file.oak` | bytecode VM (MG-H) |
| `magnolia -b --trace-dispatch file.oak` | bytecode + per-opcode dispatch counters on **stderr** |
| `magnolia build --entry X.oak --output Y.c --c` + `gcc -O2` | C AOT backend |
| `magnolia build --go ...` | Go-file backend (`lib/codegen-go.oak`) |
| `go test ./...` | full test suite |
| `go test -bench BenchmarkBytecode -benchmem .` | micro-bench, allocs/op |
| `go test -run '^TestParseCodegenC$' -count=1 .` | parse the C generator with the Go parser |

## 4. Benchmarks / ledger

```bash
# M5 ledger (10 workloads, oracle parity, -b vs --c wall)
MAGNOLIA_BIN=/tmp/ref/magnolia GO_CMD=python3 GOROOT=/tmp \
  python3 bench/todo04/run_m5.py --runs 3 --skip-go

# differential oracle across engines
GO_CMD=/tmp/ref/go_pkg/go/bin/go bash bench/todo20/oracle.sh /tmp/ref/magnolia
```

Workloads live in `bench/todo04/oak/` (fib, fib35, arith, sieve, records,
pipe, computefuse, particles_soa, lru, stride_jit). Long runs (arith ≈ 5 s,
sieve ≈ 2 s, lru ≈ 2.5 s per invocation; a full parity sweep ≈ 2.5 min;
the ledger ≈ 3.5 min) — run them as background tasks, not inline.

## 5. Sandbox traps

- **`/tmp` wipes every turn** — toolchain, built binaries, probe files all
  vanish; re-provision at turn start.
- **git HEAD can reset to the branch point** (`7a94746`) while the worktree
  keeps its edits. Verify with
  `git diff origin/arena/13fb0762-magnolia --stat` + byte-compare a few
  files, then `git reset --hard origin/arena/13fb0762-magnolia`. The work
  is on origin; do not re-do it.
- `go build` exits 0 on some errors — always grep stderr.
- Long-running commands must finish inside the tool timeout; use background
  tasks (start_process) for sweeps and ledgers.

## 6. Goose (cross-language competitor) — optional column

The TODO-04 matrix (`bench/todo04/run_bench.py`) includes a goose column
(`GOOSE_BIN`, default `/tmp/ref/goose/build/goose`). Building the compiler:

```bash
git clone --depth 1 https://github.com/aardappel/goose.git /tmp/ref/goose
pip install --break-system-packages cmake     # cmake is not preinstalled
cd /tmp/ref/goose && cmake -B build -DCMAKE_BUILD_TYPE=Release \
  && cmake --build build -j2                  # ~4 min on 2 cores
```

Ports live in `bench/todo04/goose/*.goose` (checksum-verified against the
oak workloads). Notes: recursive fns must be declared `recursive fn`;
prefer flat main-local code + `&` ref params over nested fns; `%` is
Euclidean; the runner reads a `// REPS=N` comment from each source for
per-rep normalization.
