package com.macromedia.flash;

/**
 * Bounded ABC 16/46 reader for a conservative profile of real Flash movies.
 * This is part of the player, not the host JVM. It does not verify AVM2 types,
 * instantiate classes, resolve scopes or execute script initializers. Method
 * bytes remain opaque until the limited interpreter accepts them.
 */
public final class Avm2AbcFile {
    private final byte[] data;
    private final int[] ints, uints, offsets, lengths, stacks, locals, initScopes, maxScopes, scripts;
    private final int[] stringOffsets, stringLengths, namespaceKinds, namespaceNames;
    private final int[] nameKinds, nameNames, nameNamespaces;
    private final int[] classNames, superNames, classFlags, protectedNamespaces, instanceInitializers, classInitializers;
    private final int[] traits, traitStarts, traitCounts, methodBodyBlocks;
    private final int traitBlockCount;
    private Avm2AbcFile(Reader r, int[] ip, int[] up, int[] off, int[] len,
                        int[] st, int[] loc, int[] init, int[] max, int[] si,
                        int[] so, int[] sl, int[] nk, int[] ns, int[] mk, int[] mn, int[] mns,
                        int[] cn, int[] sn, int[] cf, int[] pn, int[] ii, int[] ci,
                        int[] ts, int[] tc, int[] mb, int blocks) {
        data=r.b; ints=ip; uints=up; offsets=off; lengths=len;
        stacks=st; locals=loc; initScopes=init; maxScopes=max; scripts=si;
        stringOffsets=so; stringLengths=sl; namespaceKinds=nk; namespaceNames=ns;
        nameKinds=mk; nameNames=mn; nameNamespaces=mns;
        classNames=cn; superNames=sn; classFlags=cf; protectedNamespaces=pn;
        instanceInitializers=ii; classInitializers=ci;
        traits=r.traitRecords; traitStarts=ts; traitCounts=tc; methodBodyBlocks=mb; traitBlockCount=blocks;
    }
    /** Trait block order: instance classes, class objects, scripts, then
     * method bodies in the original file's order (not method-index order). */
    public int traitBlockCount() { return traitBlockCount; }
    /** Find the original body trait block associated with a method index,
     * or -1 if the method has no body. No method verification is implied. */
    public int methodBodyTraitBlock(int method) { return methodBodyBlocks[method]; }
    /** Signatures and bodies are independent ABC tables. */
    public int bodyCount() { return traitBlockCount-2*classNames.length-scripts.length; }
    public boolean hasBody(int method) { return methodBodyBlocks[method]>=0; }
    private void requireBody(int method) {
        if (!hasBody(method)) throw new IllegalStateException("method has no body");
    }
    public int traitCount(int block) {
        if (block<0 || block>=traitBlockCount) throw new IndexOutOfBoundsException();
        return traitCounts[block];
    }
    /** Five fields: multiname index, kind, slot/dispatch id, type/method/class index,
     *  and integer-pool default index (zero when absent). This preserves records;
     *  it does not create objects, resolve names or initialize classes. */
    public int traitField(int block, int trait, int field) {
        if (block<0 || block>=traitBlockCount || trait<0 || trait>=traitCounts[block] ||
            field<0 || field>=5) throw new IndexOutOfBoundsException();
        return traits[5*(traitStarts[block]+trait)+field];
    }
    /** Table indices are preserved; private namespaces must not be equated by text. */
    public int classCount() { return classNames.length; }
    public int classNameIndex(int i) { return classNames[i]; }
    public int superNameIndex(int i) { return superNames[i]; }
    public int classFlags(int i) { return classFlags[i]; }
    public int protectedNamespaceIndex(int i) { return protectedNamespaces[i]; }
    public int instanceInitializer(int i) { return instanceInitializers[i]; }
    public int classInitializer(int i) { return classInitializers[i]; }
    public int nameCount() { return nameKinds.length; }
    public int namespaceCount() { return namespaceKinds.length; }
    public int stringCount() { return stringLengths.length; }
    public int nameKind(int i) { return nameKinds[i]; }
    public int nameStringIndex(int i) { return nameNames[i]; }
    /** For QName this is a namespace index; for Multiname, a namespace-set index. */
    public int nameNamespaceIndex(int i) { return nameNamespaces[i]; }
    public int namespaceKind(int i) { return namespaceKinds[i]; }
    public int namespaceStringIndex(int i) { return namespaceNames[i]; }
    /** ABC strings in the admitted profile are ASCII bytes, copied defensively. */
    public byte[] stringBytes(int i) {
        byte[] out=new byte[stringLengths[i]];
        System.arraycopy(data,stringOffsets[i],out,0,out.length);
        return out;
    }
    public int methodCount() { return offsets.length; }
    public int scriptCount() { return scripts.length; }
    public int scriptInitializer(int i) { return scripts[i]; }
    public int codeLength(int i) { requireBody(i); return lengths[i]; }
    public int maxStack(int i) { requireBody(i); return stacks[i]; }
    public int localCount(int i) { requireBody(i); return locals[i]; }
    public int initialScopeDepth(int i) { requireBody(i); return initScopes[i]; }
    public int maxScopeDepth(int i) { requireBody(i); return maxScopes[i]; }
    public byte[] code(int i) {
        requireBody(i);
        byte[] copy=new byte[lengths[i]];
        System.arraycopy(data,offsets[i],copy,0,copy.length);
        return copy;
    }
    private static int[] copyInts(int[] source) {
        int[] out=new int[source.length];
        System.arraycopy(source,0,out,0,source.length);
        return out;
    }
    public int[] intPool() { return copyInts(ints); }
    public int[] uintPool() { return copyInts(uints); }

