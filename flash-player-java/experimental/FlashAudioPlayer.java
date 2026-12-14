package com.macromedia.flash;

import java.io.InputStream;
import java.io.IOException;
import javax.sound.sampled.AudioFormat;
import javax.sound.sampled.AudioSystem;
import javax.sound.sampled.LineUnavailableException;
import javax.sound.sampled.SourceDataLine;

/**
 * Desktop Java Sound bridge for the original player's raw SoundMixer streams.
 * It is not a general sun.audio implementation, AU/MIDI decoder, Magnolia
 * host binding, or proof of physical-device output. Only the experimental
 * Sound transformation selects this singleton; the normal player does not.
 * Each bounded channel pulls its real stream progressively on a producer
 * thread and writes PCM to a Java Sound line; this has NOT established safe
 * Magnolia VM ownership or a complete Applet lifecycle.
 */
public final class FlashAudioPlayer {
    public static final FlashAudioPlayer player=new FlashAudioPlayer();
    private static final int MAX_CHANNELS=8, CHUNK=256;
    private static final long STOP_WAIT_MS=1000;
    private static final AudioFormat FORMAT=new AudioFormat(
        AudioFormat.Encoding.PCM_SIGNED,8000,16,1,2,8000,false);
    private final Channel[] channels=new Channel[MAX_CHANNELS];
    private FlashAudioPlayer() {}

    /** Duplicate starts of the same active stream are a no-op. */
    public synchronized void start(InputStream stream) {
        if (!(stream instanceof SoundMixer))
            throw new IllegalArgumentException("Flash audio requires an original raw SoundMixer stream");
        int slot=-1;
        for (int i=0;i<channels.length;i++) {
            Channel c=channels[i];
            if (c!=null && c.stream==stream) {
                if (c.failure!=null) throw new IllegalStateException("Flash audio channel failed",c.failure);
                if (c.cancelled) throw new IllegalStateException("Flash audio channel is still stopping");
                return;
            }
            if (c==null && slot<0) slot=i;
        }
        if (slot<0) throw new IllegalStateException("Flash audio channel limit exceeded");
        SourceDataLine line=null;
        try {
            line=AudioSystem.getSourceDataLine(FORMAT);
            line.open(FORMAT,4096);
            line.start();
        } catch (LineUnavailableException e) {
            if (line!=null) line.close();
            throw new IllegalStateException("Flash audio device unavailable",e);
        } catch (RuntimeException e) {
            if (line!=null) line.close();
            throw new IllegalStateException("Flash audio device unavailable",e);
        }
        Channel c=new Channel(stream,line);
        channels[slot]=c;
        try { c.start(); }
        catch (RuntimeException e) { channels[slot]=null; c.cancelled=true; c.closeLine(); throw e; }
        catch (Error e) { channels[slot]=null; c.cancelled=true; c.closeLine(); throw e; }
    }

    /**
     * Stop the exact stream without closing it. On return its producer has
     * exited and queued line data was flushed. Already-rendered device samples
     * cannot be retracted. The join has a one-second bound only after the line
     * close operations return; a blocked driver close can still block stop.
     * If join times out, retain the channel until the worker actually exits.
     * This experimental behavior does not satisfy the production lifecycle.
     */
    public void stop(InputStream stream) {
        Channel c;
        synchronized(this) {
            c=find(stream);
            if (c==null) return;
            c.cancelled=true;
        }
        c.interrupt();
        c.closeLine();
        if (Thread.currentThread()==c)
            throw new IllegalStateException("Flash audio cannot join its own producer");
        try { c.join(STOP_WAIT_MS); }
        catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException("Flash audio stop interrupted",e);
        }
        if (c.isAlive()) throw new IllegalStateException("Flash audio producer did not quiesce");
        synchronized(this) { remove(c); }
        if (c.failure!=null) throw new IllegalStateException("Flash audio channel failed",c.failure);
    }

    /** Latest asynchronous channel error, or null if none is recorded. */
    public synchronized Throwable failure(InputStream stream) {
        Channel c=find(stream); return c==null ? null : c.failure;
    }
    private Channel find(InputStream stream) {
        for(Channel c:channels) if(c!=null && c.stream==stream) return c;
        return null;
    }
    private void remove(Channel target) {
        for(int i=0;i<channels.length;i++) if(channels[i]==target) channels[i]=null;
    }
    private synchronized void finished(Channel c) {
        // Keep failures discoverable until an explicit stop clears the slot.
        if(c.failure==null) remove(c);
    }
    private final class Channel extends Thread {
        final InputStream stream;
        final SourceDataLine line;
        final Object lineCloseLock=new Object();
        volatile boolean cancelled;
        volatile Throwable failure;
        private boolean closed;
        Channel(InputStream stream,SourceDataLine line) {
            super("Flash audio producer"); this.stream=stream;this.line=line;setDaemon(true);
        }
        void closeLine() {
            synchronized(lineCloseLock) {
                if(closed) return;
                closed=true;
                try { line.stop(); } finally {
                    try { line.flush(); } finally { line.close(); }
                }
            }
        }
        public void run() {
            try {
                byte[] raw=new byte[CHUNK], pcm=new byte[CHUNK*2];
                while(!cancelled) {
                    int n=stream.read(raw,0,raw.length);
                    if(cancelled) break;
                    if(n<0) { line.drain(); break; }
                    if(n==0 || n>raw.length) throw new IOException("Flash audio invalid stream read");
                    int total=FlashUlawPcm.decode(raw,0,n,pcm,0),at=0;
                    while(at<total && !cancelled) {
                        int written=line.write(pcm,at,total-at);
                        if(cancelled) break;
                        if(written<=0 || written>total-at || (written&1)!=0)
                            throw new IOException("Flash audio invalid or stalled line write");
                        at+=written;
                    }
                }
            } catch (Throwable e) {
                if(!cancelled) { failure=e; System.err.println("Flash audio producer failed: "+e); }
            } finally {
                try { closeLine(); }
                catch (Throwable e) {
                    if(!cancelled && failure==null) { failure=e; System.err.println("Flash audio close failed: "+e); }
                }
                finished(this);
            }
        }
    }
}
