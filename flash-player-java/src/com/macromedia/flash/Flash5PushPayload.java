package com.macromedia.flash;

/**
 * A bounded representation of one SWF 4/5 ActionPush payload (0x96).
 * This class is not an action dispatcher or an AVM stack. The caller retains
 * responsibility for resolving registers and constant-pool references.
 * Original Flash 2 SParser supplies the pre-existing numeric/string readers.
 */
public final class Flash5PushPayload {
    private byte[] data = new byte[0];
    private int[] kind = new int[0], first = new int[0], second = new int[0];

    /** Parse an action payload atomically. SWF action lengths are UI16. */
    public boolean replace(byte[] input, int offset, int length, int swfVersion) {
        if (input == null || offset < 0 || length < 0 || length > 65535 ||
                offset > input.length || length > input.length - offset || swfVersion < 4)
            return false;
        // The extra sentinel permits SParser's NUL-string method to finish on
        // an unterminated input; consuming the sentinel still fails validation.
        byte[] nextData = new byte[length + 1];
        for (int i = 0; i < length; i++) nextData[i] = input[offset + i];
        int[] nextKind = new int[length];
        int[] nextFirst = new int[length];
        int[] nextSecond = new int[length];
        int count = 0;
        SParser p = new SParser();
        p.\u00c1 = nextData;
        p.\u00c2 = 0;
        while (p.\u00c2 < length) {
            int type = nextData[p.\u00c2++] & 255;
            if (type > 9 || (swfVersion < 5 && type > 1)) return false;
            int a = 0, b = 0;
            if (type == 0) {
                a = p.\u00c2;
                p.\u00c8();
                if (p.\u00c2 > length) return false;
                b = p.\u00c2 - a - 1;
            } else if (type == 1 || type == 7) {
                if (length - p.\u00c2 < 4) return false;
                a = p.\u00c3();
            } else if (type == 4 || type == 5 || type == 8) {
                if (length - p.\u00c2 < 1) return false;
                a = nextData[p.\u00c2++] & 255;
            } else if (type == 6) {
                if (length - p.\u00c2 < 8) return false;
                // SWF's LE32_FLOAT64 stores the high 32-bit word first,
                // with each 32-bit word in little-endian byte order.
                a = p.\u00c3();
                b = p.\u00c3();
            } else if (type == 9) {
                if (length - p.\u00c2 < 2) return false;
                a = p.\u00c1();
            }
            nextKind[count] = type;
            nextFirst[count] = a;
            nextSecond[count] = b;
            count++;
        }
        int[] resultKind = new int[count];
        int[] resultFirst = new int[count];
        int[] resultSecond = new int[count];
        for (int i = 0; i < count; i++) {
            resultKind[i] = nextKind[i];
            resultFirst[i] = nextFirst[i];
            resultSecond[i] = nextSecond[i];
        }
        data = nextData;
        kind = resultKind;
        first = resultFirst;
        second = resultSecond;
        return true;
    }

    public int size() { return kind.length; }
    public int type(int index) { return index < 0 || index >= kind.length ? -1 : kind[index]; }
    /** Raw integer, float bits, register, bool or constant index; double high word. */
    public int first(int index) { return index < 0 || index >= kind.length ? 0 : first[index]; }
    /** Double low word, or byte length for a string. */
    public int second(int index) { return index < 0 || index >= kind.length ? 0 : second[index]; }
    public int stringByte(int index, int position) {
        if (index < 0 || index >= kind.length || kind[index] != 0 ||
                position < 0 || position >= second[index]) return -1;
        return data[first[index] + position] & 255;
    }
}
