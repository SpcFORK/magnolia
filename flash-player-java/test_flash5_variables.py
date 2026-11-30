#!/usr/bin/env python3
"""SWF5 explicitly declared flat numeric variables, including original SWF fragment."""
import argparse,hashlib,json,struct,tempfile
from pathlib import Path
import test_avm2_int as r
import test_flash5_number_compare as n
import test_flash5_original_equals_fragment as original
from test_flash5_extract import integer,push,rawstr
ROOT=Path(__file__).resolve().parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
CASES=[('Alpha','alpha',('i',0)),('alpha','ALPHA',('i',-1)),('Some_123','sOME_123',('i',2147483647)),('a','A',('i',-2147483648)),('x2','X2',('f',0x3fc00000)),('Xx','xx',('d',0x4059000000000000)),('v','v',('d',0x8000000000000000)),('hello_9','Hello_9',('i',42))]
PAIRS=[(0,1),(1,1),(1,2),(1,3),(99,100),(100,100),(101,100),(12345,67890),(-1,2),(-5,-4),(2147483647,1),(-2147483648,2147483647)]
def make_swf(actions):
 bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8);data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+r.tag(12,actions+b'\0')+r.tag(1,b'')+r.tag(0,b'');return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--swf',type=Path,required=True);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);o=ap.parse_args();mag=o.magnolia.resolve(strict=True);ruffle=o.ruffle.resolve(strict=True)
 if o.output.exists():raise FileExistsError(o.output)
 raw=original.extractor.external(o.swf);actions,_=original.extractor.extract_action_tags(raw);body=actions[0][1];records=original.records.action_records(body)['records'];part=records[14:24]
 if [x['opcode'] for x in part]!=[13,150,12,29,150,28,150,73,18,18]:raise ValueError('original action layout differs')
 if records[0]['opcode']!=0x88 or records[18]['values']!=[{'type':'constant','index':2,'value':'PercentLoaded'}]:raise ValueError('original pool differs')
 pool=body[:records[1]['offset']];fragment=body[137:165]
 if fragment!=bytes.fromhex('0d96050007640000000c1d96020008021c9605000764000000491212'):raise ValueError('original action bytes differ')
 actions=b''
 for name,read,value in CASES:
  operand=n.num(*value)[0];actions+=push(rawstr(name)+operand)+b'\x1d'+push(rawstr(read))+b'\x1c'+push(operand)+b'\x49'+push(integer(1))+b'\x60\x26'
 actions+=pool
 for x,y in PAIRS:actions+=push(rawstr('PercentLoaded')+integer(x)+integer(y))+fragment+push(integer(1))+b'\x60\x26'
 with tempfile.TemporaryDirectory(prefix='flash5-vars-') as tmp:
  d=Path(tmp);movie=d/'variables.swf';movie.write_bytes(make_swf(actions));expected_ruffle=[1]*len(CASES)+[int(x/y*100==100) for x,y in PAIRS];r.ruffle_trace(ruffle,movie,expected_ruffle,5)
  statements=[];want=[]
  for name,read,value in CASES:
   wr=rawstr(name)+n.num(*value)[0];rd=rawstr(read);fields=n.fields(value)
   statements.append('s=new Flash5ActionStack(5,8);System.out.println(s.defineNumericVariable("'+name+'",7,7,0));b=new byte[]{'+r.byte_array(wr)+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(29,e,0,0));b=new byte[]{'+r.byte_array(rd)+'};System.out.println(s.apply(150,b,0,b.length));System.out.println(s.apply(28,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));');want+=['true']*5+['1']+fields
  for x,y in PAIRS:
   inject=rawstr('PercentLoaded')+integer(x)+integer(y)
   action_calls=[]
   for rec in part:
    offset=rec['offset']-137;opcode=rec['opcode']
    if opcode==150:action_calls.append('System.out.println(s.apply(150,original,'+str(offset+3)+','+str(rec['payloadBytes'])+'));')
    else:action_calls.append('System.out.println(s.apply(original['+str(offset)+']&255,e,0,0));')
   statements.append('s=new Flash5ActionStack(5,8);System.out.println(s.defineNumericVariable("PercentLoaded",7,0,0));System.out.println(s.apply(136,pool,3,pool.length-3));b=new byte[]{'+r.byte_array(inject)+'};System.out.println(s.apply(150,b,0,b.length));'+''.join(action_calls)+'System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));');want+=['true']*(3+len(part))+['1','5',str(int(x/y*100==100))]
  # Explicit declaration is required. Failure must preserve both binding and stack.
  statements.append('''s=new Flash5ActionStack(5,8);System.out.println(s.defineNumericVariable("Score",7,17,0));System.out.println(s.defineNumericVariable("sCORE",7,99,0));System.out.println(s.defineNumericVariable("bad.path",7,1,0));System.out.println(s.defineNumericVariable("_root",7,1,0));System.out.println(s.defineNumericVariable("x",5,1,0));System.out.println(s.defineNumericVariable("x",7,1,1));''');want+=['true','false','false','false','false','false']
  for rawvar in (rawstr('unknown')+integer(9),rawstr('Score')+rawstr('str'),rawstr('Score.path')+integer(9)):
   statements.append('b=new byte[]{'+r.byte_array(rawvar)+'};s.apply(150,b,0,b.length);System.out.println(s.apply(29,e,0,0));System.out.println(s.size());s.apply(23,e,0,0);s.apply(23,e,0,0);');want+=['false','2']
  statements.append('b=new byte[]{'+r.byte_array(rawstr('Score'))+'};s.apply(150,b,0,b.length);System.out.println(s.apply(28,new byte[]{1},0,1));System.out.println(s.size());System.out.println(s.apply(28,e,0,0));System.out.println(s.type(0));System.out.println(s.first(0));s.apply(23,e,0,0);System.out.println(s.apply(29,e,0,0));');want+=['false','1','true','7','17','false']
  statements.append('s=new Flash5ActionStack(4,8);System.out.println(s.defineNumericVariable("v",7,1,0));s=new Flash5ActionStack(6,8);System.out.println(s.defineNumericVariable("v",7,1,0));');want+=['false','false']
  # Explicit ASCII identifier and length boundaries; failed declarations do
  # not consume a slot or replace an existing binding.
  name128='A'+'b'*127;name129=name128+'b'
  statements.append('s=new Flash5ActionStack(5,8);System.out.println(s.defineNumericVariable("'+name128+'",7,3,0));System.out.println(s.defineNumericVariable("'+name129+'",7,4,0));System.out.println(s.defineNumericVariable("",7,1,0));System.out.println(s.defineNumericVariable("9test",7,1,0));b=new byte[]{'+r.byte_array(rawstr('missing'))+'};s.apply(150,b,0,b.length);System.out.println(s.apply(28,e,0,0));System.out.println(s.size());System.out.println(s.stringLength(0));');want+=['true','false','false','false','false','1','7']
  # Full binding capacity and case-insensitive duplicate.
  declarations=''.join('if(!s.defineNumericVariable("V'+str(i)+'",7,'+str(i)+',0))throw new RuntimeException();' for i in range(64))
  statements.append('s=new Flash5ActionStack(5,8);'+declarations+'System.out.println(s.defineNumericVariable("overflow",7,1,0));');want+=['false']
  methods=['static void part'+str(i//6)+'(){'+''.join(statements[i:i+6])+'}' for i in range(0,len(statements),6)];fixture=d/'Flash5VariablesTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5VariablesTest{static Flash5ActionStack s;static byte[] b;static byte[] e={};static byte[] original=new byte[]{'+r.byte_array(fragment)+'};static byte[] pool=new byte[]{'+r.byte_array(pool)+'};'+''.join(methods)+'public static void main(String[] args){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(x+'.java') for x in NAMES],fixture]);classes=[d/('com/macromedia/flash/'+x+'.class') for x in NAMES]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('persisted class differs')
  inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));entry=d/'Flash5VariablesTest.class';jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5VariablesTest']);native=r.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5VariablesTest','--include',inc,'--max-steps','5000000']);js=d/'test.js';r.run([mag,'build','--entry',entry,'--entry-class','Flash5VariablesTest','--class-files',inc,'--max-steps','5000000','--output',js]);node=r.run(['node',js]);expected=('\n'.join(want)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} node={node!r} expected={expected!r}')
  o.output.write_text(json.dumps({'scope':'opt-in SWF5 explicitly declared flat ASCII numeric GetVariable/SetVariable; exact original percentage Set/Get/Equals fragment with injected operands','synthetic_cases':len(CASES),'original_fragment_cases':len(PAIRS),'source_swf_sha256':original.extractor.UPLOAD_SHA,'original_fragment_offset':137,'fragment_sha256':hashlib.sha256(fragment).hexdigest(),'ruffle_sha256':r.RUFFLE_SHA,'wrapper_sha256':r.sha(movie),'same_ruffle_jdk_native_node':True,'controls':['case-insensitive binding, represented int/float/double and raw numeric bits','underflow, wrong values, undeclared names, invalid path, duplicates, SWF4/6, malformed payload, capacity, binding and stack preservation'],'limits':['Flat explicitly predeclared environment only; no actual AVM1 scope chain, object/member paths, implicit creation, root resolution, general types or movie execution.','Original fragment and ConstantPool bytes copied to generated wrapper with injected name and two operands; original CallMethods, actual loading, timeline and SetMember are not executed.','Ruffle observes wrapper result, not Adobe Flash or actual movie playback.']},indent=2)+'\n')
 print('PASS Flash5 declared numeric variables and uploaded action fragment: Ruffle/JDK/native/Node')
if __name__=='__main__':main()
