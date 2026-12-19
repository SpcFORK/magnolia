#!/usr/bin/env python3
"""Root MovieClip lookup/type using actual SWF5 action prefix and Ruffle.

Tests the standalone player-side stack, not the applet lifecycle; root is
opaque here. The separate player-bound context handles a narrow root stop.
"""
import argparse, importlib.util, struct, tempfile
from pathlib import Path
import test_avm2_int as r
import test_flash5_variables as v
from test_flash5_extract import integer, rawstr, push
ROOT=Path(__file__).resolve().parent; REPO=ROOT.parent

def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('--swf',type=Path,required=True);p.add_argument('--magnolia',type=Path,required=True);p.add_argument('--ruffle',type=Path,required=True);a=p.parse_args()
 spec=importlib.util.spec_from_file_location('extract',REPO/'experiments/tools/avm1-preloader-oracle.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
 swf=m.external(a.swf); actions,_=m.extract_action_tags(swf); body=actions[0][1]
 if body[85]!=0x1c:raise ValueError('real GetVariable offset changed')
 prefix=body[:86]; pool=body[:71]; push0=body[71:85]
 if prefix[0]!=0x88 or push0[0]!=0x96:raise ValueError('real prefix changed')
 check=b'\x44'+push(rawstr('movieclip'))+b'\x13'+push(integer(1))+b'\x60\x26'
 # The first sequence is the exact original ConstantPool/Push/GetVariable;
 # only the observation is synthetic. SWF5 lookups are case insensitive.
 actions=prefix+check+b'\x17'
 for name in ('_root','_ROOT','_rOoT'):
  actions+=push(rawstr(name))+b'\x1c'+check
 # Ruffle allows overwriting _root. The Java subset intentionally refuses
 # this assignment, rather than continuing to report a fabricated root.
 actions+=push(rawstr('_root')+integer(42))+b'\x1d'+push(rawstr('_root'))+b'\x1c'+push(integer(42))+b'\x49'+push(integer(1))+b'\x60\x26'
 with tempfile.TemporaryDirectory(prefix='flash5-root-java-') as tmp:
  d=Path(tmp); movie=d/'root.swf';movie.write_bytes(v.make_swf(actions));r.ruffle_trace(a.ruffle,movie,[1,1,1,1,1],5)
  fixture=d/'RootLookupTest.java';fixture.write_text('''package com.macromedia.flash;
public class RootLookupTest {
 static void yes(boolean v){if(!v)throw new RuntimeException();}
 static void root(Flash5ActionStack s,byte[] b){yes(s.apply(150,b,0,b.length));yes(s.apply(28,b,0,0));yes(s.type(s.size()-1)==10);yes(s.apply(68,b,0,0));int i=s.size()-1;yes(s.stringLength(i)==9);byte[] want={109,111,118,105,101,99,108,105,112};for(int j=0;j<want.length;j++)yes(s.stringByte(i,j)==want[j]);}
 public static void main(String[] args){byte[] p={'''+r.byte_array(pool[3:])+'''},b={'''+r.byte_array(push0[3:])+'''},e={};
 Flash5ActionStack s=new Flash5ActionStack(5,128,true);yes(s.apply(136,p,0,p.length));yes(s.apply(150,b,0,b.length));yes(s.apply(28,e,0,0));yes(s.size()==2 && s.type(0)==6 && s.type(1)==10);
 yes(!s.apply(18,e,0,0) && s.type(1)==10);yes(s.apply(76,e,0,0) && s.size()==3 && s.type(2)==10);yes(s.apply(23,e,0,0));yes(s.apply(68,e,0,0));yes(s.stringLength(1)==9);System.out.println("actual-prefix");
 root(new Flash5ActionStack(5,8,true),new byte[]{0,95,114,111,111,116,0});
 root(new Flash5ActionStack(5,8,true),new byte[]{0,95,82,79,79,84,0});
 root(new Flash5ActionStack(5,8,true),new byte[]{0,95,114,79,111,84,0});System.out.println("case");
 s=new Flash5ActionStack(5,8,true);b=new byte[]{0,95,114,111,111,116,120,0};yes(s.apply(150,b,0,b.length));yes(!s.apply(28,e,0,0)&&s.type(0)==0&&s.stringLength(0)==6);
 s=new Flash5ActionStack(5,8,false);b=new byte[]{0,95,114,111,111,116,0};yes(s.apply(150,b,0,b.length));yes(!s.apply(28,e,0,0));
 s=new Flash5ActionStack(4,8,true);yes(s.apply(150,b,0,b.length));yes(!s.apply(28,e,0,0));
 s=new Flash5ActionStack(5,8,true);b=new byte[]{0,95,114,111,111,116,0,7,42,0,0,0};yes(s.apply(150,b,0,b.length));yes(!s.apply(29,e,0,0)&&s.size()==2 && s.type(0)==0 && s.type(1)==7 && s.first(1)==42);
 System.out.println("refusals");}}
''')
  src=ROOT/'src/com/macromedia/flash';names=['Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank']
  r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in names],fixture])
  classes=[d/'com/macromedia/flash'/(n+'.class') for n in names]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class mismatch '+c.name)
  entry=d/'com/macromedia/flash/RootLookupTest.class'; includes=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']))
  expected=b'actual-prefix\ncase\nrefusals\n';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'com.macromedia.flash.RootLookupTest'])
  native=r.run([a.magnolia.resolve(),'experiments/tools/applet.oak','run','--entry',entry,'--class','com/macromedia/flash/RootLookupTest','--include',includes,'--max-steps','3000000'],timeout=600)
  js=d/'root.js';r.run([a.magnolia.resolve(),'build','--entry',entry,'--entry-class','com/macromedia/flash/RootLookupTest','--class-files',includes,'--max-steps','3000000','--output',js],timeout=600); node=r.run(['node',js])
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'root mismatch {jdk!r} {native!r} {node!r}')
  print('PASS exact original SWF5 _root prefix/type: Ruffle and Java on JDK/Magnolia native/Node; unsupported member operations refuse')
if __name__=='__main__':main()
