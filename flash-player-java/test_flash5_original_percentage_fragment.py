#!/usr/bin/env python3
"""Actual uploaded Divide; Push 100; Multiply with injected Boolean and number pairs."""
import argparse,hashlib,json,struct,tempfile
from pathlib import Path
import test_flash5_original_equals_fragment as original
import test_flash5_number_compare as n
import test_avm2_int as r
from test_flash5_extract import integer,push
ROOT=Path(__file__).resolve().parent
VALUES=[(False,True),(True,True),(True,2),(4,True),(False,3),(0,1),(1,1),(1,2),(1,3),(99,100),(100,100),(101,100),(12345,67890),(-1,2),(-5,-4),(2147483647,1),(-2147483648,2147483647)]
def operand(v): return bytes([5,int(v)]) if isinstance(v,bool) else integer(v)

def main():
 ap=argparse.ArgumentParser();ap.add_argument('--swf',type=Path,required=True);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);o=ap.parse_args();mag=o.magnolia.resolve(strict=True);ruffle=o.ruffle.resolve(strict=True)
 if o.output.exists():raise FileExistsError(o.output)
 raw=original.extractor.external(o.swf);actions,_=original.extractor.extract_action_tags(raw);body=actions[0][1];piece=original.records.action_records(body)['records'][14:17]
 if [x['opcode'] for x in piece]!=[13,150,12] or piece[1]['values']!=[{'type':'int32','value':100}]:raise ValueError('original actions changed')
 frag=body[piece[0]['offset']:piece[-1]['offset']+1]
 if frag!=bytes.fromhex('0d96050007640000000c'):raise ValueError('original byte sequence changed')
 results=[a/b*100 for a,b in VALUES]
 with tempfile.TemporaryDirectory() as tmp:
  d=Path(tmp);actions=b''
  for (a,b),v in zip(VALUES,results):actions+=push(operand(a)+operand(b))+frag+push(n.dbits(struct.unpack('>Q',struct.pack('>d',v))[0]))+b'\x49'+push(integer(1))+b'\x60\x26'
  actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8);data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+r.tag(12,actions)+r.tag(1,b'')+r.tag(0,b'');swf=d/'fragment.swf';swf.write_bytes(b'FWS\x05'+struct.pack('<I',len(data)+8)+data);r.ruffle_trace(ruffle,swf,[1]*len(VALUES),5)
  stmts=[];want=[]
  for (a,b),v in zip(VALUES,results):
   bits=struct.unpack('>Q',struct.pack('>d',v))[0];payload=operand(a)+operand(b)
   stmts.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+r.byte_array(payload)+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(original[0]&255,e,0,0));System.out.println(s.apply(150,original,4,5));System.out.println(s.apply(original[9]&255,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));');want+=['true','true','true','true','1','6',str(n.signed(bits>>32)),str(n.signed(bits&0xffffffff))]
  fixture=d/'Flash5OriginalPercentTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5OriginalPercentTest {public static void main(String[] args){Flash5ActionStack s;byte[] b;byte[] e={};byte[] original=new byte[]{'+r.byte_array(frag)+'};'+''.join(stmts)+'}}');src=ROOT/'src/com/macromedia/flash';names=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank');r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(x+'.java') for x in names],fixture]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in names]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class differs')
  inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));entry=d/'Flash5OriginalPercentTest.class';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5OriginalPercentTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5OriginalPercentTest','--include',inc,'--max-steps','5000000']);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Flash5OriginalPercentTest','--class-files',inc,'--max-steps','5000000','--output',js]);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={expected!r}')
  o.output.write_text(json.dumps({'scope':'actual uploaded SWF action bytes Divide; Push 100; Multiply; injected Boolean/numeric pairs','source_swf_sha256':original.extractor.UPLOAD_SHA,'action_body_offset':137,'fragment_sha256':hashlib.sha256(frag).hexdigest(),'cases':len(VALUES),'same_ruffle_jdk_native_node':True,'limits':['The preceding CallMethod and following SetVariable do not execute; synthetic values are injected, no lifecycle or full preloader playback.','Ruffle executes copied bytes in a generated wrapper, not the original movie.','Zero divisor, NaN and infinite values refused by extension.']},indent=2)+'\n')
 print('PASS original SWF percentage fragment with injected operands: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
