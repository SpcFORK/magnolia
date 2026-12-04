package com.macromedia.flash;

/**
 * Per-player state selected by the original ScriptPlayer's parsed SWF version.
 * This is a bounded partial AVM1 implementation, not a complete Flash VM.
 * Context is retained for the same movie byte-array identity and version;
 * that lifetime is a conservative engineering choice, not proven Flash parity.
 */
final class Flash5AutomaticContext {
    private final byte[] movie;
    private final int version;
    private final Flash5ActionStack stack;
    private final ScriptPlayer player;

    private Flash5AutomaticContext(byte[] movie, int version, ScriptPlayer player) {
        this.movie = movie;
        this.version = version;
        this.player = player;
        if (version >= 4) {
            stack = new Flash5ActionStack(version, 128, true);
            stack.setRegisterBank(new Flash5RegisterBank());
        } else stack = null;
    }

    static Flash5AutomaticContext update(Flash5AutomaticContext prior, ScriptPlayer player) {
        if (player == null || player.\u00c1 == null)
            throw new IllegalStateException("Flash action movie unavailable");
        int version = player.\u012c;
        if (version < 1 || version > 5)
            throw new IllegalStateException("Unsupported Flash version");
        if (prior != null && prior.player == player && prior.movie == player.\u00c1 && prior.version == version)
            return prior;
        return new Flash5AutomaticContext(player.\u00c1, version, player);
    }

    // Only the root, with zero arguments, while the original Sound object is
    // demonstrably idle. Flash.StopPlay also stops audio; invoking it for an
    // active event/stream sound could silently discard sound that Flash 5
    // should retain. Refuse that case until sound/timeline semantics exist.
    // Lock Sound across the check and original stop to avoid start/stop races.
    boolean callRootMethod(Flash owner, int length) {
        if (stack==null || owner==null || owner.\u00f0!=player || player.\u00c1!=movie ||
            player.\u012c!=version) return false;
        if (stack.rootBytesCall(length)) {
            // The original loader stores the first 8 FWS bytes separately,
            // allocates the declared body, and advances its received count.
            // Total is the declared uncompressed FWS size, known from a
            // valid header even during streaming. Loaded is more restrictive:
            // the received byte counter is not complete-frame progress, so
            // expose it only once the entire body is present. The concurrent
            // loader's safe publication/reload ordering still needs an actor
            // or synchronization; current tests serialize calls.
            byte[] h=player.\u012e;
            int body=player.\u0127, received=player.\u0126;
            if (player.\u0125!=0 || player.\u012d!=8 || h==null || h.length!=8 ||
                h[0]!=70 || h[1]!=87 || h[2]!=83 || (h[3]&255)!=5 ||
                body<0 || body>Integer.MAX_VALUE-8 || movie.length!=body ||
                received<0 || received>body ||
                (!stack.rootBytesTotalCall(length) && received!=body)) return false;
            int declared=(h[4]&255) | ((h[5]&255)<<8) | ((h[6]&255)<<16) | ((h[7]&255)<<24);
            if (declared!=body+8) return false;
            stack.commitRootBytes(declared);
            return true;
        }
        if (!stack.rootStopCall(length) || owner.\u0150==null || !(player.\u0135 instanceof Sound)) return false;
        Sound sound=(Sound)player.\u0135;
        synchronized (sound) {
            if (!sound.__flash5Idle()) return false;
            owner.StopPlay();
            stack.commitRootStop();
            return true;
        }
    }

    Flash5ActionStack stack() { return stack; }
}
