#!/usr/bin/env python3
"""SWF5 MB string ops on portable ASCII only: Ruffle/JDK/native/Node."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as r
from test_flash5_extract import CASES as EXTRACT,rawstr,integer,push
ROOT=Path(__file__).resolve().parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
WORDS=['','x','Hello world','!~._-','  '];CHARS=[0]+list(range(32,127)); ORD=['','A','abc',' ~','~!']
def swf():
 actions=b''
 for s in WORDS:actions+=push(rawstr(s))+b'\x31\x26'
 for _,text,start,count,out in EXTRACT:actions+=push(rawstr(text)+integer(start)+integer(count))+b'\x35'+push(rawstr(out))+b'\x13'+push(integer(1))+b'\x60\x26'
 for c in CHARS:actions+=push(integer(c))+b'\x37'+push(rawstr('' if c==0 else chr(c)))+b'\x13'+push(integer(1))+b'\x60\x26'
 for s in ORD:actions+=push(rawstr(s))+b'\x36\x26'
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
 body=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+r.tag(12,actions)+r.tag(1,b'')+r.tag(0,b'')
 return b'FWS\x05'+struct.pack('<I',len(body)+8)+body

def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();mag=a.magnolia.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory(prefix='flash5-mbascii-') as tmp:
  d=Path(tmp);movie=d/'mb.swf';movie.write_bytes(swf());wantedTrace=[len(x) for x in WORDS]+[1]*len(EXTRACT)+[1]*len(CHARS)+[ord(x[0]) if x else 0 for x in ORD];r.ruffle_trace(a.ruffle,movie,wantedTrace,5)
  st=[];want=[]
  for word in WORDS:
   st.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(rawstr(word))+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(49,e,0,0));System.out.println(s.type(0));System.out.println(s.first(0));');want+=['true','true','7',str(len(word))]
  for _,text,start,count,result in EXTRACT:
   st.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(rawstr(text)+integer(start)+integer(count))+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(53,e,0,0));System.out.println(s.type(0));System.out.println(s.stringLength(0));');want+=['true','true','0',str(len(result))]
   for i,c in enumerate(result):st.append('System.out.println(s.stringByte(0,'+str(i)+'));');want.append(str(ord(c)))
  for c in CHARS:
   st.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(integer(c))+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(55,e,0,0));System.out.println(s.stringLength(0));System.out.println(s.apply(54,e,0,0));System.out.println(s.first(0));');want+=['true','true','0' if c==0 else '1','true',str(c)]
  for word in ORD:
   st.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(rawstr(word))+'};s.apply(150,b,0,b.length);System.out.println(s.apply(54,e,0,0));System.out.println(s.first(0));');want+=['true',str(ord(word[0]) if word else 0)]
  # Atomic failure on unsupported text, bad index, type, payload and version.
  for raw,op in [(b'\x00\xe9\x00',49),(b'\x00\xe9\x00',54),(integer(127),55),(integer(-1),55),(rawstr('ab')+integer(0)+integer(1),53),(rawstr('ab')+integer(1)+integer(-1),53)]:
   st.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(raw)+'};s.apply(150,b,0,b.length);System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));');want+=['false','3' if op==53 else '1','0' if raw[0]==0 else '7']
  for op in (49,53,54,55):
   st.append('s=new Flash5ActionStack(5,4);System.out.println(s.apply('+str(op)+',e,0,0));');want.append('false')
  st.append('s=new Flash5ActionStack(4,4);b=new byte[]{0,65,0};s.apply(150,b,0,b.length);System.out.println(s.apply(49,e,0,0));System.out.println(s.stringByte(0,0));s=new Flash5ActionStack(5,4);s.apply(150,b,0,b.length);System.out.println(s.apply(49,new byte[]{1},0,1));System.out.println(s.stringByte(0,0));');want+=['false','65','false','65']
  groups=['static void part'+str(i//10)+'(){'+''.join(st[i:i+10])+'}' for i in range(0,len(st),10)]
  fixture=d/'Flash5MBAsciiTest.java';fixture.write_text('import com.macromedia.flash.*;public class Flash5MBAsciiTest{static Flash5ActionStack s;static byte[] b,e={};'+''.join(groups)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(groups)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],fixture]);classes=[d/'com/macromedia/flash'/f'{n}.class' for n in NAMES]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs')
  entry=d/'Flash5MBAsciiTest.class';inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5MBAsciiTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5MBAsciiTest','--include',inc,'--max-steps','10000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Flash5MBAsciiTest','--class-files',inc,'--max-steps','10000000','--output',js],timeout=600);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'JDK/native/Node mismatch JDK={jdk[-2000:]!r} native={native[-2000:]!r} node={node[-2000:]!r} expected={expected[-2000:]!r}')
  # Test the four new cases through the transformed ORIGINAL switch under JDK.
  dispatch=d/'dispatch';dispatch.mkdir();cp=str(ROOT/'upgraded-classes')+':'+str(ROOT/'extension-classes')+':'+str(ROOT/'classes')
  r.run(['/usr/lib/jvm/jdk-11/bin/javac','-g:none','-cp',cp,'-d',dispatch,ROOT/'test/Flash5MBDispatchJdkTest.java'])
  actual=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-Djava.awt.headless=true','-cp',str(dispatch)+':'+cp,'com.macromedia.flash.Flash5MBDispatchJdkTest'])
  if actual!=b'PASS edited original switch routed all four MB actions\n':raise ValueError('transformed original switch did not dispatch MB actions')
  a.output.write_text(json.dumps({'scope':'SWF5 MBStringLength, MBStringExtract, MBCharToAscii and MBAsciiToChar with printable ASCII or empty strings','cases':len(wantedTrace),'extract_cases':len(EXTRACT),'character_cases':len(CHARS),'same_ruffle_jdk_native_node':True,'transformed_original_switch_jdk_all_four':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(movie),'class_sha256':r.sha(classes[0]),'limits':['ASCII only: non-ASCII/multibyte encodings, coercions and negative bounds refuse; this does not implement general multibyte string semantics.','Ruffle executes an owned synthetic movie; no complete original Flash playback or Adobe Flash conformance claim.']},indent=2)+'\n')
 print('PASS Flash 5 MB actions on portable ASCII: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
