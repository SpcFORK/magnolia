package com.macromedia.flash;

/**
 * Very narrow adapter for a non-null opaque local0 root and the exact AVM2
 * getlocal_0; pushscope prefix. Both returnvalue and bounded returnvoid
 * bodies are supported; on void, callers must ignore the prior payload.
 * The locals-aware entry supports represented primitive locals other than
 * local0, but never reads or writes the opaque root or scope, or branches
 * backwards. It delegates to the existing bounded primitive engine. It does
 * not expose or inspect a real object or
 * implement scope lookup, an ABC verifier, object semantics or AS3 playback.
 */
public final class Avm2RootScopeMethod {
    private Avm2IntMethod integer = new Avm2IntMethod();
    private boolean returnedVoid;
    /** Start a fresh bounded execution context with no prior result. */
    public void reset() { integer = new Avm2IntMethod(); returnedVoid = false; }
    public int result() { return integer.result(); }
    public boolean resultIsUnsigned() { return !returnedVoid && integer.resultIsUnsigned(); }
    public boolean resultIsBoolean() { return !returnedVoid && integer.resultIsBoolean(); }
    public boolean resultIsNull() { return !returnedVoid && integer.resultIsNull(); }
    public boolean resultIsUndefined() { return !returnedVoid && integer.resultIsUndefined(); }
    public boolean resultIsVoid() { return returnedVoid; }
    /** 0=int, 1=uint, 2=Boolean, 3=null, 4=undefined, 5=void. */
    public int resultTag() {
        if (resultIsVoid()) return 5;
        if (resultIsUndefined()) return 4;
        if (resultIsNull()) return 3;
        if (resultIsBoolean()) return 2;
        return resultIsUnsigned() ? 1 : 0;
    }

    public boolean run(byte[] code, boolean nonNullRoot, int maxScope,
                       int[] intPool, int[] uintPool, int maxStack) {
        return runInternal(code,nonNullRoot,maxScope,new int[]{0},intPool,uintPool,maxStack,false,false);
    }
    /** Legacy no-locals entry retains its previous stricter nullish contract. */
    public boolean runAllowNullish(byte[] code, boolean nonNullRoot, int maxScope,
                                   int[] intPool, int[] uintPool, int maxStack) {
        return runInternal(code,nonNullRoot,maxScope,new int[]{0},intPool,uintPool,maxStack,true,false);
    }
    /**
     * Run an opaque-root method with primitive locals. Local zero is a zero
     * sentinel, not a modeled AS3 object. All input arrays remain unchanged;
     * the delegate copies them and failure preserves the previous result.
     */
    public boolean run(byte[] code, boolean nonNullRoot, int maxScope, int[] locals,
                       int[] intPool, int[] uintPool, int maxStack) {
        return runInternal(code,nonNullRoot,maxScope,locals,intPool,uintPool,maxStack,true,true);
    }
    private boolean runInternal(byte[] code, boolean nonNullRoot, int maxScope, int[] locals,
                                int[] intPool, int[] uintPool, int maxStack,
                                boolean allowNullish, boolean allowLocals) {
        if (!nonNullRoot || code == null || code.length < 3 || code.length > 4096 ||
            locals == null || locals.length < 1 || locals.length > 32 || locals[0] != 0 ||
            maxScope < 1 || maxScope > 32 || maxStack < 1 || maxStack > 32 ||
            (code[0] & 255) != 0xd0 || (code[1] & 255) != 0x30) return false;
        // Exact scoped no-op method body found in actual movies. Even though
        // this does not read a pool, keep the same bounded caller contract as
        // the delegated integer path. No scope/object is exposed or mutated.
        if (code.length == 3 && (code[2] & 255) == 0x47) {
            if (intPool == null || uintPool == null || intPool.length < 1 || intPool.length > 4096 ||
                uintPool.length < 1 || uintPool.length > 4096 || intPool[0] != 0 || uintPool[0] != 0) return false;
            returnedVoid=true;
            return true;
        }
        int pc=2;
        while (pc < code.length) {
            int op=code[pc] & 255;
            int next=Avm2IntMethod.end(code,pc);
            if (next < 0) return false;
            if (op == 0x08 || op == 0x62 || op == 0x63 || op == 0xc2 || op == 0xc3) {
                if (!allowLocals) return false;
                int index=0;
                for (int i=pc+1; i<next; i++) index |= (code[i] & 127) << (7*(i-pc-1));
                if (index <= 0 || index >= locals.length) return false;
            } else if (op >= 0xd0 && op <= 0xd7) {
                if (!allowLocals) return false;
                int index=(op-0xd0) & 3;
                if (index == 0 || index >= locals.length) return false;
            }
            if (op >= 0x0c && op <= 0x1a) {
                int offset=(code[pc+1] & 255) | ((code[pc+2] & 255) << 8) | (code[pc+3] << 16);
                // The delegate checks destinations. Forbid loops, so total
                // dynamic instructions including the two-op prefix cannot
                // exceed the 4096-byte/instruction bound.
                if (offset < 0) return false;
            } else if (op == 0x1b) {
                // Unlike ordinary branches, lookupswitch offsets are relative
                // to the opcode itself. Reject backward/self edges even if
                // they are unreachable or not selected by this run.
                int header=Avm2IntMethod.switchHeader(code,pc), table=header >>> 8, count=header & 255;
                if (Avm2IntMethod.signed24(code,pc+1) <= 0) return false;
                for (int i=0;i<=count;i++)
                    if (Avm2IntMethod.signed24(code,table+3*i) <= 0) return false;
            }
            pc=next;
        }
        byte[] suffix=new byte[code.length-2];
        for (int i=0;i<suffix.length;i++) suffix[i]=code[i+2];
        boolean ok=allowNullish ? integer.runAllowVoidAndNullish(suffix,locals,intPool,uintPool,maxStack) :
            integer.runAllowVoid(suffix,locals,intPool,uintPool,maxStack);
        if (!ok) return false;
        returnedVoid=integer.resultIsVoid();
        return true;
    }
}
