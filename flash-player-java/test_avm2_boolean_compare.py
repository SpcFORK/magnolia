#!/usr/bin/env python3
"""Represented AVM2 int/uint/Boolean comparisons against Ruffle and JVM targets."""
import argparse,json,tempfile
from pathlib import Path
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent
# (instruction bytes, mathematical value, boolean?)
I0=('2400',0,False);I1=('2401',1,False);INEG=('24ff',-1,False);IMAX=('2d01',2147483647,False);U1=('2e01',1,False);UMAX=('2e03',4294967295,False);T=('26',1,True);F=('27',0,True)
PAIRS=[(I1,U1),(INEG,UMAX),(UMAX,IMAX),(T,I1),(F,I0),(T,F),(UMAX,UMAX),(I0,T),(T,U1),(IMAX,INEG)]
def expected(op,a,b):
 av,bv=a[1],b[1];strict=(a[2]==b[2])
 return int(av==bv if op==0xab else (av==bv and strict) if op==0xac else av<bv if op==0xad else av<=bv if op==0xae else av>bv if op==0xaf else av>=bv)
CASES=[(a[0]+b[0]+format(op,'02x')+'48',expected(op,a,b)) for op in range(0xab,0xb1) for a,b in PAIRS]+[('269648',0),('279648',1),('24009648',1),('2e039648',0),('262701ab48',0)]
# Last case is a malformed standalone expression; refuse it in controls instead.
CASES=CASES[:-1]
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory() as tmp:
  d=Path(tmp);movie=d/'boolean.swf';wrapped=[{'code':code[:-2]+'7348','expected':value} for code,value in CASES];movie.write_bytes(r.swf_for(wrapped));r.ruffle_trace(ruffle,movie,[v for _,v in CASES]);statements=[];want=[]
  for code,val in CASES:
   statements.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());System.out.println(m.resultIsUnsigned());');want+=['true',str(val),'true','false']
   # Coerce the exact result to int, preserving value but changing result tag.
   statements.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code[:-2]+'7348'))+'};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());');want+=['true',str(val),'false']
  statements.append('m.run(new byte[]{38,72},l,p,u,8);')
  negatives=['ab48','2442ab48','262748','96','26ff','262701ab48','26ab48','264800']
  for code in negatives:statements.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());System.out.println(m.resultIsUnsigned());');want+=['false','1','true','false']
  for code in ('26270148','262a48'):
   statements.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(m.run(b,l,p,u,1));System.out.println(m.result());System.out.println(m.resultIsBoolean());');want+=['false','1','true']
  methods=['static void part'+str(i//10)+'(){'+''.join(statements[i:i+10])+'}' for i in range(0,len(statements),10)];fixture=d/'Avm2BooleanCompareTest.java';fixture.write_text('import com.macromedia.flash.Avm2IntMethod;public class Avm2BooleanCompareTest{static Avm2IntMethod m=new Avm2IntMethod();static byte[] b;static int[] l={0};static int[] p={0,2147483647,-2147483648,305419896};static int[] u={0,1,-2147483648,-1,305419896,0};'+''.join(methods)+'public static void main(String[] args){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}');src=ROOT/'src/com/macromedia/flash/Avm2IntMethod.java';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src,fixture]);cls=d/'com/macromedia/flash/Avm2IntMethod.class'
  if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash/Avm2IntMethod.class').read_bytes():raise ValueError('class differs')
  entry=d/'Avm2BooleanCompareTest.class';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2BooleanCompareTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2BooleanCompareTest','--include',cls,'--max-steps','5000000']);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2BooleanCompareTest','--class-files',cls,'--max-steps','5000000','--output',js]);node=r.run(['node',js]);expected_out=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected_out,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={expected_out!r}')
  a.output.write_text(json.dumps({'scope':'AVM2 pushtrue/pushfalse/not and equals, strictequals, lessthan, lessequals, greaterthan, greaterequals on represented int/uint/Boolean values','cases':len(CASES),'atomic_refusals':len(negatives)+2,'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'owned_swf_sha256':r.sha(movie),'limits':['Ruffle observes a convert_i result in an owned generated trace wrapper; JDK/native/Node additionally check Boolean result type tags and exact failure atomicity.','No NaN, float, string, object, null, undefined or generic AVM2 comparison/coercion semantics. No full ABC verifier or game playback.']},indent=2)+'\n')
 print('PASS AVM2 bool and comparisons: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
