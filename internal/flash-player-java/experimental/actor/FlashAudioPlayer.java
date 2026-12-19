package com.macromedia.flash;
import java.io.InputStream;
/** Test-only target for the experimental Sound rewriter; never installed. */
public final class FlashAudioPlayer {
    public static final FlashAudioPlayer player=new FlashAudioPlayer();
    private final FlashAudioVmOwner owner=new FlashAudioVmOwner();
    private InputStream latest;private long generation;
    private FlashAudioPlayer(){}
    public void start(InputStream stream){generation=owner.guestStart(stream);latest=stream;}
    public void stop(InputStream stream){owner.guestStop(stream);}
    public void enterGuest(){owner.enterGuest();}
    public void leaveGuest(){owner.leaveGuest();}
    public boolean pumpOnce(){return owner.pumpOnce();}
    public int take(byte[] out){return owner.take(latest,generation,out,0,out.length);}
    public void destroy(){owner.destroy();}
}
