package com.macromedia.flash;

/**
 * Bounded, partial AVM1 action state. Implements ConstantPool, Push, Pop,
 * PushDuplicate, StackSwap, four explicitly shared global registers and a
 * primitive-only SWF 5 And/Or/Not, printable ASCII string actions, integer-input
 * Increment/Decrement, represented Boolean/numeric arithmetic and comparisons, explicitly
 * declared flat numeric variable bindings, Boolean/numeric comparisons, and a bounded primitive-input
 * bitwise subset as Java behavior. The separately transformed Flash action
 * loop selects this state automatically for supported movie versions.
 * Strings remain raw SWF bytes. The automatic player path additionally
 * represents the unshadowed _root MovieClip as an opaque sentinel. Locale-aware
 * decoding, general objects, function scopes and most actions are not
 * implemented. Unhandled/invalid actions return false without changing
 * the visible stack, constant pool or registers.
 */
public final class Flash5ActionStack {
    private final int version;
    // Internal sentinel for the root MovieClip; never an exposed Java object.
    // Object operations other than TypeOf and basic stack shuffling refuse.
    private static final int ROOT_MOVIECLIP = 10;
    private final boolean automaticRoot;
    private final int[] kinds, first, second;
    private final byte[][] strings;
    private final Flash5ConstantPool pool = new Flash5ConstantPool();
    private final Flash5PushPayload push = new Flash5PushPayload();
    private Flash5RegisterBank registers;
    private int size, stringBytes;
    // Explicitly declared, flat numeric bindings only. This is not AVM1's
    // scope chain, object-path resolver, global environment or variable creation.
    private final byte[][] variableNames = new byte[64][];
    private final int[] variableKinds = new int[64], variableFirst = new int[64], variableSecond = new int[64];
    private final boolean[] variablePrimitives = new boolean[64];
    private int variableCount;

    private static int lowerAscii(int c) { return c >= 65 && c <= 90 ? c + 32 : c; }
    private static boolean variableByte(int c, boolean firstByte) {
        c=lowerAscii(c);
        return (c >= 97 && c <= 122) || (!firstByte && ((c >= 48 && c <= 57) || c == 95));
    }
    private int variableIndex(byte[] name) {
        if (name == null || name.length < 1 || name.length > 128) return -1;
        for (int i=0;i<name.length;i++) if (!variableByte(name[i] & 255,i==0)) return -1;
        for (int i=0;i<variableCount;i++) {
            byte[] candidate=variableNames[i];
            if (candidate.length == name.length) {
                int j=0;
                while (j<name.length && (candidate[j] & 255)==lowerAscii(name[j] & 255)) j++;
                if (j==name.length) return i;
            }
        }
        return -1;
    }
    /** Declare one caller-owned flat binding; never resolves an AVM1 object path.
     * The caller must ensure the chosen name denotes an ordinary flat binding
     * in its external environment; no timeline, scope-chain or built-in lookup
     * is implied. SWF5 only, case-insensitive printable ASCII identifier.
     */
    public boolean defineNumericVariable(String name, int kind, int hi, int lo) {
        return defineVariable(name,kind,hi,lo,false);
    }
    /** Declare an explicitly host-owned flat binding that can also hold a
     * Boolean; unlike the legacy numeric-only binding it may change between
     * represented Boolean and Number values. No other AVM1 values are allowed. */
    public boolean definePrimitiveVariable(String name, int kind, int hi, int lo) {
        return defineVariable(name,kind,hi,lo,true);
    }
    private boolean defineVariable(String name, int kind, int hi, int lo, boolean primitive) {
        if (version != 5 || name == null || name.length() < 1 || name.length() > 128 || variableCount >= 64 ||
            (kind != 1 && kind != 6 && kind != 7 && !(primitive && kind == 5 && (hi == 0 || hi == 1))) ||
            (kind != 6 && lo != 0)) return false;
        byte[] raw=new byte[name.length()];
        for (int i=0;i<raw.length;i++) {
            int c=name.charAt(i);
            if (!variableByte(c,i==0)) return false;
            raw[i]=(byte)lowerAscii(c);
        }
        if (variableIndex(raw) >= 0) return false;
        variableNames[variableCount]=raw;
        variablePrimitives[variableCount]=primitive;
        variableKinds[variableCount]=kind;variableFirst[variableCount]=hi;variableSecond[variableCount]=lo;
        variableCount++;
        return true;
    }


