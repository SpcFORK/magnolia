import com.macromedia.flash.FlashAudioScheduler;
import java.io.*;
import java.lang.reflect.*;
import java.nio.file.*;
import java.util.Arrays;
import java.util.Random;
import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicReference;
import sun.misc.Unsafe;

/** Tests the scheduling state machine, not an Applet, VM host or device. */
public final class FlashAudioSchedulerJdkTest {
    static void yes(boolean v,String s){if(!v)throw new AssertionError(s);}
    interface Action {void run() throws Exception;}
    static void reject(Action a)throws Exception{try{a.run();throw new AssertionError("expected rejection");}catch(IllegalArgumentException|IllegalStateException ok){}}
    static InputStream mixer(byte[] b)throws Exception{
        Field f=Unsafe.class.getDeclaredField("theUnsafe");f.setAccessible(true);
        Class<?> flash=Class.forName("com.macromedia.flash.Flash");
        Object owner=((Unsafe)f.get(null)).allocateInstance(flash);
        Constructor<?> c=Class.forName("com.macromedia.flash.SoundMixer").getDeclaredConstructor(byte[].class,int.class,int.class,flash);
        c.setAccessible(true);return (InputStream)c.newInstance(b,1,b.length,owner);
    }
    static void media(byte[] raw,byte[] expected)throws Exception {
        FlashAudioScheduler s=new FlashAudioScheduler();InputStream input=mixer(raw);long g=s.start(input);
        ByteArrayOutputStream sink=new ByteArrayOutputStream();int read=0;
        while(sink.size()<expected.length){
            FlashAudioScheduler.Request r=read<raw.length ? s.nextRead() : null;
            if(r!=null){yes(r.stream()==input && r.generation()==g && r.limit()<=256,"request mismatch");
                byte[] b=new byte[r.limit()];int n=((InputStream)r.stream()).read(b,0,Math.min(b.length,raw.length-read));
                yes(n>0,"unexpected mixer EOF");read+=n;s.complete(r,b,n);
            }
            byte[] out=new byte[222];int n=s.take(input,g,out,0,out.length);sink.write(out,0,n);
        }
        yes(read==raw.length && Arrays.equals(sink.toByteArray(),expected),"original mixer PCM mismatch");
        s.stop(input);yes(s.channelCount()==0,"stream not released");
        System.out.println("actual SoundMixer plus SWF-derived samples, bounded pulls and partial drains");
    }
    static void states()throws Exception{
        FlashAudioScheduler s=new FlashAudioScheduler();Object a=new Object(),b=new Object();
        long ga=s.start(a),gb=s.start(b);yes(s.start(a)==ga,"duplicate start");
        FlashAudioScheduler.Request r=s.nextRead();yes(r.stream()==a,"first channel");
        yes(s.nextRead()==null,"multiple in-flight reads");s.complete(r,new byte[]{0,1,2},3);
        reject(()->s.complete(r,new byte[]{0},1));
        FlashAudioScheduler.Request second=s.nextRead();yes(second.stream()==b,"round robin");
        s.complete(second,new byte[]{3},1);
        byte[] o=new byte[16];yes(s.take(a,ga,o,0,4)==4 && s.take(a,ga,o,4,12)==2,"short frame reads");
        yes(s.take(b,gb,o,0,16)==2,"second channel output");
        FlashAudioScheduler.Request eof=s.nextRead();yes(eof.stream()==a,"round robin after reads");
        s.complete(eof,new byte[]{4,5},2);eof=s.nextRead();yes(eof.stream()==b,"second fair read");s.complete(eof,null,-1);
        yes(s.channelCount()==1,"empty EOF not retired");
        eof=s.nextRead();s.complete(eof,null,-1);yes(s.channelCount()==1,"queued EOF retired early");
        yes(s.take(a,ga,o,0,16)==4 && s.channelCount()==0,"EOF drain failed");
        long ga2=s.start(a);yes(ga2!=ga && s.take(a,ga,o,0,16)==0,"generation fencing");s.stop(a);s.stop(a);
        System.out.println("identity, fair scheduling, partial drains, EOF, duplicate stop and generation fencing");
    }
    static void boundsAndFailures()throws Exception{
        FlashAudioScheduler s=new FlashAudioScheduler();Object[] x=new Object[9];long[] g=new long[8];
        for(int i=0;i<8;i++){x[i]=new Object();g[i]=s.start(x[i]);}x[8]=new Object();reject(()->s.start(x[8]));
        for(int i=1;i<8;i++)s.stop(x[i]);
        for(int i=0;i<2;i++){FlashAudioScheduler.Request r=s.nextRead();yes(r.limit()==256,"unexpected read limit");s.complete(r,new byte[256],256);}
        yes(s.nextRead()==null,"backpressure missing");byte[] b=new byte[200];
        yes(s.take(x[0],g[0],b,0,200)==200,"failed drain");FlashAudioScheduler.Request r=s.nextRead();yes(r.limit()==100,"bounded remaining capacity");
        s.complete(r,new byte[100],0);yes(s.failure(x[0])!=null && s.nextRead()==null,"zero read ignored");
        reject(()->s.start(x[0]));s.stop(x[0]);s.start(x[0]);r=s.nextRead();
        IOException io=new IOException("read failure");s.fail(r,io);yes(s.failure(x[0])==io,"failure lost");
        s.stop(x[0]);yes(s.channelCount()==0,"failed stream leaked");
        reject(()->s.take(x[0],1,new byte[3],0,3));
        System.out.println("channel, in-flight and queue bounds; read failures remain observable");
    }
    static void cancellation()throws Exception{
        FlashAudioScheduler s=new FlashAudioScheduler();Object source=new Object();long gen=s.start(source);
        FlashAudioScheduler.Request r=s.nextRead();
        CountDownLatch entered=new CountDownLatch(1),release=new CountDownLatch(1);
        AtomicReference<Throwable> problem=new AtomicReference<Throwable>();
        Thread owner=new Thread(()->{try{entered.countDown();release.await();s.complete(r,new byte[]{1,2},2);}catch(Throwable e){problem.set(e);}});
        owner.start();yes(entered.await(2,TimeUnit.SECONDS),"owner did not start");
        s.stop(source);yes(s.channelCount()==1 && s.hasOutstandingRead(),"in-flight root lost");
        reject(()->s.start(source));yes(s.take(source,gen,new byte[8],0,8)==0,"stopped data delivered");
        release.countDown();owner.join(2000);yes(!owner.isAlive() && problem.get()==null && s.channelCount()==0,"old read not retired");
        long fresh=s.start(source);yes(fresh!=gen,"restart reused generation");
        yes(s.take(source,gen,new byte[8],0,8)==0,"old generation accepted");
        FlashAudioScheduler.Request active=s.nextRead();s.destroy();yes(s.isDestroyed() && s.channelCount()==1,"destroy did not fence read");
        reject(()->s.start(new Object()));s.complete(active,new byte[]{5},1);
        yes(s.channelCount()==0 && !s.hasOutstandingRead() && s.take(source,fresh,new byte[8],0,8)==0,"destroy leaked reply");
        s.destroy();reject(()->s.complete(active,new byte[]{1},1));
        FlashAudioScheduler other=new FlashAudioScheduler();reject(()->other.complete(r,new byte[]{1},1));
        long newOwnerGen=other.start(source);yes(newOwnerGen!=fresh,"new owner reused generation");
        FlashAudioScheduler.Request q=other.nextRead();other.complete(q,new byte[]{7},1);
        yes(other.take(source,fresh,new byte[8],0,8)==0,"old owner token accepted");
        yes(other.take(source,newOwnerGen,new byte[8],0,8)==2,"new owner lost data");other.destroy();
        System.out.println("blocked-read stop/destroy fence late replies and prohibit unsafe restart");
    }
    static void stress(byte[] raw,byte[] expected)throws Exception {
        FlashAudioScheduler s=new FlashAudioScheduler();Object[] stream={new Object(),new Object()};
        long[] generation={s.start(stream[0]),s.start(stream[1])};int[] offset={0,0};
        ByteArrayOutputStream[] output={new ByteArrayOutputStream(),new ByteArrayOutputStream()};
        Random random=new Random(0x54a7);
        for(int turns=0;turns<100000 && s.channelCount()!=0;turns++){
            if(random.nextBoolean()){
                FlashAudioScheduler.Request r=s.nextRead();
                if(r!=null){int i=r.stream()==stream[0]?0:1;
                    if(offset[i]==raw.length)s.complete(r,null,-1);
                    else{int n=Math.min(raw.length-offset[i],1+random.nextInt(r.limit()));
                        byte[] data=Arrays.copyOfRange(raw,offset[i],offset[i]+n);offset[i]+=n;s.complete(r,data,n);}
                }
            }else{
                int i=random.nextInt(2),length=2*(1+random.nextInt(256));byte[] data=new byte[length];
                int n=s.take(stream[i],generation[i],data,0,length);output[i].write(data,0,n);
            }
        }
        yes(s.channelCount()==0 && !s.hasOutstandingRead(),"randomized pump did not complete");
        for(int i=0;i<2;i++)yes(offset[i]==raw.length && Arrays.equals(output[i].toByteArray(),expected),"randomized ring lost or duplicated PCM");
        for(int i=0;i<100;i++){
            Object x=new Object();long old=s.start(x);FlashAudioScheduler.Request r=s.nextRead();s.stop(x);
            s.complete(r,new byte[]{1},1);long fresh=s.start(x);yes(old!=fresh,"generation reused");
            yes(s.take(x,old,new byte[2],0,2)==0,"old generation delivered");s.stop(x);
        }
        yes(s.channelCount()==0,"repeated restart leaked a channel");
        System.out.println("randomized two-stream backpressure, ring wraparound and 100 stop/restarts");
    }
    public static void main(String[] args)throws Exception {
        byte[] raw=Files.readAllBytes(Paths.get(args[0])),pcm=Files.readAllBytes(Paths.get(args[1]));
        states();boundsAndFailures();cancellation();media(raw,pcm);stress(raw,pcm);
        System.out.println("owner-driven fake sink only; no Applet, Magnolia integration or physical audio");
    }
}
