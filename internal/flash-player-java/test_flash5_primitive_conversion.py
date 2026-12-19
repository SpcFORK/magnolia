#!/usr/bin/env python3
"""SWF5 represented primitive ToNumber and limited ToString differential."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as r
import test_flash5_number_compare as n
import test_flash5_variables as v
from test_flash5_extract import integer,push,rawstr
ROOT=Path(__file__).resolve().parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
def bits(x):return struct.unpack('>Q',struct.pack('>d',x))[0]
NUM=[(b'\x02',0),(b'\x03',0),(b'\x05\x00',0),(b'\x05\x01',bits(1.0)),(integer(-2147483648),bits(-2147483648.0)),(integer(2147483647),bits(2147483647.0)),(integer(-1),bits(-1.0)),(integer(0),0),(n.fbits(0),0),(n.fbits(0x80000000),0x8000000000000000),(n.fbits(1),bits(n.fval(1))),(n.fbits(0x807fffff),bits(n.fval(0x807fffff))),(n.fbits(0x3fc00000),bits(1.5)),(n.fbits(0x7f7fffff),bits(n.fval(0x7f7fffff))),(n.dbits(1),1),(n.dbits(0x8000000000000000),0x8000000000000000),(n.dbits(0x7fefffffffffffff),0x7fefffffffffffff)]
TEXT=[(b'\x02','null'),(b'\x03',''),(b'\x05\x00','false'),(b'\x05\x01','true'),(rawstr(''),''),(rawstr('Hello, SWF5!'),'Hello, SWF5!'),(rawstr('undefined'),'undefined')]
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 actions=b''.join(push(value)+b'\x4a'+push(n.dbits(expected))+b'\x49'+push(integer(1))+b'\x60\x26' for value,expected in NUM)+b''.join(push(value)+b'\x4b'+push(rawstr(expected))+b'\x13'+push(integer(1))+b'\x60\x26' for value,expected in TEXT)
 with tempfile.TemporaryDirectory(prefix='flash5-convert-') as tmp:
  d=Path(tmp);movie=d/'conversions.swf';movie.write_bytes(v.make_swf(actions));r.ruffle_trace(a.ruffle,movie,[1]*(len(NUM)+len(TEXT)),5);st=[];want=[]
  for value,expected in NUM:
   st.append('s=new Flash5ActionStack(5,8);b=new byte[]{'+r.byte_array(value)+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(74,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));');want+=['true','true','1','6',str(n.signed(expected>>32)),str(n.signed(expected&0xffffffff))]
  for value,expected in TEXT:
   st.append('s=new Flash5ActionStack(5,8);b=new byte[]{'+r.byte_array(value)+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(75,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.stringLength(0));for(int i=0;i<s.stringLength(0);i++)System.out.println(s.stringByte(0,i));');want+=['true','true','1','0',str(len(expected))]+[str(ord(ch)) for ch in expected]
  # String identity does not decode the SWF5 string bytes.
  st.append('s=new Flash5ActionStack(5,8);b=new byte[]{0,(byte)255,0};s.apply(150,b,0,b.length);System.out.println(s.apply(75,e,0,0));System.out.println(s.stringLength(0));System.out.println(s.stringByte(0,0));');want+=['true','1','255']
  # Unsupported strings and non-finite numbers refuse without consuming or
  # changing their top operands. ToString formatting of numbers is not claimed.
  for op,value,typ,first,second in [(74,rawstr('123'),0,0,0),(74,n.fbits(0x7fc00001),1,2143289345,0),(74,n.dbits(0x7ff0000000000000),6,2146435072,0),(75,integer(1),7,1,0),(75,n.fbits(0x3fc00000),1,1069547520,0)]:
   st.append('s=new Flash5ActionStack(5,8);b=new byte[]{'+r.byte_array(value)+'};s.apply(150,b,0,b.length);System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));');want+=['false','1',str(typ),str(first),str(second)]
  st.append('s=new Flash5ActionStack(5,8);System.out.println(s.apply(74,e,0,0));System.out.println(s.apply(75,e,0,0));b=new byte[]{5,1};s.apply(150,b,0,b.length);System.out.println(s.apply(74,new byte[]{1},0,1));System.out.println(s.apply(75,new byte[]{1},0,1));System.out.println(s.type(0));System.out.println(s.first(0));');want+=['false','false','false','false','5','1']
  st.append('s=new Flash5ActionStack(4,8);b=new byte[]{0,0};s.apply(150,b,0,b.length);System.out.println(s.apply(74,e,0,0));System.out.println(s.apply(75,e,0,0));s=new Flash5ActionStack(6,8);s.apply(150,b,0,b.length);System.out.println(s.apply(74,e,0,0));System.out.println(s.apply(75,e,0,0));');want+=['false']*4
  # Test the generated-string budget with 16 shared 4096-byte values and a
  # null on top. ToString must not consume null or modify an existing string.
  st.append('s=new Flash5ActionStack(5,32);b=new byte[4098];for(int i=1;i<4097;i++)b[i]=97;if(!s.apply(150,b,0,b.length))throw new RuntimeException();for(int i=1;i<16;i++)if(!s.apply(76,e,0,0))throw new RuntimeException();b=new byte[]{2};s.apply(150,b,0,b.length);System.out.println(s.apply(75,e,0,0));System.out.println(s.size());System.out.println(s.type(16));System.out.println(s.stringByte(0,0));s.apply(23,e,0,0);s.apply(23,e,0,0);b=new byte[]{2};s.apply(150,b,0,b.length);System.out.println(s.apply(75,e,0,0));System.out.println(s.stringLength(15));System.out.println(s.stringByte(15,0));');want+=['false','17','2','97','true','4','110']
  methods=['static void part'+str(i)+'(){'+s+'}' for i,s in enumerate(st)];f=d/'Flash5PrimitiveConversionTest.java';f.write_text('import com.macromedia.flash.*;public class Flash5PrimitiveConversionTest{static Flash5ActionStack s;static byte[] b,e={};'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],f]);classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs')
  inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));entry=d/'Flash5PrimitiveConversionTest.class';mag=a.magnolia.resolve(strict=True);jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5PrimitiveConversionTest'],timeout=900);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5PrimitiveConversionTest','--include',inc,'--max-steps','10000000'],timeout=900);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Flash5PrimitiveConversionTest','--class-files',inc,'--max-steps','10000000','--output',js],timeout=600);node=r.run(['node',js],timeout=600);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={expected!r}')
  a.output.write_text(json.dumps({'scope':'SWF5 ToNumber on represented finite numbers, booleans, null/undefined; ToString on string/Boolean/null/undefined','numeric_cases':len(NUM),'text_cases':len(TEXT),'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(movie),'limits':['Ruffle executes a generated wrapper and compares numeric equality/string contents; JDK/native/Node additionally check raw binary64 bits and failure atomicity.','SWF5 undefined converts to zero and the empty string in the tested Ruffle build; these semantics are version-gated.','No numeric-to-string formatting, string-to-number parsing, nonfinite number conversion, objects, coercion side effects, or automatic SWF timeline playback.']},indent=2)+'\n')
 print('PASS Flash5 bounded primitive conversions: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
