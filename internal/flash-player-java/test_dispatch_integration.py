#!/usr/bin/env python3
"""Automatic original Flash dispatch, JDK headless fixture and original SWF.

Original Applet construction and playback are not exercised. Unsafe appears
only in the fixture. Separate stack suites cover the many individual opcodes.
"""
import argparse,hashlib,importlib.util,json,struct,subprocess,tempfile
from pathlib import Path
ROOT=Path(__file__).resolve().parent; REPO=ROOT.parent
ORIGINAL=ROOT/'classes/com/macromedia/flash/Flash.class';UPGRADED=ROOT/'upgraded-classes/com/macromedia/flash/Flash.class'
ORIGINAL_SHA='74bea8580390e8488cce578ac0d09370c1e7cc73109817dd923b1e54551313bc'
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def run(args,check=True,timeout=180):
 p=subprocess.run([str(x) for x in args],cwd=REPO,capture_output=True,timeout=timeout)
 if check and p.returncode:raise RuntimeError(f'{args[0]} exit {p.returncode}: {p.stdout[-3000:]!r} {p.stderr[-3000:]!r}')
 return p
def load(name,file):
 base=REPO/'experiments/tools' if file=='avm1-preloader-oracle.py' else REPO/'tools'
 spec=importlib.util.spec_from_file_location(name,base/file);mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod);return mod
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--output',type=Path,required=True);ap.add_argument('--swf',type=Path,required=True);ap.add_argument('--magnolia',type=Path);ap.add_argument('--java',default='/usr/lib/jvm/jdk-11/bin/java');ap.add_argument('--javac',default='/usr/lib/jvm/jdk-11/bin/javac');a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 if sha(ORIGINAL)!=ORIGINAL_SHA:raise ValueError('original class differs')
 extractor=load('real_action_extract','avm1-preloader-oracle.py');reference=load('purpose_reference','historic-media-purpose.py');raw=extractor.external(a.swf);actions,_=extractor.extract_action_tags(raw);body=actions[0][1];records=reference.action_records(body)['records']
 if [r['opcode'] for r in records[:3]] != [0x88,0x96,0x1c]:raise ValueError('original action sequence changed')
 values=records[1]['values'];hi,lo=struct.unpack('<II',bytes.fromhex(values[0]['hex']));text=records[3]['values'][0]['value'].encode('ascii');signed=lambda n:n if n<2147483648 else n-4294967296
 if values[1]['value']!='_root' or text!=b'stop' or records[4]['opcode']!=0x52:raise ValueError('real root/CallMethod prefix changed')
 name=records[6]['values'][0]['value'].encode('ascii');nextname=records[8]['values'][0]['value'].encode('ascii')
 if name!=b'PercentLoaded' or nextname!=b'getBytesLoaded' or records[9]['opcode']!=0x52:raise ValueError('next real method changed')
 expected=('\n'.join(map(str,['Unsupported or unsafe Flash CallMethod',4,0,len(name),*name,6,signed(hi),signed(lo),10,0,len(nextname),*nextname]))+'\n').encode()
 with tempfile.TemporaryDirectory(prefix='flash5-auto-integration-') as tmp:
  d=Path(tmp);tool=d/'tool';tool.mkdir();generated=d/'edited/com/macromedia/flash/Flash.class';export='java.base/jdk.internal.org.objectweb.asm=ALL-UNNAMED'
  run([a.javac,'--add-exports',export,'-d',tool,ROOT/'tools/Flash5DispatchTransformer.java',ROOT/'tools/Flash5SoundTransformer.java']);transform=[a.java,'--add-exports',export,'-cp',tool,'Flash5DispatchTransformer'];run([*transform,ORIGINAL,generated])
  if generated.read_bytes()!=UPGRADED.read_bytes():raise ValueError('upgraded class not reproducible')
  sound=d/'edited/com/macromedia/flash/Sound.class';soundtransform=[a.java,'--add-exports',export,'-cp',tool,'Flash5SoundTransformer']
  run([*soundtransform,ROOT/'classes/com/macromedia/flash/Sound.class',sound])
  if sound.read_bytes()!=(ROOT/'upgraded-classes/com/macromedia/flash/Sound.class').read_bytes():raise ValueError('upgraded Sound not reproducible')
  again=run([*soundtransform,ROOT/'classes/com/macromedia/flash/Sound.class',sound],check=False)
  if again.returncode==0 or b'refusing to overwrite output' not in again.stderr:raise ValueError('Sound overwrite accepted')
  broken=d/'bad-sound.class';broken.write_bytes(sound.read_bytes())
  wrong=run([*soundtransform,broken,d/'rejected-sound.class'],check=False)
  if wrong.returncode==0 or b'SHA-256 differs' not in wrong.stderr:raise ValueError('non-original Sound accepted')
  names=['Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank','Flash5ActionStack','Flash5AutomaticContext'];rebuilt=d/'extensions';rebuilt.mkdir()
  run([a.javac,'--release','8','-g:none','-cp',str(d/'edited')+':'+str(ROOT/'classes'),'-d',rebuilt,*[ROOT/'src/com/macromedia/flash'/(n+'.java') for n in names]])
  for name in names:
   if (rebuilt/'com/macromedia/flash'/(name+'.class')).read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(name+'.class')).read_bytes():raise ValueError('extension class not reproducible: '+name)
  duplicate=run([*transform,ORIGINAL,generated],check=False)
  if duplicate.returncode==0 or b'refusing to overwrite output' not in duplicate.stderr:raise ValueError('output overwrite accepted')
  tampered=d/'bad.class';data=bytearray(ORIGINAL.read_bytes());data[-1]^=1;tampered.write_bytes(data);bad=run([*transform,tampered,d/'rejected.class'],check=False)
  if bad.returncode==0 or b'SHA-256 differs' not in bad.stderr:raise ValueError('tampered source accepted')
  original_cp=str(ROOT/'classes');upgraded_cp=str(d/'edited')+':'+original_cp+':'+str(ROOT/'extension-classes');out=d/'test';out.mkdir();control=d/'control';control.mkdir()
  run([a.javac,'-g:none','-cp',upgraded_cp,'-d',out,ROOT/'test/Flash5AutomaticDispatchJdkTest.java',ROOT/'test/Flash5RealActionDispatchJdkTest.java',ROOT/'test/Flash5RootStopJdkTest.java',ROOT/'test/Flash5MBDispatchJdkTest.java',ROOT/'test/Flash5OriginalDispatchJdkTest.java',ROOT/'test/Flash5BranchDispatchJdkTest.java']);run([a.javac,'-g:none','-cp',original_cp,'-d',control,ROOT/'test/Flash2DispatchControlJdkTest.java'])
  jdk=[a.java,'-Xverify:all','-Djava.awt.headless=true'];old=run([*jdk,'-cp',str(control)+':'+original_cp,'com.macromedia.flash.Flash2DispatchControlJdkTest']).stdout;compat=run([*jdk,'-cp',str(control)+':'+upgraded_cp,'com.macromedia.flash.Flash2DispatchControlJdkTest']).stdout
  if old!=b'0\n0\n0\n0\n' or compat!=old:raise ValueError('SWF2 control differs')
  bodyfile=d/'actions.bin';bodyfile.write_bytes(body);real=run([*jdk,'-cp',str(out)+':'+upgraded_cp,'com.macromedia.flash.Flash5RealActionDispatchJdkTest',bodyfile]).stdout
  if real!=expected:raise ValueError(f'original action prefix mismatch {real!r} vs {expected!r}')
  stop=run([*jdk,'-cp',str(out)+':'+upgraded_cp,'com.macromedia.flash.Flash5RootStopJdkTest',bodyfile]).stdout.decode().splitlines()
  if stop!=['actual root stop reached original timeline; undefined return','active thread and mixer refuse without stopping audio or changing operands','incomplete player refuses before effect']:raise ValueError('root stop safety controls differ')
  branches=run([*jdk,'-cp',str(out)+':'+upgraded_cp,'com.macromedia.flash.Flash5BranchDispatchJdkTest',bodyfile]).stdout.decode().splitlines()
  if len(branches)!=3 or 'original branch destinations' not in branches[0]:raise ValueError('branch fixture failed')
  automatic=run([*jdk,'-cp',str(out)+':'+upgraded_cp,'com.macromedia.flash.Flash5AutomaticDispatchJdkTest',a.swf,bodyfile]).stdout.decode().splitlines()
  if len(automatic)!=7 or 'root stop reaches timeline' not in automatic[0]:raise ValueError('automatic fixture failed')
  mb=run([*jdk,'-cp',str(out)+':'+upgraded_cp,'com.macromedia.flash.Flash5MBDispatchJdkTest']).stdout.decode().strip()
  broad=run([*jdk,'-cp',str(out)+':'+upgraded_cp,'com.macromedia.flash.Flash5OriginalDispatchJdkTest']).stdout.decode().strip()
  if not broad.startswith('PASS automatic original switch routes 27 action sequences matching direct stack'):raise ValueError('automatic synthetic action regression failed')
  native=None
  if a.magnolia:
   originals=sorted(p for p in (ROOT/'classes/com/macromedia/flash').glob('*.class') if p.name not in ('Flash.class','Sound.class'));extras=sorted((ROOT/'extension-classes/com/macromedia/flash').glob('*.class'))
   attempt=run([a.magnolia.resolve(),REPO/'experiments/tools/applet.oak','run','--entry',UPGRADED,'--class','com/macromedia/flash/Flash','--include',','.join(map(str,[ROOT/'upgraded-classes/com/macromedia/flash/Sound.class',*originals,*extras])),'--max-steps','2000'],check=False)
   native={'returncode':attempt.returncode,'stdout':attempt.stdout.decode('utf8','replace').strip(),'stderr':attempt.stderr.decode('utf8','replace').strip(),'scope':'full-entry preflight, not playback'}
  report={'scope':'Automatically selected bounded original Flash action dispatch, test-only headless JDK; no player lifecycle or playback', 'original_flash_sha256':ORIGINAL_SHA,'upgraded_flash_sha256':sha(UPGRADED),'original_swf_sha256':sha(a.swf),'reproducible_new_class_and_preserved_original':True,'automatic_checks':automatic,'root_stop_safety_checks':stop,'branch_checks':branches,'mb_dispatch':mb,'synthetic_action_dispatch':broad,'flash2_original_and_patched_equal':True,'real_action_prefix_jdk_verified_output':real.decode(),'transformer_controls':['exact original SHA required','existing output not overwritten','tampered source rejected'],'magnolia_full_entry_attempt':native,'limits':['Unsafe only in test fixture; no constructor, rendering or sound.','The 27 synthetic action sequences compare dispatch against the same underlying stack implementation; this is not an independent AVM1 semantics oracle.','The original root stop uses the player-bound context and original StopPlay only when Sound is idle; active sound refuses to avoid dropping event audio. The next original getBytesLoaded CallMethod refuses in this intentionally incomplete loader fixture; complete FWS root byte counts are tested separately. No general MovieClip methods or real scope chain are implemented.','Context lifetime and behavior are not yet independently proven equivalent to Flash.']}
  a.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS automatic original Flash dispatch: transformer controls, SWF2, MB actions, actual SWF5 header and action prefix')
if __name__=='__main__':main()
