#!/usr/bin/env python3
"""Original SWF5 root.stop prefix: Ruffle timeline and player-side JVM stack.

Ruffle runs copied original actions in a two-frame synthetic movie. Magnolia
runs the Java operand stack; separate JDK integration exercises the original
Flash action method and timeline gate. Neither is complete movie playback.
"""
import argparse, importlib.util, os, re, shutil, signal, struct, subprocess, tempfile
from pathlib import Path
import test_avm2_int as ref
import test_flash5_variables as swf
from test_flash5_extract import integer, rawstr, push
ROOT=Path(__file__).resolve().parent

def main():
 p=argparse.ArgumentParser(description=__doc__)
 p.add_argument('--swf',type=Path,required=True);p.add_argument('--magnolia',type=Path,required=True);p.add_argument('--ruffle',type=Path,required=True);a=p.parse_args()
 sp=importlib.util.spec_from_file_location('extract',ROOT.parent/'experiments/tools/avm1-preloader-oracle.py');extract=importlib.util.module_from_spec(sp);sp.loader.exec_module(extract)
 actions,_=extract.extract_action_tags(extract.external(a.swf));body=actions[0][1]
 if body[0]!=0x88 or body[71]!=0x96 or body[85]!=0x1c or body[86]!=0x96 or body[91]!=0x52:raise ValueError('original action offsets changed')
 if ref.sha(a.ruffle)!=ref.RUFFLE_SHA:raise ValueError('Ruffle hash differs')
 xvfb=shutil.which('xvfb-run')
 if not xvfb:raise ValueError('xvfb-run missing')
 with tempfile.TemporaryDirectory(prefix='flash5-root-stop-') as tmp:
  d=Path(tmp)
  # Execute the precise real prefix then inspect its return and verify that
  # the rest of frame 1 runs but the timeline does not advance to frame 2.
  check=b'\x44'+push(rawstr('undefined'))+b'\x13'+push(integer(1))+b'\x60\x26'
  uppercase=push(integer(0)+rawstr('_ROOT'))+b'\x1c'+push(rawstr('STOP'))+b'\x52'+check
  first=body[:92]+check+push(integer(2))+b'\x26'+uppercase+b'\0'
  second=push(integer(3))+b'\x26\0'
  bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
  data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x02\x00'+ref.tag(12,first)+ref.tag(1,b'')+ref.tag(12,second)+ref.tag(1,b'')+ref.tag(0,b'')
  movie=d/'stop.swf';movie.write_bytes(b'FWS\x05'+struct.pack('<I',len(data)+8)+data)
  env={**os.environ,'LIBGL_ALWAYS_SOFTWARE':'1','RUST_LOG':'avm_trace=info,ruffle_core::context=info','RUST_LOG_STYLE':'never'}
  cmd=[xvfb,'-a',str(a.ruffle.resolve()),'--no-gui','--storage','memory','--filesystem-access-mode','deny','--tcp-connections','deny','--open-url-mode','deny','--load-behavior','blocking','--width','40','--height','40',str(movie)]
  process=subprocess.Popen(cmd,cwd=ROOT.parent,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,env=env,start_new_session=True)
  try:
   try: output,_=process.communicate(timeout=5)
   except subprocess.TimeoutExpired:
    os.killpg(process.pid,signal.SIGTERM);output,_=process.communicate(timeout=5)
  finally:
   if process.poll() is None:os.killpg(process.pid,signal.SIGKILL);process.wait()
  clean=re.sub(rb'\x1b\[[0-9;]*m',b'',output)
  traces=[int(x) for x in re.findall(rb'avm_trace\s*:\s*(-?\d+)\s*\r?\n',clean)]
  if traces!=[1,2,1] or b'Loaded SWF version 5' not in clean or re.search(rb'(?i)(verifyerror|panic|failed to parse)',clean):raise ValueError('Ruffle return or timeline differed: '+repr(clean[-3000:]))
  print('PASS Ruffle: actual prefix and uppercase root stop return undefined; frame continues, second frame does not run',flush=True)
  fixture=d/'RootStopStack.java';fixture.write_text('''package com.macromedia.flash;
public class RootStopStack {
 static void yes(boolean x){if(!x)throw new RuntimeException();}
 static byte[] empty={};
 static Flash5ActionStack setup(byte[] count,byte[] name,boolean root){Flash5ActionStack s=new Flash5ActionStack(5,16,root);yes(s.apply(150,count,0,count.length));byte[] n={0,95,114,111,111,116,0};yes(s.apply(150,n,0,n.length));yes(s.apply(28,empty,0,0));yes(s.apply(150,name,0,name.length));return s;}
 public static void main(String[] args){byte[] original={'''+ref.byte_array(body[:92])+'''},count={7,0,0,0,0},one={7,1,0,0,0},name={0,115,116,111,112,0},upper={0,83,84,79,80,0},bad={0,112,108,97,121,0};
 Flash5ActionStack s=new Flash5ActionStack(5,8,true);yes(s.apply(136,original,3,68));yes(s.apply(150,original,74,11));yes(s.apply(28,empty,0,0));yes(s.apply(150,original,89,2));yes(s.rootStopCall(0));yes(!s.rootStopCall(1));s.commitRootStop();yes(s.size()==1&&s.type(0)==3);yes(s.apply(23,empty,0,0));System.out.println("actual");
 s=setup(count,upper,true);yes(s.rootStopCall(0));s.commitRootStop();yes(s.type(0)==3&&s.size()==1);System.out.println("case");
 s=setup(one,name,true);yes(!s.rootStopCall(0));yes(s.size()==3&&s.first(0)==1&&s.stringByte(2,0)==115);
 s=setup(count,bad,true);yes(!s.rootStopCall(0));yes(s.size()==3&&s.stringByte(2,0)==112);
 s=new Flash5ActionStack(5,8,true);yes(!s.rootStopCall(0));
 s=new Flash5ActionStack(5,8,false);byte[] n={0,95,114,111,111,116,0};yes(s.apply(150,n,0,n.length));yes(!s.apply(28,empty,0,0));
 System.out.println("refusals");}}
''')
  src=ROOT/'src/com/macromedia/flash';names=['Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank']
  ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in names],fixture])
  classes=[d/'com/macromedia/flash'/(n+'.class') for n in names]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('persisted class differs '+c.name)
  entry=d/'com/macromedia/flash/RootStopStack.class';inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']))
  jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'com.macromedia.flash.RootStopStack'])
  native=ref.run([a.magnolia.resolve(),'experiments/tools/applet.oak','run','--entry',entry,'--class','com/macromedia/flash/RootStopStack','--include',inc,'--max-steps','3000000'],timeout=600)
  js=d/'stack.js';ref.run([a.magnolia.resolve(),'build','--entry',entry,'--entry-class','com/macromedia/flash/RootStopStack','--class-files',inc,'--max-steps','3000000','--output',js],timeout=600)
  node=ref.run(['node',js]);wanted=b'actual\ncase\nrefusals\n'
  if (jdk,native,node)!=(wanted,)*3:raise ValueError('Java stack mismatch '+repr((jdk,native,node)))
  print('PASS Java class stack: actual operands, undefined, case and atomic refusals on JDK/native/Node',flush=True)
if __name__=='__main__':main()
