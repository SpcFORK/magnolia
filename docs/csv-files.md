# CSV files and checked records

Checked CSV file loading is part of `data.CSV` and `import('data-csv')`.
Existing string parsing remains unchanged.

```oak
csv := import('data').CSV
schema := { name: [:string, :required], city: [:string, :required] }
result := csv.loadChecked('people.csv', schema) // or pass a VFS as third argument
if result.type = :ok -> result.value |> import('std').each(fn(row) {
    if row.type = :ok -> print(row.value.name)
})
```

`loadChecked(path, schema, vfs?)` reads once using the bounded foreign file
reader and the CSV parser with its **default** delimiter and parsing options.
The optional reader may be a VFS object or a synchronous `readFile(path)`
function. In Virtual code, pass `vfs.readFile` directly: Virtual bridges guest
callbacks passed as arguments but not those nested inside objects. The first row supplies headers.
Headers must be 1–256 unique nonempty strings; `__proto__` is not a
supported header. A missing file, invalid VFS, size-limit failure, missing
header, or invalid header returns an outer error. Otherwise the outer result
is `{type: :ok, value: [...]}`: each entry is an independent validation result
in data-row order. A row whose field count differs from the header yields a
`:csv_files` error entry; other rows are converted to objects and individually
validated, with `:validation` errors retained. One invalid row does not prevent
later rows from being checked. A header-only file returns an empty list and
therefore does **not** validate the schema. Fields remain strings; no number,
date, whitespace, or boolean coercion occurs. Schema defaults and extra-field
handling follow [`validate`](builtin-macros.md#validatevalue-schema).

This uses the existing permissive `data-csv` parser, not a strict RFC validator
or a hostile-input security boundary. It may accept malformed syntax; quoting,
newlines, and empty rows have that parser's existing behavior. There is no
custom delimiter option in this adapter. `foreign` caps file reads at 1 MiB,
but its VFS must bound its own allocation and neither this cap nor the header
limit bounds all parser CPU or memory. Paths and filesystem permissions follow
the host/VFS; see [foreign imports](foreign-imports.md). All data is read and
parsed in memory. Avoid using this module in startup/frame-critical code
without measuring its parser and macro dependency costs.

`test/csv-files.integration.oak` exercises interpreter, direct bytecode and
selected generated MGB, JavaScript, Go and C bundles with a deterministic VFS.
Host reads and the size limit are covered by `TestCSVFilesHostAndBoundaries`.
The generated JS fixture is also exercised in a Node VM context without
Node globals; this is not an actual browser. These checks do not imply backend
parity for all CSV inputs.
