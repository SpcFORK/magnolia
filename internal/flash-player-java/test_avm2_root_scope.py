#!/usr/bin/env python3
"""Differential for the constrained non-null root-scope adapter."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent
# Exact bodies each begin with the common original-media d0 30 prefix.
CASES=[('d030240748',7,False),('d03024ff48',-1,False),('d03024062407c748',42,False),('d0302d0148',2147483647,False),('d0302e0348',4294967295,True),('d03024012402c548',3,False),('d03024012402c648',-1,False),('d03024012402a748',0,True),('d03024012402a948',3,False)]
def movie(cases):
 ints=r.var(len(r.POOL))+b''.join(r.var(x&0xffffffff) for x in r.POOL[1:]);uints=r.var(len(r.UINTPOOL))+b''.join(r.var(x) for x in r.UINTPOOL[1:]);cp=ints+uints+bytes([1,2,5])+b'trace'+bytes([2,0x16,0,1,2,7,1,1]);method=bytes([1,0,0,0,0]);code=b'\xd0\x30'+b''.join(b'\x5d\x01'+bytes.fromhex(h)[:-1]+b'\x4f\x01\x01\x1d' for h,_,_ in cases)+b'\x47';body=bytes([1,0,8,4,0,2])+r.var(len(code))+code+b'\0\0';abc=struct.pack('<HH',16,46)+cp+method+b'\0\0'+bytes([1,0,0])+body;bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8);data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+r.tag(69,struct.pack('<I',8))+r.tag(82,b'\0'*5+abc)+r.tag(1,b'')+r.tag(0,b'');return b'FWS\x0a'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory() as tmp:
  d=Path(tmp);swf=d/'root.swf';swf.write_bytes(movie(CASES));traces=r.ruffle_trace(ruffle,swf,[x[1] for x in CASES]);statements=[];want=[]
  for h,val,unsigned in CASES:
   statements.append('b=new byte[]{'+r.byte_array(bytes.fromhex(h))+'};System.out.println(m.run(b,true,1,p,u,8));System.out.println(m.result());System.out.println(m.resultIsUnsigned());');want+=['true',str(val if val<2147483648 else val-4294967296),str(unsigned).lower()]
  # Preserve previously published unsigned result throughout the failure set.
  statements.append('b=new byte[]{(byte)0xd0,48,46,3,72};m.run(b,true,1,p,u,8);')
  neg=['','d0','d030','d130240148','d031240148','d030d048','d030620048','d030630048','d030080048','d030c20148','d0300910fbffff240148','d030ff','d03024014800','d030100000','d0302401240248']
  for h in neg:statements.append('b=new byte[]{'+r.byte_array(bytes.fromhex(h))+'};System.out.println(m.run(b,true,1,p,u,8));System.out.println(m.result());System.out.println(m.resultIsUnsigned());');want+=['false','-1','true']
  for args in ('b,false,1,p,u,8','b,true,0,p,u,8','b,true,33,p,u,8','b,true,1,p,u,0','null,true,1,p,u,8'):
   statements.append('b=new byte[]{(byte)0xd0,48,36,7,72};System.out.println(m.run('+args+'));System.out.println(m.result());System.out.println(m.resultIsUnsigned());');want+=['false','-1','true']
  methods=['static void part'+str(i//8)+'(){'+''.join(statements[i:i+8])+'}' for i in range(0,len(statements),8)];fixture=d/'Avm2RootScopeTest.java';fixture.write_text('import com.macromedia.flash.Avm2RootScopeMethod;public class Avm2RootScopeTest{static Avm2RootScopeMethod m=new Avm2RootScopeMethod();static byte[] b;static int[] p={0,2147483647,-2147483648,305419896};static int[] u={0,1,-2147483648,-1,305419896,0};'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}');src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src/'Avm2IntMethod.java',src/'Avm2RootScopeMethod.java',fixture]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in ('Avm2IntMethod','Avm2RootScopeMethod')]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('persisted class differs')
  inc=','.join(map(str,classes));entry=d/'Avm2RootScopeTest.class';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'Avm2RootScopeTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Avm2RootScopeTest','--include',inc,'--max-steps','5000000']);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Avm2RootScopeTest','--class-files',inc,'--max-steps','5000000','--output',js]);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'JDK {jdk!r} native {native!r} node {node!r} want {expected!r}')
  a.output.write_text(json.dumps({'scope':'opaque non-null local0; exact getlocal_0 pushscope prefix and integer suffix, no locals, scope access or backward branches','cases':len(CASES),'atomic_refusals':len(neg)+5,'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'owned_swf_sha256':r.sha(swf),'limits':['Ruffle executes prefix against real script object; adapter receives only trusted non-null assertion, never represents an object or scope chain.','No ABC verifier, object lookup or original media playback.','Actual Snake/Virus methods begin with this prefix; the exact void bodies pass separately, and 92 others refuse under placeholder pools and bounded resources.']},indent=2)+'\n')
 print('PASS AVM2 root scope adapter: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
