package com.macromedia.flash;

/**
 * Bounded FWS/CWS envelope reader for ordered DoABC blocks. Does not render
 * frames, initialize AS3 or verify bytecode. CWS uses player-side Java zlib;
 * ZWS and unsupported ABC profiles are intentionally rejected.
 */
public final class Avm2SwfFile {
    private final int version, frames, rate;
    private final Avm2AbcFile[] blocks;
    private final byte[][] names;
    private final boolean[] lazy;
    private Avm2SwfFile(int v,int f,int r,Avm2AbcFile[] a,byte[][] n,boolean[] l) {
        version=v;frames=f;rate=r;blocks=a;names=n;lazy=l;
    }
    public int version() { return version; }
    public int frameCount() { return frames; }
    public int frameRateFixed8() { return rate; }
    public int abcCount() { return blocks.length; }
    /** Compatibility shorthand for the first DoABC, not a merged program. */
    public Avm2AbcFile abc() { return blocks[0]; }
    public Avm2AbcFile abc(int i) { return blocks[i]; }
    public boolean lazyInitialize(int i) { return lazy[i]; }
    /** DoABC name bytes, returned without guessing UTF-8 decoding. */
    public byte[] abcName(int i) {
        byte[] out=new byte[names[i].length];
        System.arraycopy(names[i],0,out,0,out.length);
        return out;
    }
    private static IllegalArgumentException bad() { return new IllegalArgumentException("unsupported or malformed AS3 SWF"); }
    private static int u16(byte[] b,int p) { return (b[p]&255)|((b[p+1]&255)<<8); }
    private static long u32(byte[] b,int p) { return (long)u16(b,p)|((long)u16(b,p+2)<<16); }
    public static Avm2SwfFile read(byte[] input) {
        if (input==null || input.length<9 || input.length>1000000 || input[1]!='W' || input[2]!='S') throw bad();
        int sig=input[0]&255, version=input[3]&255;
        if ((sig!='F' && sig!='C') || version<9) throw bad();
        long declared=u32(input,4); if (declared<13 || declared>1000000) throw bad();
        byte[] body;
        if (sig=='F') {
            if (input.length!=declared) throw bad();
            body=new byte[(int)declared-8];
            System.arraycopy(input,8,body,0,body.length);
        } else {
            body=FlashZlib.inflate(input,8,input.length-8,(int)declared-8);
        }
        int bits=(body[0]&255)>>>3;
        if (bits==0) throw bad();
        int pos=(5+4*bits+7)/8;
        if (pos>body.length-4) throw bad();
        int rate=u16(body,pos),frames=u16(body,pos+2); pos+=4;
        boolean as3=false, ended=false, attrs=false;
        byte[][] found=new byte[16][], names=new byte[16][];
        boolean[] lazy=new boolean[16];
        int tags=0, count=0, totalABC=0;
        while (pos<body.length) {
            if (++tags>10000 || pos>body.length-2) throw bad();
            int h=u16(body,pos);pos+=2; int kind=h>>>6; long len=h&63;
            if (len==63) { if (pos>body.length-4) throw bad();len=u32(body,pos);pos+=4; }
            if (len>body.length-pos) throw bad();
            int end=pos+(int)len;
            if (kind==69) {
                if (attrs || len!=4) throw bad();
                attrs=true; as3=(u32(body,pos)&8)!=0;
            } else if (kind==82) {
                if (count==16 || len<9 || u32(body,pos)>1) throw bad();
                int name=pos+4; while (name<end && body[name]!=0) name++;
                int size=end-name-1, nameLength=name-pos-4;
                if (name>=end || nameLength>4096 || size<4 || size>65536 ||
                    size>262144-totalABC) throw bad();
                names[count]=new byte[nameLength];
                System.arraycopy(body,pos+4,names[count],0,nameLength);
                found[count]=new byte[size];System.arraycopy(body,name+1,found[count],0,size);
                lazy[count]=u32(body,pos)==1;totalABC+=size;count++;
            } else if (kind==0) {
                if (len!=0 || end!=body.length) throw bad();
                ended=true;pos=end;break;
            }
            pos=end;
        }
        if (!ended || !attrs || !as3 || count==0) throw bad();
        Avm2AbcFile[] blocks=new Avm2AbcFile[count];
        byte[][] blockNames=new byte[count][];boolean[] blockLazy=new boolean[count];
        for (int i=0;i<count;i++) {
            blocks[i]=Avm2AbcFile.read(found[i]);
            blockNames[i]=names[i];blockLazy[i]=lazy[i];
        }
        return new Avm2SwfFile(version,frames,rate,blocks,blockNames,blockLazy);
    }
}
