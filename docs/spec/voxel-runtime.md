# API Documentation

_Auto-generated from Magnolia source._

---

## Module: `lib/voxel-runtime.oak`

- `std` · `import(...)`
- `str` · `import(...)`
### `__vxTruthy(v)`

> returns `:bool`

### `__vxAnd(a, b)`

> returns `:bool`

### `__vxOr(a, b)`

> returns `:bool`

### `__vxSignal?(v)`

> returns `:bool`

### `__vxSignalTag(v)`

### `__vxFunctionReturn(v)`

### `__vxModuleResult(v)`

### `__vxWhile(test, body)`

### `__vxFor(test, update, body)`

### `__vxTry(body, catcher)`

> returns `?`

### `_vxNumber?(v)`

> returns `:bool`

### `_vxInt32(v)`

### `_vxShiftCount(v)`

### `__vxBand(a, b)`

### `__vxBor(a, b)`

### `__vxBxor(a, b)`

### `__vxBnot(a)`

### `__vxShl(a, b)`

> returns `?`

### `__vxShr(a, b)`

> returns `?`

### `__vxUshr(a, b)`

> returns `?`

### `__vxConcat(segments...)`

### `__vxApply(callee, arguments)`

### `__vxCopy(value)`

### `__vxObject(pairs)`

### `_vxIndex(lenValue, key)`

### `__vxIndex(value, key)`

> returns `?`

- `VoxelListBoundMethods` · `[13 items]`
- `VoxelStringBoundMethods` · `[13 items]`
- `VoxelObjectBoundMethods` · `[7 items]`
### `_vxBoundMethod(value, key)`

> **thunk** returns `:function`

### `__vxGet(value, key)`

### `__vxSet(value, key, item)`

> returns `?`

### `_vxNumberString(value)`

> returns `:string`

### `_vxQuote(s)`

> returns `:string`

### `_vxVxon(value)`

### `__vxString(value)`

> returns `:string`

### `__vxAdd(a, b)`

### `__vxType(value)`

> returns `:string`

### `__vxSyscall(name, arguments)`

> returns `?`

### `_vxListInsert(receiver, index, value)`

### `_vxListIterate(receiver, name, callback, initial)`

### `_vxListInvoke(receiver, name, arguments)`

### `_vxStringInvoke(receiver, name, arguments)`

### `__vxInvoke(receiver, name, arguments)`

### `_vxRemoveAt(receiver, index)`

> returns `:object`

### `_vxFind(receiver, value, equality?)`

### `__vxInvokeMut(receiver, name, arguments)`

### `__vxIsType(value, name)`

### `__vxByte(value)`

> returns `:bool`

- `VoxelMetadata` · `[]`
### `_vxMetadata(value)`

### `_vxRegister(value, parents, descriptors)`

### `_vxLookup(value, key, depth)`

> returns `:object`

- `VoxelThisFrame` · `?`
### `__vxThis()`

> returns `?`

### `_vxCallWithThis(callee, receiver, arguments)`

### `_vxEnsureMetadata(value)`

### `_vxDescriptor(value, key, kind, depth)`

> returns `?`

### `__vxClass(name, parents, members)`

### `__vxNew(class, arguments)`

### `_vxInherits(value, target, depth)`

> returns `:bool`

### `__vxIs(value, target, recursive?)`

### `__vxSuperCall(class, arguments)`

> returns `?`

### `__vxSuperInvoke(class, name, arguments)`

> returns `?`

### `_vxOwnKeys(value)`

### `_vxSeenObject?(seen, value)`

### `_vxObjectKeys(value)`

### `_vxObjectInvoke(receiver, name, arguments)`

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

