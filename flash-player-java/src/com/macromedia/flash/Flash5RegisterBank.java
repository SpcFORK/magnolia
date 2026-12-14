package com.macromedia.flash;

/**
 * Four explicitly shared AVM1 global registers for Flash 5 action contexts.
 * The owner decides the lifetime/reset boundary. Function2/local registers,
 * object values, and uninitialized-register player behavior are not modeled.
 * Unset and out-of-range register reads are refused instead of fabricated.
 */
public final class Flash5RegisterBank {
    private final boolean[] assigned = new boolean[4];
    private final int[] kind = new int[4], first = new int[4], second = new int[4];
    private final byte[][] strings = new byte[4][];
    private int stringBytes;

    public void clear() {
        for (int i = 0; i < 4; i++) {
            assigned[i] = false;
            strings[i] = null;
        }
        stringBytes = 0;
    }

    public boolean isAssigned(int index) { return index >= 0 && index < 4 && assigned[index]; }
    int type(int index) { return isAssigned(index) ? kind[index] : -1; }
    int first(int index) { return first[index]; }
    int second(int index) { return second[index]; }
    int stringLength(int index) { return strings[index] == null ? -1 : strings[index].length; }
    int stringByte(int index, int position) { return strings[index][position] & 255; }

    // Never expose or retain mutable input arrays, even to other classes in
    // this package. Check the limit and copy before publishing the register.
    boolean store(int index, int type, int a, int b, byte[] bytes) {
        if (index < 0 || index >= 4 || ((type == 0) != (bytes != null)) ||
                !(type == 0 || type == 1 || type == 2 || type == 3 ||
                  type == 5 || type == 6 || type == 7)) return false;
        int oldLength = strings[index] == null ? 0 : strings[index].length;
        int newLength = bytes == null ? 0 : bytes.length;
        if (newLength > 65536 - stringBytes + oldLength) return false;
        byte[] copy = bytes == null ? null : new byte[newLength];
        for (int i = 0; i < newLength; i++) copy[i] = bytes[i];
        assigned[index] = true;
        kind[index] = type;
        first[index] = a;
        second[index] = b;
        strings[index] = copy;
        stringBytes = stringBytes - oldLength + newLength;
        return true;
    }
}
