# NIO-style exact long buffers

`nio.ByteBuffer` provides stateful, NIO-inspired byte storage. Its existing
typed operations use **little-endian** order; `order(:big)` is not currently
implemented, and the module does not implement the full Java NIO contract.

`putLong(value)` and `getLong()` write and read eight-byte two's-complement
values using the exact limb representation from [`int64`](int64.md). A
successful relative write returns the buffer and a successful read returns an
`int64.long` value; either advances the position by eight. For example:

```oak
nio := import('nio')
long := import('int64')
buf := nio.allocate(8)
buf.putLong(long.long(2097152, 1))
buf.flip()
long.toText(buf.getLong()) // '9007199254740993'
```

For network-order interoperability, `putLongBE(value)` and `getLongBE()`
perform the same bounded exact operation in **big-endian** order. Their
absolute counterparts are `putLongBEAbs(index, value)` and
`getLongBEAbs(index)`. They are explicit methods: they do not change
`order()`, and existing typed methods remain little-endian. This is not an
implementation of Java NIO's configurable byte order.

```oak
msgpack := import('msgpack')
buf := nio.allocate(8)
value := long.long(2097152, 1)
buf.putLongBE(value)
buf.toBytes() // [0, 32, 0, 0, 0, 0, 0, 1]
msgpack.serializePacket(msgpack.Int64(value)) // [211, 0, 32, 0, 0, 0, 0, 0, 1]
```

`putLongAbs(index, value)` and `getLongAbs(index)` use little-endian encoding but do
not change the buffer position or mark. A successful absolute write returns
the buffer. Both little- and big-endian long methods accept only valid `int64.long` values, require all
eight bytes to fit below the current limit and capacity, and return `?` on
failure without a partial write or position change. Untouched allocated bytes
read as zero through these methods. Existing buffer setters and the older
byte and typed operations retain their historical behavior, including their
more permissive bounds handling; the new checks do not make the entire module
Java NIO compliant.

## Exact IEEE bit patterns

`putFloatBits(value)` / `getFloatBits()` and
`putDoubleBits(value)` / `getDoubleBits()` transfer the JVM-compatible
[`ieee754`](ieee754.md) `f32` and `f64` tagged values in little-endian order.
They preserve raw bits, including signed zero, infinities, subnormals and NaN
payloads, without converting through an ordinary Oak float. The explicit
big-endian variants append `BE` to the name. Absolute variants append `Abs`
(or `BEAbs`) and do not change position or mark. Writes reject malformed or
wrong-width tags; each operation requires the complete four- or eight-byte
span below both limit and capacity, and fails with `?` without advancing or
partially writing. Unwritten storage reads as positive-zero bits. None of
these methods changes `order()`.

```oak
fp := import('ieee754')
buf := nio.allocate(8)
buf.putDoubleBitsBE(fp.f64(0x7FF80042, 0x12345678))
buf.getDoubleBitsBEAbs(0) // exact NaN payload, not a host NaN
```

The exact-long corpus has been checked on native, bytecode, JavaScript, Go
and generated C. Generated C previously failed when a buffer method captured
its own object before initialization; shared captured-binding cells now allow
the full little- and big-endian long conformance cases to pass.
