# Bounded RIFF/IFF chunk framing

`import('chunk-spans').header(data, position, limit, order)` reads an
8-byte chunk header using `:little` or `:big` for its unsigned length. On
success it returns `{type: :ok, tag, start, size, end, next}`, where `end` is
the exclusive payload end and `next` includes the word-alignment pad. Both
must fit inside the caller's enclosing `limit`.

If the header lies inside the limit but is not fully buffered, the result is
`{type: :need, bytes}`. A complete header may describe payload bytes not yet
present; streaming callers must check availability before reading them.
Malformed input, an invalid order, an out-of-range header or a payload/pad
outside the limit returns `{type: :error, code}`. The helper does not enforce
file type, inspect padding contents, reject duplicates or set overall resource
limits; those decisions belong to the caller. Consumers include the checked
PCM and IEEE WAV readers, the streaming AIFF probe, and the native GUI sound
WAV parser; each retains its own format rules and diagnostics.
