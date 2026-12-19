import com.macromedia.flash.Flash5ActionStack;
/** Safety-policy stress; synthetic stack, not an original movie. */
public final class Flash5ExtractCapTest {
 public static void main(String[] args) {
  Flash5ActionStack s=new Flash5ActionStack(5,32);byte[] empty={};
  byte[] part=new byte[4098];for(int i=1;i<=4096;i++)part[i]=65;
  for(int i=0;i<16;i++)if(!s.apply(0x96,part,0,part.length)){System.out.println("FAIL initial");return;}
  byte[] indices={7,1,0,0,0,7,1,0,0,0};
  if(!s.apply(0x96,indices,0,indices.length)||!s.apply(0x15,empty,0,0)||s.size()!=16||s.stringLength(15)!=1){System.out.println("FAIL extract");return;}
  byte[] fill=new byte[4097];for(int i=1;i<=4095;i++)fill[i]=66;
  if(!s.apply(0x96,fill,0,fill.length)||s.size()!=17||s.apply(0x4c,empty,0,0)||s.size()!=17||s.stringByte(16,4094)!=66){System.out.println("FAIL cap");return;}
  if(!s.apply(0x17,empty,0,0)||!s.apply(0x4c,empty,0,0)||s.size()!=17||s.stringByte(16,0)!=65){System.out.println("FAIL recovery");return;}
  System.out.println("PASS extract cap");
 }
}
