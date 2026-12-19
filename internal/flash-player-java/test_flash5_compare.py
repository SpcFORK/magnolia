#!/usr/bin/env python3
"""SWF5 numeric Less2 and Equals2 on explicit ints: independent Ruffle and JVMs."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as ref
from test_flash5_extract import integer,push
ROOT=Path(__file__).resolve().parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
PAIRS=[(-2147483648,2147483647),(2147483647,-2147483648),(-2147483648,-2147483648),(2147483647,2147483647),(-1,0),(0,-1),(0,0),(1,0),(0,1),(-7,3),(3,-7),(-7,-7),(42,43),(43,42),(123456789,123456789),(123456789,-123456789)]
CASES=[(op,a,b) for op in (0x48,0x49) for a,b in PAIRS]
def expected(op,a,b):return int(a<b if op==0x48 else a==b)
def swf():
 actions=b''
 for op,a,b in CASES:actions+=push(integer(a)+integer(b))+bytes([op])+push(integer(1))+b'\x60\x26'
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
 data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+ref.tag(12,actions)+ref.tag(1,b'')+ref.tag(0,b'')
 return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);o=ap.parse_args();mag=o.magnolia.resolve(strict=True);ruffle=o.ruffle.resolve(strict=True)
 if o.output.exists():raise FileExistsError(o.output)
 with tempfile.TemporaryDirectory(prefix='flash5-compare-') as tmp:
  d=Path(tmp);movie=d/'comparison.swf';movie.write_bytes(swf());traces=ref.ruffle_trace(ruffle,movie,[expected(*c) for c in CASES],5)
  statements=[];wanted=[]
  for op,a,b in CASES:
   raw=integer(a)+integer(b);statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));');wanted+=['true','true','1','5',str(expected(op,a,b)),'0']
  for op in (0x48,0x49):
   for raw,check in [(b'\x00A\x00'+integer(2),['0','0','7','2'])]:
    statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};s.apply(0x96,b,0,b.length);System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.type(1));System.out.println(s.first(1));');wanted+=['false','2']+check
   statements.append('s=new Flash5ActionStack(5,4);System.out.println(s.apply('+str(op)+',e,0,0));b=new byte[]{7,1,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.first(0));b=new byte[]{7,2,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply('+str(op)+',new byte[]{1},0,1));System.out.println(s.first(0));System.out.println(s.first(1));');wanted+=['false','false','1','1','false','1','2']
   statements.append('s=new Flash5ActionStack(4,4);b=new byte[]{1,0,0,0,0,1,0,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());');wanted+=['false','2']
  # Booleans produced by comparison feed the existing Not/And implementation.
  statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{7,1,0,0,0,7,2,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x48,e,0,0));System.out.println(s.apply(0x12,e,0,0));System.out.println(s.type(0));System.out.println(s.first(0));');wanted+=['true','true','5','0']
  methods=[]
  for start in range(0,len(statements),10):methods.append('static void part'+str(start//10)+'(){Flash5ActionStack s;byte[] b;byte[] e={};'+''.join(statements[start:start+10])+'}')
  fixture=d/'Flash5CompareTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5CompareTest{'+''.join(methods)+'public static void main(String[] args){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],fixture]);classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for n,c in zip(NAMES,classes):
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(n+'.class')).read_bytes():raise ValueError('persisted class differs '+n)
  entry=d/'Flash5CompareTest.class';inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5CompareTest']);native=ref.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5CompareTest','--include',inc]);js=d/'test.js';ref.run([mag,'build','--entry',entry,'--entry-class','Flash5CompareTest','--class-files',inc,'--output',js]);node=ref.run(['node',js]);want=('\n'.join(wanted)+'\n').encode()
  if (jdk,native,node)!=(want,)*3:raise ValueError(f'JDK={jdk!r} native={native!r} Node={node!r} wanted={want!r}')
  report={'scope':'SWF5 Less2 and Equals2 on explicit integer ActionPush operands only','cases':len(CASES),'ruffle_sha256':ref.RUFFLE_SHA,'synthetic_swf_sha256':ref.sha(movie),'java_class_sha256':ref.sha(classes[0]),'traces':traces,'same_values_ruffle_jdk_native_node':True, 'reference':'Ruffle booleans converted to 0/1 with AVM1 BitAnd; Java types separately checked as booleans.', 'controls':['wrong types, SWF4, underflow, nonempty payload refuse without stack mutation','result composes with existing Boolean Not'], 'limits':['No general AVM1 abstract relational/equality comparison, string comparison, object coercion, floats, NaN or signed-zero distinction.', 'Ruffle is not Adobe Flash; synthetic owned SWF, not original full playback.']}
  o.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS SWF5 integer Less2/Equals2: Ruffle = JDK = Magnolia native = Node')
if __name__=='__main__':main()
