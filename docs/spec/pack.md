# API Documentation

_Auto-generated from Magnolia source._

---

## Module: `lib/pack.oak`

- `std` · `import(...)`
- `fmt` · `import(...)`
- `fs` · `import(...)`
- `str` · `import(...)`
- `path` · `import(...)`
- `packUtils` · `import(...)`
- `transpile` · `import(...)`
- `default` — constant
- `append` — constant
- `slice` — constant
- `map` — constant
- `each` — constant
- `filter` — constant
- `merge` — constant
- `keys` — constant
- `printf` — constant
- `format` — constant
- `readFile` — constant
- `writeFile` — constant
- `statFile` — constant
- `listFiles` — constant
- `join` — constant
- `split` — constant
- `replace` — constant
- `startsWith?` — constant
- `trimStart` — constant
- `trimEnd` — constant
- `dir` — constant
- `resolve` — constant
- `base` — constant
### `requireOpt(flag, value, abort)`

### `buildArgs(entry, output, includes)`

### `windowsDrivePath?(part)`

> returns `:bool`

### `normalizeVFSTargetName(name)`

### `parseVFSIncludeSpec(spec)`

> returns `:list`

### `joinVFSPath(basePath, relPath)`

### `collectVFSFiles(includeSpecs, log, onError)`

- `Configured` · `?`
### `configure(config)`

### `pack()`

> returns `:object`

### `_vfsProblem(files)`

> returns `:string`

### `_packStaged(config, staging, interpreter, vfsData, log)`

> returns `:object`

### `run(config)`

## Module: `ast-transform`

### `wrapBlock(nodes)`

> returns `:object`

### `wrapModule(block)`

> returns `:object`

### `formatIdentForWeb(name, key)`

> returns `:string`

### `formatIdentForOak(name)`

> returns `:string`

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

## Module: `comptime`

### `_keep(node, patch)`

### `isLit(n)`

### `litOf(v)`

> returns `:object`

### `foldBinary(node, box)`

### `foldUnary(node, box)`

### `foldNode(node, box)`

> returns `?`

### `fold(ast)`

### `specializeNode(node, table, box)`

> returns `?`

### `specialize(ast, table)`

### `countNodes(node, box)`

> returns `?`

### `cs foldStats(ast)`

> returns `:object`

## Module: `fmt`

### `format(raw, values...)`

### `printf(raw, values...)`

## Module: `fs`

- `ReadBufSize` · `1048576`
### `readFileSync(path)`

> returns `?`

### `readFileAsync(path, withFile)`

### `readFile(path, withFile)`

### `writeFileSyncWithFlag(path, file, flag)`

> returns `?`

### `writeFileAsyncWithFlag(path, file, flag, withEnd)`

### `writeFile(path, file, withEnd)`

### `appendFile(path, file, withEnd)`

### `makeDir(path)`

> returns `?`

### `renameFile(src, dst)`

> returns `?`

### `statFileSync(path)`

> returns `?`

### `statFileAsync(path, withStat)`

### `statFile(path, withStat)`

### `listFilesSync(path)`

> returns `?`

### `listFilesAsync(path, withFiles)`

### `listFiles(path, withFiles)`

### `readFiles(paths)`

### `readFilesConcurrent(paths, maxOpen)`

### `writeFiles(pairs)`

### `statFiles(paths)`

## Module: `hints`

- `syntax` · `import(...)`
- `subr` · `import(...)`
- `CANON` · `{13 entries}`
- `DUNDER` · `{29 entries}`
- `DEPTH_REPORT_CAP` · `5`
### `openTok?(t)`

> returns `:bool`

### `closeTok?(t)`

> returns `:bool`

### `exprTok?(t)`

> returns `:bool`

### `hint(rule, tok, message, replacement)`

> returns `:object`

### `srcSlice(source, fromOff, toOff)`

### `cs mkHint(rule, tok, message, replacement)`

> returns `:object`

### `mkHintSpan(rule, tok, endTok, endAdj, message, replacement)`

### `matchOpen(toks, i)`

### `matchClose(toks, i)`

### `cs segments(toks, from, to)`

> returns `:object`

### `nextReal(toks, i, n)`

### `backMatch(toks, i)`

### `prevReal(toks, i)`

### `stmtNl?(toks, k)`

> returns `:bool`

### `armHead?(toks, i, n)`

### `blockHasArrow?(toks, i, to)`

### `srcSlice(source, fromOff, toOff)`

