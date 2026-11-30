#!/usr/bin/env python3
"""AVM2 null/undefined subset: independent Ruffle/JDK/native/Node differential."""
import argparse,json,tempfile
from pathlib import Path
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent
# Code ending returnvalue; result payload, kind. Ruffle scaffolding converts to int.
CASES=[
 ('null','2048',0,'null'),('undefined','2148',0,'undefined'),
 ('null_not','209648',1,'boolean'),('undefined_not','219648',1,'boolean'),
 ('null_boolean','207648',0,'boolean'),('undefined_boolean','217648',0,'boolean'),
 ('null_int','207348',0,'int'),('undefined_uint','217448',0,'uint'),
 ('null_dup','202a2948',0,'null'),('undefined_local','21d5d148',0,'undefined'),
 ('null_any','208248',0,'null'),('null_eq_undefined','2021ab48',1,'boolean'),
 ('null_strict_undefined','2021ac48',0,'boolean'),('null_eq_null','2020ab48',1,'boolean'),
 ('undefined_strict_undefined','2121ac48',1,'boolean'),('null_eq_zero','202400ab48',0,'boolean'),
 ('undefined_eq_zero','212400ab48',0,'boolean'),('null_strict_zero','202400ac48',0,'boolean'),
 ('null_false_branch','2012060000240b10020000241648',22,'int'),
 ('undefined_true_branch','2111060000240b10020000241648',11,'int'),
 ('null_equal_branch','202113060000240b10020000241648',22,'int'),
 ('null_strict_branch','202119060000240b10020000241648',11,'int')]
# Branch bytecodes from AVM2 root adapter must not access locals.
ROOT_CASES=[c for c in CASES if 'local' not in c[0]]
def barray(h):return r.byte_array(bytes.fromhex(h))
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory(prefix='avm2-null-') as tmp:
  d=Path(tmp);movie=d/'null.swf';movie.write_bytes(r.swf_for([{'code':h[:-2]+'7348'} for _,h,_,_ in CASES]));r.ruffle_trace(a.ruffle,movie,[v for _,_,v,_ in CASES]);st=[];want=[]
  for name,h,v,kind in CASES:
   st.append('b=new byte[]{'+barray(h)+'};System.out.println(m.runAllowNullish(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());System.out.println(m.resultIsUnsigned());System.out.println(m.resultIsNull());System.out.println(m.resultIsUndefined());System.out.println(l[1]);')
   want+=['true',str(v),str(kind=='boolean').lower(),str(kind=='uint').lower(),str(kind=='null').lower(),str(kind=='undefined').lower(),'7']
  for name,h,v,kind in ROOT_CASES:
   st.append('b=new byte[]{'+barray('d030'+h)+'};System.out.println(root.runAllowNullish(b,true,1,p,u,8));System.out.println(root.result());System.out.println(root.resultIsNull());System.out.println(root.resultIsUndefined());');want+=['true',str(v),str(kind=='null').lower(),str(kind=='undefined').lower()]
  # Untested coercions/relational comparisons, malformed tagged locals, and
  # stack failures must preserve the previously published undefined tag.
  st.append('m.runAllowNullish(new byte[]{33,72},l,p,u,8);')
  for h in ('202400ad48','212400ae48','209748','20c048','202400c548','20d5c201d148','2020a848','2029', '202048'):
   st.append('b=new byte[]{'+barray(h)+'};System.out.println(m.runAllowNullish(b,l,p,u,8));System.out.println(m.resultIsUndefined());System.out.println(m.resultIsNull());');want+=['false','true','false']
  for val,kind in ((0,4),(0,5)):
   st.append('b=new byte[]{(byte)209,72};l=new int[]{0,'+str(val)+'};tags=new int[]{0,'+str(kind)+'};System.out.println(m.runTaggedAllowNullish(b,l,tags,p,u,8));System.out.println(m.resultIsNull());System.out.println(m.resultIsUndefined());System.out.println(l[1]);System.out.println(tags[1]);');want+=['true',str(kind==4).lower(),str(kind==5).lower(),'0',str(kind)]
  st.append('l=new int[]{0,1};tags=new int[]{0,4};System.out.println(m.runTaggedAllowNullish(new byte[]{(byte)209,72},l,tags,p,u,8));System.out.println(m.resultIsUndefined());');want+=['false','true']
  # Legacy APIs retain their value-only gate, including unreachable null pushes.
  st.append('l=new int[]{0,7};System.out.println(m.run(new byte[]{32,72},l,p,u,8));System.out.println(m.resultIsUndefined());System.out.println(m.run(new byte[]{16,1,0,0,32,36,1,72},l,p,u,8));System.out.println(m.resultIsUndefined());System.out.println(root.run(new byte[]{(byte)208,48,32,72},true,1,p,u,8));');want+=['false','true','false','true','false']
  methods=['static void part'+str(i//5)+'(){'+''.join(st[i:i+5])+'}' for i in range(0,len(st),5)]
  fixture=d/'Avm2NullUndefinedTest.java';fixture.write_text('import com.macromedia.flash.*;public class Avm2NullUndefinedTest{static Avm2IntMethod m=new Avm2IntMethod();static Avm2RootScopeMethod root=new Avm2RootScopeMethod();static int[] l={0,7,0,0},tags,p={0,2147483647,-2147483648,305419896},u={0,1,-2147483648,-1,305419896,0};static byte[] b;'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src/'Avm2IntMethod.java',src/'Avm2RootScopeMethod.java',fixture]);classes=[d/'com/macromedia/flash'/f'{n}.class' for n in ('Avm2IntMethod','Avm2RootScopeMethod')]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('persisted class differs')
  inc=','.join(map(str,classes));entry=d/'Avm2NullUndefinedTest.class';mag=a.magnolia.resolve(strict=True)
  jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2NullUndefinedTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2NullUndefinedTest','--include',inc,'--max-steps','5000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2NullUndefinedTest','--class-files',inc,'--max-steps','5000000','--output',js],timeout=600);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'JDK/native/Node mismatch JDK={jdk!r} native={native!r} node={node!r} expected={expected!r}')
  a.output.write_text(json.dumps({'scope':'explicitly opted-in null/undefined atoms in experimental Java AVM2 method and root-scope adapters','cases':[c[0] for c in CASES],'root_cases':len(ROOT_CASES),'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(movie),'failure_controls':9,'limits':['Ruffle executes synthetic expression bodies and appended convert_i for numeric trace; Java targets additionally check distinct result tags.','Relational null/undefined, arithmetic and bitwise forms remain refused even where the full VM defines coercions; failure preserves prior result.','No ABC verifier, object model, scope lookup, full AS3 or original game execution.']},indent=2)+'\n')
 print('PASS AVM2 null/undefined: Ruffle/JDK/native/Node; no original gameplay')
if __name__=='__main__':main()
