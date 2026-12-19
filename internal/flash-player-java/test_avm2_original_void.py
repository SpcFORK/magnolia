#!/usr/bin/env python3
"""Run exact no-op AVM2 method bodies extracted from the real Snake/Virus SWFs."""
import argparse,hashlib,json,struct,tempfile
from pathlib import Path
import inspect_original_avm2_entry as originals
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent
EXACT=bytes.fromhex('d03047')
def movie(bodies):
 ints=r.var(len(r.POOL))+b''.join(r.var(x&0xffffffff) for x in r.POOL[1:]);uints=r.var(len(r.UINTPOOL))+b''.join(r.var(x) for x in r.UINTPOOL[1:]);cp=ints+uints+bytes([1,2,5])+b'trace'+bytes([2,0x16,0,1,2,7,1,1]);methods=r.var(len(bodies)+1)+bytes([0,0,0,0])*(len(bodies)+1);code=b'\xd0\x30'
 for idx in range(len(bodies)):
  code+=b'\x40'+r.var(idx+1)+b'\xd0\x41\x00\x29\x5d\x01\x24'+bytes([idx+1])+b'\x4f\x01\x01'
 code+=b'\x47';body=r.var(len(bodies)+1)+bytes([0,4,1,0,1])+r.var(len(code))+code+b'\0\0'
 for i,raw in enumerate(bodies):body+=r.var(i+1)+bytes([1,1,1,2])+r.var(len(raw))+raw+b'\0\0'
 abc=struct.pack('<HH',16,46)+cp+methods+b'\0\0'+bytes([1,0,0])+body;bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8);data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+r.tag(69,struct.pack('<I',8))+r.tag(82,b'\0'*5+abc)+r.tag(1,b'')+r.tag(0,b'');return b'FWS\x0a'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--cache',type=Path,required=True);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);o=ap.parse_args();mag=o.magnolia.resolve(strict=True);ruffle=o.ruffle.resolve(strict=True)
 if o.output.exists():raise FileExistsError(o.output)
 bodies=[];meta={}
 for name,(size,digest) in originals.structures.ABC_PINS.items():
  raw=originals.base.checked(o.cache/name,name);abc=originals.base.extract_abc(raw)
  if len(abc)!=size or hashlib.sha256(abc).hexdigest()!=digest:raise ValueError('ABC SHA mismatch')
  reader=originals.structures.StructureReader(abc);reader.scan();matches=[(m,abc[s:s+l]) for m,s,l in reader.code_spans if abc[s:s+l]==EXACT]
  meta[name]={'swf_sha256':originals.base.PINS[name][1],'method_indices':[m for m,b in matches],'body_count':len(matches)};bodies.extend(b for m,b in matches)
 if len(bodies)!=17 or meta['SnakeTutorial.swf']['body_count']!=3 or meta['Virus.swf']['body_count']!=14:raise ValueError('unexpected original body count')
 with tempfile.TemporaryDirectory() as tmp:
  d=Path(tmp);swf=d/'original-void.swf';swf.write_bytes(movie(bodies));r.ruffle_trace(ruffle,swf,list(range(1,len(bodies)+1)))
  calls=''.join('check(new byte[]{'+r.byte_array(b)+'});' for b in bodies)
  fixture=d/'Avm2OriginalVoidTest.java';fixture.write_text('''import com.macromedia.flash.Avm2RootScopeMethod;
public class Avm2OriginalVoidTest {static Avm2RootScopeMethod m=new Avm2RootScopeMethod();static int[] p={0};static int[] u={0,-1};
static void check(byte[] code){System.out.println(m.run(code,true,1,p,u,8));System.out.println(m.resultIsVoid());System.out.println(m.resultIsUnsigned());System.out.println(m.resultIsBoolean());}
public static void main(String[] args){m.run(new byte[]{(byte)0xd0,48,46,1,72},true,1,p,u,8);'''+calls+'''byte[] v={(byte)0xd0,48,71};
System.out.println(m.run(v,false,1,p,u,8));System.out.println(m.resultIsVoid());
System.out.println(m.run(v,true,0,p,u,8));System.out.println(m.resultIsVoid());
System.out.println(m.run(v,true,1,null,u,8));System.out.println(m.resultIsVoid());
System.out.println(m.run(new byte[]{(byte)0xd0,48,71,0},true,1,p,u,8));System.out.println(m.resultIsVoid());
System.out.println(m.run(new byte[]{(byte)0xd0,48,38,72},true,1,p,u,8));System.out.println(m.resultIsVoid());System.out.println(m.resultIsBoolean());System.out.println(m.result());
System.out.println(m.run(v,false,1,p,u,8));System.out.println(m.resultIsVoid());System.out.println(m.resultIsBoolean());System.out.println(m.result());}}
''')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src/'Avm2IntMethod.java',src/'Avm2RootScopeMethod.java',fixture]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in ('Avm2IntMethod','Avm2RootScopeMethod')]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('persisted class differs')
  inc=','.join(map(str,classes));entry=d/'Avm2OriginalVoidTest.class';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2OriginalVoidTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2OriginalVoidTest','--include',inc,'--max-steps','5000000']);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2OriginalVoidTest','--class-files',inc,'--max-steps','5000000','--output',js]);node=r.run(['node',js]);expected=(('true\ntrue\nfalse\nfalse\n'*len(bodies))+('false\ntrue\n'*4)+'true\nfalse\ntrue\n1\nfalse\nfalse\ntrue\n1\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={expected!r}')
  o.output.write_text(json.dumps({'scope':'exact actual d0 30 47 scoped returnvoid method bodies in a generated wrapper with injected non-null root','originals':meta,'actual_body_count':len(bodies),'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'owned_wrapper_sha256':r.sha(swf),'controls':['each Ruffle call returns to a numbered trace; Java targets report successful void, with no unsigned/boolean tag','null root, zero scope capacity, invalid pools, trailing code and state-preservation controls','subsequent boolean result and failed call demonstrate tag transitions and atomic result'], 'limits':['Body bytes are copied exactly, but original movie objects, method signatures, scope chain, initializers and calling context are not executed; Ruffle calls them as owned generated functions.','Java adapter trusts the non-null root assertion and models only observable no-op/void for this exact body; it does not expose an object, scope chain, ABC verifier or game playback.']},indent=2)+'\n')
 print('PASS 17 exact original AS3 returnvoid bodies in Ruffle/JDK/native/Node wrappers; not game playback')
if __name__=='__main__':main()
