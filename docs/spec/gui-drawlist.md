# API Documentation

_Auto-generated from Magnolia source._

---

## Module: `lib/gui-drawlist.oak`

- `std` · `import(...)`
- `surface` · `import(...)`
- `default` — constant
- `each` — constant
### `_validate(d, list)`

> returns `:object`

### `cs present(deps, window, drawList)`

### `presentGUI(gui, window, drawList)`

> returns `:object`

### `_presentGUI(gui, window, drawList)`

### `hash(drawList)`

## Module: `bytes`

- `std` · `import(...)`
- `str` · `import(...)`
- `fmt` · `import(...)`
### `_byteStr(blist)`

### `_u8(n)`

> returns `:list`

### `_u16LE(n)`

> returns `:list`

### `_u32LE(n)`

> returns `:list`

### `_i16LE(n)`

### `_i32LE(n)`

### `_u16BE(n)`

> returns `:list`

### `_u32BE(n)`

> returns `:list`

### `_i16BE(n)`

### `_i32BE(n)`

### `_readU8(s, off)`

### `_readI8(s, off)`

### `_readU16LE(s, off)`

### `_readI16LE(s, off)`

### `_readU32LE(s, off)`

### `_readI32LE(s, off)`

### `_readU16BE(s, off)`

### `_readI16BE(s, off)`

### `_readU32BE(s, off)`

### `_readI32BE(s, off)`

### `signed8(n)`

### `signed16(n)`

### `signed32(n)`

### `cs Reader(raw)`

> returns `:object`

### `at(raw, pos)`

> returns `:bool`

### `atChecked(raw, pos)`

> returns `:bool`

### `u16(raw, pos)`

### `u16Checked(raw, pos)`

### `u32(raw, pos)`

### `u32Checked(raw, pos)`

### `u16be(raw, pos)`

### `u16beChecked(raw, pos)`

### `u32be(raw, pos)`

### `u32beChecked(raw, pos)`

### `u8(n)`

### `le2(n)`

### `le4(n)`

### `be2(n)`

### `be4(n)`

### `cs primErr(message)`

> returns `:object`

### `byteStr(blist)`

### `strBytes(s)`

### `uvarint(n)`

### `readUvarint(s, off)`

### `zigzag(n)`

> returns `:int`

### `unzigzag(z)`

### `ivarint(n)`

### `readIvarint(s, off)`

### `f32Bits(f)`

> returns `:list`

- `Infinity` · `+Inf`
- `NegInfinity` — constant
- `NaN` — constant
### `f64Bits(f)`

> returns `:list`

### `f64FromBits(bytesIn)`

## Module: `fmt`

### `format(raw, values...)`

### `printf(raw, values...)`

## Module: `std`

### `identity(x)`

### `is(x)`

> **thunk** returns `:function`

### `constantly(x)`

> **thunk** returns `:function`

### `_baseIterator(v)`

> returns `:string`

### `_asPredicate(pred)`

> returns `:function`

### `default(x, base)`

- `_nToH` · `'0123456789abcdef'`
### `toHex(n)`

- `_hToN` · `{22 entries}`
### `fromHex(s)`

### `clamp(min, max, n, m)`

> returns `:list`

### `slice(xs, min, max)`

### `_oakSlice(xs, min, max)`

### `zeros(n)`

### `clone(x)`

> returns `:string`

### `range(start, end, step)`

> returns `:list`

### `reverse(xs)`

### `map(xs, f)`

### `each(xs, f)`

### `_filterObject(obj, f, keep)`

### `filter(xs, f)`

### `_filterSeq(xs, f)`

### `exclude(xs, f)`

### `_excludeSeq(xs, f)`

### `separate(xs, f)`

> returns `:list`

### `_separateSeq(xs, f)`

### `reduce(xs, seed, f)`

### `flatten(xs)`

### `compact(xs)`

### `some(xs, pred)`

### `every(xs, pred)`

### `append(xs, ys)`

### `join(xs, ys)`

### `zip(xs, ys, zipper)`

### `partition(xs, by)`

### `uniq(xs, pred)`

### `first(xs)`

### `last(xs)`

### `take(xs, n)`

### `takeLast(xs, n)`

### `find(xs, pred)`

### `rfind(xs, pred)`

### `indexOf(xs, x)`

### `rindexOf(xs, x)`

