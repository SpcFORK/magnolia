package com.macromedia.flash;

/**
 * Bounded zlib/DEFLATE decoder implemented entirely in player Java bytecode.
 * Requires one complete RFC 1950 stream with no preset dictionary and an
 * exact expected output length. Rejects malformed codes, excess output,
 * bad Adler-32, truncation and trailing bytes. No host zlib is required.
 */
final class FlashZlib {
    private static final int[] LENGTH_BASE={3,4,5,6,7,8,9,10,11,13,15,17,19,23,27,31,35,43,51,59,67,83,99,115,131,163,195,227,258};
    private static final int[] LENGTH_EXTRA={0,0,0,0,0,0,0,0,1,1,1,1,2,2,2,2,3,3,3,3,4,4,4,4,5,5,5,5,0};
    private static final int[] DIST_BASE={1,2,3,4,5,7,9,13,17,25,33,49,65,97,129,193,257,385,513,769,1025,1537,2049,3073,4097,6145,8193,12289,16385,24577};
    private static final int[] DIST_EXTRA={0,0,0,0,1,1,2,2,3,3,4,4,5,5,6,6,7,7,8,8,9,9,10,10,11,11,12,12,13,13};
    private static final int[] CODE_ORDER={16,17,18,0,8,7,9,6,10,5,11,4,12,3,13,2,14,1,15};
    private FlashZlib() {}
    private static IllegalArgumentException bad() {return new IllegalArgumentException("invalid or unsupported zlib stream");}

    static byte[] inflate(byte[] input,int offset,int length,int expected) {
        if (input==null || offset<0 || length<6 || offset>input.length || length>input.length-offset ||
            length>1000000 || expected<0 || expected>1000000) throw bad();
        int cmf=input[offset]&255,flg=input[offset+1]&255;
        if ((cmf&15)!=8 || (cmf>>>4)>7 || ((cmf<<8)|flg)%31!=0 || (flg&32)!=0) throw bad();
        Bits bits=new Bits(input,offset+2,offset+length);
        byte[] out=new byte[expected]; int produced=0, blocks=0;
        boolean last=false;
        while (!last) {
            if (++blocks>65536) throw bad();
            last=bits.read(1)!=0;int kind=bits.read(2);
            if (kind==0) {
                bits.align();int len=bits.read(16),inverse=bits.read(16);
                if ((len^inverse)!=65535 || len>out.length-produced) throw bad();
                for (int i=0;i<len;i++) out[produced++]=(byte)bits.read(8);
            } else if (kind==1 || kind==2) {
                Huffman lit,dist;
                if (kind==1) {
                    int[] a=new int[288],b=new int[32];
                    for (int i=0;i<a.length;i++) a[i]=i<144?8:i<256?9:i<280?7:8;
                    for (int i=0;i<b.length;i++) b[i]=5;
                    lit=new Huffman(a,false,false);dist=new Huffman(b,false,false);
                } else {
                    int nl=257+bits.read(5),nd=1+bits.read(5),nc=4+bits.read(4);
                    if (nl>286 || nd>32) throw bad();
                    int[] c=new int[19];for(int i=0;i<nc;i++) c[CODE_ORDER[i]]=bits.read(3);
                    Huffman code=new Huffman(c,true,false);
                    int[] lengths=new int[nl+nd];int p=0;
                    while (p<lengths.length) {
                        int symbol=code.get(bits),repeat=0,value=0;
                        if (symbol<=15) {lengths[p++]=symbol;continue;}
                        if (symbol==16) {if(p==0)throw bad();repeat=3+bits.read(2);value=lengths[p-1];}
                        else if (symbol==17) repeat=3+bits.read(3);
                        else if (symbol==18) repeat=11+bits.read(7);
                        else throw bad();
                        if (repeat>lengths.length-p) throw bad();
                        for (int i=0;i<repeat;i++) lengths[p++]=value;
                    }
                    if (lengths[256]==0) throw bad();
                    int[] a=new int[nl],b=new int[nd];
                    System.arraycopy(lengths,0,a,0,nl);System.arraycopy(lengths,nl,b,0,nd);
                    lit=new Huffman(a,false,false);dist=new Huffman(b,false,true);
                }
                while (true) {
                    int symbol=lit.get(bits);
                    if (symbol==256) break;
                    if (symbol<256) {
                        if (produced==out.length) throw bad();out[produced++]=(byte)symbol;
                    } else {
                        int index=symbol-257;if (index<0 || index>=LENGTH_BASE.length) throw bad();
                        int n=LENGTH_BASE[index]+bits.read(LENGTH_EXTRA[index]);
                        int d=dist.get(bits);if (d<0 || d>=DIST_BASE.length) throw bad();
                        int distance=DIST_BASE[d]+bits.read(DIST_EXTRA[d]);
                        if (distance>produced || distance>(1<<((cmf>>>4)+8)) || n>out.length-produced) throw bad();
                        for(int i=0;i<n;i++) {out[produced]=out[produced-distance];produced++;}
                    }
                }
            } else throw bad();
        }
        bits.align();
        if (produced!=expected || bits.end-bits.pos!=4) throw bad();
        long stored=((long)bits.read(8)<<24)|((long)bits.read(8)<<16)|((long)bits.read(8)<<8)|bits.read(8);
        int a=1,b=0;
        for (int i=0;i<out.length;i++) {a=(a+(out[i]&255))%65521;b=(b+a)%65521;}
        if ((((long)b<<16)|a)!=stored) throw bad();
        return out;
    }
    private static final class Bits {
        final byte[] input;final int end;int pos,current,left;
        Bits(byte[] input,int start,int end){this.input=input;pos=start;this.end=end;}
        int read(int n) {
            int value=0;
            for(int i=0;i<n;i++) {
                if(left==0){if(pos>=end)throw bad();current=input[pos++]&255;left=8;}
                value|=(current&1)<<i;current>>>=1;left--;
            }
            return value;
        }
        void align(){left=0;}
    }
    private static final class Huffman {
        final int[] counts=new int[16];final int[] symbols;
        Huffman(int[] lengths,boolean codeTree,boolean emptyAllowed) {
            int total=0,max=0;
            for(int i=0;i<lengths.length;i++) {
                int n=lengths[i];if(n<0 || n>15)throw bad();
                if(n!=0){counts[n]++;total++;if(n>max)max=n;}
            }
            if(total==0 && !emptyAllowed)throw bad();
            int left=1;
            for(int i=1;i<=15;i++){left=(left<<1)-counts[i];if(left<0)throw bad();}
            if(total!=0 && left>0 && (codeTree || max!=1))throw bad();
            int[] next=new int[16];int at=0;
            for(int i=1;i<=15;i++){next[i]=at;at+=counts[i];}
            symbols=new int[total];
            for(int i=0;i<lengths.length;i++)if(lengths[i]!=0)symbols[next[lengths[i]]++]=i;
        }
        int get(Bits bits) {
            int code=0,first=0,index=0;
            for(int n=1;n<=15;n++) {
                code=(code<<1)|bits.read(1);int count=counts[n],delta=code-first;
                if(delta>=0 && delta<count)return symbols[index+delta];
                index+=count;first=(first+count)<<1;
            }
            throw bad();
        }
    }
}
