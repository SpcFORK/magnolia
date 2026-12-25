#!/usr/bin/env python3
"""Feed SHA-pinned actual AS3 ABC method bytes to the experimental engine.

Every selected real method begins getlocal_0/pushscope; exclude the exact
void bodies tested separately, and require atomic refusal with placeholder pools. This is a bounded
refusal test, NOT AS3 game execution, a verifier, or playback. Third-party
method bytes and generated fixture classes exist only in a temporary directory.
"""
import argparse,hashlib,json,sys,tempfile
from pathlib import Path
import inspect_original_avm2_entry as originals
import test_avm2_int as ref
ROOT=Path(__file__).resolve().parent

def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--cache',type=Path,required=True);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);o=ap.parse_args();mag=o.magnolia.resolve(strict=True)
 if o.output.exists():raise FileExistsError(o.output)
 bodies=[];meta={}
 for name,(size,digest) in originals.structures.ABC_PINS.items():
  raw=originals.base.checked(o.cache/name,name);abc=originals.base.extract_abc(raw)
  if len(abc)!=size or hashlib.sha256(abc).hexdigest()!=digest:raise ValueError('ABC hash mismatch')
  reader=originals.structures.StructureReader(abc);info=reader.scan();spans=reader.code_spans
  if len(spans)!=info['methodBodyCount']:raise ValueError('body count mismatch')
  extracted=[abc[start:start+length] for _,start,length in spans]
  if any(not b.startswith(b'\xd0\x30') or len(b)>4096 for b in extracted):raise ValueError('unexpected original body entry')
  bodies.extend(b for b in extracted if b != bytes.fromhex('d03047'));meta[name]={'swf_sha256':originals.base.PINS[name][1], 'abc_sha256':digest,'method_bodies':len(extracted),'opaque_method_bytes':sum(map(len,extracted))}
 if len(bodies)!=92:raise ValueError('unexpected body total')
 with tempfile.TemporaryDirectory(prefix='avm2-original-refusal-') as tmp:
  d=Path(tmp);src=ROOT/'src/com/macromedia/flash/Avm2IntMethod.java';root_src=ROOT/'src/com/macromedia/flash/Avm2RootScopeMethod.java';fixture=d/'Avm2RootOriginalRefusalTest.java'
  # Explicit ordinal/length boundaries prevent a different partition yielding
  # the same corpus fingerprint. No original body is stored in the report.
  corpus=b''.join(len(b).to_bytes(4,'big')+b for b in bodies)
  chunks=[]
  for i in range(0,len(bodies),8):
   calls=''.join('check("'+b.hex()+'",'+str(j)+');' for j,b in enumerate(bodies[i:i+8],i))
   chunks.append('static void part'+str(i//8)+'(){'+calls+'}')
  code='''import com.macromedia.flash.Avm2RootScopeMethod;
public final class Avm2RootOriginalRefusalTest {
 static Avm2RootScopeMethod m=new Avm2RootScopeMethod(); static int[] local={0,7,0,0}; static int[] ip={0}; static int[] up={0,-1};
 static int digit(char c){return c<=57?c-48:c-87;}
 static byte[] decode(String s){byte[] b=new byte[s.length()/2]; for(int i=0;i<b.length;i++) b[i]=(byte)((digit(s.charAt(i*2))<<4)|digit(s.charAt(i*2+1)));return b;}
 static void check(String s,int i){byte[] b=decode(s);boolean ok=m.run(b,true,1,ip,up,8);System.out.println(ok);System.out.println(m.result());System.out.println(m.resultIsUnsigned());System.out.println(local[1]);}
 '''+''.join(chunks)+'''public static void main(String[] args){if(!m.run(new byte[]{(byte)0xd0,48,46,1,72},true,1,ip,up,8))throw new RuntimeException();'''+''.join('part'+str(i)+'();' for i in range(len(chunks)))+'''}}
'''
  fixture.write_text(code);ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src,root_src,fixture]);cls=d/'com/macromedia/flash/Avm2IntMethod.class'
  if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash/Avm2IntMethod.class').read_bytes():raise ValueError('persisted engine differs')
  rootcls=d/'com/macromedia/flash/Avm2RootScopeMethod.class';
  if rootcls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash/Avm2RootScopeMethod.class').read_bytes():raise ValueError('persisted adapter differs')
  main=d/'Avm2RootOriginalRefusalTest.class';jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2RootOriginalRefusalTest']);native=ref.run([mag,'experiments/tools/applet.oak','run','--entry',main,'--class','Avm2RootOriginalRefusalTest','--include',str(cls)+','+str(rootcls),'--max-steps','4000000'],timeout=600);js=d/'refusals.js';ref.run([mag,'build','--entry',main,'--entry-class','Avm2RootOriginalRefusalTest','--class-files',str(cls)+','+str(rootcls),'--max-steps','4000000','--output',js],timeout=900);node=ref.run(['node',js]);expected=b'false\n-1\ntrue\n7\n'*len(bodies)
  if (jdk,native,node)!=(expected,)*3:raise ValueError('original body refusal or prior-result preservation differs across targets')
  report={'scope':'Fail-closed experimental AVM2 root-scope adapter on original SHA-checked ABC method bodies. No method execution or game playback.', 'originals':meta,'bodies_refused':len(bodies),'prior_unsigned_result_preserved':True,'same_jdk_native_node':True,'ordered_body_corpus_sha256':hashlib.sha256(corpus).hexdigest(),'engine_class_sha256':ref.sha(cls),'magnolia_sha256':ref.sha(mag),
  'limits':['The 17 exact void bodies are tested separately; each of the other 92 begins getlocal_0/pushscope and refuses under placeholder pools and supplied stack/scope bounds; this does not prove every body would refuse for every real pool or bound.', 'Method entry locals, real pools, objects, scope and verifier are not modeled; the test intentionally runs no original method.', 'The structural reader supplies byte spans and is not itself a verifier. Tests do not establish Adobe Flash behavior.']}
  o.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS 92 nontrivial real AS3 method bodies refuse atomically on JDK/native/Node; no game execution')
if __name__=='__main__':main()