### `contains?(xs, x)`

> returns `:bool`

### `values(obj)`

### `entries(obj)`

### `fromEntries(entries)`

### `merge(os...)`

> returns `?`

### `omit(obj, ks...)`

### `pick(obj, ks...)`

### `once(f)`

> **thunk** returns `:function`

### `loop(max, f)`

### `aloop(max, f, done)`

### `serial(xs, f, done)`

### `parallel(xs, f, done)`

### `debounce(duration, firstCall, f)`

> **thunk** returns `:function`

### `stdin()`

### `println(xs...)`

- `__std_builtin_int` — constant
- `__std_builtin_float` — constant
- `__std_builtin_string` — constant
- `__std_builtin_type` — constant
- `__std_builtin_len` — constant
- `__std_builtin_char` — constant
- `__std_builtin_codepoint` — constant
- `__std_builtin_keys` — constant
- `__std_builtin_rand` — constant
- `__std_builtin_bits` — constant
- `__std_builtin_wait` — constant
- `__std_builtin_time` — constant
- `int` — constant
- `float` — constant
- `string` — constant
- `type` — constant
- `len` — constant
- `char` — constant
- `codepoint` — constant
- `keys` — constant
- `bits` — constant
- `rand` — constant
- `time` — constant
- `wait` — constant
- `__std_builtin_sin` — constant
- `__std_builtin_cos` — constant
- `sin` — constant
- `cos` — constant
### `error(message)`

> returns `:object`

### `flatMap(xs, f)`

### `groupBy(xs, f)`

### `distinct(xs)`

### `sorted(xs, comparator)`

### `drop(xs, n)`

### `dropWhile(xs, pred)`

### `takeWhile(xs, pred)`

### `window(xs, size, step)`

### `chunk(xs, size)`

### `count(xs, pred)`

### `anyMatch(xs, pred)`

### `allMatch(xs, pred)`

### `noneMatch(xs, pred)`

> returns `:bool`

### `_quickSort(xs, comparator, low, high)`

### `naturalOrder()`

> **thunk** returns `:function`

### `reverseOrder()`

> **thunk** returns `:function`

### `comparing(keyFn)`

> **thunk** returns `:function`

### `comparingDesc(keyFn)`

> **thunk** returns `:function`

### `thenComparing(primary, secondary)`

> **thunk** returns `:function`

### `nullsFirst(comparator)`

> **thunk** returns `:function`

### `nullsLast(comparator)`

> **thunk** returns `:function`

## Module: `str`

### `checkRange(lo, hi)`

> **thunk** returns `:function`

### `upper?(c)`

> returns `:bool`

### `lower?(c)`

> returns `:bool`

### `digit?(c)`

> returns `:bool`

### `space?(c)`

> returns `:bool`

### `letter?(c)`

> returns `:bool`

### `word?(c)`

> returns `:bool`

### `join(strings, joiner)`

### `_oakJoin(strings, joiner)`

> returns `:string`

### `startsWith?(s, prefix)`

### `endsWith?(s, suffix)`

### `_matchesAt?(s, substr, idx)`

> returns `:bool`

### `indexOf(s, substr)`

### `_oakIndexOf(s, substr)`

### `rindexOf(s, substr)`

### `contains?(s, substr)`

### `cut(s, sep)`

> returns `:list`

### `lower(s)`

### `upper(s)`

### `_replaceNonEmpty(s, old, new)`

### `replace(s, old, new)`

### `_oakReplace(s, old, new)`

### `_splitNonEmpty(s, sep)`

### `split(s, sep)`

### `_oakSplit(s, sep)`

### `_extend(pad, n)`

### `padStart(s, n, pad)`

### `padEnd(s, n, pad)`

### `_trimStartSpace(s)`

### `_trimStartNonEmpty(s, prefix)`

### `trimStart(s, prefix)`

### `_trimEndSpace(s)`

### `_trimEndNonEmpty(s, suffix)`

### `trimEnd(s, suffix)`

### `trim(s, part)`

### `htmlEncode(s)`

### `htmlDecode(s)`

## Module: `style-bake`

- `std` · `import(...)`
- `str` · `import(...)`
- `surface` · `import(...)`
- `_bytes` · `import(...)`
- `default` — constant
- `map` — constant
- `filter` — constant
- `each` — constant
- `keys` — constant
- `contains?` — constant
- `split` — constant
- `join` — constant
- `trim` — constant
- `startsWith?` — constant
- `containsStr?` — constant
- `sliceStr` — constant
### `_space(n)`

