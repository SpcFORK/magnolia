#!/usr/bin/env python3
"""Check bounded Flash 5 primitive logical actions on JDK/native/Node."""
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
EXPECTED=b'true\ntrue\n5\n1\ntrue\ntrue\n5\n1\ntrue\ntrue\n5\n1\ntrue\ntrue\n5\n0\ntrue\ntrue\n5\n1\ntrue\ntrue\n5\n1\ntrue\ntrue\n5\n0\ntrue\ntrue\n5\n1\ntrue\ntrue\n5\n1\ntrue\ntrue\n5\n0\ntrue\ntrue\n1\n5\n0\ntrue\ntrue\n1\n5\n0\ntrue\ntrue\n1\n5\n0\ntrue\ntrue\n1\n5\n1\ntrue\ntrue\n1\n5\n0\ntrue\ntrue\n1\n5\n1\ntrue\ntrue\n1\n5\n1\ntrue\ntrue\n1\n5\n1\ntrue\nfalse\n2\n65\n1\nfalse\nfalse\ntrue\nfalse\n1\n'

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
             *[src/(n+'.java') for n in NAMES],ROOT/'test/Flash5LogicTest.java'])
        classes=[d/(base+n+'.class') for n in NAMES]
        for cls,n in zip(classes,NAMES):
            if cls.read_bytes()!=(ROOT/'extension-classes'/(base+n+'.class')).read_bytes():
                raise ValueError('built class differs from persisted extension: '+n)
        cp=str(d)+':'+str(ROOT/'classes');fixture=d/'Flash5LogicTest.class'
        jdk=run([a.java,'-Xverify:all','-cp',cp,'Flash5LogicTest'])
        includes=','.join(map(str,[*classes,ORIGINAL]))
        native=run([mag,'experiments/tools/applet.oak','run','--entry',fixture,'--class','Flash5LogicTest','--include',includes])
        js=d/'stack.js';run([mag,'build','--entry',fixture,'--entry-class','Flash5LogicTest','--class-files',includes,'--output',js])
        node=run([a.node,js])
        if (jdk,native,node)!=(EXPECTED,)*3:raise ValueError(f'explicit fixture/JDK/native/Node mismatch: {jdk!r} {native!r} {node!r}')
        result={'feature':'Bounded primitive-only Flash 5 AVM1 And, Or and Not in Java player classes',
                'original_sparser_sha256':ORIGINAL_SHA,
                'extension_sha256':{n:hashlib.sha256(cls.read_bytes()).hexdigest() for n,cls in zip(NAMES,classes)},
                'explicit_expectation_jdk_native_node_equal':True,'fixture_output':EXPECTED.decode(),
                'checks':['null, undefined, integer and IEEE float/double zeros, NaNs and infinities',
                          'all boolean And/Or truth-table cases',
                          'underflow, unsupported string, nonempty payload and SWF 4 refuse without changing the stack'],
                'references':['SWF specification ActionAnd/Or/Not', 'Ruffle AVM1 as_bool and action logic'],
                'limitations':['Tests encode stated expectations, not a differential against a running historical Flash 5 player.',
                  'String and object coercion and SWF 4 numeric results are not implemented; unsupported operands fail closed.',
                  'No variables, branches, functions, timeline, rendering, input or audio.']}
        a.output.write_text(json.dumps(result,indent=2)+'\n')
    print('PASS bounded Java primitive logic: explicit expectations = JDK = native Magnolia = Node')
if __name__=='__main__':main()
