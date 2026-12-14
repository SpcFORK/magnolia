#!/usr/bin/env python3
"""AVM2 bool conversions and root adapter's all-branch no-loop invariant."""
import argparse,json,tempfile
from pathlib import Path
import test_avm2_int as r
import test_avm2_root_scope as root
ROOT=Path(__file__).resolve().parent
# opcode bytes, represented numeric value, resulting Boolean
INS=[('2400',0),('2401',1),('24ff',1),('2d01',1),('2d02',1),('2e01',1),('2e02',1),('2e03',1),('26',1),('27',0)]
CONVERSIONS=[(a+f'{op:02x}'+'48',v) for op in (0x76,0x81) for a,v in INS]
# Each new branch checks both taken and untaken paths, for represented inputs.
PAIRS={0x0c:[('24002401',11),('24012400',22)],0x0d:[('24002401',11),('24012400',22)],0x0e:[('24012400',11),('24002401',22)],0x0f:[('24012400',11),('24002401',22)],0x19:[('262401',11),('24012401',22)],0x1a:[('24012401',11),('262401',22)]}
ROOT_CONVERSIONS=[('d030'+code,v) for code,v in CONVERSIONS]
FORWARD=[('d030'+pair+f'{op:02x}'+'060000240b10020000241648',v,False) for op,pairs in PAIRS.items() for pair,v in pairs]
# A valid, untaken backward edge to a label. The earlier adapter forgot the
# six newer opcodes and accepted these despite its documented no-loop rule.
UNT=[(0x0c,'24002401'),(0x0d,'24002401'),(0x0e,'24012400'),(0x0f,'24012400'),(0x19,'24002401'),(0x1a,'24002400')]
BACK=['d03009'+pair+f'{op:02x}'+'f7ffff240748' for op,pair in UNT]
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory() as tmp:
  d=Path(tmp);m1=d/'conversions.swf';m1.write_bytes(r.swf_for([{'code':code[:-2]+'7348','expected':v} for code,v in CONVERSIONS]));r.ruffle_trace(ruffle,m1,[v for _,v in CONVERSIONS]);m2=d/'branches.swf';m2.write_bytes(root.movie(FORWARD));r.ruffle_trace(ruffle,m2,[v for _,v,_ in FORWARD]);m3=d/'root-conversions.swf';m3.write_bytes(root.movie([(code[:-2]+'7348',v,False) for code,v in ROOT_CONVERSIONS]));r.ruffle_trace(ruffle,m3,[v for _,v in ROOT_CONVERSIONS])
  st=[];want=[]
  for code,v in CONVERSIONS:
   st.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(i.run(b,l,p,u,8));System.out.println(i.result());System.out.println(i.resultIsBoolean());System.out.println(i.resultIsUnsigned());');want+=['true',str(v),'true','false']
  for code,v in ROOT_CONVERSIONS:
   st.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(s.run(b,true,1,p,u,8));System.out.println(s.result());System.out.println(s.resultIsBoolean());System.out.println(s.resultIsVoid());');want+=['true',str(v),'true','false']
  for code,v,_ in FORWARD:
   st.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(s.run(b,true,1,p,u,8));System.out.println(s.result());System.out.println(s.resultIsBoolean());System.out.println(s.resultIsVoid());');want+=['true',str(v),'false','false']
  st.append('s.run(new byte[]{(byte)0xd0,48,38,72},true,1,p,u,8);')
  for code in BACK:
   st.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println(s.run(b,true,1,p,u,8));System.out.println(s.result());System.out.println(s.resultIsBoolean());System.out.println(s.resultIsVoid());');want+=['false','1','true','false']
  for code in ('7648','8148','240076','24008100','d03076240048','d03081240048'):
   isroot=code.startswith('d030');call='s.run(b,true,1,p,u,8)' if isroot else 'i.run(b,l,p,u,8)'
   st.append('b=new byte[]{'+r.byte_array(bytes.fromhex(code))+'};System.out.println('+call+');');want+=['false']
  methods=['static void part'+str(i//8)+'(){'+''.join(st[i:i+8])+'}' for i in range(0,len(st),8)];f=d/'Avm2BoolConversionRootTest.java';f.write_text('import com.macromedia.flash.*;public class Avm2BoolConversionRootTest{static Avm2IntMethod i=new Avm2IntMethod();static Avm2RootScopeMethod s=new Avm2RootScopeMethod();static byte[] b;static int[] l={0};static int[] p={0,2147483647,-2147483648,305419896};static int[] u={0,1,-2147483648,-1,305419896,0};'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src/'Avm2IntMethod.java',src/'Avm2RootScopeMethod.java',f]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in ('Avm2IntMethod','Avm2RootScopeMethod')]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('persisted class differs')
  inc=','.join(map(str,classes));entry=d/'Avm2BoolConversionRootTest.class';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2BoolConversionRootTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2BoolConversionRootTest','--include',inc,'--max-steps','5000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2BoolConversionRootTest','--class-files',inc,'--max-steps','5000000','--output',js],timeout=600);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} node={node!r} wanted={expected!r}')
  a.output.write_text(json.dumps({'scope':'AVM2 convert_b/coerce_b for represented ints, uints, bools; root-scoped forward branches and all-branch backward-edge refusal','conversions':len(CONVERSIONS),'root_conversions':len(ROOT_CONVERSIONS),'forward_branches':len(FORWARD),'new_backward_edge_controls':len(BACK),'other_refusal_controls':6,'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_conversion_swf_sha256':r.sha(m1),'synthetic_root_swf_sha256':r.sha(m2),'synthetic_root_conversions_swf_sha256':r.sha(m3),'limits':['Ruffle executes generated wrappers, not original game contexts; Java targets separately check result tags and failure atomicity.','Backward edges are deliberately rejected in the root adapter even when not taken, including all six formerly missed branch opcodes.','Objects, strings, floats, NaN, null/undefined and a general verifier are not implemented.']},indent=2)+'\n')
 print('PASS AVM2 Boolean conversions and root-branch guard: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
