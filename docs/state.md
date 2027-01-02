# State wire values

`state` serializes Magnolia values to a compact tagged byte list (`encode`)
or binary string (`encodeStr`) and reads them with `decode`. Existing wire
integers use tag `3`, followed by unsigned LEB128 of the zigzag-mapped signed
integer. Existing `encode` and `decode` retain their original in-memory types,
permissive varint behavior and other format semantics.

## Exact signed 64-bit values

`Int64(value)` explicitly wraps a valid [`int64.long`](int64.md) limb value;
`int64?(value)` identifies the wrapper. `encodeLongs` accepts these wrappers
at any nesting depth and emits the **same v1 integer tag and zigzag format**,
not a new wire type. `encodeLongsStr` returns a byte string. Invalid wrappers
produce a `{type: :error, error: ...}` object. Values are borrowed and checked
again when encoded. A raw limb object still encodes as an ordinary map.
Ordinary unwrapped Oak integers are handled by the original `encode`, so use a
wrapper whenever exactness beyond the host's integer precision matters.

`decodeLongs` reads every tag-3 integer as an `Int64` wrapper, including small
integers. It accepts overlong encodings within ten bytes, matching the legacy
reader's permissive policy, but rejects values or continuations beyond 64 bits.
Other tags use the existing decoder. Like `decode`, it reads one value and
ignores trailing input; list input uses the existing byte-list conversion.
These APIs do not make the legacy decoder a strict validator, impose global
input, nesting or allocation limits, or make older decoders exact on hosts
whose ordinary numbers cannot represent all 64-bit values. Apply suitable
bounds and validation to untrusted data.

```oak
state := import('state')
i64 := import('int64')
value := i64.long(2097152, 1) // 9007199254740993
wire := state.encodeLongs({id: state.Int64(value)})
restored := state.decodeLongs(wire)
i64.toText(restored.id.value) // '9007199254740993'
```

## Shared 64-bit varints

`int64-varint` is a separate bounded primitive, independent of the state
format. `write(long)` produces canonical unsigned LEB128 for the long's bit
pattern. `read(binaryString, offset, canonical?)` returns
`{type: :ok, value: long, next: offset}` or
`{type: :error, code: ..., next: offset}`; `canonical? = true` rejects
redundant zero groups, and false accepts them up to ten bytes. A truncated
input reports the end cursor; a malformed byte, overflow, or noncanonical
encoding reports the cursor immediately after the offending byte. Invalid
input/offset errors retain the supplied offset. No partial value is returned on
error. `zigzag` and `unzigzag` return result objects, and `writeSigned` /
`readSigned` combine them with unsigned LEB128. `signedPadded` returns the
ten-byte signed LEB representation used by WAT; it is deliberately not the
canonical unsigned/zigzag encoding. Encoders and decoders operate on limbs,
not host 64-bit numbers.
