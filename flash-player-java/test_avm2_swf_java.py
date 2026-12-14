#!/usr/bin/env python3
"""JDK player-class regression on pinned actual SWFs and corrupted controls.

The SWF/ABC parser and primitive method engine are Java class files. Python
only extracts independent expected metadata and generates temporary mutants.
No game initialization, object semantics, rendering or playback is claimed.
"""
import argparse, hashlib, importlib.util, struct, subprocess, tempfile, zlib
from pathlib import Path
import inspect_original_avm2_entry as ref
ROOT=Path(__file__).resolve().parent

def run(args):
 p=subprocess.run([str(x) for x in args],capture_output=True,timeout=120)
 if p.returncode: raise RuntimeError(f'{args[0]}: {p.stdout[-1500:]!r} {p.stderr[-1500:]!r}')
 return p.stdout.decode().splitlines()

def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--cache',type=Path,required=True);a=ap.parse_args()
 with tempfile.TemporaryDirectory(prefix='avm2-swf-jdk-') as tmp:
  d=Path(tmp); sources=ROOT/'src/com/macromedia/flash';classdir=d/'classes';classdir.mkdir()
  names=['Avm2IntMethod','Avm2RootScopeMethod','Avm2AbcFile','Avm2SwfFile','FlashZlib']
  test=d/'SwfActual.java';test.write_text('''import com.macromedia.flash.*;import java.nio.file.*;
public class SwfActual {
 static void accept(byte[] b){Avm2SwfFile s=Avm2SwfFile.read(b);Avm2AbcFile a=s.abc();int ok=0;
  Avm2RootScopeMethod vm=new Avm2RootScopeMethod();
  for(int i=0;i<a.methodCount();i++){int[] frame=new int[a.localCount(i)];int tag=vm.resultTag(),value=vm.result();
   boolean pass=a.runPrimitive(i,vm,true,frame);if(pass){if(a.codeLength(i)!=3 || vm.resultTag()!=5)throw new AssertionError("unexpected real method accepted");ok++;}
   else if(vm.resultTag()!=tag || vm.result()!=value)throw new AssertionError("refusal changed result");
   for(int x:frame)if(x!=0)throw new AssertionError("mutated frame");
  }
  if(a.runPrimitive(-1,vm,true,new int[]{0}) || a.runPrimitive(0,vm,false,new int[a.localCount(0)]) || a.runPrimitive(0,vm,true,new int[0]))throw new AssertionError("invalid invocation");
  System.out.println(s.version()+" "+s.frameCount()+" "+s.frameRateFixed8()+" "+a.methodCount()+" "+a.scriptCount()+" "+ok);
 }
 public static void main(String[] args)throws Exception{for(String p:args){byte[] b=Files.readAllBytes(Paths.get(p));
  if(p.endsWith(".multi")){Avm2SwfFile s=Avm2SwfFile.read(b);byte[] name=s.abcName(1);if(name.length!=6 || name[0]!=115)throw new AssertionError();name[0]=0;if(s.abcName(1)[0]!=115)throw new AssertionError();System.out.println(s.abcCount()+" "+s.abc(0).methodCount()+" "+s.abc(1).methodCount()+" "+s.lazyInitialize(0)+" "+s.lazyInitialize(1));}
  else if(p.endsWith(".pool")){Avm2AbcFile a=Avm2AbcFile.read(b);int[] i=a.intPool(),u=a.uintPool();System.out.println(i[i.length-4]+" "+i[i.length-3]+" "+i[i.length-2]+" "+i[i.length-1]+" "+u[1]+" "+u[2]+" "+u[3]+" "+u[4]);}
  else if(p.endsWith(".abc")){try{Avm2AbcFile.read(b);System.out.println("accepted");}catch(IllegalArgumentException expected){System.out.println("refused");}}
  else {try{accept(b);}catch(IllegalArgumentException expected){System.out.println("refused");}}
 }} }
''')
  run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',classdir,*[sources/(n+'.java') for n in names],test])
  classfiles=['Avm2IntMethod','Avm2RootScopeMethod','Avm2AbcFile','Avm2AbcFile$Reader','Avm2SwfFile','FlashZlib','FlashZlib$Bits','FlashZlib$Huffman']
  for n in classfiles:
   path=Path('com/macromedia/flash')/(n+'.class')
   if (classdir/path).read_bytes()!=(ROOT/'extension-classes'/path).read_bytes(): raise ValueError('persisted class mismatch '+n)
  arguments=[];expected=[];orig=[]
  for name in ref.structures.ABC_PINS:
   raw=ref.base.checked(a.cache/name,name); abc=ref.base.extract_abc(raw)
   reader=ref.structures.StructureReader(abc);info=reader.scan(); env=ref.structures.signatures.base.reference.inspect_swf(raw)
   nop=sum(abc[s:s+n]==bytes.fromhex('d03047') for _,s,n in reader.code_spans)
   result=f"{env['swfVersion']} {env['frames']} {int(env['fps']*256)} {info['methodBodyCount']} {info['scriptCount']} {nop}"
   path=d/name;path.write_bytes(raw);arguments.append(path);expected.append(result)
   unpack=zlib.decompress(raw[8:]);fws=d/('fws-'+name);fws.write_bytes(b'F'+raw[1:8]+unpack);arguments.append(fws);expected.append(result)
   orig.append((raw,abc,reader))
  raw,abc,reader=orig[0]; body=zlib.decompress(raw[8:])
  # A synthetic envelope containing two unmodified ABCs from the real movies
  # tests order, lazy flags and defensive name copies, not game behavior.
  virus=orig[1][1]; payload=struct.pack('<I',0)+b'second\0'+virus
  tag=struct.pack('<HI',(82<<6)|63,len(payload))+payload
  if body[-2:]!=b'\0\0':raise ValueError('original top-level End moved')
  double=body[:-2]+tag+body[-2:];declared=(len(double)+8).to_bytes(4,'little')
  for signature,data in ((b'F',double),(b'C',zlib.compress(double))):
   path=d/('two-'+signature.decode()+'.multi');path.write_bytes(signature+raw[1:4]+declared+data)
   arguments.append(path);expected.append('2 15 94 true false')
  # Insert high-bit U32 entries into a real ABC without changing any existing
  # pool indices. Values are stored as signed JVM int bit patterns.
  def var(x):
   out=[]
   while x>=128:out.append((x&127)|128);x>>=7
   return bytes(out+[x])
  if abc[4:7]!=bytes([2,10,0]):raise ValueError('unexpected original integer pools')
  values=[0xffffffff,0x7fffffff,0x80000000,0]
  wide=abc[:4]+bytes([6,10])+b''.join(var(x) for x in values)+bytes([5])+b''.join(var(x) for x in values)+abc[7:]
  ref.structures.StructureReader(wide).scan()
  poolfile=d/'wide.pool';poolfile.write_bytes(wide);arguments.append(poolfile)
  expected.append('-1 2147483647 -2147483648 0 -1 2147483647 -2147483648 0')
  def recoded(b): return raw[:8]+zlib.compress(b)
  mutants=[b'Z'+raw[1:],raw[:-1],raw+b'\0',raw[:-1]+bytes([raw[-1]^1]),
           raw[:4]+(1000001).to_bytes(4,'little')+raw[8:],raw[:4]+(len(body)+9).to_bytes(4,'little')+raw[8:]]
  def movie_with(extra):
   data=body[:-2]+extra+body[-2:]
   return raw[:4]+(len(data)+8).to_bytes(4,'little')+zlib.compress(data)
  invalid=bytearray(payload);invalid[11]=17 # second ABC minor version
  badtag=struct.pack('<HI',(82<<6)|63,len(invalid))+invalid
  badflags=bytearray(payload);badflags[0]=2
  badflagtag=struct.pack('<HI',(82<<6)|63,len(badflags))+badflags
  mutants.extend([movie_with(badtag),movie_with(badflagtag),movie_with(tag*16)])
  attr=body.find(bytes.fromhex('441118000000'));assert attr>=0
  v=bytearray(body);v[attr+2]&=~8;mutants.append(recoded(v))
  avm=body.find(bytes.fromhex('10002e00'));assert avm>=0
  v=bytearray(body);v[avm]=17;mutants.append(recoded(v))
  for idx,mut in enumerate(mutants):
   path=d/('bad'+str(idx)+'.swf');path.write_bytes(mut);arguments.append(path);expected.append('refused')
  o=reader.offsets
  changes={'metadata-count':1,'class-count':0,'first-instance-name':0,'first-instance-flags':0,
           'first-protected-namespace':0,'first-interface-count':1,'first-instance-init':127,
           'first-trait-name':0,'first-trait-tag':15,'first-class-init':127,'first-script-init':127,
           'body-count':0,'second-body-method':0,'first-body-max-stack':33,
           'first-body-local-count':0,'first-body-code-length':0,'first-body-exception-count':1}
  for label,value in changes.items():
   v=bytearray(abc);v[o[label]]=value;path=d/('abc-'+label+'.abc');path.write_bytes(v);arguments.append(path);expected.append('refused')
  for i,cut in enumerate((0,4,100,len(abc)-1)):
   path=d/('trunc'+str(i)+'.abc');path.write_bytes(abc[:cut]);arguments.append(path);expected.append('refused')
  got=run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',classdir,'SwfActual',*arguments])
  if got!=expected:
   for path,x,y in zip(arguments,expected,got):
    if x!=y: print(path.name,'expected',x,'got',y)
   raise ValueError('JDK actual SWFs or malformed controls differ')
  print('PASS Java classes: original Snake/Virus CWS and FWS, two-block envelopes, 17 no-op bodies, 92 atomic refusals; high-bit pools and '+str(len(expected)-7)+' malformed controls')
  print('Scope: synthetic opaque root and zero locals; no original game execution or rendering.')
if __name__=='__main__':main()
