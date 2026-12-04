#!/usr/bin/env python3
"""Independent SWF5 numeric arithmetic and failure-atomicity differential."""
import argparse,json,math,struct,tempfile
from pathlib import Path
import test_avm2_int as ref
import test_flash5_number_compare as n
from test_flash5_extract import integer,push
ROOT=Path(__file__).resolve().parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
I=lambda v:('i',v)
F=lambda v:('f',v)
D=lambda v:('d',v)
P=[(I(7),I(3)),(I(-7),I(2)),(I(-2147483648),I(2147483647)),(F(0x3fc00000),I(2)),(I(100),D(0x3fb999999999999a)),(D(0x8000000000000000),I(4)),(F(1),D(0x3ff0000000000000))]
CASES=[]
for op in (10,11,12,13,71):
 for a,b in P:
  x=n.num(*a)[1];y=n.num(*b)[1]
  z=(x+y if op in (10,71) else x-y if op==11 else x*y if op==12 else x/y)
  CASES.append((op,a,b,z))
def dbits(v):return struct.unpack('>Q',struct.pack('>d',v))[0]
def swf(cases):
 actions=b''
 for op,a,b,z in cases:
  actions+=push(n.num(*a)[0]+n.num(*b)[0])+bytes([op])+push(n.dbits(dbits(z)))+b'\x49'+push(integer(1))+b'\x60\x26'
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
 data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+ref.tag(12,actions)+ref.tag(1,b'')+ref.tag(0,b'')
 return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);o=ap.parse_args();mag=o.magnolia.resolve(strict=True);ruffle=o.ruffle.resolve(strict=True)
 if o.output.exists():raise FileExistsError(o.output)
 with tempfile.TemporaryDirectory() as tmp:
  d=Path(tmp);movie=d/'arithmetic.swf';movie.write_bytes(swf(CASES));traces=ref.ruffle_trace(ruffle,movie,[1]*len(CASES),5)
  statements=[];wanted=[]
  for op,a,b,z in CASES:
   raw=n.num(*a)[0]+n.num(*b)[0];bits=dbits(z)
   statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));')
   wanted+=['true','true','1','6',str(n.signed(bits>>32)),str(n.signed(bits&0xffffffff))]
  bads=[(13,I(1),I(0)),(13,I(1),D(0x8000000000000000)),(12,D(0x7fefffffffffffff),I(2)),(10,D(0x7ff0000000000000),I(1)),(11,I(1),D(0x7ff8000000000001)),(71,F(0xff800001),I(1))]
  for op,a,b in bads:
   raw=n.num(*a)[0]+n.num(*b)[0];statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};s.apply(150,b,0,b.length);System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));System.out.println(s.type(1));System.out.println(s.first(1));System.out.println(s.second(1));');wanted+=['false','2']+n.fields(a)+n.fields(b)
  # Version gate, underflow, nonempty payload, wrong type; verify no consumption.
  statements.append('s=new Flash5ActionStack(4,4);b=new byte[]{'+ref.byte_array(n.fbits(0x3f800000)+n.fbits(0x40000000))+'};s.apply(150,b,0,b.length);System.out.println(s.apply(10,e,0,0));System.out.println(s.size());s=new Flash5ActionStack(5,4);System.out.println(s.apply(10,e,0,0));System.out.println(s.size());b=new byte[]{'+ref.byte_array(integer(1)+b'\x00x\x00')+'};s.apply(150,b,0,b.length);System.out.println(s.apply(10,e,0,0));System.out.println(s.size());System.out.println(s.apply(10,b,0,1));System.out.println(s.size());');wanted+=['false','2','false','0','false','2','false','2']
  methods=['static void part'+str(i//8)+'(){Flash5ActionStack s;byte[] b;byte[] e={};'+''.join(statements[i:i+8])+'}' for i in range(0,len(statements),8)]
  fixture=d/'Flash5ArithmeticTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5ArithmeticTest{'+''.join(methods)+'public static void main(String[] args){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(x+'.java') for x in NAMES],fixture]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in NAMES]
  for x,c in zip(NAMES,classes):
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(x+'.class')).read_bytes():raise ValueError('persisted class differs '+x)
  inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));entry=d/'Flash5ArithmeticTest.class';jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5ArithmeticTest']);native=ref.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5ArithmeticTest','--include',inc,'--max-steps','5000000']);js=d/'test.js';ref.run([mag,'build','--entry',entry,'--entry-class','Flash5ArithmeticTest','--class-files',inc,'--max-steps','5000000','--output',js]);node=ref.run(['node',js]);want=('\n'.join(wanted)+'\n').encode()
  if (jdk,native,node)!=(want,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} wanted={want!r}')
  o.output.write_text(json.dumps({'scope':'opt-in SWF5 numeric Add, Subtract, Multiply, Divide, Add2; represented finite int/float/double with finite result and nonzero divisor','cases':len(CASES),'atomic_refusals':len(bads)+4,'ruffle_sha256':ref.RUFFLE_SHA,'synthetic_swf_sha256':ref.sha(movie),'same_ruffle_jdk_native_node':True,'limits':['Ruffle compares numeric equality, not signed zero bit; JDK/native/Node compare exact bits.','No AVM1 general coercion, strings, NaN, infinity or zero division; SWF4 refused.','Synthetic cases, not original player playback.']},indent=2)+'\n')
 print('PASS SWF5 bounded arithmetic: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
