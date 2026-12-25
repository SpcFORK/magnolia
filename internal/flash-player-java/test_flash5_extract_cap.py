#!/usr/bin/env python3
"""Test 65536-byte string cap and extract capacity recovery on JVM targets."""
import argparse,hashlib,json,subprocess,tempfile
from pathlib import Path
ROOT=Path(__file__).resolve().parent;REPO=ROOT.parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def run(args):
 p=subprocess.run([str(x) for x in args],cwd=REPO,capture_output=True,timeout=600)
 if p.returncode:raise RuntimeError(f'{args}: {p.returncode} {p.stdout[-2000:]!r} {p.stderr[-2000:]!r}')
 return p.stdout
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',required=True,type=Path);ap.add_argument('--output',required=True,type=Path);a=ap.parse_args();mag=a.magnolia.resolve(strict=True)
 with tempfile.TemporaryDirectory(prefix='flash5-extract-cap-') as tmp:
  d=Path(tmp);src=ROOT/'test/Flash5ExtractCapTest.java';classes=[ROOT/'extension-classes/com/macromedia/flash'/f'{n}.class' for n in NAMES];parser=ROOT/'classes/com/macromedia/flash/SParser.class'
  run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',str(ROOT/'extension-classes')+':'+str(ROOT/'classes'),'-d',d,src]);main=d/'Flash5ExtractCapTest.class';include=','.join(map(str,[*classes,parser]))
  jdk=run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'extension-classes')+':'+str(ROOT/'classes'),'Flash5ExtractCapTest']);native=run([mag,'experiments/tools/applet.oak','run','--entry',main,'--class','Flash5ExtractCapTest','--include',include,'--max-steps','10000000']);js=d/'cap.js';run([mag,'build','--entry',main,'--entry-class','Flash5ExtractCapTest','--class-files',include,'--max-steps','10000000','--output',js]);node=run(['node',js])
  if (jdk,native,node)!=(b'PASS extract cap\n',)*3:raise AssertionError(f'{jdk!r} {native!r} {node!r}')
  report={'scope':'owned Java player stack 65536-byte ASCII aggregate capacity and extraction recovery','equal_jdk_native_node':True,'checks':['sixteen 4096-byte strings reach exact 65536 cap','extract reduces last string to 1, allowing a new 4095-byte push to reach cap again','duplicate refused without mutation at cap','pop and duplicate recover capacity'],'limits':['Safety stress does not execute Ruffle or original Flash player.','Uses elevated but bounded 10 million JVM steps; no playback or throughput claim.'],'fixture_sha256':sha(main),'stack_class_sha256':sha(classes[0]),'magnolia_sha256':sha(mag)}
  a.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS Flash extract 65536-byte cap: JDK/native/Node')
if __name__=='__main__':main()
