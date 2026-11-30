#!/usr/bin/env python3
"""Execute real CWS -> Java zlib -> Java ABC on the JVM targets, not gameplay."""
import argparse, tempfile
from pathlib import Path
import inspect_original_avm2_entry as ref
import test_avm2_int as r
import test_avm2_abc_java as tables
ROOT=Path(__file__).resolve().parent

def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('--cache',type=Path,required=True);p.add_argument('--magnolia',type=Path,required=True);a=p.parse_args()
 name='SnakeTutorial.swf';swf=ref.base.checked(a.cache/name,name);abc=ref.base.extract_abc(swf)
 reader=ref.structures.StructureReader(abc);info=reader.scan();metadata=ref.structures.signatures.base.reference.inspect_swf(swf)
 text=swf.hex();chunks=[text[i:i+512] for i in range(0,len(text),512)]
 with tempfile.TemporaryDirectory(prefix='as3-java-swf-native-') as tmp:
  d=Path(tmp);fixture=d/'SwfNativeActual.java';fixture.write_text('''import com.macromedia.flash.*;
public final class SwfNativeActual {
 static int digit(char c){return c<=57?c-48:c-87;}
 static byte[] decode(String[] s,int n){byte[] b=new byte[n];int p=0;for(String t:s)for(int i=0;i<t.length();i+=2)b[p++]=(byte)((digit(t.charAt(i))<<4)|digit(t.charAt(i+1)));return b;}
 public static void main(String[] args){String[] chunks={'''+','.join('"'+x+'"' for x in chunks)+'''};
  byte[] raw=decode(chunks,'''+str(len(swf))+''');Avm2SwfFile swf=Avm2SwfFile.read(raw);raw[0]=0;Avm2AbcFile abc=swf.abc();
  System.out.println(swf.version());System.out.println(swf.frameCount());System.out.println(swf.frameRateFixed8());System.out.println(swf.abcCount());System.out.println(swf.lazyInitialize(0));
  System.out.println(abc.methodCount());System.out.println(abc.scriptCount());for(int i=0;i<abc.scriptCount();i++)System.out.println(abc.scriptInitializer(i));
  System.out.println(abc.classCount());for(int i=0;i<abc.classCount();i++){System.out.println(abc.classNameIndex(i));System.out.println(abc.superNameIndex(i));System.out.println(abc.classFlags(i));System.out.println(abc.protectedNamespaceIndex(i));System.out.println(abc.instanceInitializer(i));System.out.println(abc.classInitializer(i));}
  for(int i=0;i<abc.methodCount();i++){byte[] code=abc.code(i);int h=0x811c9dc5;for(byte x:code)h=(h^(x&255))*0x01000193;System.out.println(code.length);System.out.println(h);}
  Avm2RootScopeMethod vm=new Avm2RootScopeMethod();System.out.println(abc.runPrimitive(0,vm,true,new int[abc.localCount(0)]));System.out.println(vm.resultTag());
 }}''')
  want=[metadata['swfVersion'],metadata['frames'],int(metadata['fps']*256),1,'true',info['methodBodyCount'],info['scriptCount'],*info['scriptInitializers']]
  classmeta=tables.class_tables(abc);want+=classmeta[:1+6*classmeta[0]]
  for x in info['methodBodies']:
   code=abc[x['codeOffset']:x['codeOffset']+x['codeLength']];h=0x811c9dc5
   for c in code:h=((h^c)*0x01000193)&0xffffffff
   if h>=0x80000000:h-=0x100000000
   want += [len(code),h]
  want+=['true',5]; expected=('\n'.join(map(str,want))+'\n').encode()
  src=ROOT/'src/com/macromedia/flash';names=['Avm2IntMethod','Avm2RootScopeMethod','Avm2AbcFile','Avm2SwfFile','FlashZlib'];r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,*[src/(n+'.java') for n in names],fixture])
  classes=sorted((d/'com/macromedia/flash').glob('*.class'))
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('persisted class differs: '+c.name)
  entry=d/'SwfNativeActual.class';inc=','.join(map(str,classes))
  jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'SwfNativeActual']);
  if jdk!=expected:raise ValueError('JDK differs from independent metadata')
  print('PASS real CWS -> player Java zlib/ABC -> void method on JDK; synthetic root',flush=True)
  native=r.run([a.magnolia.resolve(),'experiments/tools/applet.oak','run','--entry',entry,'--class','SwfNativeActual','--include',inc,'--max-steps','10000000'],timeout=900)
  if native!=expected:raise ValueError('native differs '+repr(native[-1000:]))
  print('PASS real CWS -> Java zlib/ABC on Magnolia native',flush=True)
  js=d/'swf.js';r.run([a.magnolia.resolve(),'build','--entry',entry,'--entry-class','SwfNativeActual','--class-files',inc,'--max-steps','10000000','--output',js],timeout=900);node=r.run(['node',js],timeout=900)
  if node!=expected:raise ValueError('Node differs '+repr(node[-1000:]))
  print('PASS real CWS -> Java zlib/ABC on Node; no AS3 game execution',flush=True)
if __name__=='__main__':main()
