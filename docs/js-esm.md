# JavaScript ES-module bundles

`magnolia build --web --esm --entry source.oak --output module.mjs` emits an
ES module whose default export is the entry module's generated object. The
bundle has its own runtime scope rather than installing that object globally.
For example, an Oak module declaring `value := 41` can be loaded with:

```js
import oak from './module.mjs';
console.log(oak.value);
```

This is an opt-in JavaScript output mode, not an ES-module package resolver or
a separate runtime. `--esm` requires `--web` and an ordinary Oak entry, and
is incompatible with `--includeVFS`; unsupported combinations return an error.
Classic `--web` output remains the default. Oak and JavaScript representations
and naming rules still apply at the boundary; this is not a general typed FFI
or isolation mechanism.

`test/esm-exports.test.mjs` checks the default export, functions, separate module
instances and absence of global properties. The CI integration step also checks
that the incompatible flag combinations are rejected.
