#!/usr/bin/env python3
"""Verify partial Java AVM1 stack execution against explicit expectations."""
import argparse
import hashlib
import json
import subprocess
import tempfile
from pathlib import Path
ROOT=Path(__file__).resolve().parent
REPO=ROOT.parent
ORIGINAL=ROOT/'classes/com/macromedia/flash/SParser.class'
ORIGINAL_SHA='9fc21c5ec64e9daa32f163588f95d5ad18aae6cf1f73288c2932e11d882338db'
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
EXPECTED=b'false\ntrue\ntrue\n5\n0\n2\n65\n66\n7\n-1\n6\n1072693248\n0\n2\n3\ntrue\n6\nfalse\ntrue\ntrue\ntrue\ntrue\n3\ntrue\n6\n7\ntrue\ntrue\n65\nfalse\nfalse\nfalse\nfalse\n3\ntrue\n90\nfalse\ntrue\n90\ntrue\n255\nfalse\nfalse\n6\nfalse\nfalse\ntrue\n0\n'

def run(args,timeout=240):
    p=subprocess.run([str(x) for x in args],cwd=REPO,capture_output=True,timeout=timeout)
    if p.returncode:raise RuntimeError(f'{args[0]} exit {p.returncode}: {p.stdout[-1200:]!r} {p.stderr[-1200:]!r}')
    return p.stdout

def main():
    ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',type=Path,required=True)
    ap.add_argument('--output',type=Path,required=True);ap.add_argument('--javac',default='/usr/lib/jvm/jdk-11/bin/javac')
    ap.add_argument('--java',default='/usr/lib/jvm/jdk-11/bin/java');ap.add_argument('--node',default='node');a=ap.parse_args()
    mag=a.magnolia.resolve(strict=True)
    if a.output.exists():raise FileExistsError(a.output)
    if hashlib.sha256(ORIGINAL.read_bytes()).hexdigest()!=ORIGINAL_SHA:raise ValueError('original parser changed')
    with tempfile.TemporaryDirectory(prefix='flash5-action-stack-') as tmp:
        d=Path(tmp);src=ROOT/'src/com/macromedia/flash';base='com/macromedia/flash/'
        run([a.javac,'--release','8','-g:none','-cp',ROOT/'classes','-d',d,
             *[src/(n+'.java') for n in NAMES],ROOT/'test/Flash5ActionStackTest.java'])
        classes=[d/(base+n+'.class') for n in NAMES]
        for cls,n in zip(classes,NAMES):
            if cls.read_bytes()!=(ROOT/'extension-classes'/(base+n+'.class')).read_bytes():
                raise ValueError('built class differs from persisted extension: '+n)
        cp=str(d)+':'+str(ROOT/'classes');fixture=d/'Flash5ActionStackTest.class'
        jdk=run([a.java,'-Xverify:all','-cp',cp,'Flash5ActionStackTest'])
        includes=','.join(map(str,[*classes,ORIGINAL]))
        native=run([mag,'experiments/tools/applet.oak','run','--entry',fixture,'--class','Flash5ActionStackTest','--include',includes])
        js=d/'stack.js';run([mag,'build','--entry',fixture,'--entry-class','Flash5ActionStackTest','--class-files',includes,'--output',js])
        node=run([a.node,js])
        if (jdk,native,node)!=(EXPECTED,)*3:raise ValueError(f'explicit fixture/JDK/native/Node mismatch: {jdk!r} {native!r} {node!r}')
        result={'feature':'Partial AVM1 ConstantPool, Push, Pop, PushDuplicate and StackSwap in new Java classes',
                'original_sparser_sha256':ORIGINAL_SHA,
                'extension_sha256':{n:hashlib.sha256(cls.read_bytes()).hexdigest() for n,cls in zip(NAMES,classes)},
                'explicit_expectation_jdk_native_node_equal':True,'fixture_output':EXPECTED.decode(),
                'checks':['stack order and typed bit-preserving values',
                          'constant-pool resolution and byte snapshots survive pool replacement',
                          'multi-operand invalid Push leaves stack unchanged',
                          'bounded capacity, underflow, register and malformed input fail closed',
                          'Flash 4 versus 5 version gates and non-ASCII byte'],
                'limitations':['This fixture tests the action state standalone; a separate automatically selected edited Flash action loop is tested independently.',
                  'No bank is attached in this fixture; no object references, text decoding, arithmetic, branches, variables, functions, timelines, display, input or audio.',
                  'Unresolved constants, registers and underflow fail closed; this is not a claim of Flash Player compatibility for malformed input.',
                  'Cumulative logical stack string bytes limited to 65536 and stack depth to caller-supplied 4096.']}
        a.output.write_text(json.dumps(result,indent=2)+'\n')
    print('PASS partial AVM1 Java stack: explicit expectations = JDK = native Magnolia = Node')
if __name__=='__main__':main()
