#!/usr/bin/env python3
"""SWF5 printable byte ord/chr: Ruffle and Java JDK/native/Node differential."""
import argparse, json, struct, tempfile
from pathlib import Path
import test_avm2_int as ref
from test_flash5_extract import rawstr,integer,push
ROOT=Path(__file__).resolve().parent; REPO=ROOT.parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
# Every admitted character and empty; multi-character ord checks first-byte behavior.
CHARS=[0]+list(range(32,127)); WORDS=['','A','abc',' ~','~!']
def swf():
 actions=b''
 for c in CHARS:
  text='' if c==0 else chr(c)
  actions+=push(integer(c))+b'\x33'+push(rawstr(text))+b'\x13'+push(integer(1))+b'\x60\x26'
 for text in WORDS: actions+=push(rawstr(text))+b'\x32\x26'
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
 data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+ref.tag(12,actions)+ref.tag(1,b'')+ref.tag(0,b'')
 return b'FWS\x05'+struct.pack('<I',len(data)+8)+data

def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory(prefix='flash5-ascii-conversion-') as tmp:
  d=Path(tmp);movie=d/'ascii.swf';movie.write_bytes(swf());traces=ref.ruffle_trace(ruffle,movie,[1]*len(CHARS)+[ord(x[0]) if x else 0 for x in WORDS],5)
  statements=[];wanted=[];groups=[]
  for n,c in enumerate(CHARS):
   raw=integer(c);statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply(0x33,e,0,0));System.out.println(s.type(0));System.out.println(s.stringLength(0));')
   wanted+=['true','true','0','0' if c==0 else '1']
   if c:statements.append('System.out.println(s.stringByte(0,0));');wanted.append(str(c))
   statements.append('System.out.println(s.apply(0x32,e,0,0));System.out.println(s.type(0));System.out.println(s.first(0));');wanted+=['true','7',str(c)]
   if n%12==11:groups.append(''.join(statements));statements=[]
  if statements:groups.append(''.join(statements));statements=[]
  for text in WORDS:
   statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(rawstr(text))+'};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x32,e,0,0));System.out.println(s.type(0));System.out.println(s.first(0));');wanted+=['true','7',str(ord(text[0]) if text else 0)]
  # Check refusal and full retained top operand for bad code, operand kind, encoding, payload and version.
  negatives=[(integer(-1),0x33,'7','-1'),(integer(31),0x33,'7','31'),(integer(127),0x33,'7','127'),(integer(65536),0x33,'7','65536'),(b'\x05\x01',0x33,'5','1'),(integer(65),0x32,'7','65'),(b'\x00\xe9\x00',0x32,'0','0')]
  for raw,op,kind,num in negatives:
   statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};s.apply(0x96,b,0,b.length);System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));');wanted+=['false','1',kind,num]
   if kind=='0':statements.append('System.out.println(s.stringLength(0));System.out.println(s.stringByte(0,0));');wanted+=['1','233']
  statements.append('s=new Flash5ActionStack(5,4);System.out.println(s.apply(0x32,e,0,0));System.out.println(s.apply(0x33,e,0,0));b=new byte[]{7,65,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x33,new byte[]{1},0,1));System.out.println(s.first(0));s=new Flash5ActionStack(4,4);b=new byte[]{0,65,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x32,e,0,0));System.out.println(s.stringByte(0,0));');wanted+=['false','false','false','65','false','65']
  groups.append(''.join(statements))
  methods=''.join('static void part'+str(i)+'(){Flash5ActionStack s;byte[] b;byte[] e={};'+body+'}' for i,body in enumerate(groups))
  calls=''.join('part'+str(i)+'();' for i in range(len(groups)))
  fixture=d/'Flash5AsciiConversionTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack; public class Flash5AsciiConversionTest{'+methods+'public static void main(String[] a){'+calls+'}}')
  src=ROOT/'src/com/macromedia/flash';ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],fixture]);classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for n,c in zip(NAMES,classes):
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(n+'.class')).read_bytes():raise AssertionError('persisted class differs: '+n)
  entry=d/'Flash5AsciiConversionTest.class';inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5AsciiConversionTest']);native=ref.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5AsciiConversionTest','--include',inc,'--max-steps','10000000']);js=d/'test.js';ref.run([mag,'build','--entry',entry,'--entry-class','Flash5AsciiConversionTest','--class-files',inc,'--max-steps','10000000','--output',js]);node=ref.run(['node',js]);expected=('\n'.join(wanted)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise AssertionError(f'mismatch {jdk[-1000:]!r} {native[-1000:]!r} {node[-1000:]!r} wanted {expected[-1000:]!r}')
  report={'scope':'SWF5 byte ord/chr; only printable ASCII and empty/zero; explicit Push int or printable ASCII string', 'reference': 'Ruffle checks character output using StringEquals; ord results are traced numerically. JDK/native/Node inspect type, length, character and round-trip result.', 'character_cases':len(CHARS),'word_cases':len(WORDS),'ruffle_sha256':ref.RUFFLE_SHA,'synthetic_swf_sha256':ref.sha(movie),'java_class_sha256':ref.sha(classes[0]),'traces':traces,'same_ruffle_jdk_native_node':True,'controls':['empty stack, nonempty action payload, SWF4, negative or nonprintable codes, wrong operand type and non-ASCII string refuse and retain top','all 95 printable codes and empty-string/zero roundtrip'], 'limits':['Explicit integer-only chr; printable-ASCII strings only. General AVM1 coercion, nonprintable bytes, locale encodings and SWF4 excluded.','Ruffle is not Adobe Flash Player; original movie does not exercise these actions through full playback.']}
  a.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS Flash 5 ASCII ord/chr: Ruffle = JDK = Magnolia native = Node')
if __name__=='__main__':main()
