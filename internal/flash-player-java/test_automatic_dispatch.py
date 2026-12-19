#!/usr/bin/env python3
"""Automatic dispatch in the original Java player action method; no playback."""
import argparse,hashlib,importlib.util,json,subprocess,tempfile
from pathlib import Path
ROOT=Path(__file__).resolve().parent
REPO=ROOT.parent
SHA='2bde4d96b5b6695f8dd81afe005080c2bc6b9a14545f7cc8f35f49c71ac43cbc'
def run(*args):
 p=subprocess.run(list(map(str,args)),cwd=REPO,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=120)
 if p.returncode:raise RuntimeError(f'{args[0]} failed: {p.stdout[-3000:]!r} {p.stderr[-3000:]!r}')
 return p.stdout.decode()
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--swf',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 movie=a.swf.read_bytes()
 if hashlib.sha256(movie).hexdigest()!=SHA:raise ValueError('original SWF differs')
 spec=importlib.util.spec_from_file_location('extract',REPO/'experiments/tools/avm1-preloader-oracle.py');mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
 actions,_=mod.extract_action_tags(movie);body=actions[0][1]
 with tempfile.TemporaryDirectory(prefix='flash-auto-') as td:
  d=Path(td);b=d/'actions.bin';b.write_bytes(body)
  cp=':'.join(str(ROOT/x) for x in ('upgraded-classes','classes','extension-classes'))
  run('/usr/lib/jvm/jdk-11/bin/javac','-g:none','-cp',cp,'-d',d,ROOT/'test/Flash5AutomaticDispatchJdkTest.java')
  result=run('/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-Djava.awt.headless=true','-cp',str(d)+':'+cp,'com.macromedia.flash.Flash5AutomaticDispatchJdkTest',a.swf,b)
  expected=['original SWF5 root stop reaches timeline; getBytesLoaded refuses','new movie resets context; register bank automatic','same movie retains register state across action lists','constant pool cannot leak across movies','SWF2 retains original action behavior','SWF4 automatically dispatches supported typed Push','unsupported versions and actions refuse']
  if result.splitlines()!=expected:raise ValueError('unexpected test output '+result)
  report={'scope':'Actual original SWF5 header parsed by original Java ScriptPlayer, original DoAction bytes routed automatically by upgraded Flash action switch, under headless JDK Unsafe test fixture; no full player run',
   'swf_sha256':SHA,'first_action_sha256':hashlib.sha256(body).hexdigest(),'upgraded_flash_sha256':hashlib.sha256((ROOT/'upgraded-classes/com/macromedia/flash/Flash.class').read_bytes()).hexdigest(),
   'checks':expected,'limits':['Actual Java player constructor, full lifecycle, rendering and audio are not run. Unsafe is test-only.', 'Per-movie context lifetime is not established against a Flash reference; root.stop requires idle sound. This fixture has an incomplete loader and refuses getBytesLoaded; complete root byte calls and partial getBytesTotal are tested separately.', 'SWF4/5 stack is capped at 128; unsupported/newer versions stop, not complete Flash compatibility.']}
  a.output.write_text(json.dumps(report,indent=2)+'\n');print('PASS automatic Java action dispatch with actual SWF5 header and actions; not playback')
if __name__=='__main__':main()
