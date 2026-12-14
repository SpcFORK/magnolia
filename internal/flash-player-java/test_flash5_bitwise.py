#!/usr/bin/env python3
"""Compare narrow AVM1 bitwise Java actions with independently executed Ruffle."""
import argparse, hashlib, json, struct, tempfile
from pathlib import Path
import test_avm2_int as ref
ROOT=Path(__file__).resolve().parent; REPO=ROOT.parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
PARSER=ROOT/'classes/com/macromedia/flash/SParser.class'
CASES=[('and',0x60,0x78,0x0f,8),('or',0x61,0x70,0x0f,127),('xor',0x62,0x78,0x0f,119),
       ('and_sign',0x60,-1,-2147483648,-2147483648),('or_sign',0x61,-2147483648,1,-2147483647),
       ('left',0x63,1,31,-2147483648),('left_mask',0x63,1,33,2),
       ('left_negative_count',0x63,1,-1,-2147483648),('right',0x64,-128,3,-16),
       ('right_mask',0x64,-128,33,-64),('right_negative_count',0x64,-128,-1,-1),
       ('unsigned_zero',0x65,0,0,0),('unsigned_minus_one_zero',0x65,-1,0,4294967295),
       ('unsigned_minus_one_one',0x65,-1,1,2147483647),('unsigned_min_zero',0x65,-2147483648,0,2147483648),
       ('unsigned_count_mask',0x65,-1,32,4294967295),('unsigned_negative_count',0x65,-1,-1,1),
       ('unsigned_exact_low_bits',0x65,-2147483647,0,2147483649)]
def run(args,timeout=240):
    import subprocess
    p=subprocess.run([str(x) for x in args],cwd=REPO,capture_output=True,timeout=timeout)
    if p.returncode:raise RuntimeError(f'{args[0]} exited {p.returncode}: {p.stdout[-1500:]!r} {p.stderr[-1500:]!r}')
    return p.stdout
def payload(a,b):return b'\x07'+struct.pack('<i',a)+b'\x07'+struct.pack('<i',b)
def swf():
    actions=b''
    for _,op,a,b,_ in CASES:
        raw=payload(a,b);actions+=b'\x96'+struct.pack('<H',len(raw))+raw+bytes([op,0x26])
    actions+=b'\0'
    bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
    data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+ref.tag(12,actions)+ref.tag(1,b'')+ref.tag(0,b'')
    return b'FWS\x05'+struct.pack('<I',len(data)+8)+data

def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--magnolia',type=Path,required=True)
    p.add_argument('--ruffle',type=Path,required=True);p.add_argument('--output',type=Path,required=True)
    p.add_argument('--javac',default='/usr/lib/jvm/jdk-11/bin/javac');p.add_argument('--java',default='/usr/lib/jvm/jdk-11/bin/java')
    a=p.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
    if a.output.exists():raise FileExistsError(a.output)
    with tempfile.TemporaryDirectory(prefix='flash5-bitwise-') as temp:
        d=Path(temp);movie=d/'bits.swf';movie.write_bytes(swf())
        expected=[case[-1] for case in CASES]
        traces=ref.ruffle_trace(ruffle,movie,expected,5)
        statements=[]
        for name,op,left,right,out in CASES:
            raw=payload(left,right)
            statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply('+str(op)+',empty,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));')
        statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{7,1,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x60,empty,0,0));System.out.println(s.size());System.out.println(s.first(0));')
        statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{0,65,0,7,2,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x61,empty,0,0));System.out.println(s.size());System.out.println(s.stringByte(0,0));System.out.println(s.first(1));')
        statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{7,1,0,0,0,7,2,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x63,new byte[]{1},0,1));System.out.println(s.apply(0x66,empty,0,0));System.out.println(s.size());System.out.println(s.first(0));System.out.println(s.first(1));')
        statements.append('s=new Flash5ActionStack(4,4);b=new byte[]{1,0,0,0,0,1,0,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x60,empty,0,0));System.out.println(s.size());')
        statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{0,65,0,7,0,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x65,empty,0,0));System.out.println(s.size());System.out.println(s.stringByte(0,0));')
        statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{7,(byte)255,(byte)255,(byte)255,(byte)255,7,0,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x65,empty,0,0));System.out.println(s.apply(0x12,empty,0,0));System.out.println(s.type(0));System.out.println(s.first(0));')
        statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{7,0,0,0,0,7,0,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x65,empty,0,0));System.out.println(s.apply(0x12,empty,0,0));System.out.println(s.type(0));System.out.println(s.first(0));')
        fixture=d/'Flash5BitwiseTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5BitwiseTest{public static void main(String[] args){Flash5ActionStack s;byte[] b;byte[] empty={};'+''.join(statements)+'}}')
        src=ROOT/'src/com/macromedia/flash';run([a.javac,'--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],fixture])
        classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
        for name,cls in zip(NAMES,classes):
            if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(name+'.class')).read_bytes():raise ValueError('persisted class differs: '+name)
        mainclass=d/'Flash5BitwiseTest.class';includes=','.join(map(str,[*classes,PARSER]))
        jdk=run([a.java,'-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5BitwiseTest'])
        native=run([mag,'experiments/tools/applet.oak','run','--entry',mainclass,'--class','Flash5BitwiseTest','--include',includes])
        js=d/'bitwise.js';run([mag,'build','--entry',mainclass,'--entry-class','Flash5BitwiseTest','--class-files',includes,'--output',js]);node=run(['node',js])
        wanted=[]
        for _,op,_,_,val in CASES:
            if op==0x65:
                bits=struct.unpack('>Q',struct.pack('>d',float(val)))[0]
                high,low=bits>>32,bits&0xffffffff
                if high>=2147483648:high-=4294967296
                if low>=2147483648:low-=4294967296
                wanted+=['true','true','1','6',str(high),str(low)]
            else:wanted+=['true','true','1','7',str(val),'0']
        wanted+=['false','1','1','false','2','65','2','false','false','2','1','2','false','2']
        wanted+=['false','2','65','true','true','5','0','true','true','5','1']
        out=('\n'.join(wanted)+'\n').encode()
        if (jdk,native,node)!=(out,)*3:raise ValueError(f'JDK/native/Node mismatch {jdk!r} {native!r} {node!r} expected {out!r}')
        report={'scope':'integer-typed-only SWF 5 AVM1 bitwise actions; standalone Java player state, not playback',
                'ruffle_sha256':ref.RUFFLE_SHA,'synthetic_swf_sha256':ref.sha(movie),
                'same_values_ruffle_jdk_native_node':True,'cases':[x[0] for x in CASES],'traces':traces,
                'java_class_sha256':ref.sha(classes[0]),
                'safety':['underflow, string operand (including URShift), nonempty payload, unknown action and SWF 4 refuse atomically',
                          'unsigned zero and nonzero results feed existing primitive Not correctly'],
                'representation':'unsigned-right-shift emits exact IEEE-754 double bits; raw bits checked against independently computed Python packing',
                'limits':['Operands must be represented ActionPush integer values; general AVM1 ToInt32/ToUint32 coercion is absent.',
                          'Ruffle is an independent implementation, not historical Adobe Flash.',
                          'No variables, functions, display, input, sound, or original game playback.']}
        a.output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS Flash 5 integer bitwise: Ruffle = JDK = Magnolia native = Node')
if __name__=='__main__':main()
