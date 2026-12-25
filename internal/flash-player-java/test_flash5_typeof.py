#!/usr/bin/env python3
"""SWF5 TypeOf on represented ActionPush primitive values, including NaNs."""
import argparse,json,tempfile
from pathlib import Path
import test_avm2_int as r
import test_flash5_number_compare as n
import test_flash5_variables as v
from test_flash5_extract import integer,push,rawstr
ROOT=Path(__file__).resolve().parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
CASES=[(rawstr(''),'string'),(rawstr('Ab c'),'string'),(b'\x02','null'),(b'\x03','undefined'),(b'\x05\x00','boolean'),(b'\x05\x01','boolean'),(integer(0),'number'),(integer(-2147483648),'number'),(n.fbits(0),'number'),(n.fbits(0x80000000),'number'),(n.fbits(0x7f800000),'number'),(n.fbits(0x7fc00001),'number'),(n.dbits(0x8000000000000000),'number'),(n.dbits(0x7ff0000000000000),'number'),(n.dbits(0x7ff8000000000001),'number')]
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 actions=b''.join(push(value)+b'\x44'+push(rawstr(kind))+b'\x13'+push(integer(1))+b'\x60\x26' for value,kind in CASES)
 with tempfile.TemporaryDirectory(prefix='flash5-typeof-') as tmp:
  d=Path(tmp);movie=d/'typeof.swf';movie.write_bytes(v.make_swf(actions));r.ruffle_trace(a.ruffle,movie,[1]*len(CASES),5);st=[];want=[]
  for value,kind in CASES:
   st.append('s=new Flash5ActionStack(5,8);b=new byte[]{'+r.byte_array(value)+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(68,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.stringLength(0));for(int i=0;i<s.stringLength(0);i++)System.out.println(s.stringByte(0,i));');want+=['true','true','1','0',str(len(kind))]+[str(ord(ch)) for ch in kind]
  # Type classification does not decode a raw string, even if it is not in
  # the deliberately narrower printable-ASCII string-operation profile.
  st.append('s=new Flash5ActionStack(5,8);b=new byte[]{0,(byte)255,0};s.apply(150,b,0,b.length);System.out.println(s.apply(68,e,0,0));System.out.println(s.stringLength(0));System.out.println(s.stringByte(0,0));');want+=['true','6','115']
  st.append('s=new Flash5ActionStack(5,8);System.out.println(s.apply(68,e,0,0));b=new byte[]{5,1};s.apply(150,b,0,b.length);System.out.println(s.apply(68,new byte[]{1},0,1));System.out.println(s.type(0));System.out.println(s.first(0));');want+=['false','false','5','1']
  st.append('s=new Flash5ActionStack(4,8);b=new byte[]{0,0};s.apply(150,b,0,b.length);System.out.println(s.apply(68,e,0,0));System.out.println(s.type(0));s=new Flash5ActionStack(6,8);s.apply(150,b,0,b.length);System.out.println(s.apply(68,e,0,0));System.out.println(s.type(0));');want+=['false','0','false','0']
  # Total live string budget is exactly full. A numeric type result would
  # increase it; atomic refusal preserves stack and old bytes. Replacing an
  # existing 4096-byte string with its short type name must succeed.
  st.append('s=new Flash5ActionStack(5,32);b=new byte[4098];for(int i=1;i<4097;i++)b[i]=97;for(int i=0;i<16;i++)if(!s.apply(150,b,0,b.length))throw new RuntimeException();b=new byte[]{7,1,0,0,0};s.apply(150,b,0,b.length);System.out.println(s.apply(68,e,0,0));System.out.println(s.size());System.out.println(s.type(16));System.out.println(s.first(16));System.out.println(s.stringByte(0,0));s.apply(23,e,0,0);System.out.println(s.apply(68,e,0,0));System.out.println(s.size());System.out.println(s.stringLength(15));System.out.println(s.stringByte(15,0));');want+=['false','17','7','1','97','true','16','6','115']
  methods=['static void part'+str(i)+'(){'+s+'}' for i,s in enumerate(st)];f=d/'Flash5TypeOfTest.java';f.write_text('import com.macromedia.flash.*;public class Flash5TypeOfTest{static Flash5ActionStack s;static byte[] b,e={};'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],f]);classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs')
  inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));entry=d/'Flash5TypeOfTest.class';mag=a.magnolia.resolve(strict=True);jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5TypeOfTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5TypeOfTest','--include',inc,'--max-steps','8000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Flash5TypeOfTest','--class-files',inc,'--max-steps','8000000','--output',js],timeout=600);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={expected!r}')
  a.output.write_text(json.dumps({'scope':'SWF5 TypeOf on represented primitive operands, bounded 65536 live string bytes','cases':len(CASES),'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(movie),'limits':['Ruffle tests are generated wrappers; no actual movie timeline or object identity is modeled.','No movieclips, functions, objects or other ActionScript types; raw string type classification does not decode its text.','SWF4 and SWF6 are explicitly refused by this narrow addition.']},indent=2)+'\n')
 print('PASS Flash5 primitive TypeOf: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
