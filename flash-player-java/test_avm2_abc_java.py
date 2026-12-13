#!/usr/bin/env python3
"""Check player-side ABC reader on two pinned actual movies, not playback.

An independent Python reader extracts and inventories the original ABC. The
Java parser consumes those exact bytes. Temporary generated Java embeds only
those original bytes, and is removed afterwards. Magnolia runs Java class
files; it does not implement ABC or SWF in Oak for this test.
"""
import argparse, hashlib, json, subprocess, tempfile
from pathlib import Path
import inspect_original_avm2_entry as ref
import test_avm2_int as test
ROOT=Path(__file__).resolve().parent

def signed(n):
 n &= 0xffffffff
 return n if n < 0x80000000 else n-0x100000000

def fingerprint(values):
 h=0x811c9dc5
 for v in values: h=((h ^ (v & 0xffffffff))*0x01000193)&0xffffffff
 return signed(h)

def class_tables(abc):
 # Independent Python readers validate the whole original first; re-read pool
 # records and instance/class tables without relying on Java's representation.
 validated=ref.structures.StructureReader(abc);validated.scan()
 sr=ref.structures.StructureReader(abc);r=sr.r
 if r.var()!=0:raise ValueError('metadata')
 count=r.var(); classes=[]
 for _ in range(count):
  name,supername,flags,protected=r.var(),r.var(),r.u8(),r.var()
  if r.var()!=0:raise ValueError('interfaces')
  init=r.var();classes.append([name,supername,flags,protected,init]);sr.trait_block('instance',count)
 for c in classes:
  c.append(r.var());sr.trait_block('class',count)
 pool=ref.structures.signatures.base.PoolReader(abc);pool.scan()
 pool.pos=pool.offsets['string-count'];ns=pool.var();strings=[b'']+[pool.take(pool.var()) for _ in range(max(ns-1,0))]
 pool.pos=pool.offsets['namespace-count'];nn=pool.var();namespaces=[(0,0)]+[(pool.u8(),pool.var()) for _ in range(max(nn-1,0))]
 pool.pos=pool.offsets['multiname-count'];nm=pool.var();names=[(0,0,0)]
 for _ in range(max(nm-1,0)):
  kind=pool.u8()
  if kind==7:
   namespace,name=pool.var(),pool.var()
  elif kind==9:
   name,namespace=pool.var(),pool.var()
  elif kind==27:
   name,namespace=0,pool.var()
  else:raise ValueError('name kind')
  names.append((kind,name,namespace))
 out=[len(classes)]
 for c in classes:out.extend(c)
 out.append(len(names))
 for n in names:out.extend(n)
 out.append(len(namespaces))
 for n in namespaces:out.extend(n)
 out.append(len(strings));out.extend(fingerprint(x) for x in strings)
 # Independently traverse all instance, class, script and body trait blocks.
 class TraitReader(ref.structures.StructureReader):
  def __init__(self,raw):
   super().__init__(raw);self.blocks=[]
  def trait_block(self,section,class_count):
   n=self.r.var();block=[]
   for _ in range(n):
    name,kind=self.r.var(),self.r.u8()
    slot,target=self.r.var(),self.r.var();default=0
    if kind in (0,6):
     default=self.r.var()
     if default and self.r.u8()!=3:raise ValueError('trait default')
    elif kind not in (1,4):raise ValueError('trait kind')
    block.append((name,kind,slot,target,default))
   self.blocks.append(block)
 tr=TraitReader(abc);tr.scan();out.append(len(tr.blocks))
 for block in tr.blocks:
  out.append(len(block))
  for record in block:out.extend(record)
 return out

