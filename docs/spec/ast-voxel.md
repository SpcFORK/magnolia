# API Documentation

_Auto-generated from Magnolia source._

---

## Module: `lib/ast-voxel.oak`

- `VoxelReserved` · `[42 items]`
- `OakReserved` · `[7 items]`
- `VoxelShrinkingMethods` · `[5 items]`
### `_tok()`

> returns `:object`

- `VoxelStrictTranspile` · `false`
- `VoxelDiagnostics` · `[]`
- `VoxelTempCounter` · `0`
### `takeDiagnostics()`

### `clearDiagnostics()`

> returns `:list`

### `setStrictTranspile(value)`

### `strictTranspile?()`

### `_diagnose(msg)`

### `freshTemp()`

> returns `:string`

### `withTok(node, tok)`

### `voxelNull()`

> returns `:object`

### `voxelBool(val)`

> returns `:object`

### `voxelNumber(val)`

> returns `:object`

### `voxelString(val)`

> returns `:object`

### `voxelIdentifier(name)`

> returns `:object`

### `voxelThis()`

> returns `:object`

### `voxelList(elems)`

> returns `:object`

### `voxelObject(entries)`

> returns `:object`

### `voxelObjectEntry(key, val, retain?)`

> returns `:object`

### `voxelByte(val)`

> returns `:object`

### `voxelBuffer(elems)`

> returns `:object`

### `voxelFunction(name, params, restIndex, body)`

> returns `:object`

### `voxelClass(name, extends, members)`

> returns `:object`

### `voxelClassMember(key, kind, val, retain?)`

> returns `:object`

### `voxelNew(target, args)`

> returns `:object`

### `voxelCall(callee, args)`

> returns `:object`

### `voxelSpread(argument)`

> returns `:object`

### `voxelIndex(object, index)`

> returns `:object`

### `voxelProperty(object, name)`

> returns `:object`

### `voxelSuperCall(args)`

> returns `:object`

### `voxelSuperMethod(name, args)`

> returns `:object`

### `voxelAssignment(op, target, val, local?)`

> returns `:object`

### `voxelUnary(op, right)`

> returns `:object`

### `voxelUpdate(op, prefix?, target)`

> returns `:object`

### `voxelBinary(op, left, right)`

> returns `:object`

### `voxelIs(left, typeName)`

> returns `:object`

### `voxelTernary(cond, consequent, alternate)`

> returns `:object`

### `voxelSyscall(name, args)`

> returns `:object`

### `voxelMacro(name, arg)`

> returns `:object`

### `voxelEnumRef(enumName, entry, module, val)`

> returns `:object`

### `voxelImport(location, alias, stdlib?)`

> returns `:object`

### `voxelReturn(val)`

> returns `:object`

### `voxelIf(cond, consequent, alternate)`

> returns `:object`

### `voxelWhile(cond, body)`

> returns `:object`

### `voxelFor(init, cond, step, body)`

> returns `:object`

### `voxelThrow(val)`

> returns `:object`

### `voxelTry(body, catchName, catchBody)`

> returns `:object`

### `voxelEnum(name, entries)`

> returns `:object`

### `voxelBreak()`

> returns `:object`

### `voxelContinue()`

> returns `:object`

### `voxelDelete(target)`

> returns `:object`

### `voxelModule(name, body, imports, enums)`

> returns `:object`

### `_walkList(nodes, visitor)`

### `walkVoxel(node, visitor)`

> returns `?`

### `_quoteVoxel(s)`

> returns `:string`

### `_renderNumber(v)`

> returns `:string`

### `_plainKey?(s)`

> returns `:bool`

### `_compound?(node)`

> returns `:bool`

### `_renderOperand(node, indent)`

> returns `:string`

### `_renderTarget(node, indent)`

### `_renderArgs(args, indent)`

> returns `:string`

### `_renderParams(node)`

> returns `:string`

### `_blockStatement?(node)`

> returns `:bool`

### `_renderBody(stmts, indent)`

> returns `:string`

### `_renderStatement(node, indent)`

### `_renderEntryKey(key)`

### `renderVoxel(node, indent)`

> returns `:string`

### `_ident(name)`

> returns `:object`

### `_null()`

> returns `:object`

### `_bool(val)`

> returns `:object`

### `_str(val)`

> returns `:object`

### `_atom(name)`

> returns `:object`

### `_empty()`

> returns `:object`

### `_num(val)`

### `_call(callee, args)`

> returns `:object`

### `_bin(op, left, right)`

> returns `:object`

### `_not(x)`

> returns `:object`

### `_list(elems)`

> returns `:object`

### `_object(pairs)`

> returns `:object`

### `_block(exprs)`

### `_define(name, right)`

> returns `:object`

### `_rebind(left, right)`

> returns `:object`

### `_member(obj, name)`

> returns `:object`

### `_fn(name, args, restArg, body)`

> returns `:object`

### `_thunk(body)`

### `_ifBool(cond, whenTrue, whenFalse)`

> returns `:object`

### `_ifNull(subject, whenNull, otherwise)`

> returns `:object`

### `_signal(tag, value)`