### `_parseColor(token)`

### `_parseIntSuffix(token, prefix)`

### `parseToken(token)`

> returns `:list`

### `_parseSized(t)`

> returns `?`

### `_applyEntry(props, entry)`

### `compileClassString(classStr)`

> returns `:object`

### `cs emptyTable()`

> returns `:object`

### `ensureClass(table, classStr)`

### `ensureProps(table, props)`

### `getStyle(table, styleId)`

> returns `:object`

### `_u8(n)`

### `_le2(n)`

### `_le4(n)`

### `_i32le(n)`

### `_propId(name)`

> returns `?`

### `encodeTable(table)`

### `decodeTable(bytes)`

> returns `:object`

### `collectClassesFromAst(node)`

### `collectCodepointsFromAst(node)`

## Module: `ui-core`

- `std` · `import(...)`
- `surface` · `import(...)`
- `styleBake` · `import(...)`
- `default` — constant
- `map` — constant
- `filter` — constant
- `each` — constant
- `clone` — constant
- `keys` — constant
- `reduce` — constant
- `LAYOUT_DIRTYING_SET` · `reduce(...)`
### `cs _defaultProps()`

> returns `:object`

### `_mergeProps(base, over)`

- `MEASURE_CACHE` · `{}`
- `MEASURE_CACHE_MAX` · `256`
### `_measureText(text, fontSize)`

### `cs createCore(options)`

> returns `:object`

### `_node(core, id)`

> returns `?`

### `_bumpEpoch(core)`

> returns `:object`

### `_resolveProps(core, node)`

### `createNode(core, kind)`

### `destroyNode(core, id)`

> returns `?`

### `insertBefore(core, parentId, childId, anchorId)`

Returns an `:ok` or `:error` result; see the tree invariants in
[ui-core](ui-core.md#insertbeforecore-parentid-childid-anchorid).

### `removeChild(core, parentId, childId)`

> returns `?`

### `setStyle(core, id, styleId)`

> returns `?`

### `setProp(core, id, propNameOrId, value)`

> returns `?`

### `setText(core, id, text)`

> returns `?`

### `replaceText(core, id, text)`

### `setFocus(core, id)`

> returns `:int`

### `setActive(core, id)`

> returns `:int`

### `loadStyles(core, table)`

> returns `:bool`

### `_layoutNode(core, node, x, y, availW, availH)`

> returns `:int`

### `_layoutChildren(core, node, props)`

> returns `:int`

### `layout(core)`

> returns `?`

### `_emitNode(core, node, list)`

### `draw(core)`

### `tick(core, dt)`

### `debugPause(core, on?)`

### `debugStep(core)`

> returns `:bool`

### `hitTest(core, x, y)`

### `applyOp(core, code, args)`

### `drawListHash(list)`

## Module: `ui-surface`

- `SURFACE_VERSION` · `1`
- `SCREEN_W` · `480`
- `SCREEN_H` · `272`
- `FIXED_DT` — constant
- `MAX_TREE_DEPTH` · `64`
- `ROOT_ID` · `1`
- `STYLE_ID_NONE` · `-1`
- `SIZE_FULL` · `-1`
- `ID_SLOT_BITS` · `20`
- `ID_SLOT_MASK` · `1048575`
- `NODE_TYPE` · `{3 entries}`
- `OP` · `{19 entries}`
- `PROP` · `{42 entries}`
- `LAYOUT_DIRTYING` · `[31 items]`
- `ENUMS` · `{8 entries}`
- `DRAW_OP` · `{5 entries}`
- `STYLE_MAGIC` · `1414745933`
- `STYLE_VERSION` · `1`
- `STYLE_HEADER_SIZE` · `8`
### `_byCode(table)`

- `OP_NAMES` · `_byCode(...)`
- `PROP_NAMES` · `_byCode(...)`
### `fingerprint()`

> returns `:string`

### `opName(code)`

### `propName(code)`

### `knownOp?(code)`

### `knownProp?(code)`

### `packId(slot, gen)`

### `unpackSlot(id)`

### `unpackGen(id)`

### `abgr(r, g, b, a)`

### `rgb(r, g, b)`

