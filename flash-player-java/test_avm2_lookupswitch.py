#!/usr/bin/env python3
"""Bounded AVM2 lookupswitch: signed relative offsets and 256-case cap."""
import argparse,json,tempfile,subprocess,os,shutil,signal
from pathlib import Path
import test_avm2_int as r
import test_avm2_root_scope as root
ROOT=Path(__file__).resolve().parent
def s24(x):return (x&0xffffff).to_bytes(3,'little')
def forward(prefix):
 # Every branch offset in lookupswitch is relative to its opcode; jump's is
 # relative to the byte after its own operand.
 at=len(prefix);case0=at+11;case1=at+17;default=at+23;end=at+25
 return prefix+b'\x1b'+s24(default-at)+b'\x01'+s24(case0-at)+s24(case1-at)+b'\x24\x0b\x10'+s24(end-(case0+6))+b'\x24\x16\x10'+s24(end-(case1+6))+b'\x24\x21\x48'
def single(prefix):
 at=len(prefix);case0=at+8;default=case0+6;end=default+2
 return prefix+b'\x1b'+s24(default-at)+b'\x00'+s24(case0-at)+b'\x24\x0b\x10'+s24(end-(case0+6))+b'\x24\x21\x48'
def large(prefix):
 at=len(prefix);table_end=at+1+3+2+256*3;case0=table_end;case255=case0+6;default=case255+6;end=default+2
 offsets=[case0-at]+[default-at]*254+[case255-at]
 return prefix+b'\x1b'+s24(default-at)+r.var(255)+b''.join(s24(x) for x in offsets)+b'\x24\x0b\x10'+s24(end-(case0+6))+b'\x24\x16\x10'+s24(end-(case255+6))+b'\x24\x21\x48'
def backward_loop():
 # 2 -> 1 (back to label), 1 -> 0 (forward exit)
 pre=b'\x24\x02\xd5\x09\xc3\x01\xd1';at=len(pre);exit=at+11;label=3
 return pre+b'\x1b'+s24(exit-at)+b'\x01'+s24(exit-at)+s24(label-at)+b'\xd1\x48'
def untaken_backward(index=0):
 pre=b'\x09\x24'+bytes([index]);at=len(pre);exit=at+11
 return pre+b'\x1b'+s24(exit-at)+b'\x01'+s24(exit-at)+s24(-at)+b'\x24\x2a\x48'
