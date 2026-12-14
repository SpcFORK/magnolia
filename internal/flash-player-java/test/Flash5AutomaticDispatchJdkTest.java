package com.macromedia.flash;

import java.lang.reflect.Field;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.nio.file.Files;
import java.nio.file.Paths;
import sun.misc.Unsafe;

/** Headless integration fixture only; neither the Applet nor audio starts. */
public final class Flash5AutomaticDispatchJdkTest {
    private static final Unsafe U;
    private static final Method ACTION;
    private static final Field CONTEXT;
    static {
        try {
            Field f=Unsafe.class.getDeclaredField("theUnsafe"); f.setAccessible(true);
            U=(Unsafe)f.get(null);
            ACTION=Flash.class.getDeclaredMethod("\u014d",Integer.TYPE); ACTION.setAccessible(true);
            CONTEXT=Flash.class.getDeclaredField("__flash5Context"); CONTEXT.setAccessible(true);
        } catch (Exception e) { throw new RuntimeException(e); }
    }
    private static void check(boolean b,String msg) { if (!b) throw new AssertionError(msg); }
    private static void run(Flash f) throws Exception {
        // The original loop consumes its pending-action count at exit.
        f.\u00f0.\u0133=1;
        try { ACTION.invoke(f,0); }
        catch (InvocationTargetException e) {
            if (e.getCause() instanceof IllegalStateException) throw (IllegalStateException)e.getCause();
            throw e;
        }
    }
    private static Flash5ActionStack stack(Flash f) throws Exception {
        Flash5AutomaticContext c=(Flash5AutomaticContext)CONTEXT.get(f);
        return c==null ? null : c.stack();
    }
    private static void records(ScriptPlayer p,byte[] code) {
        p.\u00c1=code; p.\u0132=new int[]{0}; p.\u0133=1;
    }
    private static void refusal(Flash f,String expected) throws Exception {
        try { run(f); throw new AssertionError("operation unexpectedly accepted"); }
        catch (IllegalStateException e) { check(e.getMessage().equals(expected),e.toString()); }
    }
    public static void main(String[] args) throws Exception {
        byte[] swf=Files.readAllBytes(Paths.get(args[0]));
        byte[] body=Files.readAllBytes(Paths.get(args[1]));
        check(swf.length>8 && swf[0]==70 && swf[1]==87 && swf[2]==83 && swf[3]==5,"input SWF");
        Flash f=(Flash)U.allocateInstance(Flash.class);
        ScriptPlayer p=(ScriptPlayer)U.allocateInstance(ScriptPlayer.class); f.\u00f0=p;
        Sound sound=(Sound)U.allocateInstance(Sound.class);
        p.\u0135=sound; p.\u0138=true; f.\u0150=new Semaphore(true);
        // Use the unchanged original header parser with its ordinary fields,
        // while suppressing unrelated frame initialization in this fixture.
        p.\u012e=new byte[8]; p.\u0127=-1; p.\u012f=true; p.\u00ef=new Semaphore(false);
        p.\u013a(swf,8);
        check(p.\u012c==5 && p.\u00c1.length==swf.length-8,"original header parsing");
        System.arraycopy(body,0,p.\u00c1,0,body.length); p.\u0132=new int[]{0}; p.\u0133=1;
        refusal(f,"Unsupported or unsafe Flash CallMethod");
        Flash5ActionStack real=stack(f);
        check(real!=null && real.size()==4 && real.type(0)==0 && real.type(1)==6 &&
              real.type(2)==10 && real.type(3)==0 && real.stringLength(3)==14 &&
              real.stringByte(3,0)==103, "next actual getBytesLoaded call must refuse intact");
        check(!f.\u0150.\u0182() && !p.\u0138 && p.\u0135==sound && sound.__flash5Idle(),
              "actual root stop did not reach the original timeline gate");
        System.out.println("original SWF5 root stop reaches timeline; getBytesLoaded refuses");

        // Automatic register setup and per-buffer context replacement.
        byte[] store={(byte)0x96,5,0,7,42,0,0,0,(byte)0x87,1,0,3,0x17,0,
            (byte)0x96,2,0,4,3,0};
        records(p,store); run(f); Flash5ActionStack first=stack(f);
        check(first!=real && first.size()==0,"new movie context");
        p.\u0132[0]=14; run(f);
        check(stack(f)==first && first.size()==1 && first.type(0)==7 && first.first(0)==42,
            "register retained: same="+(stack(f)==first)+" size="+first.size()+
            (first.size()>0 ? " type="+first.type(0)+" value="+first.first(0) : ""));
        System.out.println("new movie resets context; register bank automatic");
        System.out.println("same movie retains register state across action lists");

        byte[] pool={(byte)0x88,4,0,1,0,65,0,0,(byte)0x96,2,0,8,0,0};
        records(p,pool); run(f); Flash5ActionStack withPool=stack(f);
        p.\u0132[0]=8; run(f); check(stack(f)==withPool && withPool.stringByte(0,0)==65,"same movie pool");
        byte[] other={(byte)0x96,2,0,8,0,0}; records(p,other);
        refusal(f,"Unsupported or malformed Flash action");
        check(stack(f)!=withPool,"pool not isolated");
        System.out.println("constant pool cannot leak across movies");

        p.\u012c=2; records(p,new byte[]{0x26,0}); run(f); check(stack(f)==null,"SWF2 legacy default");
        System.out.println("SWF2 retains original action behavior");
        p.\u012c=4; records(p,new byte[]{(byte)0x96,3,0,0,65,0,0}); run(f);
        check(stack(f)!=null && stack(f).size()==1 && stack(f).type(0)==0 &&
              stack(f).stringLength(0)==1 && stack(f).stringByte(0,0)==65,"SWF4 typed push");
        System.out.println("SWF4 automatically dispatches supported typed Push");
        p.\u012c=6; refusal(f,"Unsupported Flash version");
        p.\u012c=0; refusal(f,"Unsupported Flash version");
        p.\u012c=5; records(p,new byte[]{0x26,0}); refusal(f,"Unsupported Flash action");
        System.out.println("unsupported versions and actions refuse");
    }
}
