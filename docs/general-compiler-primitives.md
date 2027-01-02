# Reusable compiler and analysis primitives

These Oak modules extract reusable mechanisms, including some first developed
for the bounded Java pipeline, without turning JVM-specific rules into a
purported general virtual machine.

- `instruction-layout.layout(widths, maxBytes)` computes byte offsets for
  fixed-width instructions; `slots(widths, maxBytes)` also accepts zero-width
  entries for labels or directives. `relative(table, from, target, origin, min,
  max)` resolves signed, slot-indexed branches from either the source slot's
  start or end. Pass the unmodified successful result of `layout` or `slots`: `relative`
  checks only the shape and entries it accesses, not the full integrity of a
  fabricated or mutated table. Callers encode operands and define their own
  instruction widths, limits and semantics. It does not widen branches or
  validate bytecode. Layout is capped at 65,536 instructions and 1 MiB.
- `intern-pool.open(capacity, firstIndex)` creates a bounded, insertion-ordered
  pool. `intern(key, value)` keeps the first value for a string key and returns
  its stable numeric index; `lookup` probes a key without inserting (`:missing`
  means absent), and `get`, `size` and `snapshot` provide access by index.
  Keys must be at most 131,072 bytes and contain no NUL. A snapshot copies the
  list but not its values; callers must not mutate borrowed values unexpectedly.
- `fifo-worklist.create()` creates a FIFO for arbitrary borrowed values. It
  retains duplicate offers and their order, including `?`; use `pending?` or
  `size` to distinguish an empty queue. Consumed storage is periodically
  compacted instead of retaining the entire traversal history. It does not
  impose a queue or work limit, clone values, deduplicate, or guarantee
  convergence; those policies remain the caller's responsibility.
- `index-worklist.once(capacity)` creates a bounded FIFO for dense integer graph
  indices. `offer` enqueues an index only on its first insertion, `pending?`
  reports work, and `take` removes the next index or returns `?` when empty.
  It is for reachability or immutable first-discovery facts, **not** a
  fixed-point solver that must revisit nodes after a state changes.
  `repeating(capacity)` is a separate bounded ring FIFO that coalesces pending
  duplicates but allows a node to be offered after removal. Clients must bound
  analysis steps and ensure convergence; it is not equivalent to queues where
  duplicate pending entries affect processing order or diagnostics.