    /** The caller chooses a finite per-context operand capacity, 1..4096. */
    public Flash5ActionStack(int swfVersion, int maxStack) {
        this(swfVersion,maxStack,false);
    }
    // Only the original player action path can create a root-bound context.
    Flash5ActionStack(int swfVersion, int maxStack, boolean hasRoot) {
        if (swfVersion < 4 || maxStack < 1 || maxStack > 4096)
            throw new IllegalArgumentException();
        version = swfVersion;
        automaticRoot = hasRoot;
        kinds = new int[maxStack];
        first = new int[maxStack];
        second = new int[maxStack];
        strings = new byte[maxStack][];
    }

    /** Share a caller-owned bank across contexts, or pass null to disable it. */
    public void setRegisterBank(Flash5RegisterBank bank) { registers = bank; }

    // Return -1 for unsupported string coercion (which varies by SWF version
    // and encoding). Raw IEEE bits avoid relying on host floating-point quirks.
    private int truth(int index) {
        int type = kinds[index], a = first[index], b = second[index];
        if (type == 2 || type == 3) return 0;
        if (type == 5 || type == 7) return a == 0 ? 0 : 1;
        if (type == 1) {
            int magnitude = a & 0x7fffffff;
            if (magnitude == 0 || magnitude > 0x7f800000) return 0;
            return 1;
        }
        if (type == 6) {
            int high = a & 0x7fffffff;
            if ((high == 0 && b == 0) || high > 0x7ff00000 ||
                (high == 0x7ff00000 && b != 0)) return 0;
            return 1;
        }
        return -1;
    }

    private boolean bitOperand(int index) {
        int k = kinds[index];
        return k == 2 || k == 3 || k == 5 || k == 7;
    }
    private int bitValue(int index) {
        int k = kinds[index];
        return k == 2 || k == 3 ? 0 : first[index];
    }

    // Normalize represented numeric ActionPush/Number values into exact raw
    // binary64 bits, using integer operations only. Binary32 subnormals are
    // converted exactly, without depending on the host floating-point runtime.
    private boolean numericOperand(int i) { return kinds[i] == 1 || kinds[i] == 6 || kinds[i] == 7; }
    private long numericBits(int i) {
        int type=kinds[i], a=first[i];
        if (type == 6) return ((long)a << 32) | ((long)second[i] & 0xffffffffL);
        if (type == 1) {
            long sign=((long)(a & 0x80000000)) << 32;
            int exp=(a >>> 23) & 255, fraction=a & 0x7fffff;
            if (exp == 255) return sign | 0x7ff0000000000000L | ((long)fraction << 29);
            if (exp == 0) {
                if (fraction == 0) return sign;
                int exponent=-126;
                while ((fraction & 0x800000) == 0) {fraction <<= 1; exponent--;}
                fraction &= 0x7fffff;
                return sign | ((long)(exponent+1023) << 52) | ((long)fraction << 29);
            }
            return sign | ((long)(exp-127+1023) << 52) | ((long)fraction << 29);
        }
        long n=a, sign=0;
        if (n < 0) {sign=0x8000000000000000L; n = -n;}
        if (n == 0) return 0;
        long top=n; int exponent=0;
        while ((top >>> 1) != 0) {top >>>= 1; exponent++;}
        return sign | ((long)(exponent+1023) << 52) | ((n << (52-exponent)) & 0x000fffffffffffffL);
    }
    private boolean numericNaN(long bits) {return (bits & 0x7fffffffffffffffL) > 0x7ff0000000000000L;}
    private int numericCompare(long a, long b) {
        long x=a & 0x7fffffffffffffffL, y=b & 0x7fffffffffffffffL;
        if (x == 0 && y == 0) return 0; // +0 equals -0
        boolean sa=a < 0, sb=b < 0;
        if (sa != sb) return sa ? -1 : 1;
        int order=x < y ? -1 : x > y ? 1 : 0;
        return sa ? -order : order;
    }

