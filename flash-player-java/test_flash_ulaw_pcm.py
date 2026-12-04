#!/usr/bin/env python3
"""Player-side incremental mu-law decoder vs JDK/Python; actual SWF-derived audio.

Actual SWF MP3 is independently extracted, decoded, downmixed and resampled
into raw mu-law. The original SoundMixer consumes that derived data on JDK;
no original timeline, AudioPlayer service or device output is claimed.
"""
import argparse, audioop, hashlib, importlib.util, io, tempfile
from pathlib import Path
import numpy as np
import soundfile as sf
import test_avm2_int as r
ROOT=Path(__file__).resolve().parent
PIN='2bde4d96b5b6695f8dd81afe005080c2bc6b9a14545f7cc8f35f49c71ac43cbc'

def h(b):
 n=0x811c9dc5
 for x in b:n=((n^x)*0x01000193)&0xffffffff
 return n if n<0x80000000 else n-0x100000000

def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('--swf',type=Path,required=True);p.add_argument('--magnolia',type=Path,required=True);a=p.parse_args()
 raw=a.swf.read_bytes()
 if hashlib.sha256(raw).hexdigest()!=PIN:raise ValueError('original SWF hash differs')
 spec=importlib.util.spec_from_file_location('extract',ROOT.parent/'experiments/tools/swf-stream-mp3-oracle.py');extract=importlib.util.module_from_spec(spec);spec.loader.exec_module(extract)
 mp3,_,_=extract.independent(raw);audio,rate=sf.read(io.BytesIO(mp3),dtype='float64',always_2d=True,frames=88200)
 if rate!=44100 or audio.shape[1]!=2 or len(audio)<66150:raise ValueError('unexpected MP3 stream')
 ids=np.arange(12000,dtype=np.int64)*44100//8000;mono=(audio[ids,0]+audio[ids,1])*0.5
 encoded=io.BytesIO();sf.write(encoded,mono,8000,format='RAW',subtype='ULAW');samples=[bytes(range(256)),encoded.getvalue()]
 if len(samples[1])!=12000:raise ValueError('wrong audio sample length')
 pcm=[audioop.ulaw2lin(x,2) for x in samples]
 expected=[]
 for source,decoded in zip(samples,pcm):expected.extend((len(decoded),h(bytes([99,0])+decoded+bytes([0,88]))))
 expected+=['refusals']
 with tempfile.TemporaryDirectory(prefix='flash-ulaw-') as temp:
  d=Path(temp);inputs=[];audiofile=d/'media.raw';audiofile.write_bytes(samples[1]);allfile=d/'all.raw';allfile.write_bytes(samples[0])
  for b in samples:
   text=b.hex();chunks=[text[i:i+512] for i in range(0,len(text),512)]
   inputs.append('scan(new String[]{'+','.join('"'+chunk+'"' for chunk in chunks)+'},'+str(len(b))+');')
  fixture=d/'UlawPlayerFixture.java';fixture.write_text('''import com.macromedia.flash.FlashUlawPcm;
public final class UlawPlayerFixture {
 static int digit(char c){return c<=57?c-48:c-87;}
 static int hash(byte[] a){int h=0x811c9dc5;for(byte x:a)h=(h^(x&255))*0x01000193;return h;}
 static void scan(String[] chunks,int n){byte[] b=new byte[n];int pos=0;for(String s:chunks)for(int i=0;i<s.length();i+=2)b[pos++]=(byte)((digit(s.charAt(i))<<4)|digit(s.charAt(i+1)));
  byte[] out=new byte[2*n+4];out[0]=99;out[out.length-1]=88;int i=0,w=0;while(i<n){int k=Math.min(257,n-i);w+=FlashUlawPcm.decode(b,i,k,out,2+2*i);i+=k;}System.out.println(w);System.out.println(hash(out));}
 static void bad(byte[] in,int a,int n,byte[] out,int b){try{FlashUlawPcm.decode(in,a,n,out,b);throw new RuntimeException("accepted invalid range");}catch(IllegalArgumentException ok){if(out[0]!=42)throw new RuntimeException("mutation");}}
 public static void main(String[] args){'''+''.join(inputs)+'''byte[] in={0,1},out={42,42,42,42};bad(in,-1,1,out,0);bad(in,0,-1,out,0);bad(in,1,2,out,0);bad(in,0,2,out,1);bad(in,0,1,out,-1);bad(out,0,1,out,0);if(FlashUlawPcm.decode(in,2,0,out,4)!=0)throw new RuntimeException();System.out.println("refusals");}}
''')
  source=ROOT/'src/com/macromedia/flash/FlashUlawPcm.java'
  mixer=d/'MixerActual.java';mixer.write_text('''package com.macromedia.flash;
import java.nio.file.*;import java.io.*;import java.lang.reflect.*;import sun.misc.Unsafe;
public class MixerActual {public static void main(String[] args)throws Exception{
 byte[] in=Files.readAllBytes(Paths.get(args[0]));Field f=Unsafe.class.getDeclaredField("theUnsafe");f.setAccessible(true);Flash flash=(Flash)((Unsafe)f.get(null)).allocateInstance(Flash.class);
 InputStream s=new SoundMixer(in,1,in.length,flash);byte[] got=new byte[in.length];int p=0;while(p<got.length){int n=s.read(got,p,Math.min(257,got.length-p));if(n<=0)throw new AssertionError("short mixer");p+=n;}
 byte[] out=new byte[got.length*2];FlashUlawPcm.decode(got,0,got.length,out,0);Files.write(Paths.get(args[1]),out);
 }}''')
  r.run(['/usr/lib/jvm/jdk-11/bin/javac','--release','8','-g:none','-d',d,source,fixture])
  cls=d/'com/macromedia/flash/FlashUlawPcm.class'
  if cls.read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash/FlashUlawPcm.class').read_bytes():raise ValueError('persisted decoder differs')
  r.run(['/usr/lib/jvm/jdk-11/bin/javac','-g:none','-cp',str(d)+':'+str(ROOT/'classes'),'-d',d,mixer,ROOT.parent/'test/fixtures/audio-ref/UlawConversionReference.java'])
  for i,sourcefile in enumerate((allfile,audiofile)):
   target=d/('jdk'+str(i)+'.pcm');r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'UlawConversionReference','raw',sourcefile,target])
   if target.read_bytes()!=pcm[i]:raise ValueError('JDK and Python mu-law conversion disagree')
  mixed=d/'mixer.pcm';r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-Djava.awt.headless=true','-cp',str(d)+':'+str(ROOT/'classes'),'com.macromedia.flash.MixerActual',audiofile,mixed])
  if mixed.read_bytes()!=pcm[1]:raise ValueError('original SoundMixer path differs')
  print('PASS JDK: all mu-law codes and SWF-derived audio through original SoundMixer match Java Sound/Python',flush=True)
  entry=d/'UlawPlayerFixture.class';want=('\n'.join(map(str,expected))+'\n').encode()
  jdk=r.run(['/usr/lib/jvm/jdk-11/bin/java','-Xverify:all','-cp',d,'UlawPlayerFixture'])
  native=r.run([a.magnolia.resolve(),'experiments/tools/applet.oak','run','--entry',entry,'--class','UlawPlayerFixture','--include',cls,'--max-steps','10000000'],timeout=900)
  js=d/'ulaw.js';r.run([a.magnolia.resolve(),'build','--entry',entry,'--entry-class','UlawPlayerFixture','--class-files',cls,'--max-steps','10000000','--output',js],timeout=900)
  node=r.run(['node',js],timeout=900)
  if (jdk,native,node)!=(want,)*3:raise ValueError('JDK/native/Node mismatch '+repr((jdk,native,node,want)))
  print('PASS incremental Java decoder on JDK/Magnolia native/Node; no audio device or movie playback',flush=True)
if __name__=='__main__':main()
