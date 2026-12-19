package com.macromedia.flash;

/**
 * SWF 5 ActionConstantPool payload (action 0x88).
 *
 * This extension owns only a feature introduced in SWF 5. It does not replace
 * Flash 2's player, parser, display list, or action dispatch. Each constant is
 * retained as raw bytes: the caller is responsible for the movie's applicable
 * string encoding. Invalid payloads leave the previous pool unchanged.
 *
 * Reference: Adobe SWF File Format Specification, ActionConstantPool.
 */
public final class Flash5ConstantPool {
    private byte[] data = new byte[0];
    private int[] start = new int[0];
    private int[] end = new int[0];

    /** Replace the pool using exactly one action payload, excluding its header. */
    public boolean replace(byte[] payload, int offset, int length) {
        if (payload == null || offset < 0 || length < 2 || offset > payload.length ||
                length > payload.length - offset) return false;
        // Let the original Flash 2 SParser read the little-endian count and
        // null-terminated strings. Its field/method names are original JVM
        // identifiers; the Unicode escapes are not replacement algorithms.
        // A sentinel lets the original unbounded string method terminate on
        // malformed input; crossing the real payload length is rejected.
        if (length == Integer.MAX_VALUE) return false;
        byte[] copy = new byte[length + 1];
        for (int i = 0; i < length; i++) copy[i] = payload[offset + i];
        SParser parser = new SParser();
        parser.\u00c1 = copy;
        parser.\u00c2 = 0;
        int count = parser.\u00c1();
        if (count > length - 2) return false;
        int[] nextStart = new int[count];
        int[] nextEnd = new int[count];
        for (int i = 0; i < count; i++) {
            if (parser.\u00c2 >= length) return false;
            nextStart[i] = parser.\u00c2;
            parser.\u00c8();
            if (parser.\u00c2 > length) return false;
            nextEnd[i] = parser.\u00c2 - 1;
        }
        if (parser.\u00c2 != length) return false;
        data = copy;
        start = nextStart;
        end = nextEnd;
        return true;
    }

    public int size() { return start.length; }
    public int length(int index) {
        return index < 0 || index >= start.length ? -1 : end[index] - start[index];
    }
    /** Return an unsigned byte, or -1 if either index is invalid. */
    public int byteAt(int index, int position) {
        if (index < 0 || index >= start.length || position < 0 ||
                position >= end[index] - start[index]) return -1;
        return data[start[index] + position] & 255;
    }
}
