#!/usr/bin/env python3
"""SWF5 printable-ASCII StringExtract: Ruffle and Java JVM targets."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as ref
ROOT=Path(__file__).resolve().parent;REPO=ROOT.parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
CASES=[('begin','abcde',1,3,'abc'),('middle','abcde',2,2,'bc'),('end_clamped','abcde',5,20,'e'),('end_exact','abcde',5,1,'e'),('after_end','abcde',6,1,''),('far_after','abcde',2147483647,1,''),('zero_count','abcde',1,0,''),('big_count','abcde',2,2147483647,'bcde'),('empty','',1,99,''),('one','!',1,1,'!'),('space',' a b ',2,3,'a b'),('all','abcde',1,5,'abcde'),('end_zero','abcde',6,0,''),('punct','!~_? ',2,3,'~_?')]
def rawstr(x):return b'\x00'+x.encode('ascii')+b'\x00'
def integer(n):return b'\x07'+struct.pack('<i',n)
def push(raw):return b'\x96'+struct.pack('<H',len(raw))+raw
def swf():
 actions=b''
 for _,text,start,count,out in CASES:
  actions+=push(rawstr(text)+integer(start)+integer(count))+b'\x15'+push(rawstr(out))+b'\x13'+push(integer(1))+b'\x60\x26'
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
 data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+ref.tag(12,actions)+ref.tag(1,b'')+ref.tag(0,b'')
 return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',required=True,type=Path);ap.add_argument('--ruffle',required=True,type=Path);ap.add_argument('--output',required=True,type=Path);a=ap.parse_args();mag=a.magnolia.resolve(strict=True);ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 with tempfile.TemporaryDirectory(prefix='flash5-extract-') as tmp:
  d=Path(tmp);movie=d/'extract.swf';movie.write_bytes(swf());traces=ref.ruffle_trace(ruffle,movie,[1]*len(CASES),5)
  statements=[];wanted=[]
  for _,text,start,count,result in CASES:
   raw=rawstr(text)+integer(start)+integer(count)
   statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply(0x15,e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.stringLength(0));')
   wanted+=['true','true','1','0',str(len(result))]
   for i,c in enumerate(result):statements.append('System.out.println(s.stringByte(0,'+str(i)+'));');wanted.append(str(ord(c)))
  # Unsupported arguments must not disturb any operand or byte accounting.
  negatives=[b'',rawstr('ab')+integer(0)+integer(1),rawstr('ab')+integer(-1)+integer(1),rawstr('ab')+integer(1)+integer(-1),rawstr('ab')+b'\x05\x01'+integer(1),b'\x00\xe9\x00'+integer(1)+integer(1)]
  for raw in negatives:
   statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply(0x15,e,0,0));System.out.println(s.size());')
   wanted+=['true','false',str(0 if not raw else 3)]
   if raw:
    end=raw.index(0,1);pos=end+1;kind=raw[pos];index=struct.unpack_from('<i',raw,pos+1)[0] if kind==7 else raw[pos+1];pos+=5 if kind==7 else 2;count=struct.unpack_from('<i',raw,pos+1)[0]
    statements.append('System.out.println(s.stringLength(0));System.out.println(s.stringByte(0,0));System.out.println(s.type(1));System.out.println(s.first(1));System.out.println(s.type(2));System.out.println(s.first(2));')
    wanted += [str(end-1),'233' if raw[1]==233 else '97',str(kind),str(index),'7',str(count)]
  statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(rawstr('ab')+integer(1)+integer(1))+'};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x15,new byte[]{1},0,1));System.out.println(s.size());System.out.println(s.stringByte(0,0));')
  wanted+=['false','3','97']
  statements.append('s=new Flash5ActionStack(4,4);b=new byte[]{0,97,0};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x15,e,0,0));System.out.println(s.size());System.out.println(s.stringByte(0,0));')
  wanted+=['false','1','97']
  # Extract, duplicate, and pop verify accounting/retained independent snapshots.
  statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(rawstr('abcd')+integer(2)+integer(2))+'};s.apply(0x96,b,0,b.length);System.out.println(s.apply(0x15,e,0,0));System.out.println(s.apply(0x4c,e,0,0));System.out.println(s.apply(0x17,e,0,0));System.out.println(s.stringLength(0));System.out.println(s.stringByte(0,0));System.out.println(s.stringByte(0,1));')
  wanted+=['true','true','true','2','98','99']
  fixture=d/'Flash5ExtractTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5ExtractTest{public static void main(String[] args){Flash5ActionStack s;byte[] b;byte[] e={};'+''.join(statements)+'}}')
  src=ROOT/'src/com/macromedia/flash';ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],fixture]);classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for name,cls in zip(NAMES,classes):
   if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(name+'.class')).read_bytes():raise AssertionError('persisted class mismatch '+name)
  main=d/'Flash5ExtractTest.class';includes=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']))
  jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5ExtractTest']);native=ref.run([mag,'experiments/tools/applet.oak','run','--entry',main,'--class','Flash5ExtractTest','--include',includes,'--max-steps','1000000']);js=d/'extract.js';ref.run([mag,'build','--entry',main,'--entry-class','Flash5ExtractTest','--class-files',includes,'--max-steps','1000000','--output',js]);node=ref.run(['node',js]);expected=('\n'.join(wanted)+'\n').encode()
  if (jdk,native,node)!=(expected,)*3:raise AssertionError(f'JDK/native/Node mismatch JDK={jdk!r} native={native!r} Node={node!r} expected={expected!r}')
  report={'scope':'SWF5 StringExtract on printable ASCII strings, explicit positive integer start and nonnegative integer count', 'cases':[c[0] for c in CASES], 'ruffle_traces':traces,'same_ruffle_jdk_native_node':True,'ruffle_sha256':ref.RUFFLE_SHA,'synthetic_swf_sha256':ref.sha(movie),'java_class_sha256':ref.sha(classes[0]),
   'reference':'Ruffle tests equality against expected output; JDK/native/Node also check every result byte.', 'controls':['underflow, zero/negative start, negative count, wrong index type, non-ASCII, SWF4 and nonempty payload fail without visible operand mutation','extract/duplicate/pop preserve bounded string accounting'],
   'limits':['Only printable ASCII, positive 1-based int index, nonnegative int count; no general AVM1 string or numeric coercion. Ruffle permits additional values, intentionally refused by this profile.', 'Ruffle is not Adobe Flash Player. Owned SWF only; original playback is not demonstrated.']}
  a.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS Flash 5 ASCII StringExtract: Ruffle = JDK = Magnolia native = Node')
if __name__=='__main__':main()
