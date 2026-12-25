package com.macromedia.flash;
import java.lang.reflect.*;
import sun.misc.Unsafe;
/** Test-only private transformed original switch; not a full applet. */
public final class Flash5MBDispatchJdkTest {
 public static void main(String[] z)throws Exception{
  Field field=Unsafe.class.getDeclaredField("theUnsafe");field.setAccessible(true);Unsafe unsafe=(Unsafe)field.get(null);
  Flash f=(Flash)unsafe.allocateInstance(Flash.class);ScriptPlayer p=(ScriptPlayer)unsafe.allocateInstance(ScriptPlayer.class);
  f.\u00f0=p;p.\u012c=5;
  // Push abcde, index 2, count 3; MBExtract -> bcd; MBLength -> 3.
  p.\u00c1=new byte[]{(byte)0x96,17,0,0,97,98,99,100,101,0,7,2,0,0,0,7,3,0,0,0,0x35,0x31,
   // Push 65; MBAsciiToChar then MBCharToAscii -> 65.
   (byte)0x96,5,0,7,65,0,0,0,0x37,0x36,0};
  p.\u0132=new int[]{0};p.\u0133=1;Method action=Flash.class.getDeclaredMethod("\u014d",Integer.TYPE);action.setAccessible(true);action.invoke(f,0);
  Field cf=Flash.class.getDeclaredField("__flash5Context");cf.setAccessible(true);
  Flash5ActionStack stack=((Flash5AutomaticContext)cf.get(f)).stack();
  if(stack.size()!=2 || stack.type(0)!=7 || stack.first(0)!=3 || stack.type(1)!=7 || stack.first(1)!=65)throw new AssertionError("MB dispatch");
  System.out.println("PASS edited original switch routed all four MB actions");
 }
}
