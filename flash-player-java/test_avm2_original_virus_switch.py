#!/usr/bin/env python3
"""Exact Virus SWF method 47 lookupswitch bytes with injected test branches."""
import argparse,hashlib,json,tempfile
from pathlib import Path
import inspect_original_avm2_entry as orig
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent
BODY_SHA='a5dd75501c4fb4c5a45a76f0f5f4600fd2be5a0ac12e52b027d18f8f0ffd95e4'
SWITCH=bytes.fromhex('1bb4ffff048cffff96ffffa0ffffaaffffb4ffff')
TARGETS=[6,16,26,36,46]
def s24(x):return (x&0xffffff).to_bytes(3,'little')
def wrapped(index,fragment):
 # Reproduce the original switch offset and all five original target offsets.
 # Original target labels (0x09) survive; their remaining original bodies are
 # replaced by synthetic push/return scaffolding. Values are injected.
 code=bytearray([2]*143);code[0:4]=b'\x10'+s24(120-4)
 for position,value in zip(TARGETS,[11,22,33,44,55]):
  code[position:position+7]=b'\x09\x24'+bytes([value])+b'\x10'+s24(142-(position+7))
 code[120:122]=b'\x24'+bytes([index&255]);code[122:142]=fragment;code[142]=0x48
 return bytes(code)
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--cache',type=Path,required=True);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 raw=orig.base.checked(a.cache/'Virus.swf','Virus.swf');abc=orig.base.extract_abc(raw);size,digest=orig.structures.ABC_PINS['Virus.swf']
 if len(abc)!=size or hashlib.sha256(abc).hexdigest()!=digest:raise ValueError('ABC digest mismatch')
 reader=orig.structures.StructureReader(abc);reader.scan();body=[abc[at:at+n] for idx,at,n in reader.code_spans if idx==47]
 if len(body)!=1 or len(body[0])!=143 or hashlib.sha256(body[0]).hexdigest()!=BODY_SHA:raise ValueError('unexpected original body')
 frag=body[0][122:142]
 if frag!=SWITCH or any(body[0][t]!=9 for t in TARGETS):raise ValueError('unexpected original switch or labels')
 indices=[-1,0,1,2,3,4,5];expected=[55,11,22,33,44,55,55];cases=[wrapped(i,frag) for i in indices]
 with tempfile.TemporaryDirectory(prefix='virus-switch-') as tmp:
  d=Path(tmp);swf=d/'virus-switch-fragment.swf';swf.write_bytes(r.swf_for([{'code':c.hex()} for c in cases]));r.ruffle_trace(a.ruffle,swf,expected)
  calls=[];want=[]
  for code,value in zip(cases,expected):
   calls.append('b=new byte[]{'+r.byte_array(code)+'};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());System.out.println(m.resultIsUnsigned());');want+=['true',str(value),'false','false']
  # Root-scoped adapter rejects the same table's backward edges even when
  # injected input would only take a branch to a returning test block.
  calls.append('s.run(new byte[]{(byte)208,48,38,72},true,1,p,u,8);')
  for code in cases:
   calls.append('b=new byte[]{'+r.byte_array(b'\xd0\x30'+code)+'};System.out.println(s.run(b,true,1,p,u,8));System.out.println(s.result());System.out.println(s.resultIsBoolean());');want+=['false','1','true']
  methods=['static void part'+str(i)+'(){'+x+'}' for i,x in enumerate(calls)];f=d/'VirusSwitchTest.java';f.write_text('import com.macromedia.flash.*;public class VirusSwitchTest{static Avm2IntMethod m=new Avm2IntMethod();static Avm2RootScopeMethod s=new Avm2RootScopeMethod();static int[] l={0},p={0},u={0};static byte[] b;'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src/'Avm2IntMethod.java',src/'Avm2RootScopeMethod.java',f]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in ('Avm2IntMethod','Avm2RootScopeMethod')]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs')
  inc=','.join(map(str,classes));entry=d/'VirusSwitchTest.class';mag=a.magnolia.resolve(strict=True);jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'VirusSwitchTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','VirusSwitchTest','--include',inc,'--max-steps','5000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','VirusSwitchTest','--class-files',inc,'--max-steps','5000000','--output',js],timeout=600);node=r.run(['node',js]);want=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(want,)*3:raise ValueError(f'mismatch JDK={jdk!r}, native={native!r}, node={node!r}, wanted={want!r}')
  a.output.write_text(json.dumps({'scope':'exact 20-byte lookupswitch and five target label bytes from original Virus method body 47, executed in synthetic wrappers with injected indices','source_swf_sha256':orig.base.PINS['Virus.swf'][1],'abc_sha256':digest,'method_body_sha256':BODY_SHA,'fragment_offset':122,'fragment_sha256':hashlib.sha256(frag).hexdigest(),'original_label_offsets':TARGETS,'injected_indices':indices,'observed_values':expected,'same_ruffle_jdk_native_node':True,'wrapper_swf_sha256':r.sha(swf),'limits':['Only the switch instruction and target label bytes/relative offsets are original; original target block contents, setup and returnvoid were replaced by injected test scaffolding.','Original objects, method signature, pool, original control-flow semantics and game context are not executed.','The root-scoped adapter deliberately refuses all these backwards switch offsets; only the separate bounded integer engine executes this fragment.']},indent=2)+'\n')
 print('PASS exact original Virus lookupswitch/labels with injected indices: Ruffle/JDK/native/Node; not original game context')
if __name__=='__main__':main()