### `_vxIdentToOak(name)`

> returns `:string`

### `_boolean?(node)`

> returns `:bool`

### `_truthy(node, ctx)`

### `_collectNames(node, acc)`

### `_unique(names)`

### `_hasSignals?(node)`

### `_escapes?(node, inLoop?)`

### `_markStatements(stmts)`

### `_threadFrom(i, stmts, ctx)`

### `_lowerStatements(stmts, ctx)`

### `_lowerScope(stmts, params, ctx, functionBody?)`

### `_spliced(body)`

### `_extendCtx(ctx, fields)`

### `_spread?(args)`

### `_argList(args, ctx)`

### `_memberKey(node, ctx)`

### `_memberGet(target, object, key)`

### `_simple?(node)`

> returns `:bool`

### `_binaryOak(op, left, right, leftNode, rightNode)`

### `_boolOak(oak, node)`

### `_assignOak(node, ctx)`

### `_updateOak(node, ctx)`

### `_callOak(node, ctx)`

### `_functionOak(node, ctx)`

### `_classOak(node, ctx)`

### `_unsupported(msg)`

> returns `:object`

- `SupportedSyscalls` · `[4 items]`
### `transpileToOak(node, ctx)`

### `voxelModuleTranspiler(node)`

### `_runtimeNames(node, acc)`

### `runtimeImport(names)`

> returns `:string`

### `voxelToOak(text, opts)`

> returns `:object`

- `OakToVoxelUnsupported` · `false`
### `_oakUnsupported(msg)`

### `_oakName(name)`

### `_oakBody(node)`

> returns `:list`

### `_oakObjectEntry(entry)`

### `_oakEquality(left, right)`

### `_oakBinary(node)`

### `_oakUsesName?(node, name)`

### `_oakMatchName(node)`

### `_oakIf(node)`

### `fromOak(node)`

### `oakToVoxel(text)`

> returns `:object`

## Module: `ast-voxel`

- `VoxelReserved` · `[42 items]`
- `OakReserved` · `[7 items]`
- `VoxelShrinkingMethods` · `[5 items]`
### `_tok()`

> returns `:object`

- `VoxelStrictTranspile` · `false`
- `VoxelDiagnostics` · `[]`
- `VoxelTempCounter` · `0`
### `takeDiagnostics()`

### `clearDiagnostics()`

> returns `:list`

### `setStrictTranspile(value)`

### `strictTranspile?()`

### `_diagnose(msg)`

### `freshTemp()`

> returns `:string`

### `withTok(node, tok)`

### `voxelNull()`

> returns `:object`

### `voxelBool(val)`

> returns `:object`

### `voxelNumber(val)`

> returns `:object`

### `voxelString(val)`

> returns `:object`

### `voxelIdentifier(name)`

> returns `:object`

### `voxelThis()`

> returns `:object`

### `voxelList(elems)`

> returns `:object`

### `voxelObject(entries)`

> returns `:object`

### `voxelObjectEntry(key, val, retain?)`

> returns `:object`

### `voxelByte(val)`

> returns `:object`

### `voxelBuffer(elems)`

> returns `:object`

### `voxelFunction(name, params, restIndex, body)`

> returns `:object`

### `voxelClass(name, extends, members)`

> returns `:object`

### `voxelClassMember(key, kind, val, retain?)`

> returns `:object`

### `voxelNew(target, args)`

> returns `:object`

### `voxelCall(callee, args)`

> returns `:object`

### `voxelSpread(argument)`

> returns `:object`

### `voxelIndex(object, index)`

> returns `:object`

### `voxelProperty(object, name)`

> returns `:object`

### `voxelSuperCall(args)`

> returns `:object`

### `voxelSuperMethod(name, args)`

> returns `:object`

### `voxelAssignment(op, target, val, local?)`

> returns `:object`

### `voxelUnary(op, right)`

> returns `:object`

### `voxelUpdate(op, prefix?, target)`

> returns `:object`

### `voxelBinary(op, left, right)`

> returns `:object`

### `voxelIs(left, typeName)`

> returns `:object`

### `voxelTernary(cond, consequent, alternate)`

> returns `:object`

### `voxelSyscall(name, args)`

> returns `:object`

### `voxelMacro(name, arg)`

> returns `:object`

### `voxelEnumRef(enumName, entry, module, val)`

> returns `:object`

### `voxelImport(location, alias, stdlib?)`

> returns `:object`

### `voxelReturn(val)`

> returns `:object`

### `voxelIf(cond, consequent, alternate)`

> returns `:object`

### `voxelWhile(cond, body)`

> returns `:object`

### `voxelFor(init, cond, step, body)`

> returns `:object`

### `voxelThrow(val)`

> returns `:object`

### `voxelTry(body, catchName, catchBody)`

> returns `:object`

### `voxelEnum(name, entries)`

> returns `:object`

### `voxelBreak()`

> returns `:object`

### `voxelContinue()`

> returns `:object`

### `voxelDelete(target)`

> returns `:object`

### `voxelModule(name, body, imports, enums)`

> returns `:object`

### `_walkList(nodes, visitor)`

