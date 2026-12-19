#!/usr/bin/env python3
"""Execute Flash 5 extension together with the unmodified Flash 2 parser."""
import argparse
import hashlib
import json
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent
REPO = ROOT.parent
ORIGINAL = ROOT / 'classes/com/macromedia/flash/SParser.class'
ORIGINAL_SHA = '9fc21c5ec64e9daa32f163588f95d5ad18aae6cf1f73288c2932e11d882338db'

def invoke(args, timeout=180, ok=True):
    p = subprocess.run([str(a) for a in args], cwd=REPO, capture_output=True, timeout=timeout)
    if ok and p.returncode:
        raise RuntimeError(f'{args[0]} exited {p.returncode}: {p.stdout[-1200:]!r} {p.stderr[-1200:]!r}')
    return p

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--magnolia', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--java', default='java')
    parser.add_argument('--javac', default='javac')
    parser.add_argument('--node', default='node')
    a = parser.parse_args()
    if a.output.exists(): raise FileExistsError(a.output)
    magnolia = a.magnolia.resolve(strict=True)
    name = 'com/macromedia/flash/Flash5ConstantPool.class'
    source = ROOT / 'src/com/macromedia/flash/Flash5ConstantPool.java'
    checked_class = ROOT / 'extension-classes' / name
    if hashlib.sha256(ORIGINAL.read_bytes()).hexdigest() != ORIGINAL_SHA:
        raise ValueError('original SParser bytes changed')
    with tempfile.TemporaryDirectory(prefix='flash5-java-extension-') as d:
        d = Path(d)
        invoke([a.javac, '--release', '8', '-g:none', '-cp', ROOT/'classes', '-d', d,
                source, ROOT/'test/Flash5ConstantPoolTest.java', ROOT/'test/Flash5ConstantPoolNonAsciiTest.java'])
        actual = (d / name).read_bytes()
        if actual != checked_class.read_bytes():
            raise ValueError('stored extension class is not reproducible from Java source')
        cp = str(d) + ':' + str(ROOT/'classes')
        ref = invoke([a.java, '-Xverify:all', '-cp', cp, 'Flash5ConstantPoolTest']).stdout
        expected = b'true\n2\n2\n65\n66\n255\n66\n-1\n-1\nfalse\n255\nfalse\nfalse\ntrue\n0\n'
        if ref != expected: raise ValueError('JDK fixture differs')
        fixture = d/'Flash5ConstantPoolTest.class'
        helpers = str(d/name) + ',' + str(ORIGINAL)
        cli = [magnolia, REPO/'experiments/tools/applet.oak']
        native = invoke([*cli,'run','--entry',fixture,'--class','Flash5ConstantPoolTest','--include',helpers]).stdout
        if native != ref: raise ValueError('native differs from JDK')
        js = d/'extension.js'
        invoke([magnolia,'build','--entry',fixture,'--entry-class','Flash5ConstantPoolTest',
                '--class-files',helpers,'--output',js],timeout=240)
        if invoke([a.node,js]).stdout != ref: raise ValueError('Node differs from JDK')
        wide_ref = invoke([a.java,'-Xverify:all','-cp',cp,'Flash5ConstantPoolNonAsciiTest']).stdout
        if wide_ref != b'true\n255\n': raise ValueError('JDK non-ASCII case differs')
        wide = invoke([*cli,'run','--entry',d/'Flash5ConstantPoolNonAsciiTest.class',
                       '--class','Flash5ConstantPoolNonAsciiTest','--include',helpers])
        if wide.stdout != wide_ref:
            raise ValueError('non-ASCII original parser differs from JDK')
        report={'feature':'SWF 5 ActionConstantPool parsing with original Flash 2 SParser methods',
                'original_sparser_sha256':ORIGINAL_SHA,'extension_class_sha256':hashlib.sha256(actual).hexdigest(),
                'ascii_and_255_fixture_jdk_magnolia_native_node_equal':True,'fixture':ref.decode(),
                'non_ascii':{'jdk_and_native_output':wide_ref.decode(),'node_verified_in_main_fixture':True},
                'limitations':['General JVM String operations remain bounded; full UTF-16 is not implemented.',
                  'This fixture does not exercise the separately edited opt-in Flash action loop; no complete Flash 5 player exists.']}
        a.output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS: Flash 5 Java extension and original parser: ASCII and non-ASCII JDK = Magnolia = Node')
if __name__ == '__main__':main()
