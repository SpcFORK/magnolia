package com.macromedia.flash;

/**
 * Experimental owner-side raw-mu-law scheduling core. This class never calls
 * a guest stream or a device. The runtime owner must execute the returned
 * request on its serialized VM lane and report its result. It is NOT wired
 * into Magnolia or the normal Applet lifecycle.
 *
 * All service methods are synchronized. At most one read is in flight per
 * service. A cancelled in-flight stream remains rooted until completion;
 * restart of that identity is refused until the old read has quiesced.
 * Output copied by take() is outside this service and cannot be recalled.
 */
public final class FlashAudioScheduler {
    public static final int MAX_CHANNELS=8, MAX_READ=256, QUEUE_BYTES=1024;
    private final Channel[] channels=new Channel[MAX_CHANNELS];
    private final byte[] pcmScratch=new byte[MAX_READ*2];
    // Class-loader-local generations prevent an old owner token matching a new one.
    private static long nextGeneration=1;
    private static synchronized long allocateGeneration(){
        if(nextGeneration==Long.MAX_VALUE)throw new IllegalStateException("audio generation exhausted");
        return nextGeneration++;
    }
    private int cursor;
    private Request inFlight;
    private boolean destroyed;

    private static final class Channel {
        final Object stream;
        final long generation;
        final byte[] queue=new byte[QUEUE_BYTES];
        int head, size;
        boolean stopped, eof;
        Throwable failure;
        Channel(Object stream,long generation){this.stream=stream;this.generation=generation;}
    }
    public static final class Request {
        private final FlashAudioScheduler owner;
        private final Channel channel;
        private final int limit;
        private Request(FlashAudioScheduler owner,Channel channel,int limit){
            this.owner=owner;this.channel=channel;this.limit=limit;
        }
        public Object stream(){return channel.stream;}
        public long generation(){return channel.generation;}
        public int limit(){return limit;}
    }
    private Channel find(Object stream){
        for(Channel c:channels)if(c!=null && c.stream==stream)return c;
        return null;
    }
    private void remove(Channel c){
        for(int i=0;i<channels.length;i++)if(channels[i]==c)channels[i]=null;
    }
    private boolean pending(Channel c){return inFlight!=null && inFlight.channel==c;}
    private void retire(Channel c){
        if(!pending(c) && (c.stopped || (c.eof && c.size==0)))remove(c);
    }
    /** Start a stream by object identity; duplicate active starts are ignored. */
    public synchronized long start(Object stream){
        if(destroyed)throw new IllegalStateException("audio owner destroyed");
        if(stream==null)throw new IllegalArgumentException("null stream");
        Channel c=find(stream);
        if(c!=null){
            if(c.stopped)throw new IllegalStateException("previous read has not quiesced");
            if(c.failure!=null)throw new IllegalStateException("audio stream failed; inspect failure()");
            return c.generation;
        }
        int slot=-1;
        for(int i=0;i<channels.length;i++)if(channels[i]==null){slot=i;break;}
        if(slot<0)throw new IllegalStateException("audio channel limit exceeded");
        c=new Channel(stream,allocateGeneration());channels[slot]=c;return c.generation;
    }
    /** Stop invalidates queued component data; it neither closes the stream nor waits. */
    public synchronized void stop(Object stream){
        Channel c=find(stream);if(c==null)return;
        c.stopped=true;c.size=0;c.head=0;retire(c);
    }
    /** Destroy permanently rejects starts and fences all outstanding results. */
    public synchronized void destroy(){
        if(destroyed)return;
        destroyed=true;
        for(Channel c:channels)if(c!=null){c.stopped=true;c.size=0;c.head=0;retire(c);}
    }
    /** Select fairly among channels with space. Caller must use the VM owner lane. */
    public synchronized Request nextRead(){
        if(destroyed || inFlight!=null)return null;
        for(int n=0;n<channels.length;n++){
            int i=(cursor+n)%channels.length;Channel c=channels[i];
            if(c!=null && !c.stopped && !c.eof && c.failure==null){
                int limit=Math.min(MAX_READ,(QUEUE_BYTES-c.size)/2);
                if(limit>0){cursor=(i+1)%channels.length;inFlight=new Request(this,c,limit);return inFlight;}
            }
        }
        return null;
    }
    private Channel check(Request r){
        if(r==null || r.owner!=this || r!=inFlight)throw new IllegalArgumentException("unknown or completed audio request");
        return r.channel;
    }
    /** Complete once: n=-1 EOF; 1..limit raw bytes. Zero/invalid is an error. */
    public synchronized void complete(Request r,byte[] raw,int n){
        Channel c=check(r);inFlight=null;
        if(c.stopped || destroyed){retire(c);return;}
        if(n==-1){c.eof=true;retire(c);return;}
        if(n<=0 || n>r.limit || raw==null || raw.length<n){
            c.failure=new IllegalStateException("invalid or stalled stream read");c.size=0;c.head=0;return;
        }
        FlashUlawPcm.decode(raw,0,n,pcmScratch,0);
        for(int i=0;i<n*2;i++)c.queue[(c.head+c.size+i)%QUEUE_BYTES]=pcmScratch[i];
        c.size+=n*2;
    }
    /** A guest read exception poisons this channel until stop, but not other streams. */
    public synchronized void fail(Request r,Throwable failure){
        Channel c=check(r);
        if(failure==null)throw new IllegalArgumentException("null failure");
        inFlight=null;
        if(c.stopped || destroyed){retire(c);return;}
        c.failure=failure;c.size=0;c.head=0;
    }
    /** Copy whole PCM16 frames if the stream and generation are still live. */
    public synchronized int take(Object stream,long generation,byte[] out,int off,int len){
        if(out==null || off<0 || len<0 || off>out.length || len>out.length-off || (len&1)!=0)
            throw new IllegalArgumentException("invalid output range");
        Channel c=find(stream);
        if(c==null || c.generation!=generation || c.stopped || c.failure!=null)return 0;
        int n=Math.min(len,c.size);
        for(int i=0;i<n;i++)out[off+i]=c.queue[(c.head+i)%QUEUE_BYTES];
        c.head=(c.head+n)%QUEUE_BYTES;c.size-=n;retire(c);return n;
    }
    public synchronized Throwable failure(Object stream){Channel c=find(stream);return c==null?null:c.failure;}
    public synchronized int channelCount(){int n=0;for(Channel c:channels)if(c!=null)n++;return n;}
    public synchronized boolean hasOutstandingRead(){return inFlight!=null;}
    public synchronized boolean isDestroyed(){return destroyed;}
}
