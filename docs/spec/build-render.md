# API Documentation

_Auto-generated from Magnolia source._

---

## Module: `lib/build-render.oak`

- `std` · `import(...)`
- `str` · `import(...)`
- `sort` · `import(...)`
- `fmt` · `import(...)`
- `hex` · `import(...)`
- `buildRenderNode` · `import(...)`
- `jsshake` · `import(...)`
- `map` — constant
- `reduce` — constant
- `append` — constant
- `keys` — constant
- `len` — constant
- `join` — constant
- `replace` — constant
- `sort!` — constant
- `format` — constant
### `_oakBytes(value)`

> returns `:string`

### `renderVfsOak(vfsFiles, encodeJSON)`

> returns `:string`

### `renderVfsJs(vfsFiles, encodeJSON)`

> returns `:string`

### `renderOakBundle(bundleNode, vfsFiles, encodeJSON, oakNativeRuntime, formatIdent, abort)`

> returns `:string`

### `renderJSBundle(bundleNode, vfsFiles, encodeJSON, oakJSRuntime, formatIdent, clone)`

> returns `:string`

### `renderBundle(bundleNode, target, renderOak, renderJS, renderWasm, renderAst, renderBin, renderDoc, renderTs, renderLua, renderJava, renderGo, renderNative, renderGraph, renderC)`

## Module: `build-jsshake`

- `DeclPrefixes` · `[6 items]`
### `_identStart?(c)`

> returns `:bool`

### `declName(line)`

> returns `?`

### `slice(s, a, b)`

### `splitChunks(runtime)`

### `shake(runtime, program)`

### `cs stats(runtime, program)`

> returns `:object`

## Module: `build-render-node`

- `std` · `import(...)`
- `str` · `import(...)`
- `sort` · `import(...)`
- `fmt` · `import(...)`
- `map` — constant
- `append` — constant
- `keys` — constant
- `len` — constant
- `join` — constant
- `replace` — constant
- `sort!` — constant
- `format` — constant
### `createRenderer(formatIdent, abort)`

### `makeRenderOakNode()`

### `renderOakNode(node)`

### `renderOakVal(v)`

> returns `:string`

## Module: `fmt`

### `format(raw, values...)`

### `printf(raw, values...)`

## Module: `hex`

- `_digits` · `'0123456789abcdef'`
- `_hexToNibble` · `{22 entries}`
### `hexEncodeNibble(n)`

### `hexDecodeNibble(c)`

### `hexDecodePair(s, i)`

> returns `?`

### `hexEncodeByte(b)`

### `hexToBytes(s)`

> returns `?`

### `bytesToHex(bytes)`

### `toHex(n)`

### `fromHex(s)`

## Module: `runtime`

### `err(message)`

> returns `:object`

### `sysInfo()`

### `goVersion()`

### `jitCompile(unit)`

### `jitCall(handle, args...)`

### `jitCallMany(handle, argLists)`

### `jitFree(handle)`

### `gc()`

### `mem()`

### `proc()`

### `runtimeLib()`

### `wasmCompile(module)`

### `wasmCall(inst, name, args...)`

### `wasmFree(module)`

### `wasmExports(module)`

### `wasmExportsDetail(module)`

### `wasmInstantiate(module, hosts)`

### `wasmFreeInstance(inst)`

### `wasmMemRead(inst, addr, n)`

### `wasmMemWrite(inst, addr, bytes)`

### `wasmGlobalRead(inst, name)`

### `wasmState()`

### `sockets()`

### `websockets()`

### `channels()`

### `files()`

### `wasmModules()`

### `cs closeAll()`

> returns `:object`

## Module: `sort`

### `sort!(xs, pred)`

### `_quicksort!(xs, vpred)`

### `sort(xs, pred)`

### `_mergeSorted(a, b, pred)`

### `psort(xs, pred)`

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

## Module: `thread`

### `spawn(fnToRun, args...)`

### `makeChannel(size)`

### `send(ch, value, callback)`

### `recv(ch, callback)`

### `close(_ch)`

> returns `?`

### `Mutex()`

> returns `:object`

### `cs Semaphore(n)`

> returns `:object`

### `WaitGroup()`

> returns `:object`

### `cs Future(fnToRun)`

> returns `:object`

### `cs Pool(numWorkers)`

> returns `:object`

### `parallel(fns)`

### `pmap(list, fnToRun)`

### `pmapConcurrent(list, fnToRun, maxConcurrent)`

### `pmapWithPool(list, fnToRun, pool)`

### `race(fns)`

### `pipeline(input, stages...)`

### `retry(fnToRun, maxAttempts)`

### `debounce(fnToRun, waitTime)`

> **thunk** returns `:function`

### `throttle(fnToRun, waitTime)`

> **thunk** returns `:function`

### `cs AtomicReference(initial)`

> returns `:object`

### `cs CountDownLatch(count)`

> returns `:object`

### `ReadWriteLock()`

> returns `:object`

### `cs CompletableFuture(fnToRun)`

> returns `:object`

### `CompletableFutureAllOf(cfs)`

### `CompletableFutureAnyOf(cfs)`

### `cs ThreadLocal(fnToInit)`

> returns `:object`

### `Exchanger()`

> returns `:object`

### `ScheduledExecutor()`

> returns `:object`

### `CompletionService()`

> returns `:object`

### `cs CyclicBarrier(parties)`

> returns `:object`

### `Phaser()`

### `BlockingQueue(capacity)`

### `ForkJoinPool(numWorkers)`

### `ReentrantLock()`

> returns `:object`

### `ConcurrentHashMap()`

### `CopyOnWrite()`

> returns `:object`

### `cs AtomicInteger(initial)`

> returns `:object`

### `cs AtomicLong(initial)`

> returns `:object`

### `cs AtomicBoolean(initial)`

> returns `:object`

### `DelayQueue()`

> returns `:object`

### `SynchronousQueue()`

> returns `:object`

### `cs TimeUnit(nanosPerUnit)`

> returns `:object`

### `TimeUnitNANOS()`

### `TimeUnitMICROS()`

### `TimeUnitMILLIS()`

### `TimeUnitSECONDS()`

### `TimeUnitMINUTES()`

### `TimeUnitHOURS()`

### `TimeUnitDAYS()`

