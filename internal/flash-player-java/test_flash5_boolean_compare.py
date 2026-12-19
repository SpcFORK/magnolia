#!/usr/bin/env python3
"""SWF5 Boolean/numeric Less2 and Equals2, not general coercion."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as r
import test_flash5_number_compare as n
from test_flash5_extract import integer,push
ROOT=Path(__file__).resolve().parent;NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
B0=(b'\x05\x00',0);B1=(b'\x05\x01',1)
NUM=[(integer(-1),-1),(integer(0),0),(integer(1),1),(integer(2),2),(n.fbits(0x80000000),-0.0),(n.fbits(0x3f800000),1.0),(n.dbits(0x3fe0000000000000),0.5),(n.dbits(0x7ff0000000000000),float('inf'))]
PAIRS=[(a,b) for a in (B0,B1) for b in (B0,B1,*NUM)]+[(b,a) for a in (B0,B1) for b in NUM]
CASES=[(op,a,b) for op in (0x48,0x49) for a,b in PAIRS]
def result(op,a,b):return int(a[1]<b[1] if op==0x48 else a[1]==b[1])
def swf():
 actions=b''.join(push(a[0]+b[0])+bytes([op])+push(integer(1))+b'\x60\x26' for op,a,b in CASES)+b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8);data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+r.tag(12,actions)+r.tag(1,b'')+r.tag(0,b'');return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory() as tmp:
  d=Path(tmp);movie=d/'bool.swf';movie.write_bytes(swf());r.ruffle_trace(ruffle,movie,[result(*c) for c in CASES],5);st=[];want=[]
  for op,x,y in CASES:
   st.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(x[0]+y[0])+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));');want+=['true','true','1','5',str(result(op,x,y))]
  # Boolean plus unsupported null, undefined, string, and NaN still refuse
  # without consuming either value; arithmetic Boolean stays unsupported.
  for op in (0x48,0x49,0x0a):
   for raw in (b'\x02',b'\x03',b'\x00x\x00',n.fbits(0x7fc00001)):
    st.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(B1[0]+raw)+'};s.apply(150,b,0,b.length);System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));');want+=['false','2','5','1']
  st.append('s=new Flash5ActionStack(4,4);b=new byte[]{1,0,0,0,0,1,0,0,0,0};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(73,e,0,0));System.out.println(s.size());');want+=['true','false','2']
  methods=['static void part'+str(i//8)+'(){Flash5ActionStack s;byte[] b;byte[] e={};'+''.join(st[i:i+8])+'}' for i in range(0,len(st),8)]
  f=d/'Flash5BooleanCompareTest.java';f.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5BooleanCompareTest{'+''.join(methods)+'public static void main(String[] args){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(x+'.java') for x in NAMES],f]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in NAMES]
  for x,c in zip(NAMES,classes):
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(x+'.class')).read_bytes():raise ValueError('class differs '+x)
  inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));entry=d/'Flash5BooleanCompareTest.class';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5BooleanCompareTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5BooleanCompareTest','--include',inc,'--max-steps','5000000']);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Flash5BooleanCompareTest','--class-files',inc,'--max-steps','5000000','--output',js]);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch {jdk!r} {native!r} {node!r} wanted {expected!r}')
  a.output.write_text(json.dumps({'scope':'SWF5 Less2 and Equals2 between represented Boolean and Boolean/int/float/double, except NaN','cases':len(CASES),'atomic_refusals':13,'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(movie),'limits':['Ruffle trace uses BitAnd to represent result as integer; JDK/native/Node inspect Boolean type.','Null/undefined/string/object comparisons and NaN remain refused; finite Boolean arithmetic is covered separately.','Synthetic test movie only; no general player compatibility claim.']},indent=2)+'\n')
 print('PASS SWF5 Boolean/numeric comparison: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
