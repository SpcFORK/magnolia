#!/usr/bin/env python3
"""JDK/native/Node differential for ActionPush payload using original SParser."""
import argparse
import hashlib
import json
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent
REPO = ROOT.parent
ORIGINAL = ROOT/'classes/com/macromedia/flash/SParser.class'
ORIGINAL_SHA = '9fc21c5ec64e9daa32f163588f95d5ad18aae6cf1f73288c2932e11d882338db'
EXPECTED = b'true\n10\n0\n2\n65\n66\n-1\n1065353216\n2\n3\n250\n1\n1072693248\n0\n-1\n255\n4660\nfalse\nfalse\nfalse\nfalse\nfalse\nfalse\n10\n65\ntrue\n2\ntrue\n0\ntrue\n255\n'

def run(args, timeout=240, check=True):
    p = subprocess.run([str(x) for x in args], cwd=REPO, capture_output=True, timeout=timeout)
    if check and p.returncode:
        raise RuntimeError(f'{args[0]} exit {p.returncode}: {p.stdout[-1200:]!r} {p.stderr[-1200:]!r}')
    return p

def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--magnolia', type=Path, required=True)
    ap.add_argument('--output', type=Path, required=True)
    ap.add_argument('--java', default='/usr/lib/jvm/jdk-11/bin/java')
    ap.add_argument('--javac', default='/usr/lib/jvm/jdk-11/bin/javac')
    ap.add_argument('--node', default='node')
    a = ap.parse_args()
    if a.output.exists(): raise FileExistsError(a.output)
    mag = a.magnolia.resolve(strict=True)
    if hashlib.sha256(ORIGINAL.read_bytes()).hexdigest() != ORIGINAL_SHA:
        raise ValueError('original parser differs')
    name = 'com/macromedia/flash/Flash5PushPayload.class'
    with tempfile.TemporaryDirectory(prefix='flash5-push-test-') as tmp:
        d = Path(tmp)
        run([a.javac,'--release','8','-g:none','-cp',ROOT/'classes','-d',d,
             ROOT/'src/com/macromedia/flash/Flash5PushPayload.java',
             ROOT/'test/Flash5PushPayloadTest.java',ROOT/'test/Flash5PushPayloadNonAsciiTest.java'])
        cls = d/name
        if cls.read_bytes() != (ROOT/'extension-classes'/name).read_bytes():
            raise ValueError('checked-in extension class differs from compiled source')
        cp = str(d)+':'+str(ROOT/'classes')
        ref = run([a.java,'-Xverify:all','-cp',cp,'Flash5PushPayloadTest']).stdout
        includes = str(cls)+','+str(ORIGINAL)
        native = run([mag,'experiments/tools/applet.oak','run','--entry',d/'Flash5PushPayloadTest.class',
                      '--class','Flash5PushPayloadTest','--include',includes]).stdout
        out = d/'push.js'
        run([mag,'build','--entry',d/'Flash5PushPayloadTest.class','--entry-class','Flash5PushPayloadTest',
             '--class-files',includes,'--output',out])
        node = run([a.node,out]).stdout
        if (ref,native,node) != (EXPECTED,)*3:
            raise ValueError(f'JDK/native/Node mismatch: {ref!r} {native!r} {node!r}')
        wide = run([a.java,'-Xverify:all','-cp',cp,'Flash5PushPayloadNonAsciiTest']).stdout
        nonascii = run([mag,'experiments/tools/applet.oak','run','--entry',d/'Flash5PushPayloadNonAsciiTest.class',
                      '--class','Flash5PushPayloadNonAsciiTest','--include',includes])
        if wide != b'true\n255\n' or nonascii.stdout != wide:
            raise ValueError('non-ASCII JDK/native mismatch')
        result = {'feature':'SWF 4/5 ActionPush typed payload using original Flash 2 SParser',
                  'extension_sha256':hashlib.sha256(cls.read_bytes()).hexdigest(),
                  'original_sparser_sha256':ORIGINAL_SHA,
                  'ascii_and_255_jdk_native_node_equal':True,'fixture_output':EXPECTED.decode(),
                  'cases':['all 10 SWF 5 value types; float and swapped-word double raw bits',
                           'nonzero payload offset and detached copy',
                           'truncated, unterminated, unknown and version-disallowed types reject atomically',
                           'SWF 4 subset and empty payload', 'non-ASCII original parser string'],
                  'non_ascii_jdk_native_output':wide.decode(),
                  'limitations':['Payload parser only, not an AVM operand stack, action executor or player.',
                                 'Register and constant pool indices are retained rather than resolved.',
                                 'General JVM String operations remain bounded; full UTF-16 is not implemented.',
                                 'This fixture does not exercise the separately edited opt-in Flash action loop.']}
        a.output.write_text(json.dumps(result,indent=2)+'\n')
    print('PASS ActionPush: original SParser + extension ASCII and non-ASCII JDK = Magnolia native = Node')
if __name__ == '__main__': main()
