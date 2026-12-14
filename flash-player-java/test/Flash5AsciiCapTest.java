import com.macromedia.flash.Flash5ActionStack;
/** Aggregate cap stress for SWF5 ASCII conversions; not historical playback. */
public final class Flash5AsciiCapTest {
 public static void main(String[] args) {
  Flash5ActionStack s=new Flash5ActionStack(5,32);byte[] e={};
  byte[] part=new byte[4098];for(int i=1;i<=4096;i++)part[i]=65;
  for(int i=0;i<16;i++)if(!s.apply(0x96,part,0,part.length)){System.out.println("FAIL fill");return;}
  byte[] zero={7,0,0,0,0};
  if(!s.apply(0x96,zero,0,zero.length)||!s.apply(0x33,e,0,0)||s.stringLength(16)!=0||!s.apply(0x32,e,0,0)||s.first(16)!=0||!s.apply(0x17,e,0,0)){System.out.println("FAIL zero");return;}
  byte[] letter={7,65,0,0,0};
  if(!s.apply(0x96,letter,0,letter.length)||s.apply(0x33,e,0,0)||s.size()!=17||s.type(16)!=7||s.first(16)!=65){System.out.println("FAIL cap");return;}
  if(!s.apply(0x4d,e,0,0)||!s.apply(0x17,e,0,0)||!s.apply(0x33,e,0,0)||s.stringLength(15)!=1||s.stringByte(15,0)!=65){System.out.println("FAIL recovery");return;}
  if(!s.apply(0x32,e,0,0)||s.type(15)!=7||s.first(15)!=65){System.out.println("FAIL released");return;}
  System.out.println("PASS ASCII cap");
 }
}
