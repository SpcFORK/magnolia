#!/usr/bin/env python3
"""Compare an experimental AVM2 int-only Java method engine to Ruffle and JVMs.

Builds an owned tiny SWF containing each exact tested instruction sequence and
uses Ruffle's real AVM2 trace output as an independent comparator. No original
SWF, ActionScript source compiler, complete ABC verifier or game is claimed.
"""
import argparse, hashlib, json, os, re, selectors, shutil, signal, struct, subprocess, tempfile, time
from pathlib import Path
ROOT=Path(__file__).resolve().parent; REPO=ROOT.parent
NAMES=('Avm2IntMethod',)
RUFFLE_SHA='2e51bbb0fdb6ba8182e88b2e80c8f1306e2646b8cbcaba8555486f334228a94e'
POOL=[0,2147483647,-2147483648,305419896]
UINTPOOL=[0,1,2147483648,4294967295,305419896,0]
def sha(p): return hashlib.sha256(p.read_bytes()).hexdigest()
def run(args,timeout=240):
    p=subprocess.run([str(x) for x in args],cwd=REPO,capture_output=True,timeout=timeout)
    if p.returncode: raise RuntimeError(f'{args[0]} exit {p.returncode}: {p.stdout[-1600:]!r} {p.stderr[-1600:]!r}')
    return p.stdout

def var(n):
    if n<0 or n>0xffffffff: raise ValueError('bad integer')
    b=[]
    while n>=128:
        b.append((n&127)|128);n>>=7
    return bytes(b+[n])
def tag(kind,data):
    if len(data)<63: return struct.pack('<H',kind<<6|len(data))+data
    return struct.pack('<HI',kind<<6|63,len(data))+data