    // Only printable single-byte ASCII has locale-independent SWF5 bytes.
    // The empty string is valid. Reject other encodings without mutation.
    private boolean asciiString(int index) {
        if (kinds[index] != 0 || strings[index] == null) return false;
        byte[] value = strings[index];
        for (int i=0; i<value.length; i++) {
            int c = value[i] & 255;
            if (c < 32 || c > 126) return false;
        }
        return true;
    }

    // Replace one represented value with a short generated ASCII string.
    // Preflight the live byte budget before mutating the visible stack.
    private boolean replaceTopAscii(int at, String name) {
        int old=strings[at] == null ? 0 : strings[at].length;
        int amount=name.length();
        if (amount > 65536 - (stringBytes - old)) return false;
        byte[] result=new byte[amount];
        for (int i=0;i<amount;i++) result[i]=(byte)name.charAt(i);
        stringBytes=stringBytes-old+amount;
        strings[at]=result; kinds[at]=0; first[at]=0; second[at]=0;
        return true;
    }

    // Only the player-bound context can commit a root MovieClip stop. Validate
    // the exact zero-argument call before touching either stack or timeline.
    boolean rootStopCall(int length) {
        if (version!=5 || !automaticRoot || length!=0 || size<3) return false;
        int count=size-3, root=size-2, name=size-1;
        if (!numericOperand(count) || (numericBits(count)&0x7fffffffffffffffL)!=0 ||
            kinds[root]!=ROOT_MOVIECLIP || kinds[name]!=0 || strings[name]==null ||
            strings[name].length!=4) return false;
        byte[] s=strings[name];
        return lowerAscii(s[0]&255)=='s' && lowerAscii(s[1]&255)=='t' &&
               lowerAscii(s[2]&255)=='o' && lowerAscii(s[3]&255)=='p';
    }
    void commitRootStop() {
        int count=size-3, name=size-1;
        stringBytes-=strings[name].length;
        strings[name]=null; strings[size-2]=null; strings[count]=null;
        kinds[count]=3; first[count]=0; second[count]=0; // undefined
        size=count+1;
    }

    // Player-bound MovieClip calls: examine without mutation, then commit only
    // after the owner validates the original loader's complete FWS snapshot.
    boolean rootBytesCall(int length) {
        if (version!=5 || !automaticRoot || length!=0 || size<3) return false;
        int count=size-3, root=size-2, name=size-1;
        if (!numericOperand(count) || (numericBits(count)&0x7fffffffffffffffL)!=0 ||
            kinds[root]!=ROOT_MOVIECLIP || kinds[name]!=0 || strings[name]==null) return false;
        byte[] s=strings[name];
        String loaded="getbytesloaded", total="getbytestotal";
        String expected=s.length==loaded.length() ? loaded : s.length==total.length() ? total : null;
        if (expected==null) return false;
        for (int i=0;i<s.length;i++) if (lowerAscii(s[i]&255)!=expected.charAt(i)) return false;
        return true;
    }
    // The total is known from the FWS header before the full movie arrives;
    // loaded-frame progress requires a separate, stricter observation.
    boolean rootBytesTotalCall(int length) {
        return rootBytesCall(length) && strings[size-1].length==13;
    }
    void commitRootBytes(int bytes) {
        int count=size-3, name=size-1;
        stringBytes-=strings[name].length;
        strings[name]=null; strings[size-2]=null; strings[count]=null;
        kinds[count]=7; first[count]=bytes; second[count]=0;
        size=count+1;
    }

