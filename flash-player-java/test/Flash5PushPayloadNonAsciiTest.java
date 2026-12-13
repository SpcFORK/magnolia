import com.macromedia.flash.Flash5PushPayload;
public final class Flash5PushPayloadNonAsciiTest {
    public static void main(String[] args) {
        Flash5PushPayload p = new Flash5PushPayload();
        System.out.println(p.replace(new byte[] {0, (byte)255, 0}, 0, 3, 5));
        System.out.println(p.stringByte(0, 0));
    }
}