def swf_for(cases):
    # Minimal ABC46 script. Wrapping scaffolding calls the platform trace
    # function; the expression bytes themselves are exactly those in Java.
    ints=var(len(POOL))+b''.join(var(x & 0xffffffff) for x in POOL[1:])
    uints=var(len(UINTPOOL))+b''.join(var(x) for x in UINTPOOL[1:])
    cp=ints+uints+bytes([1,2,5])+b'trace'+bytes([2,0x16,0,1,2,7,1,1])
    method=bytes([1,0,0,0,0]);meta=b'\0';classes=b'\0';scripts=bytes([1,0,0])
    code=b'\xd0\x30'+b''.join(b'\x5d\x01'+bytes.fromhex(c['code'])[:-1]+b'\x4f\x01\x01' for c in cases)+b'\x47'
    body=bytes([1,0,4,4,0,1])+var(len(code))+code+b'\0\0'
    abc=struct.pack('<HH',16,46)+cp+method+meta+classes+scripts+body
    bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
    rect=int(bits,2).to_bytes(len(bits)//8,'big')
    data=rect+b'\x00\x18\x01\x00'+tag(69,struct.pack('<I',8))+tag(82,b'\0'*5+abc)+tag(1,b'')+tag(0,b'')
    return b'FWS'+bytes([10])+struct.pack('<I',len(data)+8)+data

def has_ruffle_error(data):
    # Equivalent to the old case-insensitive markers, but avoid repeated
    # backtracking on arbitrarily long lines containing many "avm2" tokens.
    lowered=data.lower()
    if any(marker in lowered for marker in (b'verifyerror', b'panic', b'failed to parse')):
        return True
    for line in lowered.split(b'\n'):
        start=line.find(b'avm2')
        if start >= 0 and line.find(b'error', start+4) >= 0:
            return True
    return False

def ruffle_trace(binary,swf,expected,swf_version=10):
    if sha(binary)!=RUFFLE_SHA: raise ValueError('Ruffle executable hash differs')
    xvfb=shutil.which('xvfb-run')
    if not xvfb: raise ValueError('xvfb-run missing')
    env={**os.environ,'LIBGL_ALWAYS_SOFTWARE':'1','RUST_LOG':'avm_trace=info,ruffle_core::context=info','RUST_LOG_STYLE':'never'}
    args=[xvfb,'-a',str(binary),'--no-gui','--storage','memory','--filesystem-access-mode','deny',
          '--tcp-connections','deny','--open-url-mode','deny','--load-behavior','blocking','--width','40','--height','40',str(swf)]
    proc=subprocess.Popen(args,cwd=REPO,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,env=env,start_new_session=True)
    out=b'';lines=[];deadline=time.monotonic()+35
    selector=selectors.DefaultSelector();selector.register(proc.stdout,selectors.EVENT_READ)
    try:
        while time.monotonic()<deadline:
            for key,_ in selector.select(max(0,deadline-time.monotonic())):
                chunk=os.read(key.fd,4096)
                if not chunk: break
                out+=chunk
                if len(out)>100000: raise ValueError('reference output cap exceeded')
            clean=re.sub(rb'\x1b\[[0-9;]*m',b'',out)
            lines=re.findall(rb'avm_trace\s*:\s*(-?\d+)\s*\r?\n',clean)
            if len(lines)>=len(expected): break
            if proc.poll() is not None: break
        values=[int(x) for x in lines]
        if values!=expected: raise ValueError('Ruffle AVM2 trace mismatch: '+repr((values,expected,clean[-3000:])))
        if ('Loaded SWF version '+str(swf_version)).encode() not in clean: raise ValueError('Ruffle did not identify generated SWF')
        if has_ruffle_error(clean): raise ValueError('Ruffle AVM2 reported error')
        return values
    finally:
        selector.close()
        if proc.poll() is None: os.killpg(proc.pid,signal.SIGTERM)
        try: proc.communicate(timeout=4)
        except subprocess.TimeoutExpired:
            os.killpg(proc.pid,signal.SIGKILL);proc.communicate(timeout=4)

def byte_array(b): return ','.join('(byte)'+str(x) for x in b)
def main():
    ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',type=Path,required=True)
    ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True)
    ap.add_argument('--javac',default='/usr/lib/jvm/jdk-11/bin/javac');ap.add_argument('--java',default='/usr/lib/jvm/jdk-11/bin/java');ap.add_argument('--node',default='node')
    a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
    if a.output.exists():raise FileExistsError(a.output)
    cases=json.loads((ROOT/'test/avm2-int-cases.json').read_text())
    if len(cases)!=166 or any(not bytes.fromhex(c['code']).endswith(b'\x48') for c in cases):raise ValueError('invalid test corpus')
    negatives=['', '48','24','25800048','25808080800448','2d0048','2d0448','620448','63012948',
               '29','2a','2b','c5','08','080448','08800048','0801d148','0801620148','0801c20148','0801c30148','2e','2e0048','2e0148','2e800048','50','51','52','73','74','82','83','88','97','c2','c3','c20448','c3800048','c2808080800448','a5','a6','a7','a8','a9','aa','2401240248','24014800','1048', '10','1000','100000', '10faffff240148', '10fcffff240148', '10010000240148', '10030000240148', '10010000ff240148', '11000000240148', '13000000240148', '240011faffff240148', '1002000025800048']
    with tempfile.TemporaryDirectory(prefix='avm2-int-test-') as temp:
        d=Path(temp); movie=d/'int-cases.swf';movie.write_bytes(swf_for(cases))
        expected=[c['expected'] for c in cases];ref=ruffle_trace(ruffle,movie,expected)
        src=ROOT/'src/com/macromedia/flash/Avm2IntMethod.java'
        test=d/'Avm2IntTest.java'; statements=[]
        for c in cases:
            statements.append('b=new byte[]{'+byte_array(bytes.fromhex(c['code']))+'};System.out.println(m.run(b,locals,pool,uintPool,8));System.out.println(m.result());System.out.println(m.resultIsUnsigned());')
        statements.append('b=new byte[]{36,7,72};System.out.println(m.run(b,locals,pool,8));')
        for h in negatives:
            statements.append('b=new byte[]{'+byte_array(bytes.fromhex(h))+'};System.out.println(m.run(b,locals,pool,8));System.out.println(m.result());')
        # uint pool admission is independently bounded and failure-atomic.
        for expression in ('null','new int[0]','new int[4097]','new int[]{1}'):
            statements.append('b=new byte[]{46,1,72};System.out.println(m.run(b,locals,pool,'+expression+',8));System.out.println(m.result());')
        for h in ('2e0048','2e0648','2e800048','2e808080800448'):
            statements.append('b=new byte[]{'+byte_array(bytes.fromhex(h))+'};System.out.println(m.run(b,locals,pool,uintPool,8));System.out.println(m.result());')
        # Setting a local and later failing must not mutate caller state.
        statements.append('b=new byte[]{36,99,(byte)0xd5,(byte)0xff};System.out.println(m.run(b,locals,pool,8));System.out.println(locals[1]);System.out.println(m.result());')
        statements.append('b=new byte[]{(byte)0xc2,1,(byte)0xff};System.out.println(m.run(b,locals,pool,8));System.out.println(locals[1]);System.out.println(m.result());')
        statements.append('b=new byte[]{36,1,36,2,72};System.out.println(m.run(b,locals,pool,1));System.out.println(m.result());')
        for expression in ('null,locals,pool,8','b,null,pool,8','b,locals,null,8',
                           'b,new int[0],pool,8','b,new int[33],pool,8',
                           'b,locals,new int[0],8','b,locals,new int[4097],8',
                           'b,locals,new int[]{1},8','b,locals,pool,0','b,locals,pool,33',
                           'new byte[4097],locals,pool,8'):
            statements.append('System.out.println(m.run('+expression+'));System.out.println(m.result());')
        statements.append('b=new byte[]{36,(byte)255,36,0,(byte)0xa7,72};System.out.println(m.run(b,locals,pool,8));System.out.println(m.result());System.out.println(m.resultIsUnsigned());b=new byte[]{(byte)0xff};System.out.println(m.run(b,locals,pool,8));System.out.println(m.result());System.out.println(m.resultIsUnsigned());')
        # Two loops preserve the previously published unsigned result when the
        # experiment's own 4096-instruction lifetime cap is exhausted. Ruffle
        # is intentionally NOT asked to execute the nonterminating body.
        for h in ('0910fbffff240148','2400d509c201d125b30615f5ffffd148'):
            statements.append('b=new byte[]{'+byte_array(bytes.fromhex(h))+'};System.out.println(m.run(b,locals,pool,uintPool,8));System.out.println(m.result());System.out.println(m.resultIsUnsigned());System.out.println(locals[1]);')
        methods=[]
        for i in range(0,len(statements),10):
            methods.append('static void part'+str(i//10)+'(){'+''.join(statements[i:i+10])+'}')
        test.write_text('import com.macromedia.flash.Avm2IntMethod; public final class Avm2IntTest {static byte[] b;static Avm2IntMethod m=new Avm2IntMethod();static int[] locals={0,0,0,0};static int[] pool={0,2147483647,-2147483648,305419896};static int[] uintPool={0,1,-2147483648,-1,305419896,0};'+''.join(methods)+'public static void main(String[] args){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
        run([a.javac,'--release','8','-g:none','-d',d,src,test])
        cls=d/'com/macromedia/flash/Avm2IntMethod.class'
        if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash/Avm2IntMethod.class').read_bytes():raise ValueError('persisted class differs')
        fixture=d/'Avm2IntTest.class';jdk=run([a.java,'-Xverify:all','-cp',d,'Avm2IntTest'])
        native=run([mag,'experiments/tools/applet.oak','run','--entry',fixture,'--class','Avm2IntTest','--include',cls,'--max-steps','5000000'])
        js=d/'int.js';run([mag,'build','--entry',fixture,'--entry-class','Avm2IntTest','--class-files',cls,'--max-steps','5000000','--output',js]);node=run([a.node,js])
        out=[]
        for c in cases:
            v=c['expected'];bits=v if v<2147483648 else v-4294967296
            out.extend(['true',str(bits),'true' if c.get('unsigned',False) else 'false'])
        out+=['true']
        for _ in negatives:out+=['false','7']
        out+=['false','7']*8
        out+=['false','0','7','false','0','7','false','7']
        out+=['false','7']*11
        out+=['true','-1','true','false','-1','true']
        out+=['false','-1','true','0']*2
        wanted=('\n'.join(out)+'\n').encode()
        if (jdk,native,node)!=(wanted,)*3:raise ValueError(f'JDK/native/Node mismatch: {jdk!r} {native!r} {node!r} expected {wanted!r}')
        report={'scope':'experimental Java class executes exact owned AVM2 integer-only bounded control-flow method expressions; not integrated in original Flash 2/5 player',
                'ruffle_sha256':RUFFLE_SHA,'ruffle_traces':ref,'case_names':[c['name'] for c in cases],
                'same_numeric_values_ruffle_jdk_native_node_equal':True,'negative_cases':len(negatives)+25,
                'unsigned_representation':'unsigned flag and raw 32-bit payload are checked on JDK/native/Node; Ruffle comparison observes numeric traces only, not internal storage tags',
                'method_class_sha256':sha(cls),'case_corpus_sha256':sha(ROOT/'test/avm2-int-cases.json'),'owned_synthetic_swf_sha256':sha(movie),
                'limits':['This is a narrow integer-only execution subset, not an ABC parser, AVM2 verifier, AS3 source compiler or Flash platform.',
                    'Ruffle is an independent player but not original Adobe Flash; synthetic trace scaffolding runs around the exact expression bytes.',
                    'No reference types, general coercion, scope, objects, exceptions, unrestricted loops, method calls, timelines, display, input or audio.',
                    'Canonical U30, stack/locals/code limits and exactly one return value are conservative policy; not a complete AVM2 validity judgement.',
                    'No original Snake, Virus or user SWF method executes; no game playback is shown.']}
        a.output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS AVM2 integer method subset: Ruffle = Java/JDK = native Magnolia = Node')
if __name__=='__main__':main()
