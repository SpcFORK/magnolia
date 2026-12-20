#!/usr/bin/env python3
"""Cross-language benchmark: Magnolia (5 execution modes) vs Lua, LuaJIT,
Python and Node on the same six programs.

    python3 bench/compare/run.py [--magnolia PATH] [--reps N] [--only fib,map]

Every program prints a checksum; a run only counts if its output matches
the Python reference, so a fast-but-wrong backend shows up as WRONG.
Build/compile steps are not timed: the table reports run time only, best of
--reps wall-clock runs, including process startup (see `startup` row).
Lua and LuaJIT run through the `lupa` wheel (pip install lupa), which embeds
the official interpreters; their time is measured around `execute` inside
one process, so it excludes Python's startup.
Writes bench/compare/RESULTS.md.
"""
import argparse, os, shutil, subprocess, sys, tempfile, time, platform, datetime

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
BENCHES = ["startup", "fib", "loop", "sieve", "map", "strbuild", "sort"]
TIMEOUT = 120

LUA_RUNNER = r"""
import sys, time, importlib
mod = importlib.import_module('lupa.' + sys.argv[1])
src = open(sys.argv[2]).read()
L = mod.LuaRuntime()
out = []
L.globals().print = lambda *a: out.append(' '.join(str(x) for x in a))
t = time.perf_counter(); L.execute(src); dt = time.perf_counter() - t
sys.stdout.write('\n'.join(out) + '\n'); sys.stderr.write('LUATIME %f\n' % dt)
"""


def sh(cmd, cwd=None, env=None):
    return subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True, timeout=600)


