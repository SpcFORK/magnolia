import com.macromedia.flash.Flash5PushPayload;

// Literal SWF action payload; types and bits are checked independently.
public final class Flash5PushPayloadTest {
    public static void main(String[] args) {
        byte[] payload = {
            99,                          // offset sentinel, not part of action
            0, 65, 66, 0,                // string AB
            1, 0, 0, (byte)128, 63,      // float 1.0, raw 0x3f800000
            2, 3,                        // null, undefined
            4, (byte)250,                // register 250
            5, 1,                        // boolean true
            6, 0, 0, (byte)240, 63, 0, 0, 0, 0, // double 1.0: high word first
            7, (byte)255, (byte)255, (byte)255, (byte)255,
            8, (byte)255,
            9, 0x34, 0x12,
            77                           // suffix sentinel
        };
        Flash5PushPayload p = new Flash5PushPayload();
        int n = payload.length - 2;
        System.out.println(p.replace(payload, 1, n, 5));
        payload[2] = 88; // copied data must not alias the caller
        System.out.println(p.size());
        System.out.println(p.type(0));
        System.out.println(p.second(0));
        System.out.println(p.stringByte(0, 0));
        System.out.println(p.stringByte(0, 1));
        System.out.println(p.stringByte(0, 2));
        System.out.println(p.first(1));
        System.out.println(p.type(2));
        System.out.println(p.type(3));
        System.out.println(p.first(4));
        System.out.println(p.first(5));
        System.out.println(p.first(6));
        System.out.println(p.second(6));
        System.out.println(p.first(7));
        System.out.println(p.first(8));
        System.out.println(p.first(9));
        System.out.println(p.replace(new byte[] {0, 65}, 0, 2, 5));
        System.out.println(p.replace(new byte[] {1, 0, 0, 0}, 0, 4, 5));
        System.out.println(p.replace(new byte[] {6, 0, 0, 0, 0, 0, 0, 0}, 0, 8, 5));
        System.out.println(p.replace(new byte[] {9, 1}, 0, 2, 5));
        System.out.println(p.replace(new byte[] {10}, 0, 1, 5));
        System.out.println(p.replace(new byte[] {2}, 0, 1, 4));
        System.out.println(p.size());
        System.out.println(p.stringByte(0, 0));
        System.out.println(p.replace(new byte[] {0, 0, 1, 0, 0, (byte)128, 63}, 0, 7, 4));
        System.out.println(p.size());
        System.out.println(p.replace(new byte[0], 0, 0, 5));
        System.out.println(p.size());
        System.out.println(p.replace(new byte[] {0, (byte)255, 0}, 0, 3, 5));
        System.out.println(p.stringByte(0, 0));
    }
}