The Java subset compiler uses the first two for its method layout and constant
pool. It emits bounded Applet and MIDlet lifecycle methods as real class bytes,
including the MIDlet `(Z)V` destroy callback. Access-flag checks group bit masks
before comparison: malformed main and unsupported instance declarations that
were previously accepted by mistake are now rejected. This subset is not a
full Java compiler. Magnolia's experimental native IR compiler also uses the intern pool
for string and atom literals while its pool is private, avoiding repeated
linear searches. Once the mutable pool is exposed, it returns to the original
linear search so callers' mutations retain their prior semantics. NUL,
oversized and non-string keys and pool-capacity overflow also fall back to the
original behavior. Named-function resolution also uses the pool while its
first-match pair table is private. If that table escapes or an unsupported name
or capacity limit prevents complete indexing, lookups revert to the linear
scan. On a synthetic 1,500-declaration/1,500-call workload
(`bench/native-function-lookup.oak`), a local linear-versus-indexed run took
3.200 s versus 0.179 s of process CPU; complete IR from a 500-function run
matched byte-for-byte. A separate small-workload run (300 compilers with ten
functions each) used 0.353 s versus 0.366 s CPU, so the index has overhead and
is not a universal speedup. This optimizes IR construction, not native-code feature
coverage or execution. The generated-C renderer also uses the shared pool for
its private atom-name table, preserving first-occurrence IDs and atom discovery
through late module emission. NUL-containing and oversized names or a full
pool retain linear lookup; unusual non-string AST values disable the index so
legacy normalization cannot make it stale. This preserves emitted source, not
general generated-C correctness: embedded NUL in an atom still produces a raw
NUL in C source and is not claimed interoperable. Generated Go source instead
escapes non-ASCII literal bytes as well as controls, preserving arbitrary
binary data and UTF-8 text without emitting invalid Go source. The Magnolia bytecode compiler
also uses the pool during
whole-program compilation for typed string and atom constants, including MGB
and Virtual bytecode. It discards the index before returning its mutable state;
public incremental operations and unsupported keys retain the linear fallback.
Float and int64 constant handling is unchanged. Whole-program bytecode
compilation also uses a separate private intern index per lexical scope for
local-name resolution, restoring the parent index after nested functions.
Unsupported names or an incomplete index fall back to the original scan; all
indices are discarded before returning mutable compiler state. The public
incremental compiler remains linear. On a local 1,200-local declaration and
lookup microbenchmark, process CPU was 3.318 s before versus 0.235 s after;
bytecode, local tables and function templates matched a linear-reference
corpus, and a small MGB bundle and its output were byte-identical. This is
compile-time performance on that workload, not a runtime speed claim. The IEEE-754 library extracted
from the JVM is now also used by Magnolia's MessagePack codec and by the
common little-endian float encoder used by WAT and state serialization.
MessagePack now retains all 52 binary64 fraction bits, handles finite
subnormals and special values, and rounds binary32 to nearest-even; WAT f32
constants use that same rounding. For example, a MessagePack double one ULP
above 1 no longer decodes as 1, and WAT `f32.const 1.0000000894069672` emits
`01 00 80 3f` instead of the truncated `00 00 80 3f`. MessagePack returns
ordinary Oak floats, so NaN payloads and negative-zero round-trip identity are
not guaranteed. State retains its existing special-value tags and the byte
decoder's historical all-ones-exponent policy. Extreme finite exponents use
the shared converter; common exponents retain the existing scaling path. In
local synthetic runs, `bench/state-f64-subnormal.oak` decoded 1,000 minimum
subnormals in 1.967 s versus 0.256 s CPU; 5,000 ordinary-value decodes used
0.520 s versus 0.491 s. These are workload-specific measurements. A 4,096-value
binary32/binary64 encoder corpus matched independent JavaScript DataView bytes
in native and bytecode execution. MessagePack also supports explicit signed
and unsigned 64-bit wrappers using the shared JVM `int64` limbs. This avoids
JS Number precision loss without changing the encoding of unwrapped long
objects. An Oak-authored class returning 2^53 + 1 has been linked and executed
through the verifier, then serialized and restored through MessagePack. The
wire encoding and limb round trips matched 4,096 independent BigInt vectors
for each interpreter; see `docs/msgpack.md` for the wrapper and map-key limits.
A shared validated fixed-width long codec now feeds MessagePack and opt-in
NIO network-order access, so a JVM value can be transferred byte-for-byte
without passing through an imprecise host number. The same codec also supports
CRC-checked exact Ogg page granules, including the all-ones unknown sentinel;
the legacy PCM reader remains unchanged. Existing little-endian NIO and
ordinary MessagePack behavior remain separate; see `docs/int64-bytes.md` and
`docs/audio-ogg.md`. The generated-C backend now shares live captured bindings
through cells when either enclosing or nested code writes them, including
self-referential object initializers and later declarations. This fixes
complete little- and big-endian NIO long conformance on C; closure instances
keep separate cells, shadowing parameters remain local, and stable named
tail recursion remains optimized. Rebinding a recursive named function is
checked against the native interpreter; bytecode, JavaScript and Go currently
keep that self reference pinned to the earlier function instead.
NIO also transfers the JVM-derived `ieee754` float and double tags directly
in either byte order, retaining negative zero and NaN payload bits rather than
round-tripping through a host number. MessagePack's separate exact-float
profile likewise carries those tagged values recursively without changing its
ordinary serializers or decoders; a JVM NaN payload can flow through NIO and
MessagePack intact. See `docs/nio.md` and `docs/msgpack.md`.
The same long representation now powers a bounded unsigned/zigzag 64-bit
LEB128 primitive. State's opt-in exact wrapper writes the existing integer wire
tag, while WAT uses its shared padded signed encoder without changing output.
For example, JavaScript state decoding can now retain `9007199254740993`
rather than rounding it to `9007199254740992`; see `docs/state.md` for the
legacy reader, overlong input and resource limitations. The Java-derived
Unicode unit utilities also supply strict scalar-to-UTF-8 encoding for XML
character references and opt-in Unicode JSON, including surrogate pairs;
the existing binary-oriented JSON mode and JavaScript lexer's lone-surrogate
convention remain unchanged. The shared validator also admits bounded UTF-8
strings through opt-in ABC pool, signature and structure gates, and a separate
CWS entry point composes those gates with compressed SWF input. ABC method
bodies remain opaque and AVM2 is not executed. See `docs/json.md`,
`docs/unicode-units.md` and `docs/swf-as3-abc-pool-static.md` for limits.
A small MGB bundle was
byte-identical before and after indexing and executed as expected. A separate
fixture importing the `test` module produced no MGB output both before and
after the change; its cause remains unconfirmed, so that is not a passing
integration test. This does not establish that the experimental generated Wasm
VM executes compiled programs. The separate JVM
assembler uses zero-width slots for label positions,
falling back to its original layout path for inputs beyond the helper's caps so
its existing combined diagnostics are preserved. JVM encoding, limits,
descriptor checks and class validation remain Java-specific. The JVM stack-height verifier and Magnolia's JavaScript runtime tree-shaker use
the once-only worklist. The shaker falls back to its former FIFO for graphs
above the shared 65,536-chunk cap, retains declaration order and continues to
keep the full runtime for VFS bundles. The once-only worklist is built on the
shared FIFO. The JVM's mutable frame verifier uses that FIFO directly, keeping
every re-enqueue, its original FIFO order, exception-edge handling and scan
budget; the deduplicating `repeating` queue is deliberately not substituted.
The applet method linker also uses the same FIFO while retaining its own
method-identity deduplication and virtual-call discovery. Large stable class
member lists now use per-operation indexes backed by the shared intern pool;
small lists and unsupported keys retain linear lookup. The Applet linker,
MIDlet callback preflight and edited-Oak recompiler share that lookup. It keeps
first-match behavior. Internal indexes are per-operation; direct users of
`memberIndex` must keep the indexed list and names/descriptors stable.
`bench/jvm-member-link.oak` reproduces the synthetic many-method workload:
linking 1,500 reachable methods took 19.748 s versus 1.721 s of process CPU
in one local run, with the same output statistics. The 500-method/500-field
`bench/jvm-member-recompile.oak` workload took 1.028 s versus 0.161 s CPU. These
measurements stress lookup and do not represent all JVM programs.
A bounded selected
method can explicitly link up to four concrete instance callbacks before any
guest code executes. Retained calls use the same object and cumulative VM step
budget, with at most four calls including the initially selected method.
The MIDlet lifecycle uses this path to preflight its callbacks while
keeping its own class, resource and callback checks. Specialized paint,
constructor-only, direct-key and deferred MIDP linker profiles are explicitly
refused; they are not implied by the ordinary lifecycle. These helpers do not
provide a security boundary or complete bytecode verification.

