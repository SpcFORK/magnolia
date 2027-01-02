# Java Flash player workspace

This persistent workspace separates the original Flash 2 Java classes from new Flash 5 Java extensions. The VM is responsible for JVM/JDK/host behavior; Flash behavior belongs to player class files, not to Oak or a media-specific JVM hook. Older Flash-specific Oak experiments elsewhere in the repository are not part of this class-file runtime and have not all been migrated.

## Original base

`classes/com/macromedia/flash/` contains the 20 original class files supplied
with the project. `original-manifest.json` records the original archive hash
and each class file's size and SHA-256. These files and the extension sources
are part of the repository. Their original upstream licensing and redistribution
terms have not been established here.

A fresh checkout can check its class files against the tracked manifest:

```sh
python3 internal/flash-player-java/verify_original.py
python3 -m unittest discover -s internal/flash-player-java -p 'test_verify_original.py' -v
```

The manifest lives in the same repository, so this check does not independently
prove provenance. To compare with the original archive when it is available,
pass `--archive /path/to/FlashApi.ZIP` to the verifier.

The examples below run from the repository root. Some historical report and
experiment links refer to artifacts not present in this checkout; their old
results cannot be reproduced from this directory alone. External SWFs, the
original archive and reference runtimes are not included here.

Keep this base untouched; make changes in a separate working source/build tree and preserve a way to compare changes. These are original class files, not Java source. `ScriptPlayer` is `final`; the action dispatch method is private in `Flash`. Connecting new behavior requires a deliberate class-level integration strategy rather than claiming subclassing or a free-standing parser has upgraded the player.

## Experimental ActionScript 3 / AVM2 integer subset

