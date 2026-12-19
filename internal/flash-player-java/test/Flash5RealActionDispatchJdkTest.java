package com.macromedia.flash;

import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.lang.reflect.InvocationTargetException;
import java.nio.file.Files;
import java.nio.file.Paths;
import sun.misc.Unsafe;

// Test-only: real externally extracted DoAction bytes run through the edited
// original action method, with unconstructed headless instances. An unsupported
// action must halt explicitly. This is not a running Flash applet or player.
public final class Flash5RealActionDispatchJdkTest {
    public static void main(String[] args) throws Exception {
        Field uf=Unsafe.class.getDeclaredField("theUnsafe");
        uf.setAccessible(true);
        Unsafe u=(Unsafe)uf.get(null);
        Flash f=(Flash)u.allocateInstance(Flash.class);
        ScriptPlayer p=(ScriptPlayer)u.allocateInstance(ScriptPlayer.class);
        f.\u00f0=p;
        Sound sound=(Sound)u.allocateInstance(Sound.class);
        p.\u0135=sound; p.\u0138=true; f.\u0150=new Semaphore(true);
        p.\u00c1=Files.readAllBytes(Paths.get(args[0]));
        p.\u012c=5;
        p.\u0132=new int[]{0};
        p.\u0133=1;
        Method action=Flash.class.getDeclaredMethod("\u014d",Integer.TYPE);
        action.setAccessible(true);
        try { action.invoke(f,0); System.out.println("BAD-continued"); }
        catch (InvocationTargetException e) {
            if (!(e.getCause() instanceof IllegalStateException)) throw e;
            System.out.println(e.getCause().getMessage());
        }
        Field field=Flash.class.getDeclaredField("__flash5Context"); field.setAccessible(true);
        Flash5AutomaticContext context=(Flash5AutomaticContext)field.get(f);
        Flash5ActionStack stack=context.stack();
        if (f.\u0150.\u0182() || p.\u0138 || !sound.__flash5Idle()) throw new AssertionError("timeline not stopped");
        System.out.println(stack.size());
        for(int i=0;i<stack.size();i++) {
            System.out.println(stack.type(i));
            if(stack.type(i)==0) {
                System.out.println(stack.stringLength(i));
                for(int j=0;j<stack.stringLength(i);j++)System.out.println(stack.stringByte(i,j));
            } else if(stack.type(i)==6) {System.out.println(stack.first(i));System.out.println(stack.second(i));}
        }
    }
}
