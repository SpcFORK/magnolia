#!/usr/bin/env python3
"""Pin the current captureless-factory divergence without masking other failures.

This is a regression characterization, not the desired language semantics.
"""
import argparse
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent.parent
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--magnolia', type=Path, required=True)
a = p.parse_args()
cli = a.magnolia.resolve()
source = ROOT / 'test/conformance/function_factory_identity.oak'
expected = '[false, false, true, true, 1, 1, 1, [2], 2, 0]\n'
with tempfile.TemporaryDirectory(prefix='magnolia-factory-identity-') as td:
    work = Path(td)
    for backend in ('go', 'c'):
        generated = work / f'factory.{backend}'
        subprocess.run([str(cli), '--no-hints', 'build', f'--{backend}',
                        '--entry', str(source), '--output', str(generated)],
                       cwd=ROOT, check=True, capture_output=True, text=True, timeout=180)
        if backend == 'go':
            command = ['go', 'run', str(generated)]
        else:
            exe = work / 'factory'
            subprocess.run(['gcc', '-w', '-O1', str(generated), '-lm', '-o', str(exe)],
                           cwd=ROOT, check=True, capture_output=True, text=True, timeout=180)
            command = [str(exe)]
        run = subprocess.run(command, cwd=ROOT, check=True, capture_output=True,
                             text=True, timeout=60)
        if run.stdout != expected:
            raise AssertionError(f'{backend}: {run.stdout!r}, expected known result {expected!r}')
        print(f'{backend}: known captureless identity result matched', flush=True)
