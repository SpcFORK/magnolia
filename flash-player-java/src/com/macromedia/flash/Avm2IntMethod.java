package com.macromedia.flash;

/**
 * Experimental AVM2 integer-only bounded-control-flow method-body subset.
 * This is player-side Java bytecode, NOT JVM support and NOT an ABC verifier,
 * AS3 frontend, Flash platform, or integration with the Flash 2 action loop.
 * Supports represented booleans and comparisons as well as integer operations.
 * Caller supplies initialized signed integer locals and an integer pool with
 * index 0 reserved. Unsigned-shift results carry a uint-representation flag
 * through this subset; the flag is not a complete AVM2 runtime type model.
 * No scopes, objects, general coercions, calls or exceptions.
 */
public final class Avm2IntMethod {
    private int value;
    private boolean unsigned, bool, nullValue, undefinedValue, returnedVoid;
    /** The returned 32-bit payload; interpret as unsigned when flagged. */
    public int result() { return value; }
    public boolean resultIsUnsigned() { return !returnedVoid && unsigned; }
    public boolean resultIsBoolean() { return !returnedVoid && bool; }
    /** Null/undefined are distinct AS3 values, not integer zero. Ignore result()
     * when either flag is true. On failure all flags and payload are preserved. */
    public boolean resultIsNull() { return !returnedVoid && nullValue; }
    public boolean resultIsUndefined() { return !returnedVoid && undefinedValue; }
    /** Ignore result() after a successful returnvoid; payload stays unchanged. */
    public boolean resultIsVoid() { return returnedVoid; }

    // lookupswitch embeds a signed default offset, a canonical U30 case
    // count, then count+1 signed offsets. Return packed table start/count.
    // The 255 case-count cap limits a body to at most 256 indexed targets.
    static int switchHeader(byte[] code, int at) {
        int pc=at+4, n=0, shift=0, bytes=0, part;
        if (pc > code.length) return -1;
        do {
            if (pc >= code.length || bytes == 5) return -1;
            part=code[pc++] & 255;
            if (bytes == 4 && (part & 252) != 0) return -1;
            n |= (part & 127) << shift;
            shift += 7; bytes++;
        } while ((part & 128) != 0);
        if ((bytes > 1 && (part & 127) == 0) || n > 255) return -1;
        if (pc + 3*(n+1) > code.length) return -1;
        return (pc << 8) | n;
    }
    static int signed24(byte[] code, int at) {
        return (code[at] & 255) | ((code[at+1] & 255) << 8) | (code[at+2] << 16);
    }
    private static boolean validSwitchTarget(byte[] code, boolean[] boundary, int at, int offset) {
        int target=at+offset;
        return target >= 0 && target < code.length && boundary[target] &&
            (offset > 0 || (code[target] & 255) == 0x09);
    }

