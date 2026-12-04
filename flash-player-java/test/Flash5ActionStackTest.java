import com.macromedia.flash.Flash5ActionStack;

// Owned bounded AVM1 state fixture, no player or movie-specific behavior.
public final class Flash5ActionStackTest {
    public static void main(String[] args) {
        byte[] empty = new byte[0];
        Flash5ActionStack s = new Flash5ActionStack(5, 6);
        System.out.println(s.apply(0x17, empty, 0, 0)); // empty Pop
        byte[] pool = {2,0,65,66,0,(byte)255,0};
        System.out.println(s.apply(0x88, pool, 0, pool.length));
        byte[] push = {8,0, 7,(byte)255,(byte)255,(byte)255,(byte)255,
                       6,0,0,(byte)240,63,0,0,0,0, 2,3};
        System.out.println(s.apply(0x96, push, 0, push.length));
        System.out.println(s.size());
        System.out.println(s.type(0));
        System.out.println(s.stringLength(0));
        System.out.println(s.stringByte(0,0));
        System.out.println(s.stringByte(0,1));
        System.out.println(s.type(1));
        System.out.println(s.first(1));
        System.out.println(s.type(2));
        System.out.println(s.first(2));
        System.out.println(s.second(2));
        System.out.println(s.type(3));
        System.out.println(s.type(4));
        System.out.println(s.apply(0x4c, empty, 0, 0));
        System.out.println(s.size());
        System.out.println(s.apply(0x4c, empty, 0, 0));
        System.out.println(s.apply(0x4d, empty, 0, 0));
        System.out.println(s.apply(0x17, empty, 0, 0));
        System.out.println(s.apply(0x17, empty, 0, 0));
        System.out.println(s.apply(0x17, empty, 0, 0));
        System.out.println(s.size());
        System.out.println(s.apply(0x4d, empty, 0, 0)); // swap different types
        System.out.println(s.type(1));
        System.out.println(s.type(2));
        System.out.println(s.apply(0x4d, empty, 0, 0)); // restore
        System.out.println(s.apply(0x88, new byte[]{1,0,90,0}, 0, 4));
        System.out.println(s.stringByte(0,0)); // stack keeps original snapshot
        System.out.println(s.apply(0x96, new byte[]{8,1}, 0, 2)); // missing pool
        System.out.println(s.apply(0x96, new byte[]{7,1,0,0,0,8,1}, 0, 7)); // no partial push
        System.out.println(s.apply(0x96, new byte[]{4,0}, 0, 2)); // register refused
        System.out.println(s.apply(0x96, new byte[]{5,2}, 0, 2)); // invalid boolean
        System.out.println(s.size());
        System.out.println(s.apply(0x96, new byte[]{8,0}, 0, 2));
        System.out.println(s.stringByte(3,0));
        System.out.println(s.apply(0x88, new byte[]{1,0,65}, 0, 3)); // pool unchanged
        System.out.println(s.apply(0x96, new byte[]{8,0}, 0, 2));
        System.out.println(s.stringByte(4,0));
        System.out.println(s.apply(0x96, new byte[]{0,(byte)255,0}, 0, 3));
        System.out.println(s.stringByte(5,0));
        System.out.println(s.apply(0x4c, new byte[]{1}, 0, 1));
        System.out.println(s.apply(0x7f, empty, 0, 0));
        System.out.println(s.size());
        Flash5ActionStack s4 = new Flash5ActionStack(4, 2);
        System.out.println(s4.apply(0x88, new byte[]{0,0}, 0, 2));
        System.out.println(s4.apply(0x96, new byte[]{2}, 0, 1));
        System.out.println(s4.apply(0x96, new byte[]{0,65,0}, 0, 3));
        System.out.println(s4.type(0));
    }
}