FORWARD=[(forward(bytes.fromhex(a)),v) for a,v in [('2400',11),('2401',22),('2402',33),('24ff',33),('2d01',33),('2d02',33),('2e0173',22),('2673',22)]]+[(single(bytes.fromhex(a)),v) for a,v in [('2400',11),('2401',33),('24ff',33)]]+[(large(bytes.fromhex(a)),v) for a,v in [('2400',11),('25ff01',22),('258002',33)]]
CASES=FORWARD+[(backward_loop(),0),(untaken_backward(),42)]
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory(prefix='avm2-switch-') as tmp:
  d=Path(tmp);movie=d/'switch.swf';movie.write_bytes(r.swf_for([{'code':c.hex()} for c,v in CASES]));r.ruffle_trace(a.ruffle,movie,[v for c,v in CASES]);rootswf=d/'root.swf';rootswf.write_bytes(root.movie([('d030'+c.hex(),v,False) for c,v in FORWARD]));r.ruffle_trace(a.ruffle,rootswf,[v for c,v in FORWARD]);st=[];want=[]
  # A real verifier rejects non-int switch indices even if their bit payloads
  # are representable; capture each verifier error in an isolated wrapper.
  for name,prefix in [('bool','26'),('uint','2e01')]:
   badmovie=d/(name+'.swf');badmovie.write_bytes(r.swf_for([{'code':forward(bytes.fromhex(prefix)).hex()}]));env={**os.environ,'LIBGL_ALWAYS_SOFTWARE':'1','RUST_LOG':'ruffle_core=warn','RUST_LOG_STYLE':'never'}
   proc=subprocess.Popen([shutil.which('xvfb-run'),'-a',str(a.ruffle),'--no-gui','--storage','memory','--filesystem-access-mode','deny','--tcp-connections','deny','--open-url-mode','deny','--load-behavior','blocking','--width','40','--height','40',str(badmovie)],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,start_new_session=True)
   try:out=proc.communicate(timeout=5)[0]
   except subprocess.TimeoutExpired:
    os.killpg(proc.pid,signal.SIGTERM);out=proc.communicate(timeout=5)[0]
   if b'VerifyError' not in out or b'#1058' not in out:raise ValueError('missing Ruffle non-int verifier refusal '+repr(out[-2000:]))
  for c,v in CASES:
   st.append('b=new byte[]{'+r.byte_array(c)+'};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());System.out.println(m.resultIsUnsigned());');want+=['true',str(v),'false','false']
  for c,v in FORWARD:
   st.append('b=new byte[]{'+r.byte_array(b'\xd0\x30'+c)+'};System.out.println(s.run(b,true,1,p,u,8));System.out.println(s.result());');want+=['true',str(v)]
  # The root adapter scans *all* case offsets and forbids even an untaken
  # backward edge; the integer-only engine executes a finite loop separately.
  st.append('b=new byte[]{(byte)208,48,38,72};s.run(b,true,1,p,u,8);')
  for c in (untaken_backward(),untaken_backward(2)):
   st.append('b=new byte[]{'+r.byte_array(b'\xd0\x30'+c)+'};System.out.println(s.run(b,true,1,p,u,8));System.out.println(s.result());System.out.println(s.resultIsBoolean());');want+=['false','1','true']
  st.append('b=new byte[]{38,72};m.run(b,l,p,u,8);')
  good=forward(b'\x24\x00');missing=good[2:];bad_default=bytearray(good);bad_default[3:6]=s24(1);bad_case=bytearray(good);bad_case[10:13]=s24(1)
  # Last case offset points into table; no-index switch; malformed canonical
  # counts and out-of-bounds/inside-instruction targets all fail atomically.
  neg=[b'',b'\x1b',b'\x24\x00\x1b\0\0\0',b'\x24\x00\x1b\0\0\0\x80',b'\x24\x00\x1b\0\0\0\x80\0\0\0\0',b'\x24\x00\x1b\0\0\0\x80\x02',b'\x24\x00\x1b\0\0\0\xff\xff\xff\xff\x04',missing,bytes(bad_default),bytes(bad_case),forward(b'\x26'),forward(b'\x2e\x01')]
  for c in neg:
   st.append('b=new byte[]{'+r.byte_array(c)+'};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());');want+=['false','1','true']
  # Labelled, otherwise-valid infinite switch loop consumes the instruction
  # budget and must leave the published result intact.
  at=3;infinite=b'\x09\x24\x01\x1b'+s24(-3)+b'\x01'+s24(11)+s24(-3)+b'\x24\x00\x48'
  st.append('b=new byte[]{'+r.byte_array(infinite)+'};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());');want+=['false','1','true']
  methods=['static void part'+str(i)+'(){'+st[i]+'}' for i in range(len(st))];f=d/'Avm2LookupSwitchTest.java';f.write_text('import com.macromedia.flash.*;public class Avm2LookupSwitchTest{static Avm2IntMethod m=new Avm2IntMethod();static Avm2RootScopeMethod s=new Avm2RootScopeMethod();static int[] l={0,0,0},p={0,2147483647,-2147483648,305419896},u={0,1,-2147483648,-1,305419896,0};static byte[] b;'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src/'Avm2IntMethod.java',src/'Avm2RootScopeMethod.java',f]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in ('Avm2IntMethod','Avm2RootScopeMethod')]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs')
  inc=','.join(map(str,classes));entry=d/'Avm2LookupSwitchTest.class';mag=a.magnolia.resolve(strict=True);jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2LookupSwitchTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2LookupSwitchTest','--include',inc,'--max-steps','8000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2LookupSwitchTest','--class-files',inc,'--max-steps','8000000','--output',js],timeout=600);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={expected!r}')
  a.output.write_text(json.dumps({'scope':'bounded AVM2 lookupswitch using represented int indices; canonical U30 case count <=255, offsets relative to opcode','direct_cases':len(CASES),'root_cases':len(FORWARD),'failure_controls':len(neg)+3,'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'owned_swf_sha256':r.sha(movie),'root_swf_sha256':r.sha(rootswf),'limits':['Generated wrapper expressions, not original AS3 game methods or full verifier.','The int engine permits only valid backward edges to label instructions and caps dynamic execution at 4096 instructions; root-scoped adapter forbids all backward/self switch edges, including untaken ones.','No uint, Boolean, Number, string or object index without explicit convert_i; Ruffle independently rejects uint/Boolean indices at verification.']},indent=2)+'\n')
 print('PASS AVM2 bounded lookupswitch: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