    /** Apply an action whose opcode/header were already read by the caller. */
    public boolean apply(int opcode, byte[] payload, int offset, int length) {
        if (payload == null || offset < 0 || length < 0 || length > 65535 ||
                offset > payload.length || length > payload.length - offset)
            return false;
        if (opcode == 0x87) { // StoreRegister: copy top, do not pop.
            if (version < 5 || length != 1 || size == 0 || registers == null) return false;
            int reg = payload[offset] & 255;
            int top = size - 1;
            return registers.store(reg, kinds[top], first[top], second[top], strings[top]);
        }
        if (opcode == 0x88) {
            return version >= 5 && pool.replace(payload, offset, length);
        }
        if (opcode == 0x96) {
            if (!push.replace(payload, offset, length, version)) return false;
            int count = push.size();
            if (count > kinds.length - size) return false;
            int addedBytes = 0;
            // Validate every operand before publishing even the first one.
            for (int i = 0; i < count; i++) {
                int type = push.type(i);
                int amount = 0;
                if (type == 0) amount = push.second(i);
                else if (type == 8 || type == 9) {
                    amount = pool.length(push.first(i));
                    if (amount < 0) return false; // unresolved index: fail closed
                } else if (type == 4) {
                    int reg = push.first(i);
                    if (registers == null || !registers.isAssigned(reg)) return false;
                    int registerLength = registers.stringLength(reg);
                    amount = registerLength < 0 ? 0 : registerLength;
                } else if (type == 5 && push.first(i) > 1) return false;
                if (amount > 65536 - stringBytes - addedBytes) return false;
                addedBytes += amount;
            }
            for (int i = 0; i < count; i++) {
                int type = push.type(i), index = size + i;
                if (type == 4) {
                    int reg = push.first(i);
                    kinds[index] = registers.type(reg);
                    first[index] = registers.first(reg);
                    second[index] = registers.second(reg);
                    int amount = registers.stringLength(reg);
                    if (amount >= 0) {
                        byte[] value = new byte[amount];
                        for (int j = 0; j < amount; j++) value[j] = (byte) registers.stringByte(reg, j);
                        strings[index] = value;
                    } else strings[index] = null;
                } else if (type == 0 || type == 8 || type == 9) {
                    int amount = type == 0 ? push.second(i) : pool.length(push.first(i));
                    byte[] data = new byte[amount];
                    for (int j = 0; j < amount; j++)
                        data[j] = (byte)(type == 0 ? push.stringByte(i, j) : pool.byteAt(push.first(i), j));
                    kinds[index] = 0;
                    strings[index] = data;
                    first[index] = 0;
                    second[index] = 0;
                } else {
                    kinds[index] = type;
                    first[index] = push.first(i);
                    second[index] = push.second(i);
                    strings[index] = null;
                }
            }
            stringBytes += addedBytes;
            size += count;
            return true;
        }
        // These short actions have no embedded payload.
        if (length != 0) return false;
        if (opcode == 0x1c || opcode == 0x1d) { // declared flat numeric Get/SetVariable
            int needed=opcode == 0x1c ? 1 : 2;
            if (version != 5 || size < needed) return false;
            int namePos=size-needed;
            if (kinds[namePos] != 0) return false;
            int index=variableIndex(strings[namePos]);
            // Only the unshadowed root is represented. Assignments to _root
            // refuse, so this subset never silently overwrites the MovieClip.
            // Real dynamic scope and host-side shadowing are not implemented.
            byte[] name=strings[namePos];
            if (needed == 1 && index < 0 && automaticRoot && name.length == 5 &&
                name[0] == '_' && lowerAscii(name[1] & 255) == 'r' &&
                lowerAscii(name[2] & 255) == 'o' && lowerAscii(name[3] & 255) == 'o' &&
                lowerAscii(name[4] & 255) == 't') {
                stringBytes-=name.length; strings[namePos]=null;
                kinds[namePos]=ROOT_MOVIECLIP;first[namePos]=0;second[namePos]=0;
                return true;
            }
            if (index < 0 || (needed == 2 && !numericOperand(size-1) &&
                !(variablePrimitives[index] && kinds[size-1] == 5 &&
                  (first[size-1] == 0 || first[size-1] == 1)))) return false;
            // All validation precedes both the binding and stack mutation.
            if (needed == 2) {
                variableKinds[index]=kinds[size-1];variableFirst[index]=first[size-1];variableSecond[index]=second[size-1];
                stringBytes-=strings[namePos].length;
                strings[namePos]=null; strings[size-1]=null; size-=2;
            } else {
                stringBytes-=strings[namePos].length;strings[namePos]=null;
                kinds[namePos]=variableKinds[index];first[namePos]=variableFirst[index];second[namePos]=variableSecond[index];
            }
            return true;
        }
        if (opcode == 0x44) { // TypeOf on represented primitive values
            if (version != 5 || size == 0) return false;
            int at=size-1, kind=kinds[at];
            String name=kind == 0 ? "string" : kind == 2 ? "null" :
                kind == 3 ? "undefined" : kind == 5 ? "boolean" :
                kind == ROOT_MOVIECLIP ? "movieclip" :
                (kind == 1 || kind == 6 || kind == 7) ? "number" : null;
            return name != null && replaceTopAscii(at,name);
        }
        if (opcode == 0x4a) { // ToNumber: SWF5 represented finite primitives
            if (version != 5 || size == 0) return false;
            int at=size-1, kind=kinds[at];
            if (!(numericOperand(at) || kind == 5 || kind == 2 || kind == 3)) return false;
            // SWF5 null and undefined both become positive zero; Boolean is
            // canonical 0/1. Strings/objects and non-finite numbers refuse.
            long bits=(kind == 2 || kind == 3) ? 0 : numericBits(at);
            if ((bits & 0x7fffffffffffffffL) >= 0x7ff0000000000000L) return false;
            kinds[at]=6; first[at]=(int)(bits >>> 32); second[at]=(int)bits;
            strings[at]=null;
            return true;
        }
        if (opcode == 0x4b) { // ToString: SWF5 Boolean/null/undefined/string
            if (version != 5 || size == 0) return false;
            int at=size-1, kind=kinds[at];
            // Existing strings are an identity operation, without decoding.
            if (kind == 0) return true;
            String name=kind == 2 ? "null" : kind == 3 ? "" :
                kind == 5 ? (first[at] == 0 ? "false" : "true") : null;
            return name != null && replaceTopAscii(at,name);
        }
        if (opcode == 0x10 || opcode == 0x11 || opcode == 0x12) {
            // Flash 5 boolean result; SWF 4 and string coercion are not modeled.
            int count = opcode == 0x12 ? 1 : 2;
            if (version < 5 || size < count) return false;
            int a = truth(size - 1), b = count == 2 ? truth(size - 2) : 0;
            if (a < 0 || b < 0) return false;
            int result = opcode == 0x12 ? (a == 0 ? 1 : 0) :
                opcode == 0x10 ? (a != 0 && b != 0 ? 1 : 0) :
                (a != 0 || b != 0 ? 1 : 0);
            int index = size - count;
            kinds[index] = 5;
            first[index] = result;
            second[index] = 0;
            strings[index] = null;
            if (count == 2) strings[size - 1] = null;
            size = index + 1;
            return true;
        }
        if (opcode == 0x32 || opcode == 0x33 || opcode == 0x36 || opcode == 0x37) {
            // SWF5 byte-oriented ord/chr, constrained to portable printable
            // ASCII (and the well-defined empty/zero round trip). Reject other
            // operand kinds and locale-dependent byte values before mutation.
            if (version < 5 || size == 0) return false;
            int at = size - 1;
            if (opcode == 0x32 || opcode == 0x36) {
                if (!asciiString(at)) return false;
                byte[] old = strings[at];
                int result = old.length == 0 ? 0 : old[0] & 255;
                stringBytes -= old.length;
                strings[at] = null;
                kinds[at] = 7; first[at] = result; second[at] = 0;
            } else {
                int code = first[at];
                if (kinds[at] != 7 || (code != 0 && (code < 32 || code > 126))) return false;
                int amount = code == 0 ? 0 : 1;
                if (amount > 65536 - stringBytes) return false;
                byte[] value = new byte[amount];
                if (amount != 0) value[0] = (byte) code;
                strings[at] = value; stringBytes += amount;
                kinds[at] = 0; first[at] = 0; second[at] = 0;
            }
            return true;
        }
        if (opcode == 0x15 || opcode == 0x35) { // StringExtract / MBStringExtract: ASCII string, 1-based int index, nonnegative int count
            if (version < 5 || size < 3) return false;
            int base=size-3, index=first[base+1], count=first[base+2];
            if (!asciiString(base) || kinds[base+1] != 7 || kinds[base+2] != 7 ||
                index < 1 || count < 0) return false;
            byte[] old=strings[base];
            int start=index-1;
            if (start > old.length) start=old.length;
            int available=old.length-start;
            int amount=count < available ? count : available;
            byte[] next=new byte[amount];
            for (int i=0; i<amount; i++) next[i]=old[start+i];
            stringBytes-=old.length-amount;
            strings[base]=next;
            first[base]=0; second[base]=0;
            strings[base+1]=null; strings[base+2]=null;
            size-=2;
            return true;
        }
        if (opcode == 0x13 || opcode == 0x14 || opcode == 0x21 || opcode == 0x29 || opcode == 0x31) {
            // StringEquals, StringLength, StringAdd, StringLess: printable ASCII strings
            // only. General ToString and SWF encoding are intentionally absent.
            int count = opcode == 0x14 || opcode == 0x31 ? 1 : 2;
            if (version < 5 || size < count) return false;
            int left = size-count, right = size-1;
            if (!asciiString(left) || (count == 2 && !asciiString(right))) return false;
            byte[] a=strings[left], b=count == 2 ? strings[right] : null;
            if (opcode == 0x21) {
                // Both inputs already count toward the total byte budget;
                // concatenation replaces them with precisely their sum.
                if (a.length > 65536 - b.length) return false;
                byte[] joined=new byte[a.length + b.length];
                for (int i=0; i<a.length; i++) joined[i]=a[i];
                for (int i=0; i<b.length; i++) joined[a.length+i]=b[i];
                strings[left]=joined;
                strings[right]=null;
                first[left]=0; second[left]=0;
                size--;
            } else if (opcode == 0x13 || opcode == 0x29) {
                int comparison=0, n=a.length < b.length ? a.length : b.length;
                for (int i=0; i<n && comparison == 0; i++)
                    comparison=(a[i] & 255) - (b[i] & 255);
                if (comparison == 0) comparison=a.length-b.length;
                boolean result=opcode == 0x13 ? comparison == 0 : comparison < 0;
                stringBytes -= a.length + b.length;
                strings[left]=null; strings[right]=null;
                kinds[left]=5; first[left]=result ? 1 : 0; second[left]=0;
                size--;
            } else {
                stringBytes -= a.length;
                strings[left]=null;
                kinds[left]=7; first[left]=a.length; second[left]=0;
            }
            return true;
        }
        if (opcode == 0x0a || opcode == 0x0b || opcode == 0x0c || opcode == 0x0d || opcode == 0x47) {
            // SWF5 arithmetic on represented int/float/double/Boolean operands.
            // Boolean is converted to zero/one; no string/object coercion,
            // NaN, infinity, or zero divisor; check
            // both operands and the computed result before changing the stack.
            if (version < 5 || size < 2 ||
                !(numericOperand(size-2) || kinds[size-2] == 5) ||
                !(numericOperand(size-1) || kinds[size-1] == 5)) return false;
            long ab=numericBits(size-2), bb=numericBits(size-1);
            if ((ab & 0x7fffffffffffffffL) >= 0x7ff0000000000000L ||
                (bb & 0x7fffffffffffffffL) >= 0x7ff0000000000000L ||
                (opcode == 0x0d && (bb & 0x7fffffffffffffffL) == 0)) return false;
            double a=Double.longBitsToDouble(ab), b=Double.longBitsToDouble(bb);
            double out=opcode == 0x0a || opcode == 0x47 ? a+b : opcode == 0x0b ? a-b : opcode == 0x0c ? a*b : a/b;
            long bits=Double.doubleToRawLongBits(out);
            if ((bits & 0x7fffffffffffffffL) >= 0x7ff0000000000000L) return false;
            size--;
            kinds[size-1]=6; first[size-1]=(int)(bits >>> 32); second[size-1]=(int)bits;
            strings[size-1]=null; strings[size]=null;
            return true;
        }
        if (opcode == 0x48 || opcode == 0x49) { // Less2 / Equals2, represented numbers and Booleans only
            if (version < 5 || size < 2 ||
                !(numericOperand(size-2) || kinds[size-2] == 5) ||
                !(numericOperand(size-1) || kinds[size-1] == 5)) return false;
            // AVM1 abstract comparison coerces a represented Boolean to its
            // numeric zero/one; null, undefined, strings and objects remain
            // outside this narrowly admitted domain.
            long left=numericBits(size-2), right=numericBits(size-1);
            // NaN's AVM1 relational result is version-dependent; refuse all
            // NaNs rather than conflate undefined with a Boolean result.
            if (numericNaN(left) || numericNaN(right)) return false;
            int comparison=numericCompare(left,right);
            boolean result=opcode == 0x48 ? comparison < 0 : comparison == 0;
            size--;
            kinds[size-1]=5; first[size-1]=result ? 1 : 0; second[size-1]=0;
            strings[size-1]=null; strings[size]=null;
            return true;
        }
        if (opcode == 0x3f) { // Modulo: explicit int Push operands, nonzero divisor
            if (version < 5 || size < 2 || kinds[size-2] != 7 ||
                kinds[size-1] != 7 || first[size-1] == 0) return false;
            int left=first[size-2], right=first[size-1], result=left % right;
            // AVM1 Number preserves a negative zero when a negative dividend
            // is exactly divisible. All nonzero int32 remainders are exactly
            // representable as doubles. Build raw bits using integer only.
            boolean negative=result < 0 || (result == 0 && left < 0);
            int magnitude=negative ? -result : result;
            int high=negative ? 0x80000000 : 0, low=0;
            if (magnitude != 0) {
                int top=magnitude, exponent=0;
                while ((top >>> 1) != 0) { top >>>= 1; exponent++; }
                int fraction=(magnitude << (31-exponent)) & 0x7fffffff;
                high |= ((exponent+1023) << 20) | (fraction >>> 11);
                low = fraction << 21;
            }
            size--;
            kinds[size-1]=6; first[size-1]=high; second[size-1]=low;
            strings[size-1]=null; strings[size]=null;
            return true;
        }
        if (opcode == 0x50 || opcode == 0x51) { // Increment / Decrement
            // Only explicit ActionPush int inputs. General ToNumber on other
            // representations is not implemented. The result is a Number,
            // represented exactly as an IEEE double even beyond int32.
            if (version < 5 || size == 0 || kinds[size-1] != 7) return false;
            int input=first[size-1], result, magnitude;
            boolean negative;
            if (opcode == 0x50 && input == 2147483647) {
                magnitude=0x80000000; negative=false;
            } else if (opcode == 0x51 && input == -2147483648) {
                magnitude=0x80000001; negative=true;
            } else {
                result = opcode == 0x50 ? input + 1 : input - 1;
                negative = result < 0;
                magnitude = negative ? -result : result; // unsigned magnitude bits
            }
            int high=negative ? 0x80000000 : 0, low=0;
            if (magnitude != 0) {
                int top=magnitude, exponent=0;
                while ((top >>> 1) != 0) { top >>>= 1; exponent++; }
                int fraction=(magnitude << (31-exponent)) & 0x7fffffff;
                high |= ((exponent+1023) << 20) | (fraction >>> 11);
                low = fraction << 21;
            }
            kinds[size-1]=6;
            first[size-1]=high;
            second[size-1]=low;
            strings[size-1]=null;
            return true;
        }
        if (opcode >= 0x60 && opcode <= 0x65) {
            // Narrow SWF 5 subset: integer, boolean, null, undefined.
            // Strings and floating-point coercions are still unsupported.
            if (version < 5 || size < 2 || !bitOperand(size-2) || !bitOperand(size-1)) return false;
            int left = bitValue(size-2), right = bitValue(size-1);
            int result = opcode == 0x60 ? left & right : opcode == 0x61 ? left | right :
                opcode == 0x62 ? left ^ right : opcode == 0x63 ? left << (right & 31) :
                opcode == 0x64 ? left >> (right & 31) : left >>> (right & 31);
            size--;
            if (opcode == 0x65) {
                // AVM1 results are Numbers. Preserve all unsigned 32-bit
                // values exactly as a double, not as a signed int or float.
                // Build IEEE-754 bits with integer operations only.
                int high=0, low=0;
                if (result != 0) {
                    int top=result, exponent=0;
                    while ((top >>> 1) != 0) { top >>>= 1; exponent++; }
                    int fraction=(result << (31-exponent)) & 0x7fffffff;
                    high=((exponent+1023) << 20) | (fraction >>> 11);
                    low=fraction << 21;
                }
                kinds[size-1] = 6;
                first[size-1] = high;
                second[size-1] = low;
            } else {
                kinds[size-1] = 7;
                first[size-1] = result;
                second[size-1] = 0;
            }
            strings[size] = null;
            return true;
        }
        if (opcode == 0x17) { // Pop
            if (size == 0) return false;
            size--;
            if (strings[size] != null) stringBytes -= strings[size].length;
            strings[size] = null;
            return true;
        }
        if (opcode == 0x4c) { // PushDuplicate
            if (size == 0 || size == kinds.length) return false;
            int source = size - 1;
            int amount = strings[source] == null ? 0 : strings[source].length;
            if (amount > 65536 - stringBytes) return false;
            kinds[size] = kinds[source];
            first[size] = first[source];
            second[size] = second[source];
            strings[size] = strings[source]; // immutable byte snapshot
            stringBytes += amount;
            size++;
            return true;
        }
        if (opcode == 0x4d) { // StackSwap
            if (size < 2) return false;
            int a = size - 1, b = size - 2;
            int t = kinds[a]; kinds[a] = kinds[b]; kinds[b] = t;
            t = first[a]; first[a] = first[b]; first[b] = t;
            t = second[a]; second[a] = second[b]; second[b] = t;
            byte[] s = strings[a]; strings[a] = strings[b]; strings[b] = s;
            return true;
        }
        return false;
    }

