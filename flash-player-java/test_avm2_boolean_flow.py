#!/usr/bin/env python3
"""AVM2 Boolean propagation through locals, branches and coercive int ops."""
import argparse,json,tempfile
from pathlib import Path
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent
CASES=[('local_true','26d5d148',1,'boolean'),('local_false','27d5d148',0,'boolean'),('double_not','26969648',1,'boolean'),('bool_int_add','262401c548',2,'int'),('bool_bit_or','272401a948',1,'int'),('bool_duplicate','262a2948',1,'boolean'),('iftrue_taken','2611060000240b10020000241648',22,'int'),('iftrue_not_taken','2711060000240b10020000241648',11,'int'),('compare_chain','262401ab26ac48',1,'boolean'),('bool_to_uint','267448',1,'uint'),('bool_to_int','277348',0,'int')]
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory() as tmp:
  d=Path(tmp);movie=d/'flow.swf';movie.write_bytes(r.swf_for([{'code':h[:-2]+'7348','expected':v} for _,h,v,_ in CASES]));r.ruffle_trace(ruffle,movie,[v for _,_,v,_ in CASES]);stmts=[];want=[]
  for name,h,v,kind in CASES:
   stmts.append('b=new byte[]{'+r.byte_array(bytes.fromhex(h))+'};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());System.out.println(m.resultIsUnsigned());System.out.println(l[1]);');want+=['true',str(v),str(kind=='boolean').lower(),str(kind=='uint').lower(),'7']
  src=ROOT/'src/com/macromedia/flash/Avm2IntMethod.java';fixture=d/'Avm2BooleanFlowTest.java';fixture.write_text('import com.macromedia.flash.Avm2IntMethod;public class Avm2BooleanFlowTest{public static void main(String[] args){Avm2IntMethod m=new Avm2IntMethod();byte[] b;int[] l={0,7,0,0},p={0,2147483647,-2147483648,305419896},u={0,1,-2147483648,-1,305419896,0};'+''.join(stmts)+'}}');r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src,fixture]);cls=d/'com/macromedia/flash/Avm2IntMethod.class'
  if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash/Avm2IntMethod.class').read_bytes():raise ValueError('class differs')
  entry=d/'Avm2BooleanFlowTest.class';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2BooleanFlowTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2BooleanFlowTest','--include',cls,'--max-steps','5000000']);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2BooleanFlowTest','--class-files',cls,'--max-steps','5000000','--output',js]);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} node={node!r} expected={expected!r}')
  a.output.write_text(json.dumps({'scope':'represented AVM2 Boolean values through selected locals, branches, stack and integer coercions','cases':[n for n,_,_,_ in CASES],'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'owned_swf_sha256':r.sha(movie),'limits':['Synthetic exact expressions; Ruffle trace includes convert_i scaffold. JDK/native/Node additionally inspect bool/uint tags and confirm input local array is not mutated.','Does not model arbitrary reference locals, scope, full verifier or actual game execution.']},indent=2)+'\n')
 print('PASS AVM2 Boolean propagation: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
