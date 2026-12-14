import com.macromedia.flash.FlashAudioPlayer;
import java.io.*;
import java.lang.reflect.*;
import java.nio.file.*;
import java.util.Arrays;
import sun.misc.Unsafe;

/** Actual rewritten Sound.play/stop feeding an explicitly driven actor fixture. */
public final class FlashAudioActorSoundJdkTest {
    static void yes(boolean value,String text){if(!value)throw new AssertionError(text);}
    public static void main(String[] args)throws Exception {
        byte[] raw=Files.readAllBytes(Paths.get(args[0])),expected=Files.readAllBytes(Paths.get(args[1]));
        Field u=Unsafe.class.getDeclaredField("theUnsafe");u.setAccessible(true);Unsafe unsafe=(Unsafe)u.get(null);
        Class<?> flashClass=Class.forName("com.macromedia.flash.Flash"),soundClass=Class.forName("com.macromedia.flash.Sound");
        Object flash=unsafe.allocateInstance(flashClass),sound=unsafe.allocateInstance(soundClass);
        Field data=soundClass.getDeclaredField("\u00e7"),length=soundClass.getDeclaredField("\u00e8"),owner=soundClass.getDeclaredField("\u00e9"),current=soundClass.getDeclaredField("\u00ed");
        data.setAccessible(true);length.setAccessible(true);owner.setAccessible(true);current.setAccessible(true);
        data.set(sound,raw);length.setInt(sound,raw.length);owner.set(sound,flash);
        Method play=soundClass.getDeclaredMethod("play"),stop=soundClass.getDeclaredMethod("stop");play.setAccessible(true);stop.setAccessible(true);
        FlashAudioPlayer p=FlashAudioPlayer.player;p.enterGuest();try{play.invoke(sound);}finally{p.leaveGuest();}
        yes(current.get(sound)!=null,"Sound did not create mixer");
        ByteArrayOutputStream sink=new ByteArrayOutputStream();
        while(sink.size()<4096){yes(p.pumpOnce(),"bounded read not available");byte[] b=new byte[512];int n=p.take(b);sink.write(b,0,n);}
        yes(Arrays.equals(sink.toByteArray(),Arrays.copyOf(expected,4096)),"actual Sound-to-actor PCM differs");
        yes(p.pumpOnce(),"no second queued read");
        p.enterGuest();try{stop.invoke(sound);}finally{p.leaveGuest();}
        yes(current.get(sound)==null && p.take(new byte[512])==0,"original stop did not fence queue");
        p.destroy();System.out.println("experimentally transformed Sound.play/stop uses serialized owner and original mixer; fake sink only");
    }
}