    // Conservative whole-body instruction framing. Branches must
    // target instruction starts, never payload bytes or the end of the body.
    // This is not a type/data-flow verifier and validates even dead code.
    static int end(byte[] code, int at) {
        int op=code[at] & 255, pc=at+1;
        if (op >= 0x0c && op <= 0x1a) return pc+3 <= code.length ? pc+3 : -1;
        if (op == 0x1b) {
            int header=switchHeader(code,at);
            return header < 0 ? -1 : (header >>> 8) + 3*((header & 255)+1);
        }
        if (op == 0x24) return pc < code.length ? pc+1 : -1;
        if (op == 0x08 || op == 0x25 || op == 0x2d || op == 0x2e || op == 0x62 || op == 0x63 || op == 0xc2 || op == 0xc3) {
            int bytes=0, part;
            do {
                if (pc >= code.length || bytes == 5) return -1;
                part=code[pc++] & 255;
                if (bytes == 4 && (part & 252) != 0) return -1;
                bytes++;
            } while ((part & 128) != 0);
            return bytes > 1 && (part & 127) == 0 ? -1 : pc;
        }
        if (op == 0x02 || op == 0x09 || op == 0x20 || op == 0x21 || op == 0x26 || op == 0x27 || op == 0x29 || op == 0x2a || op == 0x2b || op == 0x47 || op == 0x48 ||
            op == 0x50 || op == 0x51 || op == 0x52 || op == 0x73 || op == 0x74 || op == 0x76 || op == 0x81 ||
            op == 0x82 || op == 0x83 || op == 0x88 || op == 0x96 || op == 0x97 || (op >= 0xab && op <= 0xb0) ||
            (op >= 0xa5 && op <= 0xaa) || (op >= 0xc0 && op <= 0xc7) ||
            (op >= 0xd0 && op <= 0xd7)) return pc;
        return -1;
    }
    private static boolean framed(byte[] code, boolean allowReturnVoid, boolean allowNullish) {
        boolean[] boundary=new boolean[code.length];
        int pc=0;
        while (pc < code.length) {
            boundary[pc]=true;
            int opcode=code[pc] & 255;
            if (!allowReturnVoid && opcode == 0x47) return false;
            if (!allowNullish && (opcode == 0x20 || opcode == 0x21)) return false;
            int next=end(code,pc);
            if (next < 0) return false;
            pc=next;
        }
        pc=0;
        while (pc < code.length) {
            int op=code[pc] & 255, next=end(code,pc);
            if (op >= 0x0c && op <= 0x1a) {
                int offset=(code[pc+1] & 255) | ((code[pc+2] & 255) << 8) | (code[pc+3] << 16);
                // int overflow impossible: s24 + at most 4096.
                int target=next+offset;
                if (target < 0 || target >= code.length || !boundary[target] ||
                    (offset < 0 && (code[target] & 255) != 0x09)) return false;
            } else if (op == 0x1b) {
                int header=switchHeader(code,pc), table=header >>> 8, count=header & 255;
                if (!validSwitchTarget(code,boundary,pc,signed24(code,pc+1))) return false;
                for (int i=0;i<=count;i++)
                    if (!validSwitchTarget(code,boundary,pc,signed24(code,table+3*i))) return false;
            }
            pc=next;
        }
        return true;
    }
    /**
     * Run one complete bounded code body. A successful returnvalue publishes
     * one represented primitive; failures leave the previous result intact. Inputs
     * are never mutated. Unknown opcodes and unsupported constructs refuse.
     */
    public boolean run(byte[] code, int[] inputLocals, int[] intPool, int maxStack) {
        return run(code, inputLocals, intPool, new int[]{0}, maxStack);
    }

    /** uintPool contains raw uint32 bits; index 0 is reserved. */
    public boolean run(byte[] code, int[] inputLocals, int[] intPool, int[] uintPool, int maxStack) {
        return runTagged(code, inputLocals, null, intPool, uintPool, maxStack);
    }

    /** Host-supplied primitive local tags: 0=int, 1=uint, 3=Boolean.
     * The explicit runTaggedAllowNullish additionally admits 4=null, 5=undefined.
     * A null tag array selects legacy all-int locals. Booleans must be 0/1; null/undefined payloads must be zero.
     * No input array is mutated and failed runs leave the previous result intact.
     * This does not coerce parameters or implement ABC method verification. */
    public boolean runTagged(byte[] code, int[] inputLocals, int[] inputKinds,
                             int[] intPool, int[] uintPool, int maxStack) {
        return runInternal(code,inputLocals,inputKinds,intPool,uintPool,maxStack,false,false);
    }

