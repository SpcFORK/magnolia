#!/usr/bin/env python3
"""Exact original AS3 prefix plus synthetic return, not an original method call."""
import argparse,hashlib,json,tempfile
from pathlib import Path
import inspect_original_avm2_entry as original
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent
PREFIX=bytes.fromhex('d0302182d62182d7')
def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('--cache',type=Path,required=True);p.add_argument('--magnolia',type=Path,required=True);p.add_argument('--ruffle',type=Path,required=True);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 metadata={}
 for name,method in (('SnakeTutorial.swf',10),('Virus.swf',49)):
  raw=original.base.checked(a.cache/name,name);abc=original.base.extract_abc(raw);reader=original.structures.StructureReader(abc);reader.scan()
  body=next(abc[s:s+n] for m,s,n in reader.code_spans if m==method)
  if not body.startswith(PREFIX):raise ValueError('original prefix changed')
  metadata[name]={'swf_sha256':original.base.PINS[name][1],'method_index':method,'body_bytes':len(body),'prefix_sha256':hashlib.sha256(PREFIX).hexdigest()}
 with tempfile.TemporaryDirectory(prefix='avm2-original-nullish-') as tmp:
  d=Path(tmp); suffix=PREFIX[2:];codes=[suffix+bytes([0xd2,0x48]),suffix+bytes([0xd3,0x48])]
  # swf_for inserts exactly the original d0 30 scope prefix; conversion
  # and return are synthetic and used only to observe initialized locals.
  movie=d/'prefix.swf';movie.write_bytes(r.swf_for([{'code':(c[:-1]+b'\x73\x48').hex()} for c in codes]));r.ruffle_trace(a.ruffle,movie,[0,0])
  test=d/'OriginalNullishPrefixTest.java';test.write_text('''import com.macromedia.flash.*;public final class OriginalNullishPrefixTest {
  public static void main(String[] z){Avm2IntMethod m=new Avm2IntMethod();Avm2RootScopeMethod root=new Avm2RootScopeMethod();int[] l={0,7,8,9},p={0},u={0};
  byte[] first=new byte[]{33,(byte)130,(byte)214,33,(byte)130,(byte)215,(byte)210,72};
  byte[] second=new byte[]{33,(byte)130,(byte)214,33,(byte)130,(byte)215,(byte)211,72};
  for(byte[] b:new byte[][]{first,second}){System.out.println(m.runAllowNullish(b,l,p,u,8));System.out.println(m.resultIsUndefined());System.out.println(m.resultIsNull());System.out.println(l[2]);System.out.println(m.run(b,l,p,u,8));System.out.println(m.resultIsUndefined());}
  System.out.println(root.runAllowNullish(new byte[]{(byte)208,48,33,(byte)130,(byte)214,33,(byte)130,(byte)215,(byte)210,72},true,1,p,u,8));
  }}''')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src/'Avm2IntMethod.java',src/'Avm2RootScopeMethod.java',test]);classes=[d/'com/macromedia/flash'/f'{n}.class' for n in ('Avm2IntMethod','Avm2RootScopeMethod')]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs')
  entry=d/'OriginalNullishPrefixTest.class';inc=','.join(map(str,classes));mag=a.magnolia.resolve(strict=True)
  jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'OriginalNullishPrefixTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','OriginalNullishPrefixTest','--include',inc,'--max-steps','5000000'],timeout=600);js=d/'prefix.js';r.run([mag,'build','--entry',entry,'--entry-class','OriginalNullishPrefixTest','--class-files',inc,'--max-steps','5000000','--output',js],timeout=600);node=r.run(['node',js]);expected=b'true\ntrue\nfalse\n8\nfalse\ntrue\n'*2+b'false\n'
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch {jdk!r} {native!r} {node!r} wanted {expected!r}')
  a.output.write_text(json.dumps({'scope':'exact eight-byte original AS3 prefixes followed by synthetic local read/return; original method and game are not run','originals':metadata,'prefix_hex':PREFIX.hex(),'source_suffix_run_on_direct_engine':True,'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(movie),'controls':['legacy value-only API refuses prefix and retains previous undefined result','root adapter refuses locals','input locals remain unchanged'],'limits':['getlocal_2/getlocal_3, returnvalue, Ruffle convert_i and external locals are injected solely to observe the prefix. Remaining original method, objects, fields, real scope, side effects and gameplay are not run.']},indent=2)+'\n')
 print('PASS identical original Snake/Virus nullish prefixes with injected return: Ruffle/JDK/native/Node; no game')
if __name__=='__main__':main()
