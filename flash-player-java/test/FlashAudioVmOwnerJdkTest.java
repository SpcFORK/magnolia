import com.macromedia.flash.FlashAudioVmOwner;
import java.io.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicReference;

/** Serialized JDK lane prototype; not the Magnolia VM or a device adapter. */
public final class FlashAudioVmOwnerJdkTest {
    static void yes(boolean b,String s){if(!b)throw new AssertionError(s);}
    interface Op {void run() throws Exception;}
    static void reject(Op op)throws Exception{try{op.run();throw new AssertionError("expected refusal");}catch(IllegalStateException expected){}}
    static final class ReentrantStream extends InputStream {
        FlashAudioVmOwner owner;int calls;
        public int read(){return -1;}
        public int read(byte[] b,int off,int len){
            calls++;
            try{reject(()->owner.enterGuest());reject(()->owner.pumpOnce());}
            catch(Exception e){throw new RuntimeException(e);}
            b[off]=0;return 1;
        }
    }
    static void exclusiveLane()throws Exception {
        FlashAudioVmOwner owner=new FlashAudioVmOwner();ReentrantStream input=new ReentrantStream();input.owner=owner;
        reject(()->owner.guestStart(input));owner.enterGuest();long g=owner.guestStart(input);
        reject(()->owner.pumpOnce());reject(()->owner.enterGuest());owner.leaveGuest();
        AtomicReference<Throwable> problem=new AtomicReference<Throwable>();
        Thread t=new Thread(()->{try{owner.pumpOnce();problem.set(new AssertionError("wrong thread ran guest"));}catch(IllegalStateException expected){}catch(Throwable e){problem.set(e);}});
        t.start();t.join(2000);yes(!t.isAlive() && problem.get()==null,"wrong-lane check failed");
        yes(owner.pumpOnce() && input.calls==1,"owner did not read");
        byte[] out=new byte[2];yes(owner.take(input,g,out,0,2)==2,"no queued PCM");
        owner.enterGuest();owner.guestStop(input);owner.leaveGuest();owner.destroy();
        reject(()->owner.enterGuest());reject(()->owner.pumpOnce());
        System.out.println("guest and read turns serialized; wrong-lane and reentrant execution refused");
    }
    static void cancelledRead()throws Exception {
        CountDownLatch entered=new CountDownLatch(1),release=new CountDownLatch(1),ready=new CountDownLatch(1);
        AtomicReference<FlashAudioVmOwner> ref=new AtomicReference<FlashAudioVmOwner>();
        AtomicReference<Throwable> problem=new AtomicReference<Throwable>();
        InputStream input=new InputStream(){
            public int read(){return -1;}
            public int read(byte[] b,int off,int len)throws IOException{
                entered.countDown();try{release.await();}catch(InterruptedException e){throw new IOException(e);}
                b[off]=1;return 1;
            }
        };
        long[] gen=new long[1];
        Thread lane=new Thread(()->{try{
            FlashAudioVmOwner owner=new FlashAudioVmOwner();ref.set(owner);owner.enterGuest();gen[0]=owner.guestStart(input);owner.leaveGuest();ready.countDown();owner.pumpOnce();
        }catch(Throwable e){problem.set(e);ready.countDown();}});
        lane.start();yes(ready.await(2,TimeUnit.SECONDS) && entered.await(2,TimeUnit.SECONDS),"read never started");
        FlashAudioVmOwner owner=ref.get();yes(owner.hasOutstandingRead(),"no in-flight read");
        owner.cancel(input);yes(owner.channelCount()==1,"root released before guest returned");
        owner.destroy();release.countDown();lane.join(2000);
        yes(!lane.isAlive() && problem.get()==null && owner.channelCount()==0,"cancelled read did not retire");
        yes(owner.take(input,gen[0],new byte[2],0,2)==0,"cancelled result delivered");
        System.out.println("host control fences a blocked read without entering guest; read is not interrupted");
    }
    public static void main(String[] args)throws Exception{exclusiveLane();cancelledRead();}
}
