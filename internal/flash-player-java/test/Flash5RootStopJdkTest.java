package com.macromedia.flash;

import java.lang.reflect.*;
import java.nio.file.*;
import sun.misc.Unsafe;

/** Real original action bytes, headless synthetic owner; no Applet/device. */
public final class Flash5RootStopJdkTest {
    static Unsafe u; static Method action; static Field context,thread,mixer;
    static void ok(boolean value) { if(!value) throw new AssertionError(); }
    static Flash owner(byte[] code) throws Exception {
        Flash f=(Flash)u.allocateInstance(Flash.class);
        ScriptPlayer p=(ScriptPlayer)u.allocateInstance(ScriptPlayer.class);
        Sound sound=(Sound)u.allocateInstance(Sound.class);
        f.\u00f0=p; f.\u0150=new Semaphore(true);p.\u0138=true; p.\u0135=sound;
        p.\u012c=5;p.\u00c1=code;p.\u0132=new int[]{0};p.\u0133=1;
        return f;
    }
    static Flash5ActionStack stack(Flash f)throws Exception {
        return ((Flash5AutomaticContext)context.get(f)).stack();
    }
    static boolean invoke(Flash f)throws Exception {
        try {action.invoke(f,0);return true;}
        catch(InvocationTargetException x){if(x.getCause() instanceof IllegalStateException)return false;throw x;}
    }
    public static void main(String[] args)throws Exception {
        Field uf=Unsafe.class.getDeclaredField("theUnsafe");uf.setAccessible(true);u=(Unsafe)uf.get(null);
        action=Flash.class.getDeclaredMethod("\u014d",int.class);action.setAccessible(true);
        context=Flash.class.getDeclaredField("__flash5Context");context.setAccessible(true);
        thread=Sound.class.getDeclaredField("\u00ee");thread.setAccessible(true);
        mixer=Sound.class.getDeclaredField("\u00ed");mixer.setAccessible(true);
        byte[] all=Files.readAllBytes(Paths.get(args[0]));
        ok(all.length>92 && (all[91]&255)==82);
        byte[] first=new byte[93];System.arraycopy(all,0,first,0,92); // End after actual call
        Flash f=owner(first);ok(invoke(f));
        ok(!f.\u0150.\u0182() && !f.\u00f0.\u0138 && stack(f).size()==1 && stack(f).type(0)==3);
        ok(((Sound)f.\u00f0.\u0135).__flash5Idle());
        System.out.println("actual root stop reached original timeline; undefined return");
        for(int mode=0;mode<2;mode++) {
            f=owner(first); Sound s=(Sound)f.\u00f0.\u0135;
            Object held=mode==0 ? new Thread() : u.allocateInstance(SoundMixer.class);
            (mode==0?thread:mixer).set(s,held);
            ok(!invoke(f)); Flash5ActionStack st=stack(f);
            ok(f.\u0150.\u0182() && f.\u00f0.\u0138 && st.size()==3 &&
                st.type(0)==6 && st.type(1)==10 && st.type(2)==0 &&
                st.stringLength(2)==4 && (mode==0?thread:mixer).get(s)==held);
        }
        System.out.println("active thread and mixer refuse without stopping audio or changing operands");
        f=owner(first);f.\u0150=null;ok(!invoke(f));ok(f.\u00f0.\u0138 && stack(f).size()==3);
        System.out.println("incomplete player refuses before effect");
    }
}
