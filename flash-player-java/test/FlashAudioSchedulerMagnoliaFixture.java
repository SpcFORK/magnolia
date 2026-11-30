import com.macromedia.flash.FlashAudioScheduler;
/** Small deterministic scheduler bytecode probe, no actual audio or Applet. */
public final class FlashAudioSchedulerMagnoliaFixture {
    public static void main(String[] args){
        FlashAudioScheduler s=new FlashAudioScheduler();Object a=new Object();long g=s.start(a);
        FlashAudioScheduler.Request r=s.nextRead();
        if(r==null || r.stream()!=a || r.limit()!=256)throw new IllegalStateException("request");
        s.complete(r,new byte[]{0,1,2},3);byte[] out=new byte[6];
        if(s.take(a,g,out,0,6)!=6)throw new IllegalStateException("take");
        int hash=1;for(byte b:out)hash=31*hash+b;
        if(s.start(a)!=g)throw new IllegalStateException("duplicate start");
        Object b=new Object();long old=s.start(b);r=s.nextRead();
        if(r.stream()!=b || s.nextRead()!=null)throw new IllegalStateException("fairness");
        s.stop(b);if(s.channelCount()!=2 || !s.hasOutstandingRead())throw new IllegalStateException("root");
        s.complete(r,new byte[]{3},1);
        long fresh=s.start(b);if(fresh==old || s.take(b,old,out,0,6)!=0)throw new IllegalStateException("stale");
        s.stop(b);s.stop(a);if(s.channelCount()!=0)throw new IllegalStateException("stop");
        s.start(a);r=s.nextRead();s.destroy();s.complete(r,new byte[]{1},1);
        if(!s.isDestroyed() || s.channelCount()!=0)throw new IllegalStateException("destroy");
        System.out.println(hash);
    }
}