`swf-tag-header.read(raw, cursor, stop)` decodes a bounded SWF short or
extended tag header and reports its code, declared size and payload start.
It checks header availability, not whether the payload fits or whether its
contents are valid. The FWS envelope scanner, AVM1 first-frame and root
timeline parsers and CWS AS3 inventory share the reader while retaining their
own bounds, budgets,
errors, nesting rules and execution/metadata policies. The AVM1 adapter keeps
its older fallback for direct calls outside the shared reader's contract.

The AVM2 ABC structural preflight composes its existing constant-pool and
method-signature gates using one freshly validated pool result, instead of
parsing that pool twice. The public signature gate still performs its own
validation; structural validation retains its boundary cross-check and nested
error messages. Its method-body bytes remain opaque: this is not an AVM2
verifier or execution support.

`zip-store.write(entries)` extracts the JAR rewriter's deterministic ZIP32
container encoding for other callers. Entries are `{name, bytes}` objects in
output order. It checks safe relative names of at most 1,024 bytes, duplicate
names, binary-string values, at most 4,096 entries, a 32 MiB per-entry limit and a 64 MiB archive
limit. Output uses STORED entries and fixed 1980-01-01 timestamps. It does not
compress, encrypt, preserve metadata, extract files, or write ZIP64, comments,
extra fields or the UTF-8 filename flag; names are written as supplied bytes.
The JAR layer still verifies original members, class sets and signatures before
repacking. The Oak test suite compares against a frozen, independently checked
archive and exercises the JAR reader and rewriter. It is not a complete ZIP
implementation.