### `ruleFnBrace(toks, source, n, i)`

### `ruleIf(toks, source, n, i)`

### `ruleFlatMap(toks, source, n, i)`

- `PIPE_CALLS` · `[12 items]`
- `ALNUM_CHARS` · `'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ01234...'`
### `rulePipeWith(toks, source, n, i, P)`

### `depthIn(toks, from, k)`

> returns `:int`

### `lambdaEnd(toks, n, start)`

### `lambdaLineEnd(toks, n, k, d)`

### `ruleImportDestructure(toks, source, n, i)`

### `ruleUnusedParams(toks, source, n, i, P)`

### `ruleFnClass(toks, source, n, i, P)`

### `rnext(toks, n, k)`

> returns `:int`

### `rprev(toks, k)`

> returns `:int`

### `wordy?(s, j)`

> returns `:bool`

### `ruleAtomCmp(toks, source, n, i)`

### `ruleArmChain(toks, source, n, i, P)`

### `lineIndent(source, off)`

### `lineRest(source, off)`

### `bindsSpan?(toks, from, to)`

### `simpleSpan?(toks, from, to)`

> returns `:bool`

### `ifLevel(toks, source, n, i)`

> returns `?`

### `levelUses(lv, chainLast?)`

### `foldTarget(lv, t, seen?)`

### `chainable?(toks, source, n, lv)`

### `ruleIfFold(toks, source, n, i)`

> returns `?`

- `CONT_OPS` · `[21 items]`
- `OPLEN` · `{10 entries}`
- `LINE_MAX` · `100`
### `ruleLineLen(toks, source, n)`

### `ruleDeclIntoIf(toks, source, n, i, P)`

### `joinParts(parts)`

### `joinInScope?(toks, n)`

### `ruleJoinFold(toks, source, n, i)`

### `checkTokens(toks, source, allowRaw, n, walk?)`

### `widenArmDelete(source, h)`

### `ruleNullArm(toks, offs, n, P)`

### `pieceHints(toks, source, offs, n, existingHints)`

### `collectDefs(toks)`

### `ruleImportPosFor(toks, source)`

### `ruleImportPos(toks, source, n)`

### `checkFile(path, allowRaw, walk?)`

> returns `:object`

### `lineRule(ls, acc)`

### `cs fixSource(source, hints)`

> returns `:object`

## Module: `math`

### `hypot(x0, y0, x1, y1)`

### `scale(x, a, b, c, d)`

### `bearing(x, y, d, t)`

### `orient(x0, y0, x1, y1)`

### `sum(xs...)`

### `prod(xs...)`

### `min(xs...)`

### `max(xs...)`

### `clamp(x, a, b)`

### `mean(xs)`

### `median(xs)`

### `stddev(xs)`

### `round(n, decimals)`

### `floor(n)`

### `ceil(n)`

- `__math_builtin_sin` — constant
- `__math_builtin_cos` — constant
- `__math_builtin_tan` — constant
- `__math_builtin_asin` — constant
- `__math_builtin_acos` — constant
- `__math_builtin_atan` — constant
- `__math_builtin_pow` — constant
- `__math_builtin_log` — constant
- `sin` — constant
- `cos` — constant
- `tan` — constant
- `asin` — constant
- `acos` — constant
- `atan` — constant
- `pow` — constant
- `log` — constant
## Module: `math-base`

- `Pi` · `3.141592653589793`
- `E` · `2.718281828459045`
### `sign(n)`

> returns `:int`

### `abs(n)`

### `sqrt(n)`

## Module: `math-geo`

### `hypot(x0, y0, x1, y1)`

### `scale(x, a, b, c, d)`

### `bearing(x, y, d, t)`

> returns `:list`

### `orient(x0, y0, x1, y1)`

> returns `:int`

## Module: `math-stats`

### `sum(xs...)`

### `prod(xs...)`

### `min(xs...)`

### `max(xs...)`

### `clamp(x, a, b)`

### `mean(xs)`

> returns `?`

### `median(xs)`

> returns `?`

### `stddev(xs)`

### `pbatchMean(datasets)`

### `pbatchStddev(datasets)`

### `round(n, decimals)`

## Module: `msgpack`

- `_bytes` · `import(...)`
### `bytes(parts)`

### `packet(data)`

### `fromPacket(parts)`

### `cs Binary(data)`

> returns `:object`

### `binary?(value)`

> returns `:bool`

### `_encodeString(s)`

