#!/usr/bin/env python3
"""AVM2 strict and negated branch differential, with atomic framing controls."""
import argparse,json,tempfile
from pathlib import Path
import test_avm2_int as r
from test_avm2_boolean_compare import PAIRS
ROOT=Path(__file__).resolve().parent
OPS=(0x0c,0x0d,0x0e,0x0f,0x19,0x1a)
def branch(op,a,b):
 x,y=a[1],b[1];strict=x==y and a[2]==b[2]
 return {0x0c:not x<y,0x0d:not x<=y,0x0e:not x>y,0x0f:not x>=y,0x19:strict,0x1a:not strict}[op]
# Branch target is exactly 6 bytes after the s24: pushbyte 11, jump 2,
# pushbyte 22, then return. Test both directions and type distinctions.
CASES=[(a[0]+b[0]+f'{op:02x}'+'060000240b10020000241648',22 if branch(op,a,b) else 11) for op in OPS for a,b in PAIRS]
BAD=['240124010c0000','24011900000048','240124011a010000244248','240124010cffffff48','240124010d000000','0c00000048']
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory() as tmp:
  d=Path(tmp);movie=d/'branches.swf';movie.write_bytes(r.swf_for([{'code':code,'expected':v} for code,v in CASES]));r.ruffle_trace(ruffle,movie,[v for _,v in CASES]);st=[];want=[]
  for code,v in CASES:
   st.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());System.out.println(m.resultIsUnsigned());');want+=['true',str(v),'false','false']
  st.append('m.run(new byte[]{38,72},l,p,u,8);')
  for code in BAD:
   st.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());');want+=['false','1','true']
  methods=['static void part'+str(i//10)+'(){'+''.join(st[i:i+10])+'}' for i in range(0,len(st),10)]
  f=d/'Avm2ExtraBranchesTest.java';f.write_text('import com.macromedia.flash.Avm2IntMethod;public class Avm2ExtraBranchesTest{static Avm2IntMethod m=new Avm2IntMethod();static byte[] b;static int[] l={0};static int[] p={0,2147483647,-2147483648,305419896};static int[] u={0,1,-2147483648,-1,305419896,0};'+''.join(methods)+'public static void main(String[] args){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash/Avm2IntMethod.java';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src,f]);cls=d/'com/macromedia/flash/Avm2IntMethod.class'
  if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash/Avm2IntMethod.class').read_bytes():raise ValueError('class differs')
  entry=d/'Avm2ExtraBranchesTest.class';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2ExtraBranchesTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2ExtraBranchesTest','--include',cls,'--max-steps','5000000']);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2ExtraBranchesTest','--class-files',cls,'--max-steps','5000000','--output',js]);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch {jdk!r} {native!r} {node!r} wanted {expected!r}')
  a.output.write_text(json.dumps({'scope':'six additional AVM2 conditional branches ifnlt/ifnle/ifngt/ifnge/ifstricteq/ifstrictne, represented int/uint/Boolean only','cases':len(CASES),'atomic_refusals':len(BAD),'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(movie),'limits':['Ruffle uses synthetic trace wrappers, not original game calling contexts.','NaN, floating, string and object values unsupported; inversion assumes ordered represented numeric operands.','No general AVM2 verifier, exception, object, or game playback.']},indent=2)+'\n')
 print('PASS AVM2 six branches: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
