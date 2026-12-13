#!/usr/bin/env python3
"""Pinned Ruffle verifier probe: backward branch with/without label."""
import argparse,json,os,re,selectors,signal,subprocess,tempfile,time
from pathlib import Path
import test_avm2_int as ref
ROOT=Path(__file__).resolve().parent;REPO=ROOT.parent

def rejection(ruffle,movie):
 env={**os.environ,'LIBGL_ALWAYS_SOFTWARE':'1','RUST_LOG':'ruffle_core::avm2=error,ruffle_core::context=info','RUST_LOG_STYLE':'never'}
 args=['xvfb-run','-a',str(ruffle),'--no-gui','--storage','memory','--filesystem-access-mode','deny','--tcp-connections','deny','--open-url-mode','deny','--load-behavior','blocking','--width','40','--height','40',str(movie)]
 p=subprocess.Popen(args,cwd=REPO,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,start_new_session=True,env=env);sel=selectors.DefaultSelector();sel.register(p.stdout,selectors.EVENT_READ);out=b'';deadline=time.monotonic()+35
 try:
  while time.monotonic()<deadline:
   for key,_ in sel.select(max(0,deadline-time.monotonic())):
    chunk=os.read(key.fd,4096)
    if chunk:out+=chunk
   clean=re.sub(rb'\x1b\[[0-9;]*m',b'',out)
   if b'VerifyError: Error #1021:' in clean or p.poll() is not None:break
  if b'Loaded SWF version 10' not in clean or b'VerifyError: Error #1021:' not in clean:raise ValueError('expected Ruffle verifier rejection '+repr(clean[-2000:]))
  return 'VerifyError #1021'
 finally:
  sel.close()
  if p.poll() is None:os.killpg(p.pid,signal.SIGTERM)
  try:p.communicate(timeout=4)
  except subprocess.TimeoutExpired:os.killpg(p.pid,signal.SIGKILL);p.communicate(timeout=4)
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 if ref.sha(ruffle)!=ref.RUFFLE_SHA:raise ValueError('Ruffle hash mismatch')
 with tempfile.TemporaryDirectory(prefix='avm2-label-ref-') as tmp:
  d=Path(tmp);yes=d/'label.swf';no=d/'nolabel.swf';yescode='09240011f9ffff240748';nocode='240011faffff240748'
  yes.write_bytes(ref.swf_for([{'code':yescode}]));no.write_bytes(ref.swf_for([{'code':nocode}]));trace=ref.ruffle_trace(ruffle,yes,[7]);err=rejection(ruffle,no)
  result={'scope':'pinned Ruffle observations for one non-taken backward branch with and without a target label','ruffle_sha256':ref.RUFFLE_SHA,'label_case':{'expression':yescode,'trace':trace,'synthetic_swf_sha256':ref.sha(yes)},'without_label':{'expression':nocode,'error':err,'synthetic_swf_sha256':ref.sha(no)},'limits':['Only this narrow Ruffle verifier observation is established, not general Adobe or full AVM2 validity.', 'The experimental engine deliberately requires a label for every backward target and separately limits executed instructions.']}
  a.output.write_text(json.dumps(result,indent=2)+'\n')
 print('PASS Ruffle backward label control: labeled trace and unlabeled VerifyError #1021')
if __name__=='__main__':main()