    /**
     * Validate a forward Jump or If against an entire bounded action list.
     * The parser's position and operand stack are changed only after record
     * framing and the destination have been checked. Backward edges refuse;
     * this is not a general AVM1 control-flow verifier or loop scheduler.
     * Returns the next absolute byte position, or -1 on refusal.
     */
    int branch(int opcode, byte[] data, int start, int payload, int length) {
        if (version != 5 || (opcode != 0x99 && opcode != 0x9d) || data == null ||
            start < 0 || payload < 3 || start > payload-3 || length != 2 ||
            payload > data.length-2 || (data[payload-3] & 255) != opcode ||
            (data[payload-2] & 255) != 2 || data[payload-1] != 0) return -1;
        int next=payload+2;
        int delta=(short)((data[payload] & 255) | ((data[payload+1] & 255)<<8));
        if (delta < 0 || delta > data.length-next) return -1;
        int target=next+delta, cursor=start, count=0;
        boolean found=false, destination=false, ended=false;
        while (cursor < data.length && cursor-start <= 65535 && count++ < 1024) {
            int at=cursor;
            if (at==target) destination=true;
            int op=data[cursor++] & 255;
            if (op==0) { ended=true; break; }
            int n=0;
            if (op>=128) {
                if (cursor>data.length-2) return -1;
                n=(data[cursor] & 255) | ((data[cursor+1] & 255)<<8);
                cursor+=2;
                if (n>data.length-cursor || n>65535-(cursor-start)) return -1;
            }
            if (at==payload-3 && op==opcode && cursor==payload && n==length) found=true;
            cursor+=n;
        }
        if (!ended || !found || !destination) return -1;
        if (opcode==0x99) return target;
        if (size==0) return -1;
        int condition=truth(size-1);
        if (condition<0) return -1;
        size--; if (strings[size]!=null) stringBytes-=strings[size].length;
        strings[size]=null;
        return condition!=0 ? target : next;
    }

    public int size() { return size; }
    /** Stack index 0 is the bottom; -1 indicates an invalid index. */
    public int type(int index) { return index < 0 || index >= size ? -1 : kinds[index]; }
    public int first(int index) { return index < 0 || index >= size ? 0 : first[index]; }
    public int second(int index) { return index < 0 || index >= size ? 0 : second[index]; }
    public int stringLength(int index) {
        return index < 0 || index >= size || strings[index] == null ? -1 : strings[index].length;
    }
    public int stringByte(int index, int position) {
        int n = stringLength(index);
        return position < 0 || position >= n ? -1 : strings[index][position] & 255;
    }
}