The Java `Avm2SwfFile` and `Avm2AbcFile` classes now read bounded FWS/CWS and ABC 16/46 profiles, extract real method bytes and pools, and pass supported individual bodies to `Avm2RootScopeMethod` and `Avm2IntMethod`. The structural ABC reader accepts `max_stack = 0` (for instance a body containing only `returnvoid`); the narrower scoped execution adapter still refuses such a body. `experiments/jvm/avm2-zero-stack.py` checks structurally mutated versions of both original AS3 ABCs on JDK and the Snake-derived mutation on Magnolia native/Node; these are not evidence of original movie execution. The ABC reader retains class and superclass multiname indices, protected namespace indices, instance/class initializers, multiname and namespace records, defensive ASCII string copies, and the admitted trait records for instances, classes, scripts and method bodies. The [Adobe AVM2 overview](https://www.scribd.com/document/9704440/Actionscript-Virtual-Machine-2-AVM2-Overview-and-Opcodes) specifies that each body references its method signature. ABC method bodies are indexed by that reference rather than requiring file order to match method indices; duplicate references are rejected, and `methodBodyTraitBlock` maps an index to the corresponding file-order trait block. The bounded structural reader permits fewer body records than method signatures, including zero bodies, as described in Adobe's [ABC format](https://github.com/adobe/avmplus/blob/master/doc/avmspec/abcformat.dox), and retains their method-to-trait mapping; `hasBody`/`bodyCount` distinguish absent bodies and `runPrimitive` refuses to execute them. This does not implement native methods or verify that a bodyless signature is valid in its class context. These are structural records, not resolved classes: namespace-set members, object creation and initialization are not implemented. Private namespace identities must not be inferred from matching text. The Java classes are **not wired into the original player lifecycle**. CWS decompression is now in player-side `FlashZlib.class`, not an Oak Flash tool or a JVM zlib host hook. The SWF class accepts up to 16 ordered DoABC blocks, preserving names and lazy flags. On JDK, both actual Snake/Virus movies load as CWS and equivalent FWS; 17 exact no-op methods run with a synthetic opaque root and 92 other bodies refuse. The class, name, namespace, string and trait records and method bytes have an independent Python comparison on both originals on JDK; Snake's extracted ABC is additionally checked on Magnolia native and Node. Reordered copies of the original method-body records from both original ABCs retain their original code, metadata and associated body traits and reject duplicate references on JDK; Snake's reordered original ABC also passes native/Node. A separate structural mutant with a nonempty body trait checks the method-to-trait mapping on JDK. `experiments/jvm/avm2-sparse-bodies.py` removes and reverses bodies from both real ABCs to check sparse and empty tables, bodyless invocation refusal and malformed counts on the JDK; the Snake-derived mutants also pass Magnolia native and Node. These are structural mutants, not proven executable movies. These copies change records, not the original source files, and do not execute game methods. The original SnakeTutorial CWS now passes through the Java decompressor, ABC loader and one synthetic-root void method on JDK, Magnolia native and Node. The larger Virus CWS passes the same loading and bounded method tests on JDK; its full native run has not been established. These tests do **not** establish real AS3 initialization, scope semantics, game execution or playback.

```sh
python3 internal/flash-player-java/test_avm2_swf_java.py --cache /path/to/reference-as3
python3 internal/flash-player-java/test_avm2_swf_native.py --cache /path/to/reference-as3 --magnolia /path/to/magnolia
python3 internal/flash-player-java/test_flash_zlib.py --magnolia /path/to/magnolia
python3 internal/flash-player-java/test_avm2_abc_java.py --cache /path/to/reference-as3 --magnolia /path/to/magnolia
```

The normal locals-aware root `run` overload supports represented null and undefined values, including bounded primitive equality, truth and integer conversion, with distinct result tags. Legacy overloads remain available. This is not an object model or full AVM2. See [the current progress](../docs/avm2-integer-experiment.md).

## Flash 5 extension

`src/com/macromedia/flash/Flash5ConstantPool.java` is a **new Java class** implementing the SWF 5 `ActionConstantPool` payload, a feature introduced after Flash 2. `extension-classes/` contains its compiled Java 8 class. It calls the **original** Flash 2 `SParser` class to read the count and strings, preserves their raw bytes and replaces a valid pool atomically. Magnolia's bounded `String(char[])` implementation now admits U+0000–U+00FF, which permits all nonzero bytes in this original parser; the overall JVM String model is still incomplete. The automatic edited action loop described below uses the pool, but it is not full playback, graphics or sound. The feature is described in the [Adobe SWF specification](https://open-flash.github.io/mirrors/swf-spec-19.pdf), ActionConstantPool, and the [Open Flash action reference](https://open-flash.github.io/documentation/avm1/actions/constant-pool/).

Owned fixtures exercise the extension and original parser class bytecode, comparing ASCII and a non-ASCII byte against JDK, native Magnolia and a Node bundle:

```sh
python3 internal/flash-player-java/test_extension.py --magnolia /path/to/magnolia --output /tmp/flash5-extension-report.json
```

`src/com/macromedia/flash/Flash5PushPayload.java` adds the SWF 4/5 `ActionPush` typed payload, again using the original `SParser` for existing numeric/string reads. It retains float and double bit patterns, register and constant-pool indices, and raw string bytes, and rejects malformed payloads atomically. It is a payload representation, **not** an operand stack, action interpreter or connected playback. The SWF double stores its two 32-bit little-endian words in high-word-first order. See the [ActionPush reference](https://open-flash.github.io/documentation/avm1/actions/push/). The original parser's byte-string path now has bounded Latin-1 support; this does not imply full Unicode or text encoding support.

```sh
python3 internal/flash-player-java/test_push_extension.py --magnolia /path/to/magnolia --output /tmp/flash5-push-report.json
```

`src/com/macromedia/flash/Flash5ActionStack.java` adds a **partial Java execution context** combining those classes for ConstantPool, Push, Pop, PushDuplicate and StackSwap. It resolves valid constant references into raw-byte string snapshots, preserves numeric bits and rejects unsupported operations and out-of-profile input without mutating the visible stack or pool. It deliberately refuses unresolved pool indices and has explicit stack/string budgets. Register support requires an explicitly attached bank, as described below. The edited original Flash class selects this state automatically for SWF4/5. Additional bounded primitive arithmetic, conversion and explicitly declared flat variable subsets are described by the differential reports; functions, general coercion, actual scope chains and display remain unsupported, so this is not a complete AVM1 player.

```sh
python3 internal/flash-player-java/test_action_stack.py --magnolia /path/to/magnolia --output /tmp/flash5-action-stack-report.json
```

### Bounded experimental register bank

`Flash5RegisterBank.java` provides four explicitly shared caller-owned register slots. For SWF 5, the action stack can copy its top value to a slot without popping via `StoreRegister` (0x87), or push an assigned slot via Push type 4. A bank must be explicitly attached with `setRegisterBank`; clear and lifetime are the caller's responsibility. Unassigned, invalid, absent-bank, malformed and over-budget operations fail closed; this is a safety policy, **not** a claim about the real player's undefined or invalid-register behavior. Local Function2 registers, objects and correct automatic sharing/lifetime are not implemented. The separately edited original Flash dispatch now selects a bounded stack and attaches its bank automatically for each movie buffer; exact Flash lifetime semantics remain unverified.

```sh
python3 internal/flash-player-java/test_register_bank.py --magnolia /path/to/magnolia --output /tmp/flash5-register-report.json
```

The fixture has explicit expected outcomes, rather than a differential against a running historical Flash 5 player. The specification describes StoreRegister in [the SWF specification](https://open-flash.github.io/mirrors/swf-spec-19.pdf); Push register operands are documented by the [Open Flash action reference](https://open-flash.github.io/documentation/avm1/actions/push/).

### Primitive logical action subset

The Java action stack now implements SWF 5 and later `ActionAnd` (0x10), `ActionOr` (0x11), and `ActionNot` (0x12) **only for represented primitive non-string values**. Null and undefined are false; numeric signed zeros and NaNs are false; infinities and other nonzero numeric values are true. Results are Boolean stack values. Raw IEEE bits are classified without host floating-point operations. Underflow, string coercion, malformed payloads and SWF 4 refuse without changing the stack. Object values and version-dependent string-to-number conversion are not implemented. This follows the [SWF specification](https://open-flash.github.io/mirrors/swf-spec-19.pdf) and the corresponding [Ruffle value](https://github.com/ruffle-rs/ruffle/blob/master/core/src/avm1/value.rs) and [action](https://github.com/ruffle-rs/ruffle/blob/master/core/src/avm1/activation.rs) implementations; it has **not** been compared to an executing historical Flash Player 5.

The separately edited original switch routes these actions into the automatically selected state. A headless test-only JDK exercises the actual edited method, including And and Not. The uploaded movie's first `_root.stop()` reaches the original player timeline gate when sound is idle. Root byte queries support a fully loaded, internally consistent FWS snapshot; `getBytesTotal` additionally supports a validated partial FWS loader state, while partial `getBytesLoaded` refuses. The standalone tests include truth tables, negative zero, NaN and infinity on JDK, native and Node; these are explicit expectations, not a historical-player oracle.

```sh
python3 internal/flash-player-java/test_logic.py --magnolia /path/to/magnolia --output /tmp/flash5-logic-report.json
```

### Printable ASCII string actions

The bounded SWF 5 action stack and edited original switch now handle `StringEquals` (`0x13`), `StringLength` (`0x14`), `StringAdd` (`0x21`) and `StringLess` (`0x29`) on **printable ASCII string operands only**, including empty strings. All other input encodings and generic `ToString` coercion refuse. Twenty-six owned sequences agree with Ruffle, JDK, native Magnolia and Node; concatenated bytes are additionally checked on the three JVM targets. A 65,536-byte total-string-cap stress test ran separately on JDK only ([report](../reports/flash5-ascii-strings.json)). The JDK dispatch integration exercises the new actions but is not playback. Ruffle is an independent implementation, not Adobe Flash.

### Bounded numeric comparisons

The automatically selected SWF5 stack and transformed original action switch support `Less2` (`0x48`) and `Equals2` (`0x49`) for represented integer, binary32 and binary64 numeric operands except NaN, returning a typed Boolean. [Thirty-two integer comparisons](../reports/flash5-numeric-comparison.json) and [220 mixed-number comparisons](../reports/flash5-number-comparison.json) match pinned Ruffle, JDK, Magnolia native and Node; Ruffle's booleans are converted to integers only for trace comparison, while Java-side tests inspect the Boolean tag. Other operand types, NaN, underflow, SWF4 and nonempty payload refuse atomically. General AVM1 coercive equality/relational rules, strings, NaN and original-movie playback are not implemented.

### Bounded integer modulo

The bounded SWF 5 stack and transformed original switch route `Modulo` (`0x3f`) for two explicit signed ActionPush integer operands and a nonzero divisor. The result is a Number with exact IEEE-754 bits, including negative zero for an exactly divisible negative dividend. [Twenty-two owned pairs and four reciprocal-based zero-sign controls](../reports/flash5-modulo.json) match Ruffle, JDK, Magnolia native and Node; wrong types, underflow, zero divisor, SWF4 and invalid payload refuse. General ToNumber, divide-by-zero NaN and floating or chained arithmetic are outside this subset. The transformed-switch synthetic JDK test also covers this opcode; this is not full movie playback.

### Printable ASCII character conversion

The automatically selected SWF5 stack and transformed original action switch support `CharToAscii` (`0x32`) and `AsciiToChar` (`0x33`) for printable ASCII and empty/zero, with explicit integer input for `AsciiToChar`. Other types and encodings refuse. [All printable codes plus zero and first-character cases](../reports/flash5-ascii-conversion.json) match Ruffle/JDK/native/Node in the stated scope; a separate [exact-cap stress](../reports/flash5-ascii-cap.json) passes JDK/native/Node. No general AVM1 coercion or full player is claimed.

### Printable ASCII substring extraction

The bounded SWF5 stack and edited original dispatch support `StringExtract` (`0x15`) for a printable-ASCII string followed by an explicitly represented positive one-based integer index and a nonnegative integer count. Out-of-range positions give an empty string and the count clamps to the remaining bytes. Other encodings, types, coercions and nonpositive indices refuse without visible mutation. [Fourteen owned sequences](../reports/flash5-extract.json) match Ruffle/JDK/native/Node; Java targets inspect result bytes. A [separate exact-cap stress](../reports/flash5-extract-cap.json) checks extraction and recovery at 65,536 total bytes on JDK/native/Node. This is not general AVM1 coercion or full movie playback.

### Integer-input increment and decrement

The installed SWF 5 Java stack now handles `Increment` (`0x50`) and `Decrement` (`0x51`) for explicit integer Push values only. It produces exact Number/double bits, including 2,147,483,648 and -2,147,483,649; other operand kinds and repeated arithmetic on the resulting double currently refuse. Thirteen owned sequences match pinned Ruffle, JDK, native Magnolia and Node, and failure controls preserve visible state ([report](../reports/flash5-increment.json)). The transformed original action switch routes both opcodes through its automatically selected context, as exercised by the JDK synthetic dispatch test. This is not general AVM1 numeric coercion or full playback.

### Primitive-input bitwise actions

The automatically selected Java action stack supports SWF 5 `BitAnd`, `BitOr`, `BitXor`, `BitLShift`, signed `BitRShift` and unsigned `BitURShift` (`0x60`–`0x65`) when both operands are represented Push integers, booleans, null or undefined. These primitive inputs convert to 32-bit values (booleans become zero or one; null and undefined become zero). Shift counts are masked to five bits. Unsigned results are stored as exact IEEE-754 double bits, preserving values up to 4,294,967,295 rather than wrapping to a signed integer. String, floating-point and object coercion refuse; this conservative subset is not a complete implementation of these opcodes. The separately transformed original switch routes these actions to the selected stack. Eighteen integer-input sequences and 16 additional primitive-input sequences agree with independently executed Ruffle 0.7.1, JDK, Magnolia native and Node; [integer report](../reports/flash5-bitwise.json), [primitive report](../reports/flash5-primitive-bitwise.json). Ruffle is not the historical Adobe player. The original movie reaches its first root stop under a headless test; root byte queries accept fully loaded FWS, and `getBytesTotal` also accepts a consistent partial FWS header.

```sh
python3 internal/flash-player-java/test_flash5_bitwise.py --magnolia /path/to/magnolia \
  --ruffle /path/to/pinned/ruffle --output /tmp/flash5-bitwise.json
```

## Player-side raw audio decoding

The pinned original `Sound.class` has six `AudioPlayer.player` reads: five `start(InputStream)` calls and one `stop(InputStream)` call. The Sound transformer checks this exact inventory but does not rewrite the calls yet. `FlashUlawPcm.class` incrementally converts raw G.711 μ-law to signed 16-bit little-endian PCM without retaining buffers. Input/output ranges and overlap are checked before mutation. The [decoder test](test_flash_ulaw_pcm.py) compares all 256 codes against JDK Java Sound and Python and uses 12,000 μ-law samples downmixed and resampled from the uploaded SWF's independently extracted MP3. On JDK the derived samples pass through the original `SoundMixer` before Java decoding; the decoder itself also matches on Magnolia native and Node. This is not MP3 playback, an AudioPlayer implementation, an applet lifecycle, device output, or support for AU/MIDI/other stream formats. A real streaming service and backend remain necessary.

```sh
python3 internal/flash-player-java/test_flash_ulaw_pcm.py --swf /path/to/movie.swf --magnolia /path/to/magnolia
```

### Isolated Java Sound streaming experiment

`experimental/FlashAudioPlayer.java` is a **JDK-only prototype**, not a normal player service. An isolated SHA-pinned transformation rewrites the original `Sound` call sites in a temporary test directory; the production `Sound` transformation above is unchanged. The prototype progressively reads the real `SoundMixer`, converts μ-law, and writes to Java Sound. The test drives original transformed `Sound.play()`/`stop()` and two independent real mixer objects using 12,000 samples derived from the uploaded SWF, captured by a paced **fake** line. It checks duplicate starts/stops, restart, no late writes in this fixture, line-open failure, partial writes and a stalled-write failure. The test uses `Unsafe` to bypass Applet construction. It does not play the original MP3 or run the movie.

This prototype must not be substituted for the normal runtime: Magnolia does not provide the necessary Java Sound classes or the required concurrent-thread/serialized-VM ownership model, and no Applet service or physical device has been tested. The original Sound worker and its forced-stop behavior are not addressed. Java Sound line acquisition/close can block outside the join timeout; failure reporting, stream EOF/error/zero reads, callback races, device loss, mixing and broader cancellation are not fully verified. The original normal preflight guard remains in place. Follow `docs/audioplayer-cross-platform-plan.md` before promoting any part of the experiment.

A separate [experimental serialized owner and bounded scheduler](../docs/flash-audio-owner-experiment.md) now exercises fake-sink lifecycle and cancellation, including an isolated path through transformed original `Sound.play()`/`stop()`. Its owner uses the reusable Java `VmLane` guard. A small scheduler class-file fixture matches on JDK, Magnolia native and Node. The [generic JVM lane facility](../docs/jvm-execution-lanes.md) also schedules restricted selected-method continuations on a shared VM, but neither facility yet integrates the normal Magnolia Applet audio lifecycle or plays through a device.

```sh
python3 internal/flash-player-java/test_flash_audio_experiment.py --swf /path/to/movie.swf
```

## Automatic original action-loop extension

`upgraded-classes/com/macromedia/flash/Flash.class` is a **separate, reproducibly generated** edit of the original Flash class. The original remains untouched. The offline `tools/Flash5DispatchTransformer.java` requires the exact original hash, preserves the old switch cases, and routes supported SWF4/5 actions into the Java stack. The edited action loop now automatically chooses a context from the SWF version parsed by the original `ScriptPlayer`, installs its register bank, and replaces it when the ScriptPlayer, loaded movie buffer or version changes. SWF2 retains the historical dispatch; unsupported actions and SWF versions above 5 refuse. No action-stack installer is required or exposed by the transformed class. The same loop now routes `If` and `Jump` with forward-only, bounded instruction-boundary checks; backward branches and unsupported condition coercions refuse. The two actual uploaded SWF branch records have been checked with synthetic conditions against Ruffle and Java targets, but that does not execute the surrounding original timeline. Context lifetime and scope are **not** yet proven equivalent to Flash.

For class loading, put `upgraded-classes`, `extension-classes`, then `classes` on the classpath: edited `Flash` and `Sound` shadow their original counterparts; the other original classes remain available. `Flash5SoundTransformer.java` adds only a synchronized idle-field query to `Sound`; it does not implement AudioPlayer. Both transformers require exact original hashes. This does not by itself make the player runnable.

`test_dispatch_integration.py` builds the transformer with the JDK 11's internal ASM and checks the persisted class, original-hash/overwrite guards, and selected original-versus-edited Flash 2 behavior. A test-only headless JDK harness uses `Unsafe` to call the **actual edited original action method** without constructing the Applet or replacing audio. It checks synthetic actions including StoreRegister, register Push, And, Not, BitLShift and BitURShift, and the original uploaded SWF's ConstantPool and first Push, then confirms that the next unsupported action is refused. No rendering or live playback is claimed.

```sh
python3 internal/flash-player-java/test_dispatch_integration.py --swf /path/to/movie.swf --output /tmp/flash5-dispatch-report.json
python3 internal/flash-player-java/test_flash5_root_lookup.py --swf /path/to/movie.swf \
  --magnolia /path/to/magnolia --ruffle /path/to/pinned/ruffle
python3 internal/flash-player-java/test_flash5_root_stop.py --swf /path/to/movie.swf \\
  --magnolia /path/to/magnolia --ruffle /path/to/pinned/ruffle
python3 internal/flash-player-java/test_flash5_branches.py --swf /path/to/movie.swf \
  --magnolia /path/to/magnolia --ruffle /path/to/pinned/ruffle
```

The JDK and its bundled ASM are build/test tools only, not the Magnolia native execution backend. Extension classes must be rebuilt with `javac --release 8 -g:none` when their source changes.

## What remains

The ordinary original and edited Flash Applets still stop before construction on `sun/audio/AudioPlayer.player`; a separate bounded guest audio path is not automatically a complete player. A headless JDK fixture feeds the complete actual SWF to the unchanged Java loader and runs the original first DoAction prefix through the upgraded switch. Zero-argument `_root.stop()` reaches the original `StopPlay` timeline gate, and `_root.getBytesLoaded()` and `_root.getBytesTotal()` each return the full 2,418,588-byte FWS size. The partial original loader still refuses `getBytesLoaded` without consuming its operands. A separate direct context test against that real partial loader now returns the validated declared FWS size for `getBytesTotal`, and refuses six inconsistent loader/header states without consuming the operands. The original partial action prefix calls `getBytesLoaded` first and therefore does not yet reach the later total call. Root byte calls do **not** implement partial-frame progress, compressed/external loads or general MovieClip objects. The references describe `getBytesLoaded` as whole-frame progress ([2001 ActionScript reference](https://www.oreilly.com/library/view/actionscript-the-definitive/1565928520/re134.html)) and `getBytesTotal` as the movie size ([reference](https://www.oreilly.com/library/view/actionscript-the-definitive/1565928520/re135.html)). The internal loader's byte counter is not sufficient proof of partial frame progress. Byte-call stack behavior was compared on JDK/native/Node; original loader/action integration and the partial total context were run on JDK with test-only Unsafe holders, not a real Applet or a historical Flash Player.

The original loader mutates its counters from a worker thread; serialization and safe publication of the complete snapshot with concurrent reload have not been established. The tests invoke the loader and action serially and do not establish Java-memory-model behavior. The context is bound to the `ScriptPlayer` and movie. Because `StopPlay` also calls `Sound.stop`, this narrow path refuses when the sound object's thread or mixer field is non-null; it does not silently cancel active audio. This field check is not proof of complete audio quiescence. A separate Ruffle two-frame wrapper runs the copied original stop prefix, confirming undefined return and a stopped timeline with the remainder of frame 1 executed. There is no movie playback, general object identity/scope or full MovieClip support. Continue AudioPlayer, active-sound semantics, loading/progress, AWT and SWF5 runtime; validate context lifetime independently.

```sh
python3 experiments/tools/flash5-root-bytes-jvm-oracle.py --magnolia /path/to/magnolia --swf /path/to/movie.swf
python3 experiments/tools/avm2-reordered-bodies-oracle.py --cache /path/to/reference-as3 --magnolia /path/to/magnolia
```

The archived Flash 5 reference at `/home/user/Flash-original-materials/flash5/FlashPla.exe` identifies itself as 5.0 r30 and is an x86 Windows PE executable, not Java bytecode. It has been inspected but not run; it cannot be loaded as a `.class`.