The `Virtual-Bytecode.run` and `Virtual.runBytecode` default import resolver
also checks the host library registry, so programs can import shared primitives
such as `bounded-ranges` and `instruction-boundaries` without a bespoke
resolver. Generated bundles only contain modules included by the host build;
imports hidden inside evaluated strings are not discovered automatically. The
standalone `Virtual-Bytecode.runChunk` still requires an explicit `importFn`.

`zip-directory.findEnd(raw, maxComment)` locates a ZIP end record whose
comment reaches the end of the input, within the 64 MiB archive and 65,535-byte
comment bounds. It only locates a candidate; it does not validate directory
entries or make an archive safe. The applet and JAR class readers and the JAR
rewriter allow ZIP comments, while the MIDlet resource selector deliberately
retains its stricter no-comment policy. The locator checks the common
no-comment case directly; otherwise it searches backwards in windows of at
most 2,048 candidate offsets using `str.indexOf`, retaining the last candidate
whose comment reaches EOF. The windows bound temporary slices even when input
contains many false signatures. It does not replace directory validation: the
rewriter still checks member CRCs, class identities and signature policy
independently. On `bench/zip-directory-comments.oak` (`plain 5`, `dense 1`
and `empty 10000`), five maximum-length
plain-comment searches took 3.703 s versus 0.038 s of process CPU locally;
one dense-signature comment took 0.983 s versus 0.464 s, and 10,000 no-comment
lookups took 0.330 s versus 0.294 s. These are synthetic, workload-specific
measurements, not general speed guarantees. Class identity, member checksums,
resource limits and VM semantics remain in their respective layers.

The JAR manifest reader uses `str.split` and `std.loop` directly for physical
lines. It retains its 64 KiB input cap, 8,192-byte line limit after stripping
one trailing CR, and early termination at the first blank line or error. The
browser's plain-text preview uses `str.split` without stripping CR and retains
its 256-line limit, including empty and trailing lines. The former
`bounded-lines` module has been removed; callers must migrate to the standard
string and iteration APIs and enforce their own limits.


`unsigned-varint.read(raw, offset, width)` and `write(value, width)` handle
canonical unsigned LEB128 for widths from 1 through 32 bits. Reads return a
next offset and partial value even for truncation, overflow or noncanonical
input. Three AVM2 ABC preflight layers use it while retaining their own error
messages and profile checks. It does not parse ABC, verify opcodes, execute AVM2,
or handle signed LEB128. Some formats permit nonminimal encodings, so this is
not a drop-in replacement for every LEB128 reader. Its bounded writer now
uses Magnolia's existing `bytes.uvarint` encoder, and the WAT assembler uses
the same encoder for U32 fields. WAT retains its previous fallback for values
outside that range and its separate signed LEB128 encoding; this does not add
Wasm validation or change ABC's canonical-read policy. The bounded read
traversal is shared with `bytes.readBoundedUvarint` and the longer-value path
of `bytes.readUvarint`, which is used by Magnolia's state decoder. The latter
keeps its legacy unbounded, noncanonical-accepting arithmetic and fast paths,
but now returns its existing `uvarint past end of input` error when a
continuation is truncated. This is not a width or resource limit on state
inputs, nor does it make the state decoder a general untrusted-data validator.

