# MessagePack Library (msgpack)

## Overview

`libmsgpack` encodes Oak values into MessagePack wire bytes.

MessagePack is a compact binary serialization format that is similar to JSON in
structure but smaller and faster to parse on many workloads. Instead of text,
it uses byte tags and packed payloads.

This module is focused on serialization output, either as:

- a byte string (for files/sockets)
- a packet list (`[0..255]` integers) for inspection or transport adapters

## Import

```oak
msgpack := import('msgpack')
{ serialize: serialize, serializePacket: serializePacket } := import('msgpack')
```

## Functions

### `serializeSafe(value)`

Encodes `value` and returns a MessagePack byte string.

Returns `:error` when the value cannot be encoded by this implementation.

### `serialize(value)`

Encodes `value` and returns a MessagePack byte string.

If the value is unsupported, this falls back to MessagePack `nil` (`0xC0`).

### `serializePacket(value)`

Encodes `value` and returns a list of bytes (`[int]`) instead of a string.

Returns `:error` for unsupported values.

### `packet(byteString)`

Converts a byte string to a byte list.

### `fromPacket(parts)`

Converts a byte list to a byte string.

### `Binary(data)`

Wraps a byte string so it is encoded using MessagePack `bin` family (`bin8`,
`bin16`, `bin32`) instead of UTF-8 string tags.

### `binary?(value)`

Returns true when `value` is a `Binary(...)` wrapper object.

### Opt-in bit-preserving IEEE payloads

`Float32Bits(value)` and `Float64Bits(value)` wrap a validated JVM-compatible
[`ieee754.f32` or `ieee754.f64`](ieee754.md) value. Use
`serializeFloatBits(value)` or `serializePacketFloatBits(value)` to encode
these explicit wrappers as MessagePack float32/float64, including their exact
negative-zero and NaN payload bits. These serializers validate borrowed
values again and return `:error` for malformed wrappers, including nested ones.
The ordinary `serialize` and `serializePacket` APIs remain unchanged and treat
the new wrappers as maps.

`parseFloatBits(data)` and `parsePacketFloatBits(packet)` return these
wrappers for float32/float64 **values**, including inside arrays and maps.
They compose with the existing `Int64`/`UInt64` wrappers. Map keys retain the
legacy stringification behavior, so they do not preserve float payloads.
Like the existing parser, these APIs decode one value, accept trailing bytes,
and are not strict or resource-bounded untrusted-input validators; the new
float payloads themselves are checked for length and valid byte values.
In the opt-in serializers, object keys `__msgpack_f32__` and
`__msgpack_f64__` are reserved wrapper markers.

```oak
fp := import('ieee754')
value := fp.f64(0x7FF80042, 0x12345678) // a NaN with a payload
raw := msgpack.serializeFloatBits(msgpack.Float64Bits(value))
restored := msgpack.parseFloatBits(raw)
restored.value // exactly {jvmDouble: true, hi: 0x7FF80042, lo: 0x12345678}
```

### `Int64(value)` and `UInt64(value)`

Explicitly wrap a valid [`int64.long`](int64.md) two-limb value for the
MessagePack `int64` (`0xD3`) or `uint64` (`0xCF`) wire type. Both wrappers
borrow the value and return `:error` for invalid limbs; serialization validates
the value again. `int64?(value)` and `uint64?(value)` identify the wrappers.
The markers `__msgpack_i64__` and `__msgpack_u64__` are reserved for these
wrappers. An unwrapped `int64.long` object continues to encode as a map.
The eight-byte payload shares the validated big-endian
[`int64-bytes`](int64-bytes.md) codec with NIO's explicit network-order long
methods; tags and wrapper semantics remain MessagePack-specific.

`parse` and `parsePacket` return these wrappers for `0xD3` and `0xCF`, even
when the value fits in a smaller number; access the exact limbs as `.value`.
For unsigned values with the top bit set, the signed `hi` limb is negative;
use `int64.cmpUnsigned` for unsigned ordering. `int64.toText` is signed, not
an unsigned decimal formatter. No JS `Number` conversion is needed.

### `parse(data)` and `parsePacket(bytes)`

Decode one supported MessagePack value from a byte string or byte list, or
return `:error` for malformed/truncated input. These functions decode the
first value and do not reject trailing bytes.

## Supported Value Types

- `?` -> `nil`
- `bool` -> `true` / `false`
- `int` -> fixint/int8/int16/int32/uint8/uint16/uint32
- `Int64(value)` / `UInt64(value)` -> exact int64 / uint64
- `float` -> float64; `encodeFloat32` explicitly emits float32
- `string` -> fixstr/str8/str16/str32
- `atom` -> encoded as string
- `list` -> fixarray/array16/array32
- `object` -> fixmap/map16/map32 (keys encoded as strings)
- `Binary(data)` -> bin8/bin16/bin32

## Current Limitations

- Ordinary Oak integers use the signed 32-bit / unsigned 32-bit range;
  exact 64-bit values require explicit wrappers.
- MessagePack integer map keys are not preserved as typed keys; Oak object
  keys are strings.
- Map/object key order is not guaranteed.
- Host floats cannot guarantee NaN payload or negative-zero wire identity.
- Extension types are not implemented; this is not a full MessagePack profile.

## Examples

### Basic serialization

```oak
msgpack := import('msgpack')

raw := msgpack.serialize({ kind: 'ping', id: 7, ok: true })
packet := msgpack.packet(raw)

// packet starts with a map header and can be sent over sockets/files
```

### Binary payload packet

```oak
msgpack := import('msgpack')

payload := '\x01\x02\x03\x04'
wrapped := msgpack.Binary(payload)

bytes := msgpack.serializePacket({ type: 'blob', data: wrapped })
```

### Exact integers beyond JavaScript's safe range

```oak
msgpack := import('msgpack')
int64 := import('int64')

// 2^53 + 1, represented by signed high and unsigned low limbs.
value := int64.long(2097152, 1)
raw := msgpack.serialize({id: msgpack.Int64(value)})
restored := msgpack.parse(raw)
int64.toText(restored.id.value) // => '9007199254740993'
```

The wrapped value uses nine wire bytes including its type tag. The unwrapped
record above remains a map (22 bytes in this example), not a MessagePack
integer. The two encodings have different types and are not interchangeable.

### Safe mode vs fallback mode

```oak
msgpack := import('msgpack')

msgpack.serializeSafe(fn() 0) // => :error
msgpack.serialize(fn() 0)     // => byte string [0xC0]
```

## Parallel Batch Operations

### `pbatchSerialize(values)`

Serializes a list of values into MessagePack byte strings in parallel.

```oak
msgpack.pbatchSerialize([{a: 1}, {b: 2}, 'hello'])
```

### `pbatchParse(packets)`

Parses multiple MessagePack byte strings in parallel.

```oak
msgpack.pbatchParse([packed1, packed2])
// => [value1, value2]
```
