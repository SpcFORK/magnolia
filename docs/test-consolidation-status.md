# Test and tooling consolidation: remaining work

The Oak test entrypoint is `test/main.oak`. Standalone conformance fixtures and
Python/shell drivers are not yet fully migrated. Do not delete a legacy fixture
until its registered replacement preserves its backend-specific expectations
and any host or compiled-bytecode checks.

At this snapshot, `test/conformance` still contains 185 `.oak` programs.
Nine additional cases were migrated into registered suites and passed tree,
bytecode, JavaScript, Go and C checks. A registered CLI integration also
executes their source directly as bytecode, rather than relying on imports
that use the tree evaluator.
The standalone bytecode build of the registered suite now resolves dynamic
`--include` aliases; the `mgb-imports` suite covers bundled, fallback and
lexically shadowed imports, while CI compiles selected registered tests into
optimized and unoptimized `.mgb` files. A remaining bundler edge case is a
literal import inside a closure declared before a later local `import` binding:
if that closure is only called after rebinding, dependency scanning can still
mistake its argument for a module path and reject the build. Fixing this must
also preserve calls made before rebinding and relative-path resolution.

Excluding generated directories, there are still 132 Python files and seven
shell scripts. They include benchmark comparators, Flash integrity and JVM
experiment tests, release/installer tooling, host integration drivers, the
conformance runner, and source-toolchain bootstrap scripts. These categories
need Oak replacements or an explicit decision to remove the feature; merely
moving them does not complete the migration. In particular, preserve tests
that actually execute browser, operating-system, compiled-bytecode and other
backend paths, rather than substituting headless assertions for them.

The registered `java-int-oracle` and `unicode-utf8-index` suites use fixed
values calculated with independent Python arithmetic and strict UTF-8 decoding,
respectively. Keeping their expected values fixed preserves independent oracle
coverage without running Python in CI. Automatic hints remain enabled for these
registered suites.
