# Fixed-width exact 64-bit byte interchange

`int64-bytes` converts the shared JVM-compatible `int64.long` limbs to and
from eight bytes without converting the complete value to a host number.
This supports signed two's-complement values and unsigned bit patterns alike.

```oak
i := import('int64')
wire := import('int64-bytes')
v := i.long(2097152, 1) // 9007199254740993
bytes := wire.write(v, :big).value // [0,32,0,0,0,0,0,1]
r := wire.read(bytes, 0, :big)
i.toText(r.value) // '9007199254740993'; r.next is 8
```

`write(value, order)` accepts `:big` or `:little` and returns
`{type: :ok, value: byteList}`. `read(packet, offset, order)` accepts a list
of integer bytes, validates the entire eight-byte span, and returns
`{type: :ok, value: long, next: offset + 8}`. Failure is
`{type: :error, code, next}` with `code` one of `:input`, `:offset`,
`:order`, `:truncated`, `:byte` or `:value` as applicable. Error `next` is the
provided offset for read errors and zero for write errors. Reads do not
modify the input. The API does not impose a global packet size limit; callers
own their input and resource limits.

MessagePack's explicit `Int64`/`UInt64` payloads and NIO's explicit
big-endian long operations share this codec. The original little-endian NIO
operations and ordinary MessagePack number behavior remain unchanged. The
MessagePack tag, signed/unsigned wrapper distinction, buffer state, and their
existing error contracts remain owned by those callers.
