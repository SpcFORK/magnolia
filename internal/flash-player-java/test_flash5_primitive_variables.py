#!/usr/bin/env python3
"""SWF5 opt-in Boolean-or-number flat bindings vs Ruffle and Java JVMs."""
import argparse,json,tempfile
from pathlib import Path
import test_avm2_int as r
import test_flash5_variables as v
from test_flash5_extract import integer,push,rawstr
ROOT=Path(__file__).resolve().parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
B=lambda x:bytes([5,x])
CASES=[('Flag','fLAG',0),('Flag','FLAG',1),('Enabled_2','enabled_2',1),('alpha','ALPHA',0)]
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 actions=b''
 for name,read,val in CASES:
  actions+=push(rawstr(name)+B(val))+b'\x1d'+push(rawstr(read))+b'\x1c\x44'+push(rawstr('boolean'))+b'\x13'+push(integer(1))+b'\x60\x26'
  actions+=push(rawstr(read))+b'\x1c'+push(B(val))+b'\x49'+push(integer(1))+b'\x60\x26'
 # demonstrate type-changing property in independent Ruffle, including overwrite
 actions+=push(rawstr('v')+B(1))+b'\x1d'+push(rawstr('v')+integer(7))+b'\x1d'+push(rawstr('V'))+b'\x1c\x44'+push(rawstr('number'))+b'\x13'+push(integer(1))+b'\x60\x26'
 with tempfile.TemporaryDirectory(prefix='flash5-primvars-') as tmp:
  d=Path(tmp);movie=d/'variables.swf';movie.write_bytes(v.make_swf(actions));r.ruffle_trace(a.ruffle,movie,[1]*(len(CASES)*2+1),5);st=[];want=[]
  for name,read,val in CASES:
   wr=rawstr(name)+B(val);rd=rawstr(read)
   st.append('s=new Flash5ActionStack(5,8);System.out.println(s.definePrimitiveVariable("'+name+'",7,9,0));b=new byte[]{'+r.byte_array(wr)+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(29,e,0,0));b=new byte[]{'+r.byte_array(rd)+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(28,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));');want+=['true']*5+['1','5',str(val),'0']
  st.append('s=new Flash5ActionStack(5,8);System.out.println(s.definePrimitiveVariable("v",5,1,0));b=new byte[]{'+r.byte_array(rawstr('v')+integer(7))+'};s.apply(150,b,0,b.length);System.out.println(s.apply(29,e,0,0));b=new byte[]{'+r.byte_array(rawstr('V'))+'};s.apply(150,b,0,b.length);System.out.println(s.apply(28,e,0,0));System.out.println(s.type(0));System.out.println(s.first(0));');want+=['true','true','true','7','7']
  # Reject malformed declarations, malformed boolean assignment, strings,
  # duplicate names and the existing numeric-only contract, atomically.
  st.append('s=new Flash5ActionStack(5,8);System.out.println(s.definePrimitiveVariable("v",5,2,0));System.out.println(s.definePrimitiveVariable("v",5,1,1));System.out.println(s.definePrimitiveVariable("v",2,0,0));System.out.println(s.definePrimitiveVariable("v",5,1,0));System.out.println(s.definePrimitiveVariable("V",7,1,0));');want+=['false','false','false','true','false']
  st.append('b=new byte[]{'+r.byte_array(rawstr('v')+B(2))+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.size());');want+=['false','0']
  for val in (rawstr('bad'),b'\x02',b'\x03'):
   st.append('b=new byte[]{'+r.byte_array(rawstr('v')+val)+'};s.apply(150,b,0,b.length);System.out.println(s.apply(29,e,0,0));System.out.println(s.size());s.apply(23,e,0,0);s.apply(23,e,0,0);');want+=['false','2']
  st.append('b=new byte[]{'+r.byte_array(rawstr('V'))+'};s.apply(150,b,0,b.length);System.out.println(s.apply(28,e,0,0));System.out.println(s.type(0));System.out.println(s.first(0));s.apply(23,e,0,0);');want+=['true','5','1']
  st.append('s=new Flash5ActionStack(5,8);System.out.println(s.defineNumericVariable("v",7,7,0));b=new byte[]{'+r.byte_array(rawstr('v')+B(1))+'};s.apply(150,b,0,b.length);System.out.println(s.apply(29,e,0,0));System.out.println(s.size());s.apply(23,e,0,0);s.apply(23,e,0,0);b=new byte[]{'+r.byte_array(rawstr('v'))+'};s.apply(150,b,0,b.length);s.apply(28,e,0,0);System.out.println(s.type(0));System.out.println(s.first(0));');want+=['true','false','2','7','7']
  st.append('s=new Flash5ActionStack(4,8);System.out.println(s.definePrimitiveVariable("v",5,1,0));s=new Flash5ActionStack(6,8);System.out.println(s.definePrimitiveVariable("v",5,1,0));');want+=['false','false']
  methods=['static void part'+str(i//5)+'(){'+''.join(st[i:i+5])+'}' for i in range(0,len(st),5)];f=d/'Flash5PrimitiveVariablesTest.java';f.write_text('import com.macromedia.flash.*;public class Flash5PrimitiveVariablesTest{static Flash5ActionStack s;static byte[] b,e={};'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],f]);classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs')
  inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));entry=d/'Flash5PrimitiveVariablesTest.class';mag=a.magnolia.resolve(strict=True);jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5PrimitiveVariablesTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5PrimitiveVariablesTest','--include',inc,'--max-steps','5000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Flash5PrimitiveVariablesTest','--class-files',inc,'--max-steps','5000000','--output',js],timeout=600);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} node={node!r} expected={expected!r}')
  a.output.write_text(json.dumps({'scope':'explicitly predeclared flat Boolean-or-number bindings in optional SWF5 extension','boolean_cases':len(CASES),'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(movie),'limits':['Ruffle checks typeof and equality on a generated movie, while Java targets check raw type tags and atomic failure.','No automatic integration into original Flash dispatch, actual scope-chain, implicit variable creation, objects, strings or general AVM1 player. Numeric-only declarations retain their old refusal of Boolean writes.']},indent=2)+'\n')
 print('PASS Flash5 primitive bindings: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
