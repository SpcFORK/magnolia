package com.macromedia.flash;

import java.lang.reflect.*;
import java.nio.file.Files;
import java.nio.file.Paths;
import sun.misc.Unsafe;

/** Headless tests only; the original movie is not initialized or played. */
public final class Flash5BranchDispatchJdkTest {
    private static final Unsafe U;
    private static final Method ACTION;
    private static final Field CONTEXT;
    static {
        try {
            Field f=Unsafe.class.getDeclaredField("theUnsafe");f.setAccessible(true);U=(Unsafe)f.get(null);
            ACTION=Flash.class.getDeclaredMethod("\u014d",Integer.TYPE);ACTION.setAccessible(true);
            CONTEXT=Flash.class.getDeclaredField("__flash5Context");CONTEXT.setAccessible(true);
        } catch (Exception e) {throw new RuntimeException(e);}
    }
    static void check(boolean b) {if(!b)throw new AssertionError();}
    static Flash5ActionStack run(byte[] code, boolean fail) throws Exception {
        Flash f=(Flash)U.allocateInstance(Flash.class);ScriptPlayer p=(ScriptPlayer)U.allocateInstance(ScriptPlayer.class);
        f.\u00f0=p;p.\u012c=5;p.\u00c1=code;p.\u0132=new int[]{0};p.\u0133=1;
        try {ACTION.invoke(f,0);if(fail)throw new AssertionError("accepted invalid branch");}
        catch(InvocationTargetException ex) {
            if (!fail || !(ex.getCause() instanceof IllegalStateException) ||
                !ex.getCause().getMessage().equals("Unsupported or malformed Flash branch")) throw ex;
        }
        return ((Flash5AutomaticContext)CONTEXT.get(f)).stack();
    }
    static byte[] conditional(int value, int delta) {
        return new byte[]{(byte)150,5,0,7,(byte)value,0,0,0,(byte)157,2,0,(byte)delta,(byte)(delta>>8),
            (byte)150,5,0,7,42,0,0,0,0};
    }
    public static void main(String[] args) throws Exception {
        byte[] body=Files.readAllBytes(Paths.get(args[0]));
        check(body.length==201 && (body[165]&255)==157 && (body[185]&255)==153);
        byte[] b={5,1};Flash5ActionStack s=new Flash5ActionStack(5,8,true);
        check(s.apply(150,b,0,b.length) && s.branch(157,body,0,168,2)==190 && s.size()==0);
        b[1]=0;check(s.apply(150,b,0,b.length) && s.branch(157,body,0,168,2)==170 && s.size()==0);
        check(s.branch(153,body,0,188,2)==200 && s.size()==0);
        b[1]=1;check(s.apply(150,b,0,b.length));byte[] bad=body.clone();bad[168]=1;bad[169]=0;
        check(s.branch(157,bad,0,168,2)==-1 && s.size()==1 && s.first(0)==1);
        check(s.branch(157,body,0,168,1)==-1 && s.size()==1);
        check(s.branch(157,body,0,168,2)==190 && s.size()==0);
        System.out.println("original branch destinations and atomic refusal");
        s=run(conditional(1,8),false);check(s.size()==0);
        s=run(conditional(0,8),false);check(s.size()==1 && s.type(0)==7 && s.first(0)==42);
        byte[] jump={(byte)153,2,0,8,0,(byte)150,5,0,7,42,0,0,0,(byte)150,5,0,7,7,0,0,0,0};
        s=run(jump,false);check(s.size()==1 && s.first(0)==7);
        System.out.println("automatic If true/false and Jump");
        s=run(conditional(1,1),true);check(s.size()==1 && s.first(0)==1);
        s=run(conditional(1,-5),true);check(s.size()==1 && s.first(0)==1);
        s=run(conditional(1,9),true);check(s.size()==1 && s.first(0)==1);
        byte[] stringCondition={(byte)150,3,0,0,65,0,(byte)157,2,0,0,0,0};
        s=run(stringCondition,true);check(s.size()==1 && s.type(0)==0 && s.stringByte(0,0)==65);
        System.out.println("invalid targets, backward edge and unsupported coercion refuse atomically");
    }
}
