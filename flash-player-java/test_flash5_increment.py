#!/usr/bin/env python3
"""Compare SWF5 Increment/Decrement on integer Push operands with Ruffle."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as ref
ROOT=Path(__file__).resolve().parent; REPO=ROOT.parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
CASES=[('inc_zero',0x50,0,1),('dec_zero',0x51,0,-1),('inc_negative_one',0x50,-1,0),('dec_one',0x51,1,0),('inc_positive',0x50,42,43),('dec_negative',0x51,-42,-43),('inc_max',0x50,2147483647,2147483648),('dec_min',0x51,-2147483648,-2147483649),('inc_min',0x50,-2147483648,-2147483647),('dec_max',0x51,2147483647,2147483646),('dec_near_min',0x51,-2147483647,-2147483648),('inc_large',0x50,123456789,123456790),('dec_large',0x51,-123456789,-123456790)]
def payload(n):return b'\x07'+struct.pack('<i',n)
def swf():
 actions=b''
 for _,op,n,_ in CASES:
  raw=payload(n);actions+=b'\x96'+struct.pack('<H',len(raw))+raw+bytes([op,0x26])
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
 data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+ref.tag(12,actions)+ref.tag(1,b'')+ref.tag(0,b'')
 return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def main():
 a=argparse.ArgumentParser(description=__doc__);a.add_argument('--magnolia',required=True,type=Path);a.add_argument('--ruffle',required=True,type=Path);a.add_argument('--output',required=True,type=Path);o=a.parse_args();mag=o.magnolia.resolve(strict=True);ruffle=o.ruffle.resolve(strict=True)
 if o.output.exists():raise FileExistsError(o.output)
 with tempfile.TemporaryDirectory(prefix='flash5-inc-') as tmp:
  d=Path(tmp);movie=d/'increment.swf';movie.write_bytes(swf());traces=ref.ruffle_trace(ruffle,movie,[c[-1] for c in CASES],5)
  statements=[]
  for _,op,n,_ in CASES:
   b=payload(n);statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(b)+'};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply('+str(op)+',empty,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));')
  statements += [
   's=new Flash5ActionStack(5,4);System.out.println(s.apply(0x50,empty,0,0));System.out.println(s.size());',
   's=new Flash5ActionStack(5,4);b=new byte[]{0,65,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x51,empty,0,0));System.out.println(s.size());System.out.println(s.stringByte(0,0));',
   's=new Flash5ActionStack(5,4);b=new byte[]{7,1,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x50,new byte[]{1},0,1));System.out.println(s.type(0));System.out.println(s.first(0));',
   's=new Flash5ActionStack(4,4);b=new byte[]{1,0,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x51,empty,0,0));System.out.println(s.size());System.out.println(s.type(0));',
   's=new Flash5ActionStack(5,4);b=new byte[]{1,0,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x50,empty,0,0));System.out.println(s.type(0));System.out.println(s.first(0));',
   's=new Flash5ActionStack(5,4);b=new byte[]{5,1};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x51,empty,0,0));System.out.println(s.type(0));System.out.println(s.first(0));',
   's=new Flash5ActionStack(5,4);b=new byte[]{7,1,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x50,empty,0,0));System.out.println(s.apply(0x51,empty,0,0));System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));',
   's=new Flash5ActionStack(5,4);b=new byte[]{7,(byte)255,(byte)255,(byte)255,(byte)255};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x50,empty,0,0));System.out.println(s.apply(0x12,empty,0,0));System.out.println(s.type(0));System.out.println(s.first(0));'
  ]
  fixture=d/'Flash5IncrementTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5IncrementTest{public static void main(String[] args){Flash5ActionStack s;byte[] b;byte[] empty={};'+''.join(statements)+'}}')
  src=ROOT/'src/com/macromedia/flash';ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],fixture])
  classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for n,cl in zip(NAMES,classes):
   if cl.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(n+'.class')).read_bytes():raise AssertionError('class differs '+n)
  mainclass=d/'Flash5IncrementTest.class';includes=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']))
  jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5IncrementTest']);native=ref.run([mag,'experiments/tools/applet.oak','run','--entry',mainclass,'--class','Flash5IncrementTest','--include',includes]);js=d/'inc.js';ref.run([mag,'build','--entry',mainclass,'--entry-class','Flash5IncrementTest','--class-files',includes,'--output',js]);node=ref.run(['node',js])
  wanted=[]
  for _,_,_,n in CASES:
   bits=struct.unpack('>Q',struct.pack('>d',float(n)))[0];high=bits>>32;low=bits&0xffffffff
   wanted+=['true','true','1','6',str(high if high<0x80000000 else high-0x100000000),str(low if low<0x80000000 else low-0x100000000)]
  wanted+=['false','0','false','1','65','false','7','1','false','1','1','false','1','0','false','5','1','true','false','6','1073741824','0','true','true','5','1']
  expect=('\n'.join(wanted)+'\n').encode()
  if (jdk,native,node)!=(expect,)*3:raise AssertionError(f'JDK/native/Node mismatch {jdk!r} {native!r} {node!r} expected {expect!r}')
  report={'scope':'SWF5 ActionIncrement/ActionDecrement only on explicit integer Push operands in standalone Java stack', 'cases':[c[0] for c in CASES],'traces':traces,'same_numeric_values_ruffle_jdk_native_node':True,'ruffle_sha256':ref.RUFFLE_SHA,'synthetic_swf_sha256':ref.sha(movie),'java_class_sha256':ref.sha(classes[0]),
   'representation':'exact IEEE-754 double bits are separately checked with Python for all integer results including 2147483648 and -2147483649',
   'safety':['underflow, unsupported string/float/boolean and a repeated action on the resulting double, nonempty payload and SWF4 refuse without visible mutation','incremented zero can feed primitive Not'],
   'limitations':['Only integer-typed Push inputs; general AVM1 ToNumber coercion, subsequent floating-point arithmetic and full AVM1 are absent.','Ruffle is not Adobe Flash; owned synthetic SWF only. No original movie playback.']}
  o.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS Flash 5 integer Increment/Decrement: Ruffle = JDK = native = Node')
if __name__=='__main__':main()