### `walkVoxel(node, visitor)`

> returns `?`

### `_quoteVoxel(s)`

> returns `:string`

### `_renderNumber(v)`

> returns `:string`

### `_plainKey?(s)`

> returns `:bool`

### `_compound?(node)`

> returns `:bool`

### `_renderOperand(node, indent)`

> returns `:string`

### `_renderTarget(node, indent)`

### `_renderArgs(args, indent)`

> returns `:string`

### `_renderParams(node)`

> returns `:string`

### `_blockStatement?(node)`

> returns `:bool`

### `_renderBody(stmts, indent)`

> returns `:string`

### `_renderStatement(node, indent)`

### `_renderEntryKey(key)`

### `renderVoxel(node, indent)`

> returns `:string`

### `_ident(name)`

> returns `:object`

### `_null()`

> returns `:object`

### `_bool(val)`

> returns `:object`

### `_str(val)`

> returns `:object`

### `_atom(name)`

> returns `:object`

### `_empty()`

> returns `:object`

### `_num(val)`

### `_call(callee, args)`

> returns `:object`

### `_bin(op, left, right)`

> returns `:object`

### `_not(x)`

> returns `:object`

### `_list(elems)`

> returns `:object`

### `_object(pairs)`

> returns `:object`

### `_block(exprs)`

### `_define(name, right)`

> returns `:object`

### `_rebind(left, right)`

> returns `:object`

### `_member(obj, name)`

> returns `:object`

### `_fn(name, args, restArg, body)`

> returns `:object`

### `_thunk(body)`

### `_ifBool(cond, whenTrue, whenFalse)`

> returns `:object`

### `_ifNull(subject, whenNull, otherwise)`

> returns `:object`

### `_signal(tag, value)`

### `_vxIdentToOak(name)`

> returns `:string`

### `_boolean?(node)`

> returns `:bool`

### `_truthy(node, ctx)`

### `_collectNames(node, acc)`

### `_unique(names)`

### `_hasSignals?(node)`

### `_escapes?(node, inLoop?)`

### `_markStatements(stmts)`

### `_threadFrom(i, stmts, ctx)`

### `_lowerStatements(stmts, ctx)`

### `_lowerScope(stmts, params, ctx, functionBody?)`

### `_spliced(body)`

### `_extendCtx(ctx, fields)`

### `_spread?(args)`

### `_argList(args, ctx)`

### `_memberKey(node, ctx)`

### `_memberGet(target, object, key)`

### `_simple?(node)`

> returns `:bool`

### `_binaryOak(op, left, right, leftNode, rightNode)`

### `_boolOak(oak, node)`

### `_assignOak(node, ctx)`

### `_updateOak(node, ctx)`

### `_callOak(node, ctx)`

### `_functionOak(node, ctx)`

### `_classOak(node, ctx)`

### `_unsupported(msg)`

> returns `:object`

- `SupportedSyscalls` · `[4 items]`
### `transpileToOak(node, ctx)`

### `voxelModuleTranspiler(node)`

### `_runtimeNames(node, acc)`

### `runtimeImport(names)`

> returns `:string`

### `voxelToOak(text, opts)`

> returns `:object`

- `OakToVoxelUnsupported` · `false`
### `_oakUnsupported(msg)`

### `_oakName(name)`

### `_oakBody(node)`

> returns `:list`

### `_oakObjectEntry(entry)`

### `_oakEquality(left, right)`

### `_oakBinary(node)`

### `_oakUsesName?(node, name)`

### `_oakMatchName(node)`

### `_oakIf(node)`

### `fromOak(node)`

### `oakToVoxel(text)`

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

## Module: `voxel-parse`

- `ast` · `import(...)`
### `newEnumState()`

> returns `:object`

- `ExpressionKeywords` · `[7 items]`
- `PrefixOperators` · `[4 items]`
### `cs Parser(tokens, moduleName, enumState)`

> returns `:object`

### `parse(text, opts)`

## Module: `voxel-runtime`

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

### `_vxListInvoke(receiver, name, arguments)`

### `__vxInvoke(receiver, name, arguments)`

### `_vxRemoveAt(receiver, index)`

> returns `:object`

### `_vxFind(receiver, value, equality?)`

### `__vxInvokeMut(receiver, name, arguments)`

### `__vxIsType(value, name)`

### `__vxByte(value)`

> returns `:bool`

## Module: `voxel-tokenize`

- `Keywords` · `[25 items]`
- `Atoms` · `[5 items]`
- `TypeNames` · `[10 items]`
- `WordOperators` · `[2 items]`
- `Macros` · `[4 items]`
- `Brackets` · `[6 items]`
- `AssignOps` · `[16 items]`
- `Operators` · `[27 items]`
### `identStart?(c)`

> returns `:bool`

### `identChar?(c)`

> returns `:bool`

### `space?(c)`

> returns `:bool`

### `renderPos(pos)`

> returns `:string`

### `renderToken(token)`

### `parseRadix(digits, base)`

### `_firstMatch(text, i, options)`

### `cs Tokenizer(text)`

> returns `:object`

### `tokenize(text)`