    /** Explicit opt-in to a final empty-stack returnvoid. Legacy run and
     * runTagged continue to reject every returnvoid, even in dead code, so
     * their successful-run contract still publishes a value. On void success
     * resultIsVoid() is true and callers must ignore result(). */
    public boolean runAllowVoid(byte[] code, int[] inputLocals, int[] intPool,
                                int[] uintPool, int maxStack) {
        return runInternal(code,inputLocals,null,intPool,uintPool,maxStack,true,false);
    }
    public boolean runTaggedAllowVoid(byte[] code, int[] inputLocals, int[] inputKinds,
                                      int[] intPool, int[] uintPool, int maxStack) {
        return runInternal(code,inputLocals,inputKinds,intPool,uintPool,maxStack,true,false);
    }
    /** Explicit opt-in to distinct null/undefined result and local tags.
     * Legacy entry points refuse these atoms, including unreachable pushes. */
    public boolean runAllowNullish(byte[] code, int[] locals, int[] intPool,
                                   int[] uintPool, int maxStack) {
        return runInternal(code,locals,null,intPool,uintPool,maxStack,false,true);
    }
    public boolean runTaggedAllowNullish(byte[] code, int[] locals, int[] kinds,
                                         int[] intPool, int[] uintPool, int maxStack) {
        return runInternal(code,locals,kinds,intPool,uintPool,maxStack,false,true);
    }
    public boolean runAllowVoidAndNullish(byte[] code, int[] locals, int[] intPool,
                                          int[] uintPool, int maxStack) {
        return runInternal(code,locals,null,intPool,uintPool,maxStack,true,true);
    }
    private boolean runInternal(byte[] code, int[] inputLocals, int[] inputKinds,
                                int[] intPool, int[] uintPool, int maxStack,
                                boolean allowReturnVoid, boolean allowNullish) {
        if (code == null || inputLocals == null || intPool == null || uintPool == null ||
            uintPool.length < 1 || uintPool.length > 4096 || uintPool[0] != 0 ||
            code.length < 1 || code.length > 4096 || inputLocals.length < 1 ||
            inputLocals.length > 32 || intPool.length < 1 || intPool.length > 4096 ||
            intPool[0] != 0 || maxStack < 1 || maxStack > 32 || !framed(code,allowReturnVoid,allowNullish)) return false;
        if (inputKinds != null && inputKinds.length != inputLocals.length) return false;
        int[] locals = new int[inputLocals.length];
        int[] localKinds = new int[inputLocals.length]; // 0 int, 1 uint, 2 killed (unreadable), 3 Boolean, 4 null, 5 undefined
        for (int i=0; i<locals.length; i++) {
            int kind=inputKinds == null ? 0 : inputKinds[i];
            if ((kind != 0 && kind != 1 && kind != 3 && kind != 4 && kind != 5) ||
                (!allowNullish && (kind == 4 || kind == 5)) ||
                (kind == 3 && inputLocals[i] != 0 && inputLocals[i] != 1) ||
                ((kind == 4 || kind == 5) && inputLocals[i] != 0)) return false;
            locals[i] = inputLocals[i]; localKinds[i] = kind;
        }
        int[] stack = new int[maxStack];
        int[] stackKinds = new int[maxStack]; // 0 int, 1 uint, 3 Boolean, 4 null, 5 undefined
        int pc=0, sp=0, instructions=0;
        while (pc < code.length && instructions++ < 4096) {
            int op = code[pc++] & 255;
            if (op == 0x02 || op == 0x09) continue; // nop / label
            if (op >= 0x0c && op <= 0x1a) {
                int offset=(code[pc] & 255) | ((code[pc+1] & 255) << 8) | (code[pc+2] << 16);
                pc += 3;
                boolean take;
                if (op == 0x10) take=true;
                else if (op == 0x11 || op == 0x12) {
                    if (sp < 1) return false;
                    int a=stack[--sp];
                    take=op == 0x11 ? a != 0 : a == 0;
                } else {
                    if (sp < 2) return false;
                    int right=--sp, left=sp-1;
                    int ka=stackKinds[left], kb=stackKinds[right];
                    boolean nullishA=ka >= 4, nullishB=kb >= 4;
                    // Relational null/undefined involve Number/NaN semantics;
                    // do not substitute integer zero for them.
                    if ((nullishA || nullishB) && op != 0x13 && op != 0x14 &&
                        op != 0x19 && op != 0x1a) return false;
                    long a=ka == 1 ? (stack[left] & 0xffffffffL) : stack[left];
                    long b=kb == 1 ? (stack[right] & 0xffffffffL) : stack[right];
                    sp--;
                    boolean equal=(nullishA || nullishB) ? nullishA && nullishB : a == b;
                    boolean strict=(nullishA || nullishB) ? ka == kb :
                        a == b && ((ka == 3) == (kb == 3));
                    // Negated relational branches are the inverse only for
                    // represented, ordered int/uint/Boolean inputs; NaN and
                    // arbitrary objects are deliberately not represented.
                    take=op == 0x0c ? !(a < b) : op == 0x0d ? !(a <= b) :
                        op == 0x0e ? !(a > b) : op == 0x0f ? !(a >= b) :
                        op == 0x13 ? equal : op == 0x14 ? !equal :
                        op == 0x15 ? a < b : op == 0x16 ? a <= b :
                        op == 0x17 ? a > b : op == 0x18 ? a >= b :
                        op == 0x19 ? strict : !strict;
                }
                if (take) pc += offset;
            } else if (op == 0x1b) { // lookupswitch, offsets relative to opcode
                // Ruffle's verifier requires an int-typed index; uint and
                // Boolean are not admitted without an explicit convert_i.
                if (sp < 1 || stackKinds[sp-1] != 0) return false;
                int at=pc-1, header=switchHeader(code,at), table=header >>> 8;
                int count=header & 255, index=stack[--sp];
                int offset=(index < 0 || index > count) ? signed24(code,at+1) : signed24(code,table+3*index);
                pc=at+offset;
            } else if (op == 0x20 || op == 0x21) { // pushnull / pushundefined
                if (sp == maxStack) return false;
                stack[sp]=0; stackKinds[sp++]=op == 0x20 ? 4 : 5;
            } else if (op == 0x26 || op == 0x27) { // pushtrue / pushfalse
                if (sp == maxStack) return false;
                stackKinds[sp]=3; stack[sp++]=op == 0x26 ? 1 : 0;
            } else if (op == 0x24) { // pushbyte, signed 8-bit
                if (pc >= code.length || sp == maxStack) return false;
                stackKinds[sp] = 0;
                stack[sp++] = code[pc++];
            } else if (op == 0x08 || op == 0x25 || op == 0x2d || op == 0x2e || op == 0x62 || op == 0x63 || op == 0xc2 || op == 0xc3) {
                // Checked, canonical U30, at most five bytes. Reject values
                // above the architectural limit before performing any action.
                int n=0, shift=0, bytes=0, part;
                do {
                    if (pc >= code.length || bytes == 5) return false;
                    part = code[pc++] & 255;
                    if (bytes == 4 && (part & 252) != 0) return false;
                    n |= (part & 127) << shift;
                    shift += 7; bytes++;
                } while ((part & 128) != 0);
                if (bytes > 1 && (part & 127) == 0) return false;
                if (op == 0x08) { // kill local; reading undefined is outside this subset
                    if (n >= locals.length) return false;
                    locals[n] = 0;
                    localKinds[n] = 2;
                } else if (op == 0x25) {
                    if (sp == maxStack) return false;
                    stackKinds[sp] = 0;
                    stack[sp++] = (short)n;
                } else if (op == 0x2d) {
                    if (n == 0 || n >= intPool.length || sp == maxStack) return false;
                    stackKinds[sp] = 0;
                    stack[sp++] = intPool[n];
                } else if (op == 0x2e) { // pushuint: retain uint numeric interpretation
                    if (n == 0 || n >= uintPool.length || sp == maxStack) return false;
                    stackKinds[sp] = 1;
                    stack[sp++] = uintPool[n];
                } else if (op == 0x62) {
                    if (n >= locals.length || sp == maxStack || localKinds[n] == 2) return false;
                    stackKinds[sp] = localKinds[n];
                    stack[sp++] = locals[n];
                } else if (op == 0x63) {
                    if (n >= locals.length || sp == 0) return false;
                    --sp;
                    locals[n] = stack[sp];
                    localKinds[n] = stackKinds[sp];
                } else { // inclocal_i / declocal_i, integer locals only
                    if (n >= locals.length || localKinds[n] == 2 || localKinds[n] >= 4) return false;
                    locals[n] = op == 0xc2 ? locals[n] + 1 : locals[n] - 1;
                    localKinds[n] = 0;
                }
            } else if (op >= 0xd0 && op <= 0xd3) {
                int n = op - 0xd0;
                if (n >= locals.length || sp == maxStack || localKinds[n] == 2) return false;
                stackKinds[sp] = localKinds[n];
                stack[sp++] = locals[n];
            } else if (op >= 0xd4 && op <= 0xd7) {
                int n = op - 0xd4;
                if (n >= locals.length || sp == 0) return false;
                --sp;
                locals[n] = stack[sp];
                localKinds[n] = stackKinds[sp];
            } else if (op == 0x29) { // pop
                if (sp == 0) return false;
                sp--;
            } else if (op == 0x2a) { // dup
                if (sp == 0 || sp == maxStack) return false;
                stack[sp] = stack[sp-1];
                stackKinds[sp] = stackKinds[sp-1]; sp++;
            } else if (op == 0x2b) { // swap
                if (sp < 2) return false;
                int tmp=stack[sp-1]; stack[sp-1]=stack[sp-2]; stack[sp-2]=tmp;
                tmp=stackKinds[sp-1]; stackKinds[sp-1]=stackKinds[sp-2]; stackKinds[sp-2]=tmp;
            } else if (op == 0x50 || op == 0x51 || op == 0x52) { // sxi1 / sxi8 / sxi16
                // Integer-only inputs; other AVM2 ToInt32 coercions are not modeled.
                if (sp == 0 || stackKinds[sp-1] >= 4) return false;
                int n = op == 0x50 ? 31 : op == 0x51 ? 24 : 16;
                stack[sp-1] = (stack[sp-1] << n) >> n;
                stackKinds[sp-1] = 0;
            } else if (op == 0x82) { // coerce_a: any atom, identity for represented int/uint
                if (sp == 0) return false;
            } else if (op == 0x73 || op == 0x74 || op == 0x83 || op == 0x88) { // convert_i/u and deprecated coerce_i/u on represented ints
                if (sp == 0) return false;
                // Conversion between the two integer types preserves all 32
                // payload bits; only their numeric interpretation changes.
                // Null and undefined both ToInt32/ToUint32 to zero.
                if (stackKinds[sp-1] >= 4) stack[sp-1]=0;
                stackKinds[sp-1] = op == 0x74 || op == 0x88 ? 1 : 0;
            } else if (op == 0x76 || op == 0x81) { // convert_b / deprecated coerce_b
                if (sp == 0) return false;
                // All represented numeric payloads have a nonzero truth value;
                // bool is already canonical. Objects, NaN and strings are not
                // represented, so their conversion is not claimed here.
                stack[sp-1] = stack[sp-1] == 0 ? 0 : 1;
                stackKinds[sp-1] = 3;
            } else if (op == 0x96) { // not: represented int, uint or boolean only
                if (sp == 0) return false;
                stack[sp-1]=stack[sp-1] == 0 ? 1 : 0; stackKinds[sp-1]=3;
            } else if (op >= 0xab && op <= 0xb0) { // comparisons on represented primitive values
                if (sp < 2) return false;
                int right=--sp, left=sp-1;
                int ka=stackKinds[left], kb=stackKinds[right];
                boolean na=ka >= 4, nb=kb >= 4;
                if ((na || nb) && op != 0xab && op != 0xac) return false;
                long a=ka == 1 ? (stack[left] & 0xffffffffL) : stack[left];
                long b=kb == 1 ? (stack[right] & 0xffffffffL) : stack[right];
                boolean equal=(na || nb) ? na && nb : a == b;
                boolean strict=(na || nb) ? ka == kb : equal && ((ka == 3) == (kb == 3));
                boolean result=op == 0xab ? equal : op == 0xac ? strict : op == 0xad ? a < b :
                    op == 0xae ? a <= b : op == 0xaf ? a > b : a >= b;
                stack[left]=result ? 1 : 0; stackKinds[left]=3;
            } else if (op == 0x97) { // bitnot; represented integers/booleans only
                if (sp == 0 || stackKinds[sp-1] >= 4) return false;
                stack[sp-1] = ~stack[sp-1];
                stackKinds[sp-1] = 0;
            } else if (op == 0xa5 || op == 0xa6 || op == 0xa7 || op == 0xa8 || op == 0xa9 || op == 0xaa) {
                // AVM2 coerces to int32/uint32, then masks shift counts to 5 bits.
                // Here the caller has already supplied int operands exclusively.
                if (sp < 2 || stackKinds[sp-1] >= 4 || stackKinds[sp-2] >= 4) return false;
                int b=stack[--sp], a=stack[sp-1];
                stack[sp-1] = op == 0xa5 ? a << (b & 31) : op == 0xa6 ? a >> (b & 31) :
                    op == 0xa7 ? a >>> (b & 31) : op == 0xa8 ? a & b : op == 0xa9 ? a | b : a ^ b;
                stackKinds[sp-1] = op == 0xa7 ? 1 : 0;
            } else if (op == 0xc0 || op == 0xc1 || op == 0xc4) {
                if (sp == 0 || stackKinds[sp-1] >= 4) return false;
                int a=stack[sp-1];
                stack[sp-1] = op == 0xc0 ? a+1 : op == 0xc1 ? a-1 : -a;
                stackKinds[sp-1] = 0;
            } else if (op == 0xc5 || op == 0xc6 || op == 0xc7) {
                if (sp < 2 || stackKinds[sp-1] >= 4 || stackKinds[sp-2] >= 4) return false;
                int b=stack[--sp], a=stack[sp-1];
                stack[sp-1] = op == 0xc5 ? a+b : op == 0xc6 ? a-b : a*b;
                stackKinds[sp-1] = 0;
            } else if (op == 0x47) { // returnvoid with empty stack
                if (sp != 0 || pc != code.length) return false;
                // Preserve the previous payload, but publish a distinct void
                // tag. Failures never change the prior payload or tag.
                returnedVoid = true;
                return true;
            } else if (op == 0x48) { // returnvalue
                if (sp != 1 || pc != code.length) return false;
                value = stack[0];
                unsigned = stackKinds[0] == 1;
                bool = stackKinds[0] == 3;
                nullValue = stackKinds[0] == 4;
                undefinedValue = stackKinds[0] == 5;
                returnedVoid = false;
                return true;
            } else return false;
        }
        return false;
    }
}
