#!/usr/bin/env python3
"""Scoped AS3 primitive locals via normal run overload: original prefixes + reference engines."""
import argparse,hashlib,json,tempfile
from pathlib import Path
import inspect_original_avm2_entry as original
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent
PREFIX=bytes.fromhex('d0302182d62182d7')
# Suffixes: whole test body starts with opaque root getlocal_0;pushscope.
# Name, suffix ending returnvalue, integer-converted Ruffle trace, result tag.
CASES=[
 ('original_local2','2182d62182d7d248',0,'undefined'),
 ('original_local3','2182d62182d7d348',0,'undefined'),
 ('short_int','2409d5d148',9,'int'),
 ('long_int','24ff6302620248',-1,'int'),
 ('inc_local','2403d5c201d148',4,'int'),
 ('dec_local','2403d5c301d148',2,'int'),
 ('killed_unused','2403d50801240a48',10,'int'),
 ('null_local','20d5d148',0,'null'),
 ('boolean_local','26d5d148',1,'boolean'),
 ('forward_branch','2401d5d112060000240b10020000241648',11,'int')]
BAD=['d030d048','d030d448','d030620048','d030630048','d0300800240148',
 'd030c200240148','d030c300240148','d03010010000d0240148',
 'd03062800048','d03062800148','d030620448','d0300910fbffff240148',
 'd03030240148','d03024014800','d030d1','d03021d529d148']
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--cache',type=Path,required=True);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 meta={}
 for name,method in (('SnakeTutorial.swf',10),('Virus.swf',49)):
  swf=original.base.checked(a.cache/name,name);abc=original.base.extract_abc(swf);rd=original.structures.StructureReader(abc);rd.scan()
  body=next(abc[s:s+n] for m,s,n in rd.code_spans if m==method)
  if not body.startswith(PREFIX):raise ValueError('original prefix changed')
  meta[name]={'swf_sha256':original.base.PINS[name][1],'method_index':method,'body_sha256':hashlib.sha256(body).hexdigest(),'prefix_hex':PREFIX.hex()}
 with tempfile.TemporaryDirectory(prefix='as3-root-locals-') as tmp:
  d=Path(tmp);movie=d/'cases.swf'
  movie.write_bytes(r.swf_for([{'code':suffix[:-2]+'7348'} for _,suffix,_,_ in CASES]))
  r.ruffle_trace(a.ruffle,movie,[v for _,_,v,_ in CASES]);statements=[];want=[]
  for _,suffix,v,tag in CASES:
   full='d030'+suffix
   statements.append('b=new byte[]{'+r.byte_array(bytes.fromhex(full))+'};System.out.println(m.run(b,true,1,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsNull());System.out.println(m.resultIsUndefined());System.out.println(m.resultIsBoolean());System.out.println(l[1]);System.out.println(l[2]);')
   want+=['true',str(v),str(tag=='null').lower(),str(tag=='undefined').lower(),str(tag=='boolean').lower(),'7','8']
  # Publish undefined then ensure all failures preserve the last visible result.
  statements.append('m.run(new byte[]{(byte)208,48,33,72},true,1,l,p,u,8);')
  for h in BAD:
   statements.append('b=new byte[]{'+r.byte_array(bytes.fromhex(h))+'};System.out.println(m.run(b,true,1,l,p,u,8));System.out.println(m.resultIsUndefined());')
   want+=['false','true']
  for local in ('null','new int[]{}','new int[]{1,7,8,9}','new int[]{0,7}'):
   statements.append('b=new byte[]{(byte)208,48,(byte)210,72};System.out.println(m.run(b,true,1,'+local+',p,u,8));System.out.println(m.resultIsUndefined());');want+=['false','true']
  statements.append('b=new byte[]{(byte)208,48,33,(byte)130,(byte)214,33,(byte)130,(byte)215,(byte)210,72};System.out.println(m.runAllowNullish(b,true,1,p,u,8));System.out.println(m.resultIsUndefined());');want+=['false','true']
  statements.append('b=new byte[]{(byte)208,48,(byte)209,72};System.out.println(m.run(b,true,1,l,p,u,8));System.out.println(m.result());System.out.println(l[1]);');want+=['true','7','7']
  statements.append('b=new byte[]{(byte)208,48,36,4,(byte)213,71};System.out.println(m.run(b,true,1,l,p,u,8));System.out.println(m.resultIsVoid());System.out.println(l[1]);');want+=['true','true','7']
  statements.append('b=new byte[]{(byte)208,48,71};System.out.println(m.run(b,true,1,l,p,u,8));System.out.println(m.resultIsVoid());System.out.println(m.resultIsNull());System.out.println(m.resultIsUndefined());System.out.println(m.resultIsBoolean());');want+=['true','true','false','false','false']
  statements.append('System.out.println(m.run(b,true,1,l,null,u,8));System.out.println(m.resultIsVoid());System.out.println(m.run(b,true,1,null,p,u,8));System.out.println(m.resultIsVoid());');want+=['false','true','false','true']
  methods=['static void part'+str(i//6)+'(){'+''.join(statements[i:i+6])+'}' for i in range(0,len(statements),6)]
  fixture=d/'Avm2RootPrimitiveLocalsTest.java';fixture.write_text('import com.macromedia.flash.Avm2RootScopeMethod;public class Avm2RootPrimitiveLocalsTest{static Avm2RootScopeMethod m=new Avm2RootScopeMethod();static byte[] b;static int[] l={0,7,8,9},p={0,2147483647,-2147483648,305419896},u={0,1,-2147483648,-1,305419896,0};'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src/'Avm2IntMethod.java',src/'Avm2RootScopeMethod.java',fixture]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in ('Avm2IntMethod','Avm2RootScopeMethod')]
  for cls in classes:
   if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/cls.name).read_bytes():raise ValueError('extension class differs')
  inc=','.join(map(str,classes));entry=d/'Avm2RootPrimitiveLocalsTest.class';mag=a.magnolia.resolve(strict=True)
  jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2RootPrimitiveLocalsTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2RootPrimitiveLocalsTest','--include',inc,'--max-steps','5000000'],timeout=600)
  js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2RootPrimitiveLocalsTest','--class-files',inc,'--max-steps','5000000','--output',js],timeout=900);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'JDK/native/Node mismatch: {jdk!r} {native!r} {node!r} expected={expected!r}')
  report={'scope':'Normal locals-aware run overload for opaque-root AVM2 primitive subset, including exact Snake/Virus entry prefixes plus synthetic return; not original method/game execution',
   'actual_swf_prefixes':meta,'cases':[x[0] for x in CASES],'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(movie),
   'invalid_bodies':len(BAD),'additional_argument_controls':4,'legacy_local_refusal_preserved':True,
   'jvm_only_controls':['initial signed local copied and returned','no-op void fast path hides prior tags','no-op invalid pools and locals preserve prior void result'],
   'limits':['Ruffle runs synthetic trace wrappers and convert_i for null/undefined; original remaining bodies and contexts are not executed.',
    'Local0 remains an opaque root assertion, inaccessible beyond the exact initial scope prefix. Inputs are copied, no object/scope lookup or ABC verifier.',
    'Only forward branches and represented primitive values; full AS3, Flash APIs and gameplay remain unsupported.']}
  a.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS AS3 opaque-root primitive locals: Ruffle/JDK/Magnolia native/Node; exact original prefixes, not game')
if __name__=='__main__':main()
