import com.macromedia.flash.Flash5ConstantPool;

// JDK succeeds; Magnolia currently refuses the original SParser's UTF-16
// String(char[]) construction for 255. This is a JVM limitation, not a
// reason to reimplement the player's string parser outside the class files.
public final class Flash5ConstantPoolNonAsciiTest {
    public static void main(String[] args) {
        Flash5ConstantPool pool = new Flash5ConstantPool();
        System.out.println(pool.replace(new byte[] {1, 0, (byte) 255, 0}, 0, 4));
        System.out.println(pool.byteAt(0, 0));
    }
}