> returns `:atom`

### `_encodeBinary(data)`

> returns `:atom`

### `_encodeInt(n)`

> returns `:list`

### `_encodeList(xs)`

> returns `:atom`

### `_encodeObject(obj)`

> returns `:atom`

### `_encodeToPacket(value)`

### `_f64ToPacket(f)`

> returns `:list`

### `_f32ToPacket(f)`

> returns `:list`

### `_encodeFloat64(f)`

### `encodeFloat64(f)`

### `encodeFloat32(f)`

### `_readU8(pkt, i)`

### `_readU16(pkt, i)`

> returns `:bool`

### `_readU32(pkt, i)`

> returns `:bool`

### `_readI8(pkt, i)`

> returns `:atom`

### `_readI16(pkt, i)`

> returns `:atom`

### `_readI32(pkt, i)`

> returns `:atom`

### `_readBits64(pkt, i)`

### `_ieee754f64(bs)`

> returns `:float`

### `_ieee754f32(bs)`

> returns `:float`

### `_decode(pkt, i)`

> returns `:atom`

### `_decodeStr(pkt, i, n)`

> returns `:atom`

### `_decodeBin(pkt, i, n)`

> returns `:atom`

### `_decodeArray(pkt, i, n)`

### `_decodeMap(pkt, i, n)`

### `_slicePkt(pkt, a, b)`

### `parsePacket(pkt)`

> returns `:atom`

### `parse(data)`

### `serializeSafe(value)`

> returns `:atom`

### `serialize(value)`

### `serializePacket(value)`

> returns `:atom`

### `pbatchSerialize(values)`

### `pbatchParse(packets)`

## Module: `pack-utils`

- `MagicBytes` · `'oak �'`
- `MaxBundleSizeLen` · `24`
### `encodeBundleSize(bundleSize)`

### `packBundle(executable, oakBundle)`

- `VFSMagicBytes` · `'vfs    '`
- `MaxVFSSizeLen` · `24`
### `encodeVFSSize(vfsSize)`

### `serializeVFS(vfsFiles)`

> returns `:string`

### `deserializeVFS(vfsData)`

> returns `:object`

### `packBundleWithVFS(executable, oakBundle, vfsFiles)`

### `packBundleWithVFSData(executable, oakBundle, vfsData)`

### `extractVFSFromPacked(packedData)`

> returns `:object`

## Module: `path`

### `abs?(path)`

### `rel?(path)`

### `_lastSlash(path)`

> returns `:int`

### `dir(path)`

### `base(path)`

### `cut(path)`

> returns `:list`

### `clean(path)`

> returns `:string`

### `join(parts...)`

### `split(path)`

> returns `:list`

### `resolve(path, base)`

### `safeEntryName?(name)`

> returns `:bool`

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

## Module: `syntax`

## Module: `syntax-macros`

- `std` · `import(...)`
- `comptime` · `import(...)`
- `default` — constant
- `clone` — constant
- `map` — constant
- `filter` — constant
- `slice` — constant
- `string` — constant
- `range` — constant
- `each` — constant
- `contains?` — constant
- `keys` — constant
### `Macro(expand)`

> returns `:object`

### `macro?(x)`

> returns `:bool`

### `expandMacros(ast, macros)`

### `collectIdents(node, acc)`

### `collectBindings(node, acc)`

- `gensymCounter` · `0`
### `hygienize(expanded, callNode)`

### `renameIdents(node, renames)`

> returns `?`

### `anyParamMapped(params, renames)`

### `parseWithMacros(text, macros)`

### `macroDefs(ast)`

### `quote(src)`

### `quasiSubst(node, bindings)`

> returns `?`

### `quasi(template, bindings)`

## Module: `syntax-parse`

- `std` · `import(...)`
- `str` · `import(...)`
- `fmt` · `import(...)`
- `fromHex` — constant
- `slice` — constant
- `append` — constant
- `last` — constant
- `filter` — constant
- `map` — constant
- `each` — constant
- `strContains?` — constant
- `format` — constant
### `cloneNameSet(set)`

### `addPatternBindings(shadowed, node)`

> returns `:bool`

### `rewriteClassSugarAssignmentLeft(node, visibleFields, allFields, shadowed, selfName, isLocal)`

### `rewriteClassSugarNode(node, visibleFields, allFields, shadowed, selfName)`

### `classBodyFromAssignmentBlock(body, reservedNames)`

> returns `:list`

