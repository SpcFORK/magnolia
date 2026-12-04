#!/usr/bin/env python3
"""SWF5 numeric Equals2/Less2 on int, binary32 and binary64 except NaN."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as ref
from test_flash5_extract import integer,push
ROOT=Path(__file__).resolve().parent
NAMES=('Flash5ActionStack','Flash5ConstantPool','Flash5PushPayload','Flash5RegisterBank')
def fbits(bits):return bytes([1])+struct.pack('<I',bits)
def dbits(bits):return bytes([6])+struct.pack('<II',bits>>32,bits&0xffffffff)
def fval(raw):return struct.unpack('>f',struct.pack('>I',raw))[0]
def dval(raw):return struct.unpack('>d',struct.pack('>Q',raw))[0]
def num(kind,bits):
 if kind=='i':return integer(bits),bits
 if kind=='f':return fbits(bits),fval(bits)
 return dbits(bits),dval(bits)
# Curated boundary values span signs, zero, float subnormals/normal, exact
# single-to-double, int extrema, fraction, huge finite and infinities.
A=[('i',-2147483648),('i',2147483647),('i',100),('i',-1),('i',0),('f',0),('f',0x80000000),('f',1),('f',0x80000001),('f',0x007fffff),('f',0x00800000),('f',0x3dcccccd),('f',0x3fc00000),('f',0x42c80000),('f',0x4f000000),('f',0x7f7fffff),('f',0x7f800000),('f',0xff800000),('d',0),('d',0x8000000000000000),('d',1),('d',0x8000000000000001),('d',0x3fb999999999999a),('d',0x3ff8000000000000),('d',0x4059000000000000),('d',0x4058f9999999999a),('d',0x41dfffffffc00000),('d',0x7fefffffffffffff),('d',0x7ff0000000000000),('d',0xfff0000000000000)]
# Neighbor and mirrored selections catch sign/reversal and equal-value cases.
PAIRS=[(A[i],A[j]) for i,j in [(0,1),(1,0),(2,24),(24,2),(2,25),(25,2),(3,4),(4,3),(5,6),(6,5),(5,19),(19,5),(7,8),(8,7),(7,9),(9,10),(10,9),(11,22),(22,11),(12,23),(23,12),(13,24),(14,1),(1,14),(15,27),(27,15),(16,28),(28,16),(17,29),(29,17),(17,0),(16,1),(20,21),(21,20),(20,7),(7,20),(26,1),(1,26),(27,28),(29,27),(5,5),(8,8),(28,28),(29,29)]]
# Sweep signs, mantissas and exponent classes. A binary32 value must compare
# equal to its exact binary64 widening, and its adjacent binary64 value must
# preserve the expected inequality. Python supplies the independent widening.
for e in (0,1,2,16,63,100,126,127,128,200,254):
 for j,fraction in enumerate((1,0x123456,0x7fffff)):
  single=(0x80000000 if (e+j)&1 else 0) | (e<<23) | fraction
  widened=struct.unpack('>Q',struct.pack('>d',fval(single)))[0]
  PAIRS.append((('f',single),('d',widened)))
  PAIRS.append((('d',widened+1),('f',single)))
CASES=[(op,a,b) for op in (0x48,0x49) for a,b in PAIRS]
def value(op,a,b):
 _,x=num(*a);_,y=num(*b);return int(x<y if op==0x48 else x==y)
def swf(cases):
 actions=b''
 for op,a,b in cases:actions+=push(num(*a)[0]+num(*b)[0])+bytes([op])+push(integer(1))+b'\x60\x26'
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8)
 data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+ref.tag(12,actions)+ref.tag(1,b'')+ref.tag(0,b'')
 return b'FWS\x05'+struct.pack('<I',len(data)+8)+data
def signed(n):return n if n<0x80000000 else n-0x100000000
def fields(a):
 k,b=a
 if k=='i':return ['7',str(b),'0']
 if k=='f':return ['1',str(signed(b)),'0']
 return ['6',str(signed(b>>32)),str(signed(b&0xffffffff))]
def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--magnolia',type=Path,required=True);ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);ap.add_argument('--segment',choices=('base','sweep-a','sweep-b'),default='base');o=ap.parse_args();mag=o.magnolia.resolve(strict=True);ruffle=o.ruffle.resolve(strict=True)
 if o.output.exists():raise FileExistsError(o.output)
 bounds={'base':(0,44),'sweep-a':(44,77),'sweep-b':(77,110)};start,end=bounds[o.segment]
 selected=[(op,a,b) for op in (0x48,0x49) for a,b in PAIRS[start:end]]
 with tempfile.TemporaryDirectory(prefix='flash5-numcompare-') as tmp:
  d=Path(tmp);movie=d/'comparison.swf';movie.write_bytes(swf(selected));traces=ref.ruffle_trace(ruffle,movie,[value(*c) for c in selected],5)
  statements=[];wanted=[]
  for op,a,b in selected:
   raw=num(*a)[0]+num(*b)[0];statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};System.out.println(s.apply(0x96,b,0,b.length));System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));');wanted+=['true','true','1','5',str(value(op,a,b)),'0']
  # NaN of either format and sign cannot be admitted as numeric equality or
  # ordering until SWF-version-specific abstract comparison is implemented.
  for op in (0x48,0x49):
   for bad in [('f',0x7fc00001),('f',0xff800001),('d',0x7ff8000000000001),('d',0xfff0000000000001)]:
    for left,right in [(bad,('i',100)),(('i',100),bad)]:
     raw=num(*left)[0]+num(*right)[0];statements.append('s=new Flash5ActionStack(5,4);b=new byte[]{'+ref.byte_array(raw)+'};s.apply(0x96,b,0,b.length);System.out.println(s.apply('+str(op)+',e,0,0));System.out.println(s.size());System.out.println(s.type(0));System.out.println(s.first(0));System.out.println(s.second(0));System.out.println(s.type(1));System.out.println(s.first(1));System.out.println(s.second(1));');wanted+=['false','2']+fields(left)+fields(right)
  methods=[]
  for i in range(0,len(statements),8):methods.append('static void part'+str(i//8)+'(){Flash5ActionStack s;byte[] b;byte[] e={};'+''.join(statements[i:i+8])+'}')
  fixture=d/'Flash5NumberCompareTest.java';fixture.write_text('import com.macromedia.flash.Flash5ActionStack;public class Flash5NumberCompareTest{'+''.join(methods)+'public static void main(String[] args){'+''.join('part'+str(i)+'();' for i in range(len(methods)))+'}}')
  src=ROOT/'src/com/macromedia/flash';ref.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-cp',ROOT/'classes','-d',d,*[src/(n+'.java') for n in NAMES],fixture]);classes=[d/('com/macromedia/flash/'+n+'.class') for n in NAMES]
  for n,c in zip(NAMES,classes):
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/(n+'.class')).read_bytes():raise ValueError('persisted class differs '+n)
  entry=d/'Flash5NumberCompareTest.class';inc=','.join(map(str,[*classes,ROOT/'classes/com/macromedia/flash/SParser.class']));jdk=ref.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',str(d)+':'+str(ROOT/'classes'),'Flash5NumberCompareTest']);native=ref.run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','Flash5NumberCompareTest','--include',inc,'--max-steps','5000000']);js=d/'test.js';ref.run([mag,'build','--entry',entry,'--entry-class','Flash5NumberCompareTest','--class-files',inc,'--max-steps','5000000','--output',js]);node=ref.run(['node',js]);want=('\n'.join(wanted)+'\n').encode()
  if (jdk,native,node)!=(want,)*3:raise ValueError(f'mismatch JDK={jdk!r} native={native!r} Node={node!r} want={want!r}')
  report={'scope':'SWF5 numeric Less2 and Equals2 for explicit ints and represented float/double except NaN', 'segment':o.segment,'cases':len(selected), 'nan_atomic_refusals':16, 'ruffle_sha256':ref.RUFFLE_SHA,'synthetic_swf_sha256':ref.sha(movie),'java_class_sha256':ref.sha(classes[0]),'traces':traces,'same_ruffle_jdk_native_node':True,
   'controls':['signed zero, binary32/binary64 subnormals, mixed integer/single/double, exact and inexact fractions, infinities, extremal finite magnitudes','additional sweep segments compare binary32 against exact and adjacent binary64 across signs and exponents', 'positive and negative NaNs on either side refuse without stack mutation','original integer, SWF4, underflow, nonempty payload and wrong-type controls run separately'],
   'limits':['NaN, nonnumeric operands and general AVM1 ToPrimitive/ToNumber comparisons are not implemented.', 'Ruffle is not Adobe Flash; owned synthetic SWF, not full playback.']}
  o.output.write_text(json.dumps(report,indent=2)+'\n')
 print('PASS SWF5 numeric Less2/Equals2: Ruffle = JDK = native = Node')
if __name__=='__main__':main()