`bounded-reachability` walks a caller-supplied stable string-keyed graph with
an exclusive depth bound. Equality targets prune nodes already visited at an
equal or shorter depth; depth-sensitive predicates retain distinct node/depth
pairs. It does not bound graph size, validate edges or define subtype rules.
Applet virtual-link resolution, JVM verifier subtype checks and JVM runtime
subtype checks share it; Builder and JAR Applet selection and MIDlet ancestor
checks also use the same bounded traversal. The verifier and Oak runtime share
`jvm-reference-subtype` for host types, array covariance and graph walking,
with caller-supplied accessors preserving their distinct class metadata. The
frame verifier retains its legacy traversal for negative or non-integer direct
calls. Each caller keeps its previous depth limit and host/array policies. A local
synthetic 15-level interface diamond took 1.030 s versus 0.093 s to link,
and, with the final depth-aware walker, 3.494 s versus 0.076 s of process
CPU time for linking plus the negative runtime interface check. Both return
the same result and guest step count. In a separate local run, 80 ordinary
Applet/paint compiles took 1.560 s versus 1.615 s. `bench/jvm-hierarchy.oak`
reproduces the synthetic link/runtime
workload. These are illustrative local measurements, not general performance
guarantees. The ordinary figures used the first shared linker;
runtime measurements additionally include the shared runtime traversal.
`bench/jvm-frame-hierarchy.oak` separately exercises the real long-frame
verifier: rejecting a mismatched return in a 15-level diamond used 3.171 s of
process CPU with the old verifier versus 0.041 s with the shared subtype
implementation, with the identical rejection. A separate 80-iteration
Applet/paint compile workload used 1.993 s versus 2.030 s CPU; the shared
machinery can add overhead on small inputs. These measurements stress
repeated graph paths rather than representing typical Java programs. A
38,096-case verifier comparison and 4,056 runtime subtype cases matched their
respective pre-change implementations; this is not a completeness proof.

AVM1 root, FWS and CWS tag walkers use the existing `std.loop` breaker instead of
allocating and traversing a full budget-sized `std.range` after parsing ends.
They retain their 10,000-step limits and existing failure diagnostics. The
Applet/JAR class and resource selectors use the same loop and stop only on
validation failure: finding the requested entry still checks later entries for
duplicate or unsafe names. This also feeds MIDlet local-resource loading. The
caller remains responsible for supplying a finite nonnegative limit; `std.loop`
also supports intentionally unbounded iteration. See the `std.loop` entry in
[the standard library reference](spec/std.md).

In local native-interpreter ablations, 50 malformed small CWS scans
(`bench/cws-early-exit.oak`) used 2.48 s CPU before and 0.036 s after. Ten
malformed selective JAR scans (`bench/jar-invalid-early-exit.oak`) used 2.33 s
before and 0.026 s after. One valid 4,100-tag scan (`bench/cws-full-scan.oak`)
used 0.172 s before and 0.188 s after. Five FWS scans of 32 tiny sprites
(`bench/fws-many-sprites.oak`) used 10.627 s CPU before and 0.035 s after.
Four valid 10,000-tag FWS scans (`bench/fws-full-budget.oak`) used 1.720 s
versus 1.749 s CPU. These are workload-specific measurements, not general
throughput guarantees.

`instruction-boundaries.build(offsets)` snapshots strictly increasing
instruction-start byte offsets and provides exact offset-to-index lookup.
It accepts up to 65,536 starts no greater than 1 MiB, rejecting duplicates,
negative, unordered or non-integer offsets. It neither computes branch origins
nor verifies instructions, and does not model zero-width labels. The JVM
lowerer uses it for branch and exception-handler targets, retaining its previous
map as a fallback for unusual direct callers outside the helper contract. AVM1
uses the same index for ActionRecord boundary checks and branch execution,
falling back to its previous linear search outside that contract. AVM1 keeps
its end-relative displacements, record and execution limits and diagnostics;
JVM target/handler validation and stack/frame verification remain separate.
This does not add AVM2 execution or complete JVM or AVM verification.

