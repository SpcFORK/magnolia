#!/usr/bin/env python3
"""Ruffle verifier rejects reserved index zero for both AVM2 pushint/pushuint."""
import argparse,json,os,re,selectors,signal,subprocess,tempfile,time
from pathlib import Path
import test_avm2_int as ref
ROOT=Path(__file__).resolve().parent;REPO=ROOT.parent

def reject(ruffle,movie):
 env={**os.environ,'LIBGL_ALWAYS_SOFTWARE':'1','RUST_LOG':'ruffle_core::avm2=error,ruffle_core::context=info','RUST_LOG_STYLE':'never'}
 args=['xvfb-run','-a',str(ruffle),'--no-gui','--storage','memory','--filesystem-access-mode','deny','--tcp-connections','deny','--open-url-mode','deny','--load-behavior','blocking','--width','40','--height','40',str(movie)]
 p=subprocess.Popen(args,cwd=REPO,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,start_new_session=True,env=env)
 sel=selectors.DefaultSelector();sel.register(p.stdout,selectors.EVENT_READ);out=b'';deadline=time.monotonic()+35
 try:
  while time.monotonic()<deadline:
   for key,_ in sel.select(max(0,deadline-time.monotonic())):
    chunk=os.read(key.fd,4096)
    if chunk:out+=chunk
   clean=re.sub(rb'\x1b\[[0-9;]*m',b'',out)
   if b'VerifyError: Error #1032: Cpool index 0 is out of range' in clean:break
   if p.poll() is not None:break
  clean=re.sub(rb'\x1b\[[0-9;]*m',b'',out)
  if b'Loaded SWF version 10' not in clean or b'VerifyError: Error #1032: Cpool index 0 is out of range' not in clean:raise ValueError(f'missing expected Ruffle verifier error {clean[-3000:]!r}')
  return re.search(rb'VerifyError: Error #1032: Cpool index 0 is out of range \d+\.',clean).group().decode()
 finally:
  sel.close()
  if p.poll() is None:os.killpg(p.pid,signal.SIGTERM)
  try:p.communicate(timeout=4)
  except subprocess.TimeoutExpired:os.killpg(p.pid,signal.SIGKILL);p.communicate(timeout=4)

def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--ruffle',required=True,type=Path);ap.add_argument('--output',required=True,type=Path);a=ap.parse_args();ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 if ref.sha(ruffle)!=ref.RUFFLE_SHA:raise ValueError('Ruffle executable hash differs')
 with tempfile.TemporaryDirectory(prefix='avm2-zero-index-') as t:
  d=Path(t);cases={}
  for name,code in [('pushint','2d0048'),('pushuint','2e0048')]:
   movie=d/(name+'.swf');movie.write_bytes(ref.swf_for([{'name':name,'code':code,'expected':0}]))
   cases[name]={'error':reject(ruffle,movie),'synthetic_swf_sha256':ref.sha(movie),'instruction_bytes':code}
  report={'scope':'owned minimal AVM2 SWF verifier controls for reserved constant-pool index zero','ruffle_sha256':ref.RUFFLE_SHA,'cases':cases,'limits':['Only this pinned Ruffle behavior is established; not a full ABC validity judgment or Adobe Flash test.', 'Separate JDK/native/Node policy tests check failure-atomicity in Avm2IntMethod.']}
  a.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS Ruffle verifies reserved pushint/pushuint index zero is invalid')
if __name__=='__main__':main()
