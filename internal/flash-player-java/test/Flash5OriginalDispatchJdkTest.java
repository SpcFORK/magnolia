package com.macromedia.flash;
import java.lang.reflect.*;
import sun.misc.Unsafe;

/** Actual transformed switch versus the underlying bounded stack, not playback. */
public final class Flash5OriginalDispatchJdkTest {
 private static final Unsafe U;
 private static final Method ACTION;
 private static final Field CONTEXT;
 static { try {
  Field f=Unsafe.class.getDeclaredField("theUnsafe");f.setAccessible(true);U=(Unsafe)f.get(null);
  ACTION=Flash.class.getDeclaredMethod("\u014d",Integer.TYPE);ACTION.setAccessible(true);
  CONTEXT=Flash.class.getDeclaredField("__flash5Context");CONTEXT.setAccessible(true);
 } catch(Exception e){throw new RuntimeException(e);} }
 private static void check(boolean value,String message){if(!value)throw new AssertionError(message);}
 private static void compare(byte[] code,int index)throws Exception{
  Flash f=(Flash)U.allocateInstance(Flash.class);ScriptPlayer p=(ScriptPlayer)U.allocateInstance(ScriptPlayer.class);
  f.\u00f0=p;p.\u012c=5;p.\u00c1=code;p.\u0132=new int[]{0};p.\u0133=1;
  Flash5ActionStack expected=new Flash5ActionStack(5,128);expected.setRegisterBank(new Flash5RegisterBank());
  int pos=0;
  while(pos<code.length){int op=code[pos++]&255;if(op==0)break;
   int len=0;if(op>=128){check(pos+2<=code.length,"short record");len=(code[pos]&255)|((code[pos+1]&255)<<8);pos+=2;}
   check(len<=code.length-pos,"bad test length");
   check(expected.apply(op,code,pos,len),"direct stack refused case "+index+" opcode "+op);pos+=len;
  }
  ACTION.invoke(f,0);
  Flash5ActionStack actual=((Flash5AutomaticContext)CONTEXT.get(f)).stack();
  check(actual.size()==expected.size(),"stack size case "+index);
  for(int i=0;i<actual.size();i++){
   check(actual.type(i)==expected.type(i) && actual.first(i)==expected.first(i) && actual.second(i)==expected.second(i),"value case "+index);
   if(actual.type(i)==0){check(actual.stringLength(i)==expected.stringLength(i),"length");
    for(int j=0;j<actual.stringLength(i);j++)check(actual.stringByte(i,j)==expected.stringByte(i,j),"string");}
  }
 }
 private static byte[] nums(int op){return new byte[]{(byte)0x96,10,0,7,7,0,0,0,7,3,0,0,0,(byte)op,0};}
 public static void main(String[] args)throws Exception{
  byte[][] cases={
   {(byte)0x88,4,0,1,0,65,0,(byte)0x96,2,0,8,0,0x4c,0x17,0},
   {(byte)0x96,5,0,7,42,0,0,0,(byte)0x87,1,0,3,0x17,(byte)0x96,2,0,4,3,0},
   {(byte)0x96,4,0,5,1,5,0,0x10,0x12,0},
   {(byte)0x96,10,0,7,1,0,0,0,7,33,0,0,0,0x63,0},
   {(byte)0x96,10,0,7,(byte)255,(byte)255,(byte)255,(byte)255,7,0,0,0,0,0x65,0},
   {(byte)0x96,3,0,5,1,2,0x61,0},
   {(byte)0x96,5,0,7,(byte)255,(byte)255,(byte)255,127,0x50,0},
   {(byte)0x96,5,0,7,0,0,0,(byte)128,0x51,0},
   {(byte)0x96,7,0,0,104,105,0,0,33,0,0x21,0x14,0},
   {(byte)0x96,6,0,0,65,0,0,65,0,0x13,0},
   {(byte)0x96,6,0,0,65,0,0,66,0,0x29,0},
   {(byte)0x96,15,0,0,97,98,99,0,7,2,0,0,0,7,2,0,0,0,0x15,0x14,0},
   {(byte)0x96,5,0,7,65,0,0,0,0x33,0x32,0},
   {(byte)0x96,10,0,7,(byte)249,(byte)255,(byte)255,(byte)255,7,3,0,0,0,0x3f,0},
   {(byte)0x96,10,0,7,(byte)255,(byte)255,(byte)255,(byte)255,7,1,0,0,0,0x48,0},
   {(byte)0x96,10,0,7,42,0,0,0,7,42,0,0,0,0x49,0},
   {(byte)0x96,14,0,6,0,0,89,64,0,0,0,0,7,100,0,0,0,0x49,0},
   nums(10),nums(11),nums(12),nums(13),nums(71),
   {(byte)0x96,7,0,5,1,7,1,0,0,0,0x49,0},
   {(byte)0x96,7,0,5,1,7,1,0,0,0,0x0a,0},
   {(byte)0x96,2,0,5,1,0x44,0x14,0},
   {(byte)0x96,1,0,3,0x4a,0x44,0x14,0},
   {(byte)0x96,1,0,3,0x4b,0x14,0}
  };
  for(int i=0;i<cases.length;i++)compare(cases[i],i);
  System.out.println("PASS automatic original switch routes "+cases.length+" action sequences matching direct stack");
 }
}
