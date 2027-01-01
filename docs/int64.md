# lib/int64

`lib/int64.oak` implements exact signed **64-bit integers** in Oak. It is a
general-purpose primitive: the JVM execution layer uses it for `long`
arithmetic, and any other Oak program can too. It depends on `libstd` only.

## What it represents

A value is a plain Oak object with the interchange shape shared with the
bounded JVM execution layer and its generated Java `WideLong`:

```oak
{jvmLong: true, hi: <signed int32>, lo: <unsigned int32>}
```

- `hi` is the signed high 32-bit limb (`-2147483648` … `2147483647`).
- `lo` is the unsigned low 32-bit limb (`0` … `4294967295`).

All arithmetic is limb-exact; no JS `Number` floats beyond the safe integer
range are ever involved.

## Exports

`u32(n)`, `s32(n)` — wrap any number into unsigned/signed 32-bit limb form.
`long?(v)` — predicate for the interchange shape.
`long(hi, lo)` — construct a value (limbs are normalized).
`parse(text, radix, unsigned?)` — parse up to 4,096 ASCII bytes in radix
2–36 into `{type: :ok, value: long}`; invalid digits, invalid radix or
out-of-range magnitudes return `{type: :error, message: ...}`. Signed mode
accepts `-2^63` through `2^63-1`; unsigned mode accepts `0` through `2^64-1`
and rejects a minus sign. Unsigned values above `2^63-1` retain their bits in
the same limbs; `toText` renders those limbs as a signed value. A leading plus
is accepted. Prefixes, whitespace, and digit separators are not accepted;
format adapters own those rules.
`add(a, b)`, `sub(a, b)`, `mul(a, b)` — wrapping two's-complement arithmetic
(`add`/`sub`/`mul` wrap modulo 2^64, matching the JVM).
`neg(a)` — two's-complement negation (`MIN_VALUE` wraps to itself).
`cmp(a, b)` — `-1`, `0` or `1`.
`and(a, b)`, `or(a, b)`, `xor(a, b)` — bitwise operators (limb-exact).
`shiftLeft(a, n)`, `shiftRightUnsigned(a, n)`, `shiftRightSigned(a, n)` —
shift count masked to its low six bits, as the JVM requires;
`shiftRightUnsigned` is logical, `shiftRightSigned` is arithmetic.
`divRem(a, b)` — truncated division, JVM sign rules; returns
`{type: :ok, quotient, remainder}` or `{type: :error, message: 'long division by zero'}`.
`MIN_VALUE / -1` wraps to `MIN_VALUE`.
`toText(value)` — decimal formatting without a 64-bit or floating-point
intermediate; at most twenty digits.

## Relationship to the JVM execution layer

`lib/applet-runtime.oak` owns the JVM-side policy: argument validation,
raising `java/lang/ArithmeticException` on division by zero, and the
`lshl`/`lshr`/`lushr` opcode dispatch. Static JVM `Long.parseLong` also
delegates to the shared signed radix parser, with catchable Java exceptions,
a bounded ASCII profile and per-character VM metering; see
[JVM VM libraries](jvm-vm-libraries.md). Generated standalone Oak inlines
the module and keeps the same behavior. Magnolia's MessagePack codec
also accepts explicit `msgpack.Int64(value)` and `msgpack.UInt64(value)`
wrappers. They serialize these limbs as MessagePack integers without a
JavaScript `Number` conversion; see [MessagePack](msgpack.md). NIO-style
buffers can also read and write the same values as little-endian or explicit
big-endian bytes. The shared fixed-width codec and its bounded reads are
described in [64-bit bytes](int64-bytes.md); see also [NIO](nio.md).
The opt-in JSON integer adapter shares the same limbs and
bounded decimal parser; see [JSON](json.md). State serialization and the WAT
assembler also share exact 64-bit varint primitives; see [State](state.md).

## Status and verification

- On 2026-11-16, during the extraction into this module, the multiply path
  was found to be **broken as it existed** in the unvetted in-tree addition:
  the 16-bit-limb schoolbook dropped the carry out of the high 16-bit digit
  (`a1*b0 + carry`) and packed the wrong limbs into the 64-bit result, so
  `lmul` produced garbage for essentially all non-trivial operands (a Python
  limb model of the original code was wrong on 20,000/20,000 random vectors).
  The fix is minimal (carry the limb, pack `[hi32, w2*65536 + w0]`) and is
  covered below.
- A Python model of this module's exact algorithms (limb ops, shift masking,
  truncated division, decimal formatting) was checked against
  arbitrary-precision arithmetic on ~30k generated vectors plus the edge set
  (`MIN_VALUE`, `MIN_VALUE/-1` wraps to `MIN_VALUE`, `MIN_VALUE/1`, sign-of-
  remainder = dividend sign): **zero mismatches**. This validates the limb
  algorithms as extracted, **not** a JDK oracle, **not** an Oak-executed test
  run, and **not** the frame gate's admission of these opcodes (the gate
  still does not admit them). It remains unvalidated assistance; the
  keep/revert decision in [docs/applet.md](docs/applet.md) and
  [applet.md](applet.md) still governs.

## Portability notes

- Operations have bounded work, but are not guaranteed constant-time;
  parsing and formatting in particular depend on input length and values.
  Limb arithmetic does not rely on host 64-bit integer precision.
- `divRem` is a bit-by-bit unsigned-magnitude algorithm (64 iterations);
  it is correct, not fast.
