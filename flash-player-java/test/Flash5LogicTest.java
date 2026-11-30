import com.macromedia.flash.Flash5ActionStack;

// Explicit expectations for a bounded primitive-only SWF 5 logic subset.
public final class Flash5LogicTest {
    static void not(byte[] payload) {
        Flash5ActionStack s = new Flash5ActionStack(5, 4);
        System.out.println(s.apply(0x96, payload, 0, payload.length));
        System.out.println(s.apply(0x12, new byte[0], 0, 0));
        System.out.println(s.type(0));
        System.out.println(s.first(0));
    }
    static void binary(int op, int a, int b) {
        Flash5ActionStack s = new Flash5ActionStack(5, 4);
        byte[] values = {5,(byte)a,5,(byte)b};
        System.out.println(s.apply(0x96, values, 0, values.length));
        System.out.println(s.apply(op, new byte[0], 0, 0));
        System.out.println(s.size());
        System.out.println(s.type(0));
        System.out.println(s.first(0));
    }
    public static void main(String[] args) {
        not(new byte[]{2}); // null
        not(new byte[]{3}); // undefined
        not(new byte[]{7,0,0,0,0}); // integer 0
        not(new byte[]{7,(byte)255,(byte)255,(byte)255,(byte)255}); // integer -1
        not(new byte[]{1,0,0,0,(byte)128}); // negative float zero
        not(new byte[]{1,1,0,(byte)128,0x7f}); // float NaN
        not(new byte[]{1,0,0,(byte)128,0x7f}); // float infinity
        not(new byte[]{6,0,0,0,(byte)128,0,0,0,0}); // double negative zero
        not(new byte[]{6,0,0,(byte)240,0x7f,1,0,0,0}); // double NaN low word
        not(new byte[]{6,0,0,(byte)240,0x7f,0,0,0,0}); // double infinity
        for (int a=0;a<2;a++) for (int b=0;b<2;b++) {
            binary(0x10,a,b);
            binary(0x11,a,b);
        }
        Flash5ActionStack s = new Flash5ActionStack(5, 4);
        byte[] str = {0,65,0,5,1};
        System.out.println(s.apply(0x96, str, 0, str.length));
        System.out.println(s.apply(0x10, new byte[0], 0, 0)); // refuses string
        System.out.println(s.size());
        System.out.println(s.stringByte(0,0));
        System.out.println(s.first(1));
        System.out.println(s.apply(0x12, new byte[]{1}, 0, 1)); // nonzero payload
        Flash5ActionStack empty = new Flash5ActionStack(5, 1);
        System.out.println(empty.apply(0x12, new byte[0], 0, 0));
        Flash5ActionStack old = new Flash5ActionStack(4, 2);
        System.out.println(old.apply(0x96,new byte[]{1,0,0,0,0},0,5));
        System.out.println(old.apply(0x12,new byte[0],0,0));
        System.out.println(old.type(0));
    }
}
