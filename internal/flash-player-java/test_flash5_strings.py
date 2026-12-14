#!/usr/bin/env python3
"""SWF5 printable ASCII StringEquals/Length/Add: Ruffle and Java JVM targets."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as ref
ROOT=Path(__file__).resolve().parent; REPO=ROOT.parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
CASES=[('len_empty','len','','',0),('len_one','len','x','',1),('len_words','len','Hello world','',11),('len_spaces','len','  ','',2),('len_punct','len','!~._-','',5),
 ('eq_empty','eq','','',1),('eq_same','eq','abc','abc',1),('eq_case','eq','abc','Abc',0),('eq_prefix','eq','abc','ab',0),('eq_space','eq','x ','x',0),
 ('less_empty','less','','',0),('less_empty_a','less','','a',1),('less_empty_b','less','a','',0),('less_prefix','less','ab','abc',1),('less_prefix_reverse','less','abc','ab',0),('less_case','less','A','a',1),('less_case_reverse','less','a','A',0),('less_punct','less','!','~',1),('less_equal','less','same','same',0),('less_tail','less','abcX','abcY',1),
 ('add_words','add','Hello',' world',1),('add_empty_left','add','','x',1),('add_empty_right','add','x','',1),('add_empty_both','add','','',1),('add_order','add','abc','XYZ',1),('add_punct','add','! ','~',1)]
def rawstr(x):return b'\x00'+x.encode('ascii')+b'\x00'
def push(raw):return b'\x96'+struct.pack('<H',len(raw))+raw
def swf():
 actions=b''
 for _,kind,a,b,_ in CASES:
  if kind=='len': actions+=push(rawstr(a))+b'\x14\x26'
  elif kind in ('eq','less'):actions+=push(rawstr(a)+rawstr(b))+(b'\x13' if kind=='eq' else b'\x29')+push(b'\x07\x01\x00\x00\x00')+b'\x60\x26'
  else:actions+=push(rawstr(a)+rawstr(b))+b'\x21'+push(rawstr(a+b))+b'\x13'+push(b'\x07\x01\x00\x00\x00')+b'\x60\x26'
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
 data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+ref.tag(12,actions)+ref.tag(1,b'')+ref.tag(0,b'')
 return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',required=True,type=Path);ap.add_argument('--ruffle',required=True,type=Path);ap.add_argument('--output',required=True,type=Path);a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory(prefix='flash5-strings-') as tmp:
  d=Path(tmp);movie=d/'strings.swf';movie.write_bytes(swf());traces=ref.ruffle_trace(ruffle,movie,[x[-1] for x in CASES],5)
  statements=[];wanted=[]
  for _,kind,left,right,out in CASES:
   raw=rawstr(left)+(rawstr(right) if kind!='len' else b'')
   op=0x14 if kind=='len' else 0x13 if kind=='eq' else 0x29 if kind=='less' else 0x21
   statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply('+str(op)+',empty,0,0));System.out.println(s.size());System.out.println(s.type(0));')
   wanted+=['true','true','1', '7' if kind=='len' else '5' if kind in ('eq','less') else '0']
   if kind in ('len','eq','less'):
    statements.append('System.out.println(s.first(0));');wanted.append(str(out))
   else:
    value=left+right;statements.append('System.out.println(s.stringLength(0));')
    wanted.append(str(len(value)))
    for i,c in enumerate(value):statements.append('System.out.println(s.stringByte(0,'+str(i)+'));');wanted.append(str(ord(c)))
  # Refusals must not alter stack, bytes or operand order.
  statements += [
   's=new Flash5ActionStack(5,4);System.out.println(s.apply(0x14,empty,0,0));System.out.println(s.size());',
   's=new Flash5ActionStack(5,4);b=new byte[]{0,(byte)233,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x14,empty,0,0));System.out.println(s.stringByte(0,0));System.out.println(s.size());',
   's=new Flash5ActionStack(5,4);b=new byte[]{0,65,0,0,1,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x21,empty,0,0));System.out.println(s.size());System.out.println(s.stringByte(0,0));System.out.println(s.stringByte(1,0));',
   's=new Flash5ActionStack(5,4);b=new byte[]{0,65,0,7,1,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x13,empty,0,0));System.out.println(s.size());System.out.println(s.stringByte(0,0));System.out.println(s.first(1));',
   's=new Flash5ActionStack(4,4);b=new byte[]{0,65,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x14,empty,0,0));System.out.println(s.stringByte(0,0));',
   's=new Flash5ActionStack(5,4);b=new byte[]{0,65,0,0,66,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x21,new byte[]{1},0,1));System.out.println(s.size());System.out.println(s.stringByte(0,0));System.out.println(s.stringByte(1,0));',
   's=new Flash5ActionStack(5,4);b=new byte[]{0,65,0,7,1,0,0,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x29,empty,0,0));System.out.println(s.size());System.out.println(s.stringByte(0,0));System.out.println(s.first(1));',
   's=new Flash5ActionStack(5,4);b=new byte[]{0,65,66,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x4c,empty,0,0));System.out.println(s.apply(0x21,empty,0,0));System.out.println(s.stringLength(0));System.out.println(s.apply(0x14,empty,0,0));System.out.println(s.first(0));'
  ]
  wanted += ['false','0','false','233','1','false','2','65','1','false','2','65','1','false','65','false','2','65','66','false','2','65','1','true','true','4','true','4']
  fixture=d/'Flash5StringsTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5StringsTest{public static void main(String[] args){Flash5ActionStack s;byte[] b;byte[] empty={};'+''.join(statements)+'}}')
  src=ROOT/'src/com/macromedia/flash';ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],fixture]);classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for name,cls in zip(NAMES,classes):
   if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(name+'.class')).read_bytes():raise AssertionError('persisted class mismatch '+name)
  main=d/'Flash5StringsTest.class';includes=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']))
  jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5StringsTest']);native=ref.run([mag,'experiments/tools/applet.oak','run','--entry',main,'--class','Flash5StringsTest','--include',includes,'--max-steps','1000000']);js=d/'strings.js';ref.run([mag,'build','--entry',main,'--entry-class','Flash5StringsTest','--class-files',includes,'--max-steps','1000000','--output',js]);node=ref.run(['node',js]);expect=('\n'.join(wanted)+'\n').encode()
  if (jdk,native,node)!=(expect,)*3:raise AssertionError(f'JDK/native/Node mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={expect!r}')
  # Separate JDK-only stress: exact stack-byte cap, duplicate rejection and
  # capacity recovery after pop. This is intentionally NOT claimed for Node.
  stress=d/'Flash5StringCapTest.java';stress.write_text('''import com.macromedia.flash.Flash5ActionStack;public class Flash5StringCapTest{public static void main(String[]z){Flash5ActionStack s=new Flash5ActionStack(5,4);byte[] b=new byte[32770],e={};for(int i=1;i<=32768;i++)b[i]=65;if(!s.apply(0x96,b,0,b.length)||!s.apply(0x96,b,0,b.length)||!s.apply(0x21,e,0,0)||s.stringLength(0)!=65536||s.apply(0x4c,e,0,0)||s.size()!=1||s.stringByte(0,65535)!=65||!s.apply(0x17,e,0,0)||!s.apply(0x96,b,0,b.length))throw new AssertionError();System.out.println("PASS cap");}}''')
  ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',str(d)+':'+str(ROOT/'classes'),'-d',d,stress]);cap=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5StringCapTest']);
  if cap!=b'PASS cap\n':raise AssertionError('cap stress failed')
  report={'scope':'SWF5 StringEquals, StringLength, StringAdd, StringLess on printable ASCII string operands only; Java player-side action stack', 'cases':[c[0] for c in CASES],'ruffle_traces':traces,'same_numeric_results_ruffle_jdk_native_node':True,'ruffle_sha256':ref.RUFFLE_SHA,'synthetic_swf_sha256':ref.sha(movie),'java_class_sha256':ref.sha(classes[0]),
   'reference':'Ruffle numeric traces compare lengths and equality; concatenations are compared to an expected string via StringEquals and boolean-to-bitwise; Java targets also check every resulting ASCII byte.',
   'safety':['underflow, non-ASCII/control bytes, non-string, SWF4 and nonempty payload refuse without changing visible stack','duplicate + concatenation + length preserve correct accounting','JDK-only 65536-byte aggregate cap, duplicate refusal, and capacity recovery after pop'],
   'limitations':['ASCII 0x20..0x7e only plus empty strings; other encodings and general AVM1 ToString coercion fail closed.', 'Ruffle is independent, not Adobe Flash Player. Owned synthetic SWF only; not original playback.']}
  a.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS Flash 5 ASCII strings: Ruffle = JDK = Magnolia native = Node')
if __name__=='__main__':main()
