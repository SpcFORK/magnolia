#!/usr/bin/env python3
"""Bounded AVM2 returnvoid after represented operations and control flow."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as r
import test_avm2_lookupswitch as switch
ROOT=Path(__file__).resolve().parent
DIRECT=[bytes.fromhex(x) for x in ['47','24012947','2627292947','24022403c52947','2e03972947','2401d5d12947','24001103000024012947','24011103000024012947']]+[switch.backward_loop()[:-1]+b'\x29\x47']
ROOTS=DIRECT[:5]+DIRECT[6:8]
def movie(bodies):
 ints=r.var(len(r.POOL))+b''.join(r.var(x&0xffffffff) for x in r.POOL[1:]);uints=r.var(len(r.UINTPOOL))+b''.join(r.var(x) for x in r.UINTPOOL[1:]);cp=ints+uints+bytes([1,2,5])+b'trace'+bytes([2,0x16,0,1,2,7,1,1]);methods=r.var(len(bodies)+1)+bytes([0,0,0,0])*(len(bodies)+1);code=b'\xd0\x30'
 for idx in range(len(bodies)):code+=b'\x40'+r.var(idx+1)+b'\xd0\x41\x00\x29\x5d\x01\x24'+bytes([idx+1])+b'\x4f\x01\x01'
 code+=b'\x47';body=r.var(len(bodies)+1)+bytes([0,4,1,0,1])+r.var(len(code))+code+b'\0\0'
 for i,raw in enumerate(bodies):body+=r.var(i+1)+bytes([8,4,1,2])+r.var(len(raw))+raw+b'\0\0'
 abc=struct.pack('<HH',16,46)+cp+methods+b'\0\0'+bytes([1,0,0])+body;bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8);data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+r.tag(69,struct.pack('<I',8))+r.tag(82,b'\0'*5+abc)+r.tag(1,b'')+r.tag(0,b'');return b'FWS\x0a'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory(prefix='avm2-void-') as tmp:
  d=Path(tmp);bodies=[b'\xd0\x30'+x for x in DIRECT];swf=d/'void.swf';swf.write_bytes(movie(bodies));r.ruffle_trace(a.ruffle,swf,list(range(1,len(bodies)+1)));st=[];want=[]
  st.append('b=new byte[]{38,72};m.run(b,l,p,u,8);b=new byte[]{71};System.out.println(m.run(b,l,p,u,8));System.out.println(m.runTagged(b,l,null,p,u,8));System.out.println(m.result());System.out.println(m.resultIsBoolean());');want+=['false','false','1','true']
  # Legacy value-only APIs reject returnvoid even in unreachable code.
  st.append('b=new byte[]{16,1,0,0,71,38,72};System.out.println(m.run(b,l,p,u,8));System.out.println(m.result());System.out.println(m.runAllowVoid(b,l,p,u,8));System.out.println(m.resultIsVoid());System.out.println(m.resultIsBoolean());');want+=['false','1','true','false','true']
  # Explicit tagged invocation copies Boolean locals and can return void.
  st.append('b=new byte[]{(byte)209,41,71};int[] tags={0,3,0,0};int[] values={0,1,0,0};System.out.println(m.runTaggedAllowVoid(b,values,tags,p,u,8));System.out.println(m.resultIsVoid());System.out.println(values[1]);System.out.println(tags[1]);');want+=['true','true','1','3']
  for code in DIRECT:
   st.append('b=new byte[]{'+r.byte_array(code)+'};System.out.println(m.runAllowVoid(b,l,p,u,8));System.out.println(m.resultIsVoid());System.out.println(m.result());System.out.println(m.resultIsBoolean());System.out.println(m.resultIsUnsigned());System.out.println(l[1]);');want+=['true','true','1','false','false','7']
  for code in ROOTS:
   st.append('b=new byte[]{'+r.byte_array(b'\xd0\x30'+code)+'};System.out.println(s.run(b,true,1,p,u,8));System.out.println(s.resultIsVoid());System.out.println(s.resultIsBoolean());System.out.println(s.resultIsUnsigned());');want+=['true','true','false','false']
  for bad in ('','2947','240147','4700','240129','2401294702','267447','240124022947'):
   st.append('b=new byte[]{'+r.byte_array(bytes.fromhex(bad))+'};System.out.println(m.runAllowVoid(b,l,p,u,8));System.out.println(m.resultIsVoid());System.out.println(m.result());');want+=['false','true','1']
  st.append('b=new byte[]{46,3,72};System.out.println(m.runAllowVoid(b,l,p,u,8));System.out.println(m.resultIsVoid());System.out.println(m.result());System.out.println(m.resultIsUnsigned());b=new byte[]{71};System.out.println(m.runAllowVoid(b,l,p,u,8));System.out.println(m.resultIsVoid());System.out.println(m.result());System.out.println(m.resultIsUnsigned());');want+=['true','false','-1','true','true','true','-1','false']
  st.append('b=new byte[]{(byte)208,48,38,72};System.out.println(s.run(b,true,1,p,u,8));System.out.println(s.resultIsVoid());System.out.println(s.resultIsBoolean());b=new byte[]{(byte)208,48,36,1,41,71};System.out.println(s.run(b,true,1,p,u,8));System.out.println(s.resultIsVoid());System.out.println(s.resultIsBoolean());b=new byte[]{(byte)208,48,36,1,71};System.out.println(s.run(b,true,1,p,u,8));System.out.println(s.resultIsVoid());');want+=['true','false','true','true','true','false','false','true']
  methods=['static void part'+str(i//5)+'(){'+''.join(st[i:i+5])+'}' for i in range(0,len(st),5)];f=d/'Avm2ReturnVoidTest.java';f.write_text('import com.macromedia.flash.*;public class Avm2ReturnVoidTest{static Avm2IntMethod m=new Avm2IntMethod();static Avm2RootScopeMethod s=new Avm2RootScopeMethod();static int[] l={0,7,0,0},p={0,2147483647,-2147483648,305419896},u={0,1,-2147483648,-1,305419896,0};static byte[] b;'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src/'Avm2IntMethod.java',src/'Avm2RootScopeMethod.java',f]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in ('Avm2IntMethod','Avm2RootScopeMethod')]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs')
  inc=','.join(map(str,classes));entry=d/'Avm2ReturnVoidTest.class';mag=a.magnolia.resolve(strict=True);jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2ReturnVoidTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2ReturnVoidTest','--include',inc,'--max-steps','5000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2ReturnVoidTest','--class-files',inc,'--max-steps','5000000','--output',js],timeout=600);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} wanted={expected!r}')
  a.output.write_text(json.dumps({'scope':'explicit opt-in empty-stack returnvoid in bounded integer and root-scoped engines after selected supported operations','direct_cases':len(DIRECT),'root_cases':len(ROOTS),'failure_controls':8,'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(swf),'limits':['Ruffle invokes generated function bodies under an injected root scope; the direct engine receives their suffix, while the root engine additionally models only the scope prefix.','Legacy run/runTagged reject returnvoid, including dead code. The new resultIsVoid flag makes previous payload unavailable after void; it remains unchanged solely for atomicity. Only copied locals exist, no real side effects.','Conservatively require empty stack and final-in-body return; no general ABC verifier, calls, objects, original game execution or arbitrary exceptions.']},indent=2)+'\n')
 print('PASS AS3 bounded returnvoid after operations: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
