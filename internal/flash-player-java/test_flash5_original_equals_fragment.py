#!/usr/bin/env python3
"""Exercise actual uploaded SWF5 Push/Equals2/Not/Not bytes with injected numeric inputs.

The original preceding GetVariable and floating-point percentage calculation
are NOT executed or emulated. Inputs here are explicitly supplied integers or doubles and
are not proof of original SWF semantics or lifecycle. Extracted movie bytes
are verified by SHA and used only in a temporary generated owned fixture/SWF.
"""
import argparse,importlib.util,json,struct,tempfile
from pathlib import Path
import test_avm2_int as ref
from test_flash5_extract import integer,push
ROOT=Path(__file__).resolve().parent;REPO=ROOT.parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
def module(name,path):
 spec=importlib.util.spec_from_file_location(name,REPO/path);m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);return m
extractor=module('actual','experiments/tools/avm1-preloader-oracle.py');records=module('records','tools/historic-media-purpose.py')
VALUES=[('b',False),('b',True),('i',-2147483648),('i',-1),('i',0),('i',1),('i',99),('i',100),('i',101),('i',2147483647),('d',-0.0),('d',0.0),('d',99.9),('d',100.0),('d',100.00000000000001),('d',101.0)]
def operand(k,v):
 if k=='i': return integer(v)
 if k=='b': return bytes([5,int(v)])
 bits=struct.unpack('>Q',struct.pack('>d',v))[0]
 return bytes([6])+struct.pack('<II',bits>>32,bits&0xffffffff)
def swf(fragment):
 actions=b''
 for kind,v in VALUES:actions+=push(operand(kind,v))+fragment+push(integer(1))+b'\x60\x26'
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
 data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+ref.tag(12,actions)+ref.tag(1,b'')+ref.tag(0,b'')
 return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--swf',type=Path,required=True);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);o=ap.parse_args();mag=o.magnolia.resolve(strict=True);ruffle=o.ruffle.resolve(strict=True)
 if o.output.exists():raise FileExistsError(o.output)
 raw=extractor.external(o.swf);actions,_=extractor.extract_action_tags(raw);body=actions[0][1];parsed=records.action_records(body)['records'];piece=parsed[20:24]
 if [x['opcode'] for x in piece]!=[0x96,0x49,0x12,0x12] or piece[0]['values']!=[{'type':'int32','value':100}]:raise ValueError('original fragment shape changed')
 fragment=body[piece[0]['offset']:piece[-1]['offset']+1]
 if fragment!=bytes.fromhex('9605000764000000491212'):raise ValueError('original action bytes changed')
 with tempfile.TemporaryDirectory(prefix='swf5-real-equals-') as tmp:
  d=Path(tmp);movie=d/'fragment.swf';movie.write_bytes(swf(fragment));traces=ref.ruffle_trace(ruffle,movie,[int(v==100) for _,v in VALUES],5)
  statements=[];wanted=[]
  for kind,v in VALUES:
   inp=operand(kind,v);statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(inp)+'};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply(0x96,original,3,5));System.out.println(s.apply(original[8]&255,e,0,0));System.out.println(s.apply(original[9]&255,e,0,0));System.out.println(s.apply(original[10]&255,e,0,0));System.out.println(s.type(0));System.out.println(s.first(0));');wanted+=['true','true','true','true','true','5',str(int(v==100))]
  # NaN is still outside the constrained implementation and must not mutate
  # either operand, even with the original Push-100 bytes on top.
  statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{6,0,0,(byte)248,127,1,0,0,0};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply(0x96,original,3,5));System.out.println(s.apply(original[8]&255,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));System.out.println(s.type(1));System.out.println(s.first(1));');wanted+=['true','true','false','2','6','2146959360','1','7','100']
  fixture=d/'Flash5OriginalEqualsTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5OriginalEqualsTest{public static void main(String[] args){Flash5ActionStack s;byte[] b;byte[] e={};byte[] original=new byte[]{'+ref.byte_array(fragment)+'};'+''.join(statements)+'}}')
  src=ROOT/'src/com/macromedia/flash';ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],fixture]);classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for n,c in zip(NAMES,classes):
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(n+'.class')).read_bytes():raise ValueError('persisted class differs '+n)
  entry=d/'Flash5OriginalEqualsTest.class';inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5OriginalEqualsTest']);native=ref.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5OriginalEqualsTest','--include',inc]);js=d/'test.js';ref.run([mag,'build','--entry',entry,'--entry-class','Flash5OriginalEqualsTest','--class-files',inc,'--output',js]);node=ref.run(['node',js]);want=('\n'.join(wanted)+'\n').encode()
  if (jdk,native,node)!=(want,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={want!r}')
  report={'scope':'Actual uploaded SWF5 contiguous Push 100, Equals2, Not, Not bytes with synthetic injected Boolean, integer and double operands; NOT real preloader execution.', 'source_swf_sha256':extractor.UPLOAD_SHA,'action_body_offset':piece[0]['offset'],'fragment_sha256':__import__('hashlib').sha256(fragment).hexdigest(), 'injected_numeric_values':[{'type':k,'value':v} for k,v in VALUES],'traces':traces,'same_ruffle_jdk_native_node':True,'controls':['NaN double refuses before changing either operand', 'source hash and exact parsed original opcode/push shape checked'], 'limits':['The preceding GetVariable and floating-point percentage calculation are not executed; the actual runtime value and full preloader are not established.', 'Independent Ruffle runs a generated wrapper around the copied bytes; it is not Adobe Flash or the complete uploaded movie.', 'No lifecycle, actual percent-loaded state or playback claimed.'], 'engine_class_sha256':ref.sha(classes[0]),'ruffle_sha256':ref.RUFFLE_SHA}
  o.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS real SWF5 Equals2 fragment with injected Booleans/ints/doubles: Ruffle/JDK/native/Node; no full preloader')
if __name__=='__main__':main()