`std.reduceUntil(xs, seed, f)` is a general left-to-right fold with an
explicit early result, an index and support for lists and byte strings. Unlike
`comprehend(:try_reduce, ...)`, it does not require result objects or snapshot
its input. `bounded-ranges.partition` uses it to stop at the first invalid
field. `std.loop` now returns a breaker value even on its final finite
iteration; code that relied on the former `?` must ignore the value or break
with `?`. See [std](std.md) and [its reference](spec/std.md).

`bounded-ranges.end(start, length, limit)` checks a half-open range before
adding its endpoint. `partition` computes consecutive field starts and retains
the cursor and index of the first rejected field. Positions are capped at
2^53−1 and partitions at 4,096 fields; the helper does not read data or apply
format policy. The JVM instruction layout uses checked ends; the ZIP readers
use field partitioning, and the AVM1 tag reader uses a checked
payload end. Each caller retains its own diagnostics and format limits.

`compression-zlib.inflate(raw, expected, limit)` provides the shared bounded
zlib envelope around raw DEFLATE, rejecting preset dictionaries, trailing bytes,
incorrect output lengths and Adler-32 mismatches. `checksum-adler32` provides
one-shot and incremental checksums with bounded chunked iteration. The PNG
image decoder (including MIDlet resource preflight) and the CWS metadata gate
retain their own size limits, diagnostics and format policies. The shared
`checksum-crc32.update(state, raw)` accepts a previously finalized CRC-32/ISO-HDLC
value (initial state 0), so binary strings can be processed incrementally; the
one-shot `crc32(raw)` interface remains available. Its traversal uses a range
of at most 4,096 byte positions per chunk and a separate range with one entry
per chunk rather than a range for every byte of a ZIP member. It imposes no new
whole-input size limit. PNG checks each chunk's tag and data incrementally
without concatenating them, while ZIP/JAR read and write paths continue using
the same one-shot checksum and their existing limits and diagnostics. Adler-32 and
CRC-32 detect accidental corruption; neither authenticates content. In the
combined generated-C conformance sequence, PNG decoding reports an IHDR CRC
error after earlier Adler/zlib assertions; the same PNG decodes in isolation.
That divergence is tracked as a known C result, not a confirmed codec fix.
The broader `browser_jpeg` fixture also fails on generated C with `? is not a
function`; the same failure occurred in a binary built before the Huffman
integration. Its cause is unconfirmed, and that fixture is only run on native,
bytecode, JS and Go in CI. This is not a general archive extractor, Flash player
or complete image implementation.

`compression-huffman.canonicalFromLengths(lengths, symbols, maxBits, strict?)` and
`canonicalFromCounts(counts, symbols, strict?)` build width/code lookup tables with at
most 4,096 symbols and 24 bits per code. They do not read bits or determine
format validity. Strict mode rejects oversubscribed tables; incomplete tables
are accepted. DEFLATE preserves its existing permissive tree-building policy
and ignores out-of-range widths, while JPEG DHT retains its strict rejection,
format-specific count checks and diagnostics. The legacy DEFLATE private
builder remains as a fallback for inputs outside the shared helper contract.
`chunk-spans.header` applies checked half-open ranges to RIFF/IFF chunk
headers, payloads and word padding. It supports incomplete streaming buffers
without assuming the complete payload is present. The bounded AIFF streaming
probe and checked audio readers use this framing while retaining their own
limits, format rules and diagnostics; see `docs/audio-pcm-checked.md`.

The original frequency-tree `HUF1` text codec remains unchanged; canonical
construction is a separate API within the existing module.
JPEG pixel decoding is also reached through applet image preparation and MIDlet
resource preflight; this does not expand their image profiles or imply complete
JPEG support. The Oak tests include frozen pre-extraction tables, coefficient
and pixel output, malformed DHT diagnostics, and those applet/MIDlet paths.

