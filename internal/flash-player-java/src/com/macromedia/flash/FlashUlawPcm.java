package com.macromedia.flash;

/**
 * Incremental raw G.711 mu-law to signed 16-bit little-endian PCM conversion.
 * Original SoundMixer output uses this raw format in the observed profile.
 * This is a decoder only: no format probing, AudioPlayer, device or playback.
 */
public final class FlashUlawPcm {
    private FlashUlawPcm() {}

    /**
     * Convert exactly count input bytes into count*2 PCM bytes, without
     * allocating or retaining buffers. Returns the number of bytes written.
     * Input and output must be distinct. Validate before any output mutation.
     */
    public static int decode(byte[] input,int from,int count,byte[] output,int to) {
        if (input==null || output==null || input==output || from<0 || count<0 ||
            from>input.length || count>input.length-from || to<0 ||
            to>output.length || count>(output.length-to)/2)
            throw new IllegalArgumentException("invalid mu-law buffer range");
        for(int i=0;i<count;i++) {
            int u=(~input[from+i])&255;
            int sample=(((u&15)<<3)+132)<<((u>>>4)&7);
            sample-=132;
            if ((u&128)!=0) sample=-sample;
            output[to+2*i]=(byte)sample;
            output[to+2*i+1]=(byte)(sample>>8);
        }
        return count*2;
    }
}
