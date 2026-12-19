#!/usr/bin/env python3
"""Forward If/Jump in Java: original SWF records, Ruffle and JVM targets.

The exact original branch instructions are tested with synthetic conditions;
no original loading/timeline state or original movie playback is claimed.
"""
import argparse, importlib.util, tempfile
from pathlib import Path
import test_avm2_int as r
import test_flash5_variables as v
from test_flash5_extract import push,integer,rawstr
ROOT=Path(__file__).resolve().parent;REPO=ROOT.parent

def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('--swf',type=Path,required=True);p.add_argument('--ruffle',type=Path,required=True);p.add_argument('--magnolia',type=Path,required=True);a=p.parse_args()
 spec=importlib.util.spec_from_file_location('extract',REPO/'experiments/tools/avm1-preloader-oracle.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
 swf=m.external(a.swf);actions,_=m.extract_action_tags(swf);body=actions[0][1]
 iff=body[165:170];jump=body[185:190]
 if iff!=bytes.fromhex('9d02001400') or jump!=bytes.fromhex('9902000a00'):raise ValueError('original branch records changed')
 # The copied If/Jump each retain their exact original displacement. The
 # surrounding instructions are owned scaffolding used to observe the path.
 filler=push(integer(9))+b'\x4d\x17'+push(rawstr(''))+b'\x17\x4c\x17\x4c\x17'
 if len(filler)!=20:raise ValueError('wrong If filler')
 short=push(integer(9))+b'\x4d\x17'
 if len(short)!=10:raise ValueError('wrong Jump filler')
 trace=lambda n:push(integer(n))+b'\x49'+push(integer(1))+b'\x60\x26'
 reference=b''
 for cond,want in ((0,9),(1,777),(-1,777)):
  reference+=push(integer(777)+integer(cond))+iff+filler+trace(want)
 reference+=push(integer(777))+jump+short+trace(777)
 with tempfile.TemporaryDirectory(prefix='flash5-branch-java-') as tmp:
  d=Path(tmp);movie=d/'branch.swf';movie.write_bytes(v.make_swf(reference));r.ruffle_trace(a.ruffle,movie,[1,1,1,1],5)
  fixture=d/'BranchOracleTest.java';fixture.write_text('''package com.macromedia.flash;
public class BranchOracleTest {
 static void yes(boolean b){if(!b)throw new RuntimeException();}
 public static void main(String[] args){byte[] body={'''+r.byte_array(body)+'''}, one={5,1},zero={5,0},text={0,65,0};
  Flash5ActionStack s=new Flash5ActionStack(5,8,true);
  yes(s.apply(150,one,0,one.length));System.out.println(s.branch(157,body,0,168,2));System.out.println(s.size());
  yes(s.apply(150,zero,0,zero.length));System.out.println(s.branch(157,body,0,168,2));System.out.println(s.size());
  System.out.println(s.branch(153,body,0,188,2));
  yes(s.apply(150,one,0,one.length));byte[] bad=new byte[body.length];System.arraycopy(body,0,bad,0,body.length);bad[168]=1;bad[169]=0;
  System.out.println(s.branch(157,bad,0,168,2));System.out.println(s.size());System.out.println(s.first(0));
  bad[168]=(byte)255;bad[169]=(byte)255;System.out.println(s.branch(157,bad,0,168,2));System.out.println(s.size());
  bad[168]=31;bad[169]=0;System.out.println(s.branch(157,bad,0,168,2));
  bad[168]=20;bad[169]=0;bad[200]=1;System.out.println(s.branch(157,bad,0,168,2));
  System.out.println(s.branch(157,body,0,168,1));yes(s.apply(23,body,0,0));
  yes(s.apply(150,text,0,text.length));System.out.println(s.branch(157,body,0,168,2));System.out.println(s.size());System.out.println(s.stringByte(0,0));
  byte[] pref=new byte[body.length+2];System.arraycopy(body,0,pref,2,body.length);yes(s.apply(23,body,0,0));yes(s.apply(150,one,0,one.length));System.out.println(s.branch(157,pref,2,170,2));System.out.println(s.size());
  Flash5ActionStack v4=new Flash5ActionStack(4,8,true);System.out.println(v4.branch(153,body,0,188,2));
 }}''')
  src=ROOT/'src/com/macromedia/flash';names=['Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank']
  r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(x+'.java') for x in names],fixture]);classes=[d/'com/macromedia/flash'/(x+'.class') for x in names]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs '+c.name)
  entry=d/'com/macromedia/flash/BranchOracleTest.class';inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));want=b'190\n0\n170\n0\n200\n-1\n1\n1\n-1\n1\n-1\n-1\n-1\n-1\n1\n65\n192\n0\n-1\n'
  jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'com.macromedia.flash.BranchOracleTest']);native=r.run([a.magnolia.resolve(),'experiments/tools/applet.oak','run','--entry',entry,'--class','com/macromedia/flash/BranchOracleTest','--include',inc,'--max-steps','3000000'],timeout=600)
  js=d/'branches.js';r.run([a.magnolia.resolve(),'build','--entry',entry,'--entry-class','com/macromedia/flash/BranchOracleTest','--class-files',inc,'--max-steps','3000000','--output',js],timeout=600);node=r.run(['node',js])
  if (jdk,native,node)!=(want,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={want!r}')
  print('PASS original SWF5 branch records: Ruffle and Java JDK/Magnolia native/Node; no original movie playback')
if __name__=='__main__':main()
