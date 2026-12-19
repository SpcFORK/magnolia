#!/usr/bin/env python3
"""Injected SWF5 ToNumber before exact uploaded percentage-equality fragment."""
import argparse,hashlib,json,tempfile
from pathlib import Path
import test_avm2_int as r
import test_flash5_original_equals_fragment as original
import test_flash5_number_compare as n
from test_flash5_extract import integer,push
ROOT=Path(__file__).resolve().parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
INPUTS=[(b'\x02',0),(b'\x03',0),(b'\x05\x00',0),(b'\x05\x01',0),(integer(-1),0),(integer(99),0),(integer(100),1),(integer(101),0),(n.fbits(0x42c80000),1),(n.dbits(0x4059000000000000),1),(n.dbits(0x8000000000000000),0)]
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--swf',type=Path,required=True);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args()
 if a.output.exists():raise FileExistsError(a.output)
 raw=original.extractor.external(a.swf);actions,_=original.extractor.extract_action_tags(raw);body=actions[0][1];records=original.records.action_records(body)['records'];piece=records[20:24]
 if [x['opcode'] for x in piece]!=[0x96,0x49,0x12,0x12] or piece[0]['values']!=[{'type':'int32','value':100}]:raise ValueError('original action shape changed')
 fragment=body[piece[0]['offset']:piece[-1]['offset']+1]
 if fragment!=bytes.fromhex('9605000764000000491212'):raise ValueError('original bytes changed')
 with tempfile.TemporaryDirectory(prefix='flash5-original-convert-') as tmp:
  d=Path(tmp);act=b''.join(push(value)+b'\x4a'+fragment+push(integer(1))+b'\x60\x26' for value,expected in INPUTS)
  import test_flash5_variables as v
  swf=d/'original-conversion.swf';swf.write_bytes(v.make_swf(act));r.ruffle_trace(a.ruffle,swf,[expected for _,expected in INPUTS],5);st=[];want=[]
  for value,expected in INPUTS:
   st.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(value)+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(74,e,0,0));System.out.println(s.apply(150,original,3,5));System.out.println(s.apply(original[8]&255,e,0,0));System.out.println(s.apply(original[9]&255,e,0,0));System.out.println(s.apply(original[10]&255,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));');want+=['true']*6+['1','5',str(expected)]
  methods=['static void part'+str(i//4)+'(){'+''.join(st[i:i+4])+'}' for i in range(0,len(st),4)];f=d/'Flash5OriginalConvertedEqualsTest.java';f.write_text('import com.macromedia.flash.*;public class Flash5OriginalConvertedEqualsTest{static Flash5ActionStack s;static byte[] b,e={},original=new byte[]{'+r.byte_array(fragment)+'};'+''.join(methods)+'public static void main(String[] a){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(x+'.java') for x in NAMES],f]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in NAMES]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs')
  inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));entry=d/'Flash5OriginalConvertedEqualsTest.class';mag=a.magnolia.resolve(strict=True);jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5OriginalConvertedEqualsTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5OriginalConvertedEqualsTest','--include',inc,'--max-steps','5000000'],timeout=600);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Flash5OriginalConvertedEqualsTest','--class-files',inc,'--max-steps','5000000','--output',js],timeout=600);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} node={node!r} wanted={expected!r}')
  a.output.write_text(json.dumps({'scope':'added ToNumber on injected primitive values followed by exact uploaded SWF5 Push 100/Equals2/Not/Not bytes','source_swf_sha256':original.extractor.UPLOAD_SHA,'fragment_offset':piece[0]['offset'],'fragment_sha256':hashlib.sha256(fragment).hexdigest(),'injected_cases':len(INPUTS),'same_ruffle_jdk_native_node':True,'ruffle_sha256':r.RUFFLE_SHA,'generated_swf_sha256':r.sha(swf),'limits':['ToNumber and input pushes are injected, not extracted from the user movie. Original preceding code, GetVariable, timeline/loading lifecycle and actual runtime inputs are not executed.','Ruffle runs copied original bytes in a generated wrapper; this does not establish full movie playback or Adobe Flash conformance.']},indent=2)+'\n')
 print('PASS injected ToNumber with exact original SWF equality bytes: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
