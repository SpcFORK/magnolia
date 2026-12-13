#!/usr/bin/env python3
"""SWF5 bounded arithmetic between represented Booleans and numeric values."""
import argparse,json,math,struct,tempfile
from pathlib import Path
import test_avm2_int as r
import test_flash5_number_compare as n
from test_flash5_extract import integer,push
ROOT=Path(__file__).resolve().parent;NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
B0=(b'\x05\x00',0.0);B1=(b'\x05\x01',1.0)
I=lambda x:(integer(x),float(x))
F=lambda x:(n.fbits(x),n.fval(x))
D=lambda x:(n.dbits(x),n.dval(x))
PAIRS=[(B0,B1),(B1,B1),(B1,I(2)),(I(-7),B1),(B0,I(-4)),(I(-4),B1),(B1,F(0x3fc00000)),(F(0xbf000000),B1),(B1,D(0x3fb999999999999a)),(D(0x8000000000000000),B1),(B0,D(0x3ff0000000000000)),(I(2147483647),B1)]
OPS=(10,11,12,13,71)
def value(op,a,b):
 x,y=a[1],b[1]
 return x+y if op in (10,71) else x-y if op==11 else x*y if op==12 else x/y
CASES=[(op,a,b,value(op,a,b)) for op in OPS for a,b in PAIRS]
def bits(v):return struct.unpack('>Q',struct.pack('>d',v))[0]
def swf():
 actions=b''.join(push(a[0]+b[0])+bytes([op])+push(n.dbits(bits(v)))+b'\x49'+push(integer(1))+b'\x60\x26' for op,a,b,v in CASES)+b'\0';box='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');box+='0'*(-len(box)%8);data=int(box,2).to_bytes(len(box)//8,'big')+b'\x00\x18\x01\x00'+r.tag(12,actions)+r.tag(1,b'')+r.tag(0,b'');return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory() as tmp:
  d=Path(tmp);movie=d/'bool-arith.swf';movie.write_bytes(swf());r.ruffle_trace(ruffle,movie,[1]*len(CASES),5);st=[];want=[]
  for op,x,y,v in CASES:
   z=bits(v);st.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(x[0]+y[0])+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));');want+=['true','true','1','6',str(n.signed(z>>32)),str(n.signed(z&0xffffffff))]
  bad=[(13,B1[0]+B0[0]),(13,I(2)[0]+B0[0]),(10,B1[0]+b'\x02'),(71,B1[0]+b'\x03'),(12,B1[0]+b'\x00x\x00'),(11,B1[0]+n.fbits(0x7fc00001)),(10,B1[0]+n.dbits(0x7ff0000000000000))]
  for op,raw in bad:
   st.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(raw)+'};s.apply(150,b,0,b.length);System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.type(1));');want+=['false','2','5' if raw[:1]==b'\x05' else '7','1' if raw[:1]==b'\x05' else '2',str(raw[2] if raw[:1]==b'\x05' else raw[5])]
  # wrong-length action and underflow do not consume inputs
  st.append('s=new Flash5ActionStack(5,4);b=new byte[]{5,1,7,2,0,0,0};s.apply(150,b,0,b.length);System.out.println(s.apply(10,b,0,1));System.out.println(s.size());s.apply(23,e,0,0);System.out.println(s.apply(10,e,0,0));System.out.println(s.size());');want+=['false','2','false','1']
  st.append('s=new Flash5ActionStack(4,4);b=new byte[]{1,0,0,0,0,1,0,0,(byte)128,63};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(10,e,0,0));System.out.println(s.size());');want+=['true','false','2']
  methods=['static void part'+str(i//8)+'(){Flash5ActionStack s;byte[] b;byte[] e={};'+''.join(st[i:i+8])+'}' for i in range(0,len(st),8)];f=d/'Flash5BooleanArithmeticTest.java';f.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5BooleanArithmeticTest{'+''.join(methods)+'public static void main(String[] args){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(x+'.java') for x in NAMES],f]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in NAMES]
  for x,c in zip(NAMES,classes):
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(x+'.class')).read_bytes():raise ValueError('class differs '+x)
  inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));entry=d/'Flash5BooleanArithmeticTest.class';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5BooleanArithmeticTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5BooleanArithmeticTest','--include',inc,'--max-steps','5000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Flash5BooleanArithmeticTest','--class-files',inc,'--max-steps','5000000','--output',js],timeout=600);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} node={node!r} wanted={expected!r}')
  a.output.write_text(json.dumps({'scope':'SWF5 Add/Subtract/Multiply/Divide/Add2 on represented finite Boolean/int/float/double, finite results and nonzero divisor','cases':len(CASES),'atomic_refusals':len(bad)+3,'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(movie),'limits':['Ruffle numeric equality check does not distinguish signed zero; JDK/native/Node additionally check raw binary64 bits.','No general string/object/null/undefined coercion, NaN, infinity, or zero divisor; SWF4 refused.','Synthetic wrapper, not full player.']},indent=2)+'\n')
 print('PASS Flash5 Boolean arithmetic: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