### `cs wrapBodyWithSelfVar(body, reservedNames)`

> returns `:object`

### `cs Parser(tokens)`

> returns `:object`

### `parse(text)`

### `parseTokens(tokens)`

## Module: `syntax-print`

- `std` · `import(...)`
- `str` · `import(...)`
- `math` · `import(...)`
- `fmt` · `import(...)`
- `default` — constant
- `range` — constant
- `take` — constant
- `first` — constant
- `each` — constant
- `map` — constant
- `cut` — constant
- `join` — constant
- `trimStart` — constant
- `trim` — constant
- `min` — constant
- `max` — constant
- `printf` — constant
### `cs Printer(tokens)`

> returns `:object`

### `print(text)`

## Module: `syntax-subrtopti`

- `syntax` · `import(...)`
- `EBUILTINS` · `{}`
### `calleeKnown?(cv, known, pieces)`

> returns `:bool`

### `_pieceName?(cv, pieces)`

> returns `:bool`

### `kindSeq(toks, from, to, k, out)`

### `shapeTok(toks, m, n)`

> returns `:string`

### `tKindHasValue?(t)`

> returns `:bool`

### `scanPatterns(toks, n, minLen, maxLen)`

- `UNSAFE` · `[4 items]`
- `MAX_SITES` · `48`
### `stmtNl?(toks, k)`

> returns `:bool`

- `DANGLERS` · `[26 items]`
- `UNIT_STARTS` · `[8 items]`
### `openTok?(t)`

> returns `:bool`

### `closeTok?(t)`

> returns `:bool`

### `topScopes(toks, n)`

### `scopeFor(scopes, k)`

### `nameTaken?(nm, scopes, pieces)`

### `importHeaderEnd(toks, n)`

### `lambdaParams(toks, from, to)`

### `windowUnsafe(toks, from, to, k)`

> returns `:bool`

### `endOffs(toks, source, n)`

### `srcOf(source, toks, offs, k)`

### `differingSlots(toks, source, offs, siteA, siteB, win, k, out)`

### `renderBody(toks, source, offs, site, win, slots, k, out)`

### `renderCalls(toks, source, offs, p, slots, name)`

### `rewrite(source, toks, offs, n, pieces)`

### `prevTok(toks, base, rel)`

> returns `?`

### `scanUseful(toks, base, win, paramRels, known, localFns, rel)`

> returns `:bool`

### `cs planToksCore(toks, source, offs, doRewrite)`

> returns `:object`

### `planToks(toks, source, offs)`

### `planToksReport(toks, source, offs)`

### `plan(source)`

## Module: `syntax-tokenize`

- `std` · `import(...)`
- `str` · `import(...)`
- `fmt` · `import(...)`
- `contains?` — constant
- `digit?` — constant
- `word?` — constant
- `space?` — constant
- `startsWith?` — constant
- `trimEnd` — constant
- `trim` — constant
- `format` — constant
### `shebang?(text)`

### `renderPos(pos)`

> returns `:string`

### `renderToken(token)`

### `cs Tokenizer(source)`

> returns `:object`

### `tokenize(text)`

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

## Module: `transpile`

- `std` · `import(...)`
- `fmt` · `import(...)`
- `transform` · `import(...)`
- `subr` · `import(...)`
- `hints` · `import(...)`
- `syntax` · `import(...)`
- `map` — constant
- `each` — constant
- `clone` — constant
- `merge` — constant
- `filter` — constant
- `reduce` — constant
- `printf` — constant
- `format` — constant
- `TranspileRegistry` · `[]`
- `TranspileConfig` · `{3 entries}`
### `configure(config)`

### `registerTranspiler(transpiler)`

### `clearTranspilers()`

> returns `:list`

### `applyTranspiler(node, transpiler)`

### `transpileNode(node)`

### `walkNode(node, visitor)`

### `_mkInt(pos, value)`

> returns `:object`

### `_mkFloat(pos, value)`

> returns `:object`

### `_mkBool(pos, value)`

> returns `:object`

### `_mkString(pos, value)`

> returns `:object`

### `_isConst?(n)`

> returns `:bool`

### `_isNum?(n)`

> returns `:bool`

### `_isInt?(n)`

### `optimizeConstants(node)`

### `removeDebugCalls(node)`

### `createTranspiler(visitor)`

> **thunk** returns `:function`

### `hintFixParse(text)`

> returns `:object`

### `hintFixParseEnabled(text)`

### `hintFix(text)`

