#!/usr/bin/env python3
"""Player-side Java zlib differential against Python/JDK, no Flash playback."""
import argparse, random, subprocess, tempfile, zlib
from pathlib import Path
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent

def signed(x):
 x&=0xffffffff
 return x if x<0x80000000 else x-0x100000000

def digest(b):
 h=0x811c9dc5
 for x in b:h=((h^x)*0x01000193)&0xffffffff
 return signed(h)

def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('--magnolia',type=Path,required=True);a=p.parse_args()
 rng=random.Random(20261026);cases=[]
 corpus=[b'',b'A',bytes(range(128)),b'a'*256,b'hello world!'*20,
         bytes(rng.randrange(8) for _ in range(256)),bytes(rng.randrange(256) for _ in range(256))]
 for raw in corpus:
  for level,strategy in [(0,zlib.Z_DEFAULT_STRATEGY),(6,zlib.Z_DEFAULT_STRATEGY),(6,zlib.Z_FIXED)]:
   z=zlib.compressobj(level,zlib.DEFLATED,zlib.MAX_WBITS,8,strategy);packed=z.compress(raw)+z.flush()
   if zlib.decompress(packed)!=raw:raise ValueError('Python zlib mismatch')
   cases.append((packed,len(raw),len(raw),digest(raw)))
 negatives=[];base=zlib.compress(b'bounded zlib stream')
 negatives += [(base[:-1],19),(base+b'\0',19),(base[:-1]+bytes([base[-1]^1]),19),(base,18),(base,20),
               (b'\x00'+base[1:],19),(base[:2]+b'\x07'+base[3:],19)]
 z=zlib.compressobj(zdict=b'dictionary');withdict=z.compress(b'dictionary data')+z.flush();negatives.append((withdict,15))
 with tempfile.TemporaryDirectory(prefix='flash-java-zlib-') as tmp:
  d=Path(tmp);parts=[];expect=[]
  for i,(packed,n,length,h) in enumerate(cases):
   # All bytes/expected values come from independent Python zlib.
   parts.append('static void p'+str(i)+'(){byte[] b={'+r.byte_array(packed)+'};byte[] out=FlashZlib.inflate(b,0,b.length,'+str(n)+');System.out.println(out.length);System.out.println(hash(out));}')
   expect += [str(length),str(h)]
  for j,(packed,n) in enumerate(negatives):
   i=len(parts);parts.append('static void p'+str(i)+'(){byte[] b={'+r.byte_array(packed)+'};try{FlashZlib.inflate(b,0,b.length,'+str(n)+');System.out.println(1);}catch(IllegalArgumentException x){System.out.println(0);}}');expect.append('0')
  fixture=d/'ZlibDifferential.java';fixture.write_text('''package com.macromedia.flash;
public class ZlibDifferential {static int hash(byte[] b){int h=0x811c9dc5;for(byte x:b)h=(h^(x&255))*0x01000193;return h;}
'''+''.join(parts)+'public static void main(String[] a){'+''.join('p'+str(i)+'();' for i in range(len(parts)))+'}}')
  src=ROOT/'src/com/macromedia/flash/FlashZlib.java';r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,src,fixture]);classes=[d/'com/macromedia/flash'/(n+'.class') for n in ('FlashZlib','FlashZlib$Bits','FlashZlib$Huffman')]
  for c in classes:
   if c.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash'/c.name).read_bytes():raise ValueError('class mismatch '+c.name)
  entry=d/'com/macromedia/flash/ZlibDifferential.class';want=('\n'.join(expect)+'\n').encode();inc=','.join(map(str,classes))
  jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'com.macromedia.flash.ZlibDifferential']);
  if jdk!=want:raise ValueError('JDK vs Python mismatch '+repr(jdk[-1000:]))
  print('PASS Java zlib JDK/Python: '+str(len(cases))+' streams, '+str(len(negatives))+' malformed controls',flush=True)
  native=r.run([a.magnolia.resolve(),'experiments/tools/applet.oak','run','--entry',entry,'--class','com/macromedia/flash/ZlibDifferential','--include',inc,'--max-steps','10000000'],timeout=900)
  if native!=want:raise ValueError('native differs '+repr(native[-1000:]))
  print('PASS Java zlib Magnolia native',flush=True)
  js=d/'zlib.js';r.run([a.magnolia.resolve(),'build','--entry',entry,'--entry-class','com/macromedia/flash/ZlibDifferential','--class-files',inc,'--max-steps','10000000','--output',js],timeout=900);node=r.run(['node',js],timeout=900)
  if node!=want:raise ValueError('Node differs '+repr(node[-1000:]))
  print('PASS Java zlib Node; no Flash game playback',flush=True)
if __name__=='__main__':main()
