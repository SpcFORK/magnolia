package com.macromedia.flash;

import java.io.InputStream;
import java.io.IOException;
import org.magnolia.jvm.VmLane;

/**
 * JDK-only owner-lane experiment, not a Magnolia VM adapter. The creating
 * thread is the sole lane allowed to execute guest code or guest reads.
 * Host cancellation touches only the scheduling state and never calls guest
 * code. The caller must arrange safe guest references and lifecycle routing.
 */
public final class FlashAudioVmOwner {
    private static final int GUEST=1,READING=2;
    private final VmLane lane=new VmLane();
    private final FlashAudioScheduler scheduler=new FlashAudioScheduler();
    private final byte[] rawBuffer=new byte[FlashAudioScheduler.MAX_READ];
    public void enterGuest(){lane.enter(GUEST);}
    public void leaveGuest(){lane.exit(GUEST);}
    /** Called synchronously by guest AudioPlayer start while on its owner lane. */
    public long guestStart(InputStream stream){
        lane.requireTurn(GUEST);return scheduler.start(stream);
    }
    public void guestStop(InputStream stream){
        lane.requireTurn(GUEST);scheduler.stop(stream);
    }
    /** Host control can invalidate queued data without entering guest code. */
    public void cancel(InputStream stream){scheduler.stop(stream);}
    public void destroy(){scheduler.destroy();lane.close();}
    /** Sink copy; this performs no guest calls. Already-copied data is not retractable. */
    public int take(InputStream stream,long generation,byte[] out,int offset,int length){
        return scheduler.take(stream,generation,out,offset,length);
    }
    public Throwable failure(InputStream stream){return scheduler.failure(stream);}
    public int channelCount(){return scheduler.channelCount();}
    public boolean hasOutstandingRead(){return scheduler.hasOutstandingRead();}
    /**
     * At most one stream read per call; caller owns and provides the serialized
     * lane. A guest read can block indefinitely: cancellation fences its result
     * but cannot safely interrupt, roll back, or guarantee progress of the VM.
     */
    public boolean pumpOnce(){
        lane.enter(READING);
        try{
            final FlashAudioScheduler.Request request=scheduler.nextRead();
            if(request==null)return false;
            final int n;
            try{n=((InputStream)request.stream()).read(rawBuffer,0,request.limit());}
            catch(IOException e){scheduler.fail(request,e);return true;}
            catch(RuntimeException e){scheduler.fail(request,e);return true;}
            catch(Error e){scheduler.fail(request,e);throw e;}
            scheduler.complete(request,rawBuffer,n);return true;
        }finally{lane.exit(READING);}
    }
}