def timed(cmd, reps, env=None):
    best, out = None, None
    for _ in range(reps):
        t = time.perf_counter()
        try:
            p = subprocess.run(cmd, capture_output=True, text=True, timeout=TIMEOUT, env=env)
        except subprocess.TimeoutExpired:
            return None, 'TIMEOUT'
        dt = time.perf_counter() - t
        if p.returncode != 0:
            return None, 'ERROR: ' + (p.stderr or p.stdout).strip().splitlines()[-1][:120] if (p.stderr or p.stdout).strip() else 'ERROR'
        for line in p.stderr.splitlines():
            if line.startswith('LUATIME '):
                dt = float(line.split()[1])
        out = p.stdout.strip()
        best = dt if best is None or dt < best else best
    return best, out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--magnolia', default=os.path.join(ROOT, 'magnolia'))
    ap.add_argument('--reps', type=int, default=3)
    ap.add_argument('--only', default='')
    ap.add_argument('--lupa-path', default=os.environ.get('LUPA_PATH', ''))
    args = ap.parse_args()
    mg = os.path.abspath(args.magnolia)
    benches = [b for b in BENCHES if not args.only or b in args.only.split(',') or b == 'startup']
    work = tempfile.mkdtemp(prefix='mgbench-')
    pyenv = dict(os.environ)
    if args.lupa_path:
        pyenv['PYTHONPATH'] = args.lupa_path + os.pathsep + pyenv.get('PYTHONPATH', '')
    have = lambda x: shutil.which(x) is not None
    lua_ok = sh([sys.executable, '-c', 'import lupa.lua54'], env=pyenv).returncode == 0
    jit_ok = sh([sys.executable, '-c', 'import lupa.luajit21'], env=pyenv).returncode == 0

    # startup programs are written on the fly: print one line and exit
    open(os.path.join(work, 'startup.oak'), 'w').write("print('ok\\n')\n")
    open(os.path.join(work, 'startup.lua'), 'w').write("print('ok')\n")
    open(os.path.join(work, 'startup.py'), 'w').write("print('ok')\n")
    open(os.path.join(work, 'startup.js'), 'w').write("console.log('ok')\n")
    src = lambda b, ext: os.path.join(work if b == 'startup' else HERE, b + '.' + ext)

    modes = ['magnolia (tree-walk)', 'magnolia -b (bytecode VM)', 'magnolia → JS (node)', 'magnolia → Go', 'magnolia → C (gcc -O2)',
             'Lua 5.4', 'LuaJIT 2.1', 'Python 3', 'Node (hand-written JS)']
    results = {m: {} for m in modes}
    for b in benches:
        ref = sh([sys.executable, src(b, 'py')]).stdout.strip()
        runs = {}
        runs['magnolia (tree-walk)'] = lambda: timed([mg, '--no-hints', src(b, 'oak')], args.reps)
        runs['magnolia -b (bytecode VM)'] = lambda: timed([mg, '--no-hints', '-b', src(b, 'oak')], args.reps)
        if have('node'):
            def js():
                o = os.path.join(work, b + '.mg.js')
                if sh([mg, '--no-hints', 'build', '--entry', src(b, 'oak'), '--output', o, '--web']).returncode or not os.path.exists(o):
                    return None, 'BUILD FAILED'
                return timed(['node', o], args.reps)
            runs['magnolia → JS (node)'] = js
        if have('go'):
            def go():
                d = os.path.join(work, 'go-' + b); os.makedirs(d, exist_ok=True)
                if sh([mg, '--no-hints', 'build', '--entry', src(b, 'oak'), '--output', os.path.join(d, 'main.go'), '--go']).returncode:
                    return None, 'BUILD FAILED'
                if not os.path.exists(os.path.join(d, 'go.mod')):
                    sh(['go', 'mod', 'init', 'bench'], cwd=d)
                if sh(['go', 'build', '-o', 'bin', '.'], cwd=d).returncode:
                    return None, 'GO BUILD FAILED'
                return timed([os.path.join(d, 'bin')], args.reps)
            runs['magnolia → Go'] = go
        if have('gcc'):
            def c():
                cf = os.path.join(work, b + '.c'); binf = os.path.join(work, b + '.cbin')
                if sh([mg, '--no-hints', 'build', '--entry', src(b, 'oak'), '--output', cf, '--c']).returncode or not os.path.exists(cf):
                    return None, 'BUILD FAILED'
                if sh(['gcc', '-w', '-O2', '-o', binf, cf, '-lm']).returncode:
                    return None, 'GCC FAILED'
                return timed([binf], args.reps)
            runs['magnolia → C (gcc -O2)'] = c
        if lua_ok:
            runs['Lua 5.4'] = lambda: timed([sys.executable, '-c', LUA_RUNNER, 'lua54', src(b, 'lua')], args.reps, env=pyenv)
        if jit_ok:
            runs['LuaJIT 2.1'] = lambda: timed([sys.executable, '-c', LUA_RUNNER, 'luajit21', src(b, 'lua')], args.reps, env=pyenv)
        runs['Python 3'] = lambda: timed([sys.executable, src(b, 'py')], args.reps)
        if have('node'):
            runs['Node (hand-written JS)'] = lambda: timed(['node', src(b, 'js')], args.reps)
        for m in modes:
            if m not in runs:
                results[m][b] = 'n/a'
                continue
            dt, out = runs[m]()
            if dt is None:
                results[m][b] = out.split(':')[0]
            elif out != ref:
                results[m][b] = 'WRONG'
            else:
                results[m][b] = '%d ms' % round(dt * 1000)
            print('%-28s %-9s %s' % (m, b, results[m][b]), flush=True)

    lines = ['# Cross-language benchmark results', '',
             'Generated by `bench/compare/run.py` on %s (%s, %s, %d CPUs). Best of %d runs, wall clock,'
             % (datetime.date.today(), platform.system(), platform.machine(), os.cpu_count() or 0, args.reps),
             'run time only (compilation excluded). Every cell was checked against the Python checksum.', '',
             '| mode | ' + ' | '.join(benches) + ' |', '|---|' + '---:|' * len(benches)]
    for m in modes:
        lines.append('| %s | %s |' % (m, ' | '.join(results[m].get(b, '') for b in benches)))
    lines += ['', 'Programs: `fib` recursive fib(30); `loop` 5M-iteration integer loop; `sieve` primes below 2M;',
              '`map` 200k string-key insert + lookup + delete half; `strbuild` append 300k numbers to a string;',
              '`sort` sort 200k ints. `startup` prints one line (process start-up cost).', '']
    open(os.path.join(HERE, 'RESULTS.md'), 'w').write('\n'.join(lines))
    print('\n'.join(lines))
    shutil.rmtree(work, ignore_errors=True)


if __name__ == '__main__':
    main()
