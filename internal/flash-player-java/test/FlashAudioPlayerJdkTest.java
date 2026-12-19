import com.macromedia.flash.FlashAudioPlayer;
import java.io.*;
import java.lang.reflect.*;
import java.nio.file.*;
import sun.misc.Unsafe;

/** Paced test line; actual original SoundMixer, no physical audio device. */
public final class FlashAudioPlayerJdkTest {
    static void yes(boolean v,String message){if(!v)throw new AssertionError(message);}
    static InputStream mixer(byte[] b,Object f)throws Exception {
        Class<?> k=Class.forName("com.macromedia.flash.SoundMixer");
        Constructor<?> c=k.getDeclaredConstructor(byte[].class,int.class,int.class,f.getClass());c.setAccessible(true);
        return (InputStream)c.newInstance(b,1,b.length,f);
    }
    static int position(InputStream s)throws Exception {
        Field f=s.getClass().getDeclaredField("\u00f9");f.setAccessible(true);synchronized(s){return f.getInt(s);}
    }
    static int delivered(){synchronized(ExperimentalMixerProvider.LOCK){return ExperimentalMixerProvider.delivered;}}
    static byte[] capture(){synchronized(ExperimentalMixerProvider.LOCK){return ExperimentalMixerProvider.PCM.toByteArray();}}
    static void waitFor(int n)throws Exception {
        synchronized(ExperimentalMixerProvider.LOCK){long end=System.nanoTime()+5000000000L;
            while(ExperimentalMixerProvider.delivered<n && System.nanoTime()<end)ExperimentalMixerProvider.LOCK.wait(30);
            yes(ExperimentalMixerProvider.delivered>=n,"timed out waiting for producer");}
    }
    static void equalPart(byte[] actual,int from,byte[] expected,int at) {
        yes(actual.length-from<=expected.length-at,"output exceeds source");
        for(int i=from;i<actual.length;i++)yes(actual[i]==expected[at+i-from],"PCM mismatch at "+i);
    }
    public static void main(String[] args)throws Exception {
        byte[] b=Files.readAllBytes(Paths.get(args[0])),pcm=Files.readAllBytes(Paths.get(args[1]));
        Field u=Unsafe.class.getDeclaredField("theUnsafe");u.setAccessible(true);
        Object flash=((Unsafe)u.get(null)).allocateInstance(Class.forName("com.macromedia.flash.Flash"));
        FlashAudioPlayer p=FlashAudioPlayer.player;
        InputStream s=mixer(b,flash),never=mixer(b,flash);
        p.stop(never);yes(delivered()==0,"unexpected inactive stop");
        try {p.start(new ByteArrayInputStream(b));throw new AssertionError("unknown format accepted");}
        catch(IllegalArgumentException ok){}
        p.start(s);p.start(s);yes(ExperimentalMixerProvider.lines==1,"duplicate start created a line");
        waitFor(1600);p.stop(s);int first=delivered();byte[] firstPCM=capture();int offset=position(s);
        yes(first>=1600 && first<pcm.length && offset>=first/2 && offset<b.length,"unexpected capture/stream position");
        equalPart(firstPCM,0,pcm,0);Thread.sleep(120);yes(delivered()==first,"late PCM after stop");
        p.stop(s);yes(position(s)==offset,"duplicate stop changed stream");
        p.start(s);yes(ExperimentalMixerProvider.lines==2,"restart did not open new line");waitFor(first+960);p.stop(s);
        int last=delivered();byte[] resumed=capture();equalPart(resumed,first,pcm,offset*2);
        Thread.sleep(120);yes(delivered()==last,"late PCM after restart stop");
        System.out.println("original SoundMixer streamed, duplicate start/stop, restart and no late writes");
        InputStream a=mixer(b,flash),other=mixer(b,flash);
        int base=delivered();p.start(a);p.start(other);p.start(a);
        yes(ExperimentalMixerProvider.lines==4,"identity or duplicate line count");p.stop(never);
        waitFor(base+640);p.stop(a);int one=delivered();waitFor(one+320);p.stop(other);
        int end=delivered();Thread.sleep(120);yes(delivered()==end,"late mixed output");
        System.out.println("two independent stream identities; stopping one leaves the other active");
        // The original Sound.play/stop bytecode, with only AudioPlayer owner
        // references rewritten, automatically drives the bridge and real mixer.
        Class<?> sc=Class.forName("com.macromedia.flash.Sound");
        Object sound=((Unsafe)u.get(null)).allocateInstance(sc);
        Field data=sc.getDeclaredField("\u00e7"),length=sc.getDeclaredField("\u00e8"),owner=sc.getDeclaredField("\u00e9"),current=sc.getDeclaredField("\u00ed");
        data.setAccessible(true);length.setAccessible(true);owner.setAccessible(true);current.setAccessible(true);
        data.set(sound,b);length.setInt(sound,b.length);owner.set(sound,flash);
        Method play=sc.getDeclaredMethod("play"),stop=sc.getDeclaredMethod("stop");play.setAccessible(true);stop.setAccessible(true);
        int before=delivered();play.invoke(sound);yes(current.get(sound)!=null,"original play did not create mixer");
        waitFor(before+960);stop.invoke(sound);yes(current.get(sound)==null,"original stop retained mixer");
        byte[] soundPCM=capture();equalPart(soundPCM,before,pcm,0);int after=delivered();Thread.sleep(120);yes(delivered()==after,"late original Sound output");
        System.out.println("experimentally transformed Sound.play/stop drives original SoundMixer and Java Sound");
        ExperimentalMixerProvider.failOpen=true;
        try {p.start(never);throw new AssertionError("device failure was ignored");}
        catch(IllegalStateException expected){}
        finally {ExperimentalMixerProvider.failOpen=false;}
        ExperimentalMixerProvider.shortWrite=true;before=delivered();p.start(never);waitFor(before+640);p.stop(never);
        ExperimentalMixerProvider.shortWrite=false;
        System.out.println("device-open failure is explicit; partial line writes are retried");
        InputStream broken=mixer(b,flash);ExperimentalMixerProvider.zeroWrite=true;p.start(broken);
        long deadline=System.nanoTime()+5000000000L;
        while(p.failure(broken)==null && System.nanoTime()<deadline)Thread.sleep(10);
        yes(p.failure(broken)!=null,"zero write failure not recorded");
        try {p.stop(broken);throw new AssertionError("producer failure was ignored");}
        catch(IllegalStateException expected){}
        finally {ExperimentalMixerProvider.zeroWrite=false;}
        System.out.println("stalled line write leaves an observable asynchronous failure");
        System.out.println("no physical device or full Applet was tested");
    }
}
