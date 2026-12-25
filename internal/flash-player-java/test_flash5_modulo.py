#!/usr/bin/env python3
"""SWF5 modulo on explicit nonzero-divisor integers: Ruffle and JVMs."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as ref
from test_flash5_extract import integer,push
ROOT=Path(__file__).resolve().parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
PAIRS=[(7,3),(-7,3),(7,-3),(-7,-3),(1,2),(-1,2),(0,7),(-4,2),(4,2),(-4,-2),(4,-2),(-2147483648,-1),(-2147483648,1),(-2147483648,3),(-2147483648,2147483647),(2147483647,-2147483648),(2147483647,65537),(-2147483647,65537),(2147483647,1),(123456789,12345),(-123456789,-12345),(2147483647,2147483647)]
def result(a,b):
 n=abs(a)%abs(b)
 return -n if a<0 else n
def swf():
 actions=b''
 for a,b in PAIRS:actions+=push(integer(a)+integer(b))+b'\x3f\x26'
 # Check sign of zero through 1 / remainder < 0; Ruffle trace string alone
 # cannot distinguish -0 from +0. BitAnd converts the boolean for trace.
 for a,b in [(-4,2),(4,2),(-2147483648,-1),(0,-1)]:
  actions+=push(integer(1)+integer(a)+integer(b))+b'\x3f\x0d'+push(integer(0))+b'\x0f'+push(integer(1))+b'\x60\x26'
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
 data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+ref.tag(12,actions)+ref.tag(1,b'')+ref.tag(0,b'')
 return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',required=True,type=Path);ap.add_argument('--ruffle',required=True,type=Path);ap.add_argument('--output',required=True,type=Path);o=ap.parse_args();mag=o.magnolia.resolve(strict=True);ruffle=o.ruffle.resolve(strict=True)
 if o.output.exists():raise FileExistsError(o.output)
 with tempfile.TemporaryDirectory(prefix='flash5-modulo-') as tmp:
  d=Path(tmp);movie=d/'mod.swf';movie.write_bytes(swf());trace=ref.ruffle_trace(ruffle,movie,[result(a,b) for a,b in PAIRS]+[1,0,1,0],5)
  stmts=[];wanted=[]
  for a,b in PAIRS:
   raw=integer(a)+integer(b);stmts.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply(0x3f,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));')
   v=result(a,b); f=-0.0 if v==0 and a<0 else float(v);bits=struct.unpack('>Q',struct.pack('>d',f))[0];hi=bits>>32;lo=bits&0xffffffff;wanted+=['true','true','1','6',str(hi if hi<0x80000000 else hi-0x100000000),str(lo if lo<0x80000000 else lo-0x100000000)]
  for a,b in [(1,0),(-1,0),(-2147483648,0)]:
   raw=integer(a)+integer(b);stmts.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x3f,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.type(1));System.out.println(s.first(1));');wanted+=['false','2','7',str(a),'7','0']
  for raw,expected in [(b'\x05\x01'+integer(2),['5','1','7','2']),(integer(2)+b'\x05\x01',['7','2','5','1'])]:
   stmts.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x3f,e,0,0));System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.type(1));System.out.println(s.first(1));');wanted+=['false']+expected
  stmts.append('s=new Flash5ActionStack(5,4);System.out.println(s.apply(0x3f,e,0,0));b=new byte[]{7,1,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x3f,e,0,0));System.out.println(s.first(0));b=new byte[]{7,2,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x3f,new byte[]{1},0,1));System.out.println(s.first(0));System.out.println(s.first(1));');wanted+=['false','false','1','false','1','2']
  stmts.append('s=new Flash5ActionStack(4,4);b=new byte[]{1,0,0,0,0,1,0,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x3f,e,0,0));System.out.println(s.size());');wanted+=['false','2']
  fixture=d/'Flash5ModuloTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5ModuloTest{public static void main(String[] args){Flash5ActionStack s;byte[] b;byte[] e={};'+''.join(stmts)+'}}')
  src=ROOT/'src/com/macromedia/flash';ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],fixture]);classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for n,c in zip(NAMES,classes):
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(n+'.class')).read_bytes():raise ValueError('persisted class differs '+n)
  entry=d/'Flash5ModuloTest.class';inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5ModuloTest']);native=ref.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5ModuloTest','--include',inc]);js=d/'test.js';ref.run([mag,'build','--entry',entry,'--entry-class','Flash5ModuloTest','--class-files',inc,'--output',js]);node=ref.run(['node',js]);expected=('\n'.join(wanted)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'JDK={jdk!r} native={native!r} Node={node!r} want={expected!r}')
  report={'scope':'SWF5 Modulo on explicit ActionPush signed integers with nonzero divisor', 'cases':len(PAIRS),'negative_zero_reference_checks':4,'ruffle_sha256':ref.RUFFLE_SHA,'synthetic_swf_sha256':ref.sha(movie),'java_class_sha256':ref.sha(classes[0]),'traces':trace,'same_ruffle_jdk_native_node':True,'representation':'JVM targets check exact IEEE double bits, including negative zero. Ruffle checks sign of zero via reciprocal/less-than.', 'controls':['zero divisor, wrong operands, stack underflow, nonempty payload and SWF4 refuse atomically', 'extreme signed input and -2147483648 % -1 checked'], 'limitations':['No divide-by-zero NaN, general numeric ToNumber coercion, float/double input, chained arithmetic or broader AVM1 behavior.', 'Ruffle is not Adobe Flash Player; generated owned SWF, not full movie playback.']}
  o.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS Flash 5 modulo integer subset: Ruffle = JDK = native = Node')
if __name__=='__main__':main()