def main():
 p=argparse.ArgumentParser(description=__doc__)
 p.add_argument('--cache',type=Path,required=True);p.add_argument('--magnolia',type=Path,required=True)
 p.add_argument('--movie',choices=['all',*ref.structures.ABC_PINS],default='SnakeTutorial.swf',help='select original; all is substantially slower')
 p.add_argument('--jdk-only',action='store_true',help='skip slow Magnolia native and Node routes')
 a=p.parse_args(); originals=[]; expected=[]
 for name,(size,digest) in ref.structures.ABC_PINS.items():
  if a.movie!='all' and a.movie!=name:continue
  swf=ref.base.checked(a.cache/name,name);abc=ref.base.extract_abc(swf)
  if len(abc)!=size or hashlib.sha256(abc).hexdigest()!=digest: raise ValueError('ABC hash')
  reader=ref.structures.StructureReader(abc);info=reader.scan()
  pools=reader.headers.pool
  # Read raw integer pools independently from beginning, preserving uint bits.
  cp=ref.signatures.base.PoolReader(abc) if hasattr(ref,'signatures') else ref.structures.signatures.base.PoolReader(abc)
  ni=cp.var(); ip=[0]+[signed(cp.var(32)) for _ in range(max(ni-1,0))]
  nu=cp.var(); up=[0]+[signed(cp.var(32)) for _ in range(max(nu-1,0))]
  expected += [info['methodBodyCount'],info['scriptCount'],fingerprint(info['scriptInitializers']),fingerprint(ip),fingerprint(up)]
  expected += class_tables(abc)
  for body in info['methodBodies']:
   code=abc[body['codeOffset']:body['codeOffset']+body['codeLength']]
   expected += [body['codeLength'],body['maxStack'],body['localCount'],body['initScope'],body['maxScope'],fingerprint(code)]
  originals.append((name,abc,info,reader,ip,up))
 with tempfile.TemporaryDirectory(prefix='avm2-java-abc-') as temp:
  d=Path(temp); src=ROOT/'src/com/macromedia/flash'
  fixture=d/'AbcActualTest.java'
  pieces=[]
  for _,abc,_,_,_,_ in originals:
   text=abc.hex(); chunks=[text[i:i+1024] for i in range(0,len(text),1024)]
   pieces.append('scan(new String[]{'+','.join('"'+chunk+'"' for chunk in chunks)+'},'+str(len(abc))+');')
  fixture.write_text('''import com.macromedia.flash.*;
public final class AbcActualTest {
 static int digit(char c){return c<=57?c-48:c-87;}
 static byte[] decode(String[] chunks,int n){byte[] b=new byte[n];int p=0;for(String s:chunks)for(int i=0;i<s.length();i+=2)b[p++]=(byte)((digit(s.charAt(i))<<4)|digit(s.charAt(i+1)));return b;}
 static int hash(int[] a){int h=0x811c9dc5;for(int x:a)h=(h^x)*0x01000193;return h;}
 static int hash(byte[] a){int h=0x811c9dc5;for(byte x:a)h=(h^(x&255))*0x01000193;return h;}
 static void scan(String[] text,int n){byte[] raw=decode(text,n);Avm2AbcFile f=Avm2AbcFile.read(raw);raw[0]=0;
  System.out.println(f.methodCount());System.out.println(f.scriptCount());int[] s=new int[f.scriptCount()];for(int i=0;i<s.length;i++)s[i]=f.scriptInitializer(i);System.out.println(hash(s));System.out.println(hash(f.intPool()));System.out.println(hash(f.uintPool()));
  System.out.println(f.classCount());for(int i=0;i<f.classCount();i++){System.out.println(f.classNameIndex(i));System.out.println(f.superNameIndex(i));System.out.println(f.classFlags(i));System.out.println(f.protectedNamespaceIndex(i));System.out.println(f.instanceInitializer(i));System.out.println(f.classInitializer(i));}
  System.out.println(f.nameCount());for(int i=0;i<f.nameCount();i++){System.out.println(f.nameKind(i));System.out.println(f.nameStringIndex(i));System.out.println(f.nameNamespaceIndex(i));}
  System.out.println(f.namespaceCount());for(int i=0;i<f.namespaceCount();i++){System.out.println(f.namespaceKind(i));System.out.println(f.namespaceStringIndex(i));}
  System.out.println(f.stringCount());for(int i=0;i<f.stringCount();i++){byte[] b=f.stringBytes(i);int h=hash(b);System.out.println(h);if(b.length>0){b[0]^=1;if(h!=hash(f.stringBytes(i)))throw new RuntimeException();}}
  System.out.println(f.traitBlockCount());for(int i=0;i<f.traitBlockCount();i++){System.out.println(f.traitCount(i));for(int j=0;j<f.traitCount(i);j++)for(int k=0;k<5;k++)System.out.println(f.traitField(i,j,k));}
  for(int i=0;i<f.methodCount();i++){System.out.println(f.codeLength(i));System.out.println(f.maxStack(i));System.out.println(f.localCount(i));System.out.println(f.initialScopeDepth(i));System.out.println(f.maxScopeDepth(i));byte[] b=f.code(i);System.out.println(hash(b));b[0]^=1;if(hash(b)==hash(f.code(i)))throw new RuntimeException();}
 }
 public static void main(String[] args){'''+''.join(pieces)+'''}}
''')
  classes=['Avm2IntMethod','Avm2RootScopeMethod','Avm2AbcFile']
  test.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,*[src/(n+'.java') for n in classes],fixture])
  for n in classes:
   if (d/'com/macromedia/flash'/(n+'.class')).read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(n+'.class')).read_bytes():raise ValueError('persisted class differs '+n)
  if (d/'com/macromedia/flash/Avm2AbcFile$Reader.class').read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash/Avm2AbcFile$Reader.class').read_bytes():raise ValueError('reader class differs')
  out=('\n'.join(map(str,expected))+'\n').encode()
  entry=d/'AbcActualTest.class'; inc=','.join(str(x) for x in (d/'com/macromedia/flash').glob('*.class'))
  jdk=test.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'AbcActualTest'])
  if jdk!=out:raise ValueError('JDK and independent reader disagree')
  print('PASS JDK: '+str(len(originals))+' actual ABC(s), class/name/namespace/string/trait tables and '+str(sum(x[2]['methodBodyCount'] for x in originals))+' method records match independent Python; defensive copies',flush=True)
  if a.jdk_only:return
  native=test.run([a.magnolia.resolve(),'experiments/tools/applet.oak','run','--entry',entry,'--class','AbcActualTest','--include',inc,'--max-steps','10000000'],timeout=900)
  if native!=out:raise ValueError('Magnolia native differs')
  print('PASS Magnolia native: actual ABCs match JDK/Python',flush=True)
  js=d/'abc.js';test.run([a.magnolia.resolve(),'build','--entry',entry,'--entry-class','AbcActualTest','--class-files',inc,'--max-steps','10000000','--output',js],timeout=900)
  node=test.run(['node',js],timeout=900)
  if node!=out:raise ValueError('Node differs')
  print('PASS Node: actual ABCs match JDK/Python; no game execution',flush=True)
if __name__=='__main__':main()
