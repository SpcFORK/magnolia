import com.macromedia.flash.Flash5ConstantPool;

// Owned synthetic action payloads: no movie-specific data or player behavior.
public final class Flash5ConstantPoolTest {
    public static void main(String[] args) {
        Flash5ConstantPool pool = new Flash5ConstantPool();
        byte[] bytes = {9, 2, 0, 65, 66, 0, (byte) 255, 0, 9};
        System.out.println(pool.replace(bytes, 1, 7));
        System.out.println(pool.size());
        System.out.println(pool.length(0));
        System.out.println(pool.byteAt(0, 0));
        System.out.println(pool.byteAt(0, 1));
        System.out.println(pool.byteAt(1, 0));
        bytes[4] = 90; // replacement snapshots the payload
        System.out.println(pool.byteAt(0, 1));
        System.out.println(pool.byteAt(1, 1));
        System.out.println(pool.length(2));
        System.out.println(pool.replace(new byte[] {1, 0, 65}, 0, 3));
        System.out.println(pool.byteAt(1, 0)); // malformed action is atomic
        System.out.println(pool.replace(new byte[] {0, 0, 1}, 0, 3));
        System.out.println(pool.replace(null, 0, 2));
        System.out.println(pool.replace(new byte[] {0, 0}, 0, 2));
        System.out.println(pool.size());
    }
}