`byte-spans.validate` checks an explicit byte range, and `readZero` reads a
bounded NUL-terminated byte string with caller-supplied byte limits. Scanning
uses a 64-byte first chunk followed by bounded 2,048-byte chunks, avoiding an
allocation for the entire range and stopping after the first chunk containing
an invalid byte or terminator. The existing one-megabyte cap and first-error
diagnostics are unchanged. In a native-interpreter run of
`bench/byte-spans-early-exit.oak` (100 early exits over 32 KiB inputs), CPU time
fell from about 35.0 s to 0.11 s; this is an ablation, not a general throughput
claim. Neither operation decodes Unicode or interprets file formats. AVM1 uses
it under its printable ASCII policy, while the ABC pool uses range validation
under its separate ASCII-only profile. The CWS metadata gate uses the terminator reader for opaque
DoABC name bytes, retaining its bounds and 16/46 version policy. This fixes
crashes in the former ABC string-pool counter and CWS name-scanning loop; it
does not add general ABC UTF-8 or AVM2 execution. A separate AVM1 timeline
callback now reads each sprite record correctly. An owned synthetic FWS5
fixture exercises the existing narrow first-frame gate end to end; it is not
the original movie or evidence of general SWF playback. The full synthetic
fixture passed native, bytecode, JS and Go; generated C failed with a runtime
`? is not a function` error. The cause is not yet established. The smaller
record-selector conformance case covers C but does not establish full-timeline
C support.

Existing shared pieces include `bytes` for byte order and bounded
readers, `int64` for exact limb arithmetic, `ieee754` for floating-point
representation, and `path.safeEntryName?` for archive entry validation.
The standalone Applet-to-Oak emitter includes the runtime's shared byte,
integer, IEEE, VM-library and bounded-subtype dependencies in isolated scopes.
WAT `i64.const` also uses the shared exact-limb integer parser, allowing
signed 64-bit values and unsigned 64-bit bit patterns without host-number
rounding; malformed or out-of-range literals are rejected. WAT float special
constants reuse the same exact limbs and JVM IEEE values to preserve NaN
payloads, infinity signs and decimal negative zero in Wasm binary output. The existing
runtime integrity check covers the included Applet implementations;
the reverse compiler still accepts only checked, same-layout method edits.
`test/applet-standalone-generalization.oak` exercises generation, archive
recovery and rejection of runtime edits. This packaging fix does not broaden
the supported JVM or MIDP profile.

Run `magnolia --no-hints -n test/main.oak java-generalization avm-generalization avm1-timeline cws-generalization zlib-generalization huffman-generalization native-pool-generalization c-atom-pool-generalization bytecode-pool-generalization jsshake-generalization wat-generalization state-varint-generalization crc32-generalization fifo-verifier-generalization instruction-boundaries byte-spans bounded-ranges zip-directory midp-generalization`
and repeat with `-b` for the Oak test suites. They use `test`, `Virtual` and
`debug`, with frozen
pre-extraction class bytes, diagnostics, and manifest and assembler corpora in
`test/fixtures/`. The Oak fixtures in `test/conformance/` additionally exercise
individual helpers across available backends; `jvm_assembler_slots` covers
label and signed-branch edges. These checks are not full Java or JVM conformance.

Generated C gives module globals with the same Oak name separate storage cells;
lookups and writes select the cell belonging to the function's module. Distinct
global names that sanitize to the same C identifier also get separate cells.
Builtin and higher-order-function shortcuts respect a module's own bindings
rather than bindings declared by another module. Name-based list-global fast
paths are disabled for shared or mangling-colliding names, since their proofs do
not distinguish those cells. `c_module_isolation` exercises imported mutable
bindings, closures, lists, builtin shadowing and repeated imports;
`c_global_mangling` checks distinct names with the same C spelling.
