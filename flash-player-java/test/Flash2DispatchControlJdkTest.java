package com.macromedia.flash;
import java.lang.reflect.Field;
import java.lang.reflect.Method;
import sun.misc.Unsafe;

// Selected compatibility control for the original action loop, with no new
// context installed. Unsafe is test-only; no Applet or audio is constructed.
public final class Flash2DispatchControlJdkTest {
    public static void main(String[] args) throws Exception {
        Field uf=Unsafe.class.getDeclaredField("theUnsafe");
        uf.setAccessible(true);
        Unsafe u=(Unsafe)uf.get(null);
        Flash f=(Flash)u.allocateInstance(Flash.class);
        ScriptPlayer p=(ScriptPlayer)u.allocateInstance(ScriptPlayer.class);
        f.\u00f0=p;
        p.\u012c=2; // Original parser's SWF version field.
        p.\u00c1=new byte[]{(byte)0x81,2,0,0,0,0x26,0}; // GotoFrame 0, unknown, End
        p.\u0132=new int[]{0};
        p.\u0133=1;
        Method action=Flash.class.getDeclaredMethod("\u014d",Integer.TYPE);
        action.setAccessible(true);
        System.out.println(((Integer)action.invoke(f,0)).intValue());
        System.out.println(p.\u0133);
        // SWF2 did not implement Jump or If: the transformed switch must
        // preserve the old default/skip behavior, not use the SWF5 stack.
        p.\u00c1=new byte[]{(byte)0x99,2,0,0,0,(byte)0x9d,2,0,0,0,0};
        p.\u0132=new int[]{0};p.\u0133=1;
        System.out.println(((Integer)action.invoke(f,0)).intValue());
        System.out.println(p.\u0133);
    }
}
