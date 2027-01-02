#!/usr/bin/env python3
"""Generate Go and race-test integer-key cache and object set/delete behavior."""
import argparse
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
HERE = ROOT / 'bench/language-snapshot'
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--magnolia', type=Path, required=True)
a = p.parse_args()
cli = a.magnolia.resolve()
env = dict(os.environ, GO111MODULE='off', GOTOOLCHAIN='local', GOMAXPROCS='4')
with tempfile.TemporaryDirectory(prefix='magnolia-go-key-race-') as td:
    d = Path(td)
    source = d / 'main.go'
    subprocess.run([str(cli), 'build', '--go', '--entry',
                    str(HERE / 'go-object-delete.oak'), '--output', str(source)],
                   cwd=ROOT, env=env, check=True, stdout=subprocess.PIPE, text=True, timeout=180)
    shutil.copyfile(ROOT / 'test/go/testdata/go_object_key_test.go', d / 'main_test.go')
    subprocess.run(['go', 'test', '-race', '-count=1',
                    '-run', '^(TestIntObjectKeysConcurrent|TestSetDeleteNonIntegerKeyTypes)$', '.'],
                   cwd=d, env=env, check=True, timeout=180)
