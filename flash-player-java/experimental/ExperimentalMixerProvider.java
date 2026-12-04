import java.io.ByteArrayOutputStream;
import java.lang.reflect.*;
import javax.sound.sampled.*;
import javax.sound.sampled.spi.MixerProvider;

/** Test-only paced SourceDataLine; not a hardware sink or a production mixer. */
public final class ExperimentalMixerProvider extends MixerProvider {
    private static final Mixer.Info INFO=new Mixer.Info("Paced capture","Magnolia test","clocked test line","1"){};
    private static final DataLine.Info LINE=new DataLine.Info(SourceDataLine.class,null);
    static final Object LOCK=new Object();
    static final ByteArrayOutputStream PCM=new ByteArrayOutputStream();
    static int writes, flushes, lines, delivered;
    static volatile boolean failOpen, zeroWrite, shortWrite;
    static AudioFormat format;
    private static SourceDataLine makeLine() {
        synchronized(LOCK){lines++;}
        return (SourceDataLine)Proxy.newProxyInstance(ExperimentalMixerProvider.class.getClassLoader(),new Class[]{SourceDataLine.class},new InvocationHandler(){
            boolean open, running; int generation;
            public Object invoke(Object p,Method m,Object[] a)throws Throwable {
                String n=m.getName();
                if(n.equals("open")){if(failOpen)throw new LineUnavailableException("injected failure");open=true;if(a!=null && a.length>0 && a[0] instanceof AudioFormat) synchronized(LOCK){format=(AudioFormat)a[0];}return null;}
                if(n.equals("start")){running=true;return null;}
                if(n.equals("stop")){running=false;return null;}
                if(n.equals("close")){open=false;return null;}
                if(n.equals("isOpen"))return open;
                if(n.equals("isRunning")||n.equals("isActive"))return running;
                if(n.equals("getFormat"))return format;
                if(n.equals("flush")){synchronized(LOCK){generation++;flushes++;LOCK.notifyAll();}return null;}
                if(n.equals("write")){
                    byte[] b=(byte[])a[0];int off=(Integer)a[1],length=(Integer)a[2],written=0;
                    if(zeroWrite)return 0;
                    if(shortWrite)length=Math.min(length,160);
                    synchronized(LOCK){
                        writes++;int token=generation;
                        while(written<length && token==generation){
                            // 160 PCM16 samples represent 20ms at 8 kHz.
                            int piece=Math.min(320,length-written);
                            long deadline=System.nanoTime() + (long)piece*1000000000L/16000L;
                            while(token==generation){long left=deadline-System.nanoTime();if(left<=0)break;LOCK.wait(Math.max(1L,left/1000000L));}
                            if(token!=generation)break;
                            PCM.write(b,off+written,piece);written+=piece;delivered+=piece;LOCK.notifyAll();
                        }
                    }
                    return written;
                }
                if(n.equals("getBufferSize")||n.equals("available"))return 4096;
                if(n.equals("getLineInfo"))return LINE;
                if(n.equals("getControls"))return new Control[0];
                if(n.equals("isControlSupported"))return false;
                if(m.getReturnType()==long.class)return 0L;
                if(m.getReturnType()==float.class)return 0f;
                if(m.getReturnType()==int.class)return 0;
                if(m.getReturnType()==boolean.class)return false;
                return null;
            }
        });
    }
    private static final Mixer MIXER=(Mixer)Proxy.newProxyInstance(ExperimentalMixerProvider.class.getClassLoader(),new Class[]{Mixer.class},new InvocationHandler(){
        public Object invoke(Object p,Method m,Object[] a)throws Throwable{
            String n=m.getName();
            if(n.equals("getMixerInfo"))return INFO;
            if(n.equals("getSourceLineInfo"))return new Line.Info[]{LINE};
            if(n.equals("getTargetLineInfo"))return new Line.Info[0];
            if(n.equals("getSourceLines")||n.equals("getTargetLines"))return new Line[0];
            if(n.equals("isLineSupported"))return ((Line.Info)a[0]).getLineClass().isAssignableFrom(SourceDataLine.class);
            if(n.equals("getLine"))return makeLine();
            if(n.equals("getLineInfo"))return new Line.Info(Mixer.class);
            if(n.equals("getControls"))return new Control[0];
            if(n.equals("isControlSupported")||m.getReturnType()==boolean.class)return false;
            if(m.getReturnType()==int.class)return 0;
            return null;
        }
    });
    public Mixer.Info[] getMixerInfo(){return new Mixer.Info[]{INFO};}
    public Mixer getMixer(Mixer.Info i){if(i==null||i==INFO)return MIXER;throw new IllegalArgumentException();}
}
