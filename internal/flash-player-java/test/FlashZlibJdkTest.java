package com.macromedia.flash;

import java.util.Arrays;
import java.util.Random;
import java.util.zip.Deflater;
import java.util.zip.Inflater;

/** Independent JDK zlib controls; no third-party media or playback. */
public final class FlashZlibJdkTest {
    private static void check(boolean b) { if (!b) throw new AssertionError(); }
    private static void reject(byte[] b,int expected) {
        try { FlashZlib.inflate(b,0,b.length,expected);throw new AssertionError("malformed accepted"); }
        catch (IllegalArgumentException good) { }
    }
    public static void main(String[] args) throws Exception {
        Random random=new Random(20261026L);int count=0;
        for (int trial=0;trial<160;trial++) {
            int n=trial<4 ? trial : random.nextInt(16001);
            byte[] plain=new byte[n];
            for (int j=0;j<n;j++) plain[j]=(byte)(trial%3==0 ? random.nextInt(4) :
                trial%3==1 ? random.nextInt(256) : j%37);
            for (int level:new int[]{0,1,6,9}) {
                Deflater def=new Deflater(level);def.setStrategy(trial%3==0 ? Deflater.HUFFMAN_ONLY :
                    trial%3==1 ? Deflater.DEFAULT_STRATEGY : Deflater.FILTERED);
                def.setInput(plain);def.finish();byte[] buf=new byte[n*2+128];int len=0,stalls=0;
                while(!def.finished()) {int x=def.deflate(buf,len,buf.length-len);if(x==0){if(++stalls>8)throw new AssertionError();}else stalls=0;len+=x;}
                def.end();byte[] encoded=Arrays.copyOf(buf,len),holder=new byte[len+6];System.arraycopy(encoded,0,holder,3,len);
                byte[] actual=FlashZlib.inflate(holder,3,len,n);check(Arrays.equals(actual,plain));
                Inflater reference=new Inflater();reference.setInput(encoded);byte[] jdk=new byte[n+1];int out=0;
                while(!reference.finished()) {int x=reference.inflate(jdk,out,jdk.length-out);out+=x;if(x==0&&!reference.finished())throw new AssertionError();}
                check(out==n && reference.getRemaining()==0 && Arrays.equals(Arrays.copyOf(jdk,n),actual));reference.end();
                byte[] checksum=encoded.clone();checksum[checksum.length-1]^=1;reject(checksum,n);
                reject(Arrays.copyOf(encoded,encoded.length-1),n);
                byte[] trailing=Arrays.copyOf(encoded,encoded.length+1);reject(trailing,n);
                reject(encoded,n+1);if(n>0)reject(encoded,n-1);
                count++;
            }
        }
        System.out.println("PASS "+count+" JDK zlib streams and malformed controls");
    }
}