    /**
     * Run an individual supported body with a synthetic opaque root. This is
     * not a real AS3 call frame or movie initialization. A refusal does not
     * modify the supplied interpreter's last result or the caller's locals.
     */
    public boolean runPrimitive(int method, Avm2RootScopeMethod vm, boolean root,
                                int[] frame) {
        if (method < 0 || method >= methodCount() || !hasBody(method) || vm == null || frame == null ||
            frame.length != locals[method] || frame.length == 0 || frame[0] != 0)
            return false;
        return vm.run(code(method),root,maxScopes[method]-initScopes[method],
                      frame,ints,uints,stacks[method]);
    }

    /** Read an ABC byte array; rejects profiles outside the checked subset. */
    public static Avm2AbcFile read(byte[] source) {
        if (source == null || source.length < 12 || source.length > 65536)
            throw new IllegalArgumentException("ABC size");
        byte[] snapshot=new byte[source.length];
        System.arraycopy(source,0,snapshot,0,source.length);
        Reader r=new Reader(snapshot);
        if (r.u8()!=16 || r.u8()!=0 || r.u8()!=46 || r.u8()!=0) r.bad();
        int ni=r.count(), nu; int[] ip=new int[Math.max(ni,1)];
        for (int i=1;i<ni;i++) ip[i]=r.var(32);
        nu=r.count(); int[] up=new int[Math.max(nu,1)];
        for (int i=1;i<nu;i++) up[i]=r.var(32);
        int nd=r.count(); r.skip(8*Math.max(0,nd-1));
        int ns=r.count(), text=0; int[] so=new int[Math.max(ns,1)], sl=new int[Math.max(ns,1)];
        for (int i=1;i<ns;i++) {
            int n=r.var(30); if (n>4096 || n>32768-text) r.bad();
            so[i]=r.pos; sl[i]=n; text+=n;
            for (int j=0;j<n;j++) if (r.u8()>127) r.bad();
        }
        int nn=r.count(); int[] nk=new int[Math.max(nn,1)], nstr=new int[Math.max(nn,1)];
        for (int i=1;i<nn;i++) {
            int kind=r.u8(); nk[i]=kind;
            if (kind==5) nstr[i]=r.ref(ns,true);
            else if (kind==8 || kind==22 || kind==23 || kind==24 || kind==26) nstr[i]=r.ref(ns,false);
            else r.bad();
        }
        int nset=r.count();
        for (int i=1;i<nset;i++) {
            int n=r.between(1,256); for (int j=0;j<n;j++) r.ref(nn,false);
        }
        int nm=r.count(); int[] mk=new int[Math.max(nm,1)], mn=new int[Math.max(nm,1)], mns=new int[Math.max(nm,1)];
        for (int i=1;i<nm;i++) {
            int kind=r.u8(); mk[i]=kind;
            if (kind==7) { mns[i]=r.ref(nn,false); mn[i]=r.ref(ns,false); }
            else if (kind==9) { mn[i]=r.ref(ns,false); mns[i]=r.ref(nset,false); }
            else if (kind==27) mns[i]=r.ref(nset,false);
            else r.bad();
        }
        int methods=r.between(1,256), params=0;
        for (int i=0;i<methods;i++) {
            int n=r.between(0,32); params+=n; if (params>2048) r.bad();
            r.ref(nm,true); for (int j=0;j<n;j++) r.ref(nm,true);
            r.ref(ns,true); if (r.u8()!=0) r.bad();
        }
        r.between(0,0); // metadata
        int nc=r.between(1,32);
        int[] cn=new int[nc], sn=new int[nc], cf=new int[nc], pn=new int[nc], ii=new int[nc], ci=new int[nc];
        int[] ts=new int[2*nc+32+methods], tc=new int[ts.length];
        for (int i=0;i<nc;i++) {
            cn[i]=r.ref(nm,false); sn[i]=r.ref(nm,true);
            int flags=r.u8(); if (flags!=8 && flags!=9) r.bad(); cf[i]=flags;
            pn[i]=r.ref(nn,false); r.between(0,0); ii[i]=r.ref(methods,true);
            r.traitBlock(ts,tc,i,nm,ni,methods,nc);
        }
        for (int i=0;i<nc;i++) { ci[i]=r.ref(methods,true); r.traitBlock(ts,tc,nc+i,nm,ni,methods,nc); }
        int sc=r.between(1,32); int[] scripts=new int[sc];
        for (int i=0;i<sc;i++) { scripts[i]=r.ref(methods,true); r.traitBlock(ts,tc,2*nc+i,nm,ni,methods,nc); }
        // ABC method signatures and bodies are separate tables. Some
        // signatures (for example, native methods) do not have a body.
        // This remains a structural reader, not a method verifier.
        int bodies=r.between(0,methods);
        int[] off=new int[methods], len=new int[methods], st=new int[methods], loc=new int[methods],
              init=new int[methods], max=new int[methods];
        int total=0; boolean[] seen=new boolean[methods]; int[] bodyBlocks=new int[methods];
        for (int i=0;i<methods;i++) bodyBlocks[i]=-1;
        for (int i=0;i<bodies;i++) {
            // The ABC body table references the signature table; it need not
            // be sorted by method index. Reject duplicates before recording.
            int method=r.ref(methods,true);
            if (seen[method]) r.bad();
            seen[method]=true;
            // max_stack is a u30 and may be zero (e.g. returnvoid).
            // The separate execution adapter may still refuse such a body.
            st[method]=r.between(0,32); loc[method]=r.between(1,32);
            init[method]=r.between(0,32); max[method]=r.between(init[method],32);
            len[method]=r.between(1,2048); total+=len[method]; if (total>16384) r.bad();
            off[method]=r.pos; r.skip(len[method]); r.between(0,0);
            bodyBlocks[method]=2*nc+sc+i;
            r.traitBlock(ts,tc,bodyBlocks[method],nm,ni,methods,nc);
        }
        if (r.pos!=r.b.length) r.bad();
        return new Avm2AbcFile(r,ip,up,off,len,st,loc,init,max,scripts,
            so,sl,nk,nstr,mk,mn,mns,cn,sn,cf,pn,ii,ci,ts,tc,bodyBlocks,2*nc+sc+bodies);
    }
    private static final class Reader {
        final byte[] b; int pos, traitCount;
        final int[] traitRecords=new int[5*256];
        void traitBlock(int[] starts,int[] counts,int block,int names,int ints,int methods,int classes) {
            starts[block]=traitCount;
            traits(names,ints,methods,classes);
            counts[block]=traitCount-starts[block];
        }
        Reader(byte[] bytes) { b=bytes; }
        void bad() { throw new IllegalArgumentException("unsupported or malformed ABC at " + pos); }
        int u8() { if (pos>=b.length) bad(); return b[pos++] & 255; }
        void skip(int n) { if (n<0 || n>b.length-pos) bad(); pos+=n; }
        int var(int bits) {
            long x=0;
            for (int i=0;i<5;i++) {
                int v=u8(); x|=(long)(v&127)<<(7*i);
                if ((v&128)==0) {
                    if ((i>0 && (v&127)==0) || x >= (1L<<bits)) bad();
                    return (int)x;
                }
            }
            bad(); return 0;
        }
        int between(int low,int high) { int n=var(30); if (n<low || n>high) bad(); return n; }
        int count() { return between(0,4096); }
        int ref(int count,boolean zero) {
            int n=var(30); if (n>=count || (!zero && n==0)) bad(); return n;
        }
        void traits(int multinames,int ints,int methods,int classes) {
            int n=between(0,128); if (n>256-traitCount) bad();
            for (int i=0;i<n;i++) {
                int p=5*traitCount++; traitRecords[p]=ref(multinames,false);
                int kind=u8(); if ((kind&240)!=0) bad(); traitRecords[p+1]=kind;
                if (kind==0 || kind==6) {
                    traitRecords[p+2]=between(0,128); traitRecords[p+3]=ref(multinames,true); int def=var(30);
                    if (def!=0) { if (def>=ints || u8()!=3) bad(); }
                    traitRecords[p+4]=def;
                } else if (kind==1) { traitRecords[p+2]=between(0,128); traitRecords[p+3]=ref(methods,true); }
                else if (kind==4) { traitRecords[p+2]=between(0,128); traitRecords[p+3]=ref(classes,true); }
                else bad();
            }
        }
    }
}
