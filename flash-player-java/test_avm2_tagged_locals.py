#!/usr/bin/env python3
"""Host-tagged AVM2 primitive locals against real Ruffle execution."""
import argparse,json,tempfile
from pathlib import Path
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent
# name, initial local value (signed raw bits), kind, equivalent AVM2 setup,
# tested code, returned raw value, returned representation
CASES=[
 ('true','1',3,'26','d148',1,'boolean'),('false','0',3,'27','d148',0,'boolean'),
 ('uint_high','-2147483648',1,'2e02','d148',-2147483648,'uint'),('uint_max','-1',1,'2e03','d148',-1,'uint'),
 ('int_negative','-1',0,'24ff','d148',-1,'int'),
 ('bool_strict_number','1',3,'26','d12401ac48',0,'boolean'),('bool_loose_number','1',3,'26','d12401ab48',1,'boolean'),
 ('bool_strict_bool','1',3,'26','d126ac48',1,'boolean'),('uint_gt_int','-1',1,'2e03','d12401af48',1,'boolean'),
 ('uint_ne_signed','-1',1,'2e03','d124ffab48',0,'boolean'),('uint_to_int','-1',1,'2e03','d17348',-1,'int'),
 ('int_to_uint','-1',0,'24ff','d17448',-1,'uint'),('bool_to_int','1',3,'26','d17348',1,'int'),
 ('copy_bool','1',3,'26','d1d6d248',1,'boolean'),('increment_bool','1',3,'26','c201d148',2,'int'),
 ('kill_reassign','1',3,'26','08012402d5d148',2,'int'),('not_uint','-1',1,'2e03','d19648',0,'boolean'),
 ('input_unchanged','1',3,'26','2402d5d148',2,'int')]
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory(prefix='avm2-tagged-') as tmp:
  d=Path(tmp);movie=d/'tagged.swf';movie.write_bytes(r.swf_for([{'code':setup+'d5'+code[:-2]+'7348'} for _,_,_,setup,code,_,_ in CASES]));r.ruffle_trace(a.ruffle,movie,[v for *_,v,k in CASES]);st=[];want=[]
  for name,val,tag,setup,code,result,kind in CASES:
   st.append('l=new int[]{0,'+val+',0};k=new int[]{0,'+str(tag)+',0};b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(m.runTagged(b,l,k,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());System.out.println(m.resultIsUnsigned());System.out.println(l[1]);System.out.println(k[1]);');want+=['true',str(result),str(kind=='boolean').lower(),str(kind=='uint').lower(),val,str(tag)]
  # Preserve an earlier bool result on malformed tags, noncanonical bool, bad
  # lengths, invalid local reads and later failures; inputs are never mutated.
  st.append('b=new byte[]{38,72};m.runTagged(b,new int[]{0},new int[]{0},p,u,8);')
  for loc,kinds,code in [('{0,2}','{0,3}','d148'),('{0,-1}','{0,3}','d148'),('{0,1}','{0,2}','d148'),('{0,1}','{0,4}','d148'),('{0,1}','{0,-1}','d148'),('{0,1}','{0}','d148'),('{0,1}','{0,3}','0801d148'),('{0,1}','{0,3}','d12948')]:
   st.append('l=new int[]'+loc+';k=new int[]'+kinds+';b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(m.runTagged(b,l,k,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());System.out.println(l[1]);');want+=['false','1','true',loc.split(',')[1][:-1]]
  # Null kinds is the explicitly documented legacy all-int path.
  st.append('l=new int[]{0,1};b=new byte[]{(byte)209,72};System.out.println(m.runTagged(b,l,null,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());');want+=['true','1','false']
  methods=['static void part'+str(i//6)+'(){'+''.join(st[i:i+6])+'}' for i in range(0,len(st),6)];f=d/'Avm2TaggedLocalsTest.java';f.write_text('import com.macromedia.flash.Avm2IntMethod;public class Avm2TaggedLocalsTest{static Avm2IntMethod m=new Avm2IntMethod();static int[] l,k,p={0,2147483647,-2147483648,305419896},u={0,1,-2147483648,-1,305419896,0};static byte[] b;'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash/Avm2IntMethod.java';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src,f]);cls=d/'com/macromedia/flash/Avm2IntMethod.class'
  if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash/Avm2IntMethod.class').read_bytes():raise ValueError('class not reproducible')
  entry=d/'Avm2TaggedLocalsTest.class';mag=a.magnolia.resolve(strict=True);jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2TaggedLocalsTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2TaggedLocalsTest','--include',cls,'--max-steps','5000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2TaggedLocalsTest','--class-files',cls,'--max-steps','5000000','--output',js],timeout=600);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={expected!r}')
  a.output.write_text(json.dumps({'scope':'host-tagged int/uint/Boolean initial locals in bounded AVM2 method engine','cases':len(CASES),'failure_controls':8,'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'wrapper_sha256':r.sha(movie),'limits':['Ruffle initializes the equivalent AVM2 locals with bytecode in generated synthetic wrappers and converts result to int for trace; Java verifies returned representation tags.','Not an ABC verifier or general AS3 method call, parameter coercion, objects, strings, null, undefined or actual gameplay.']},indent=2)+'\n')
 print('PASS AVM2 host-tagged locals: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
