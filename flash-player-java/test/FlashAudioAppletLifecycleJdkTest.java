import com.macromedia.flash.FlashAudioVmOwner;
import java.applet.Applet;
import java.io.ByteArrayInputStream;

/** Normal JDK Applet object and manually driven fake audio adapter. No VM host. */
public final class FlashAudioAppletLifecycleJdkTest {
    static void yes(boolean v,String s){if(!v)throw new AssertionError(s);}
    static final class AudioFixture extends Applet {
        final FlashAudioVmOwner audio=new FlashAudioVmOwner();
        final ByteArrayInputStream stream;
        long generation;
        AudioFixture(ByteArrayInputStream s){stream=s;}
        public void start(){audio.enterGuest();try{generation=audio.guestStart(stream);}finally{audio.leaveGuest();}}
        public void stop(){audio.enterGuest();try{audio.guestStop(stream);}finally{audio.leaveGuest();}}
        public void destroy(){audio.destroy();}
    }
    static void pump(AudioFixture f) {yes(f.audio.pumpOnce(),"request missing");}
    public static void main(String[] args)throws Exception {
        byte[] source=new byte[4096];for(int i=0;i<source.length;i++)source[i]=(byte)i;
        ByteArrayInputStream stream=new ByteArrayInputStream(source);
        AudioFixture f=new AudioFixture(stream);f.init();f.start();long first=f.generation;
        pump(f);byte[] out=new byte[24];yes(f.audio.take(stream,first,out,0,24)==24,"first applet output");
        f.stop();yes(f.audio.take(stream,first,out,0,24)==0,"stop did not clear queue");
        f.start();long second=f.generation;yes(second!=first,"restart reused generation");pump(f);
        yes(f.audio.take(stream,first,out,0,24)==0 && f.audio.take(stream,second,out,0,24)==24,"restart output fence");
        f.stop();f.destroy();
        yes(f.audio.channelCount()==0 && f.audio.take(stream,second,out,0,24)==0,"destroy leaked output");
        try{f.start();throw new AssertionError("destroyed applet restarted");}catch(IllegalStateException expected){}
        AudioFixture replacement=new AudioFixture(stream);replacement.init();replacement.start();pump(replacement);
        yes(replacement.generation!=second && replacement.audio.take(stream,second,out,0,24)==0,"replacement accepted stale token");
        yes(replacement.audio.take(stream,replacement.generation,out,0,24)==24,"replacement output missing");
        replacement.stop();replacement.destroy();
        System.out.println("JDK Applet fixture lifecycle, stop/restart/destroy and replacement owner passed");
        System.out.println("manually driven fake adapter; no Magnolia lifecycle, AudioPlayer or physical output");
    }
}
