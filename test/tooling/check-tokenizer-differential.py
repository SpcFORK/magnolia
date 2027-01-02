#!/usr/bin/env python3
"""Compare tokenizer streams and parser errors between two Magnolia binaries.

Run from any directory: python3 test/tooling/check-tokenizer-differential.py BEFORE AFTER
Each engine runs deterministic malformed/byte inputs and eleven real libraries.
The programs only read the checkout. Temporary output is kept outside the repo.
"""
import argparse
import random
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
PRELUDE = r"""
s := import('syntax')
std := import('std')
fn dump(name, source) {
    print('SOURCE ' + name + '\n')
    tokens := s.tokenize(source)
    // Individual token strings avoid display-time shared-object cycle markers.
    tokens |> std.each(fn(tok) print(string(tok) + '\n'))
    parsed := s.parseTokens(tokens)
    if type(parsed) = :object & parsed.type = :error {
        true -> print(string([parsed.type, parsed.error, parsed.pos]) + '\n')
        _ -> print(string([type(parsed), len(parsed)]) + '\n')
    }
}
"""


def random_program():
    rng = random.Random(483701)
    inputs = [
        b'', b'()', b'(1)', b'([{}])', b'([1,2],{a:[3]})', b'(', b'))}',
        b'([)]', b'(() //comment\n)', b'(\n// comment\n)', b'[a, //x\n b]',
        b'#! /bin/oak\nfn f(x) {\n x + 1\n}', b"'\\\\\\'quote' // caf\xc3\xa9\n",
        b'\x00()\xff', b':mc mc()\nmc a(_) __macroArgAst(0)', b'foo(1 +\n 2)',
        b'([1 //hello\n,2])',
    ]
    alphabet = b"aZ_09 ()[]{}:,.?!+*/-<>=|&^~'\\#\n\t\r" + bytes([0, 128, 195, 169, 255])
    for _ in range(200):
        inputs.append(bytes(rng.choice(alphabet) for _ in range(rng.randrange(65))))
    calls = ["dump('%d', bits([%s]))" % (i, ','.join(map(str, data)))
             for i, data in enumerate(inputs)]
    return PRELUDE + '\n'.join(calls) + '\n'


def library_program():
    names = ['std', 'syntax-tokenize', 'syntax-parse', 'comprehensions',
             'foreign-macros', 'collections', 'GUI', 'Virtual', 'video', 'json', 'errors']
    calls = ["dump('%s', fs.readFile('lib/%s.oak'))" % (name, name) for name in names]
    return PRELUDE + "\nfs := import('fs')\n" + '\n'.join(calls) + '\n'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('before', type=lambda s: Path(s).resolve())
    parser.add_argument('after', type=lambda s: Path(s).resolve())
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix='magnolia-token-diff-') as directory:
        temp = Path(directory)
        for label, source in [('random', random_program()), ('libraries', library_program())]:
            program = temp / (label + '.oak')
            program.write_text(source, encoding='utf-8')
            for mode in ('--normal', '--bytecode'):
                outputs = []
                for binary in (args.before, args.after):
                    result = subprocess.run([str(binary), mode, str(program)],
                                            cwd=ROOT, stdout=subprocess.PIPE,
                                            stderr=subprocess.PIPE, timeout=180)
                    if result.stderr:
                        print(result.stderr.decode('utf-8', 'replace'), end='', file=sys.stderr)
                    if result.returncode:
                        raise SystemExit(f'{binary} {label} {mode} failed:\n' +
                                         result.stderr.decode('utf-8', 'replace'))
                    outputs.append(result.stdout)
                if outputs[0] != outputs[1]:
                    index = next((i for i, pair in enumerate(zip(*outputs)) if pair[0] != pair[1]),
                                 min(map(len, outputs)))
                    raise SystemExit(f'{label} {mode}: output mismatch at byte {index} '
                                     f'(lengths {len(outputs[0])}, {len(outputs[1])})')
                print(f'{label} {mode}: identical ({len(outputs[0])} bytes)')


if __name__ == '__main__':
    main()
