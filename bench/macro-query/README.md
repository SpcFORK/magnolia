# Snapshot-comprehension cross-language diagnostic

This deliberately small workload produces `query=666733332` in every variant:
20,000 integers; five repetitions with a different offset per repetition;
select/project values divisible by three; then sum the selected values. The
runner verifies the checksum on **every** run and reports interleaved whole-
process wall time, including startup. Run from the repository root.

* Magnolia uses `:array` followed by `:reduce`. Each takes a shallow snapshot;
  its filter and projection each compute the expression separately.
* C++ explicitly copies the source, builds a filtered vector, copies the
  filtered vector, then sums it. Build with `g++ -O3 -march=native -std=c++20`.
* Goose uses `map`, `filter` and `fold`, with an extra mapped vector; it does
  not explicitly reproduce Magnolia's snapshot allocations. The Goose build's
  generated C is optimized at `-O2` by its selected C compiler. Check the
  compiler version and generated executable before reporting results.
* Generated Magnolia C is a separate backend, compiled with `cc -O3
  -march=native`. The benchmark script must compile it before timing.

The inputs are immutable within a repetition, so these implementations have the
same result here, but they are not identical in evaluation count, allocation,
or general mutation semantics. Native runs are so short that process startup
can dominate. These numbers compare this workload, not language performance or
proof that any implementation beats another generally.

Example commands (adjust compiler paths; the old binary must be from before the
callback change):

```sh
mkdir -p tmp
goose build bench/macro-query/workload.goose -o tmp/macro-query-goose
g++ -O3 -march=native -std=c++20 bench/macro-query/workload.cpp -o tmp/macro-query-cpp
./magnolia --no-hints build --c --entry bench/macro-query/workload.oak --output tmp/macro-query.c
cc -O3 -march=native tmp/macro-query.c -o tmp/macro-query-c -lm -pthread
python3 bench/macro-query/run.py /path/to/old-magnolia ./magnolia \
  tmp/macro-query-goose tmp/macro-query-cpp tmp/macro-query-c
```

The runner takes five samples per implementation, rotating order, checks exit
status and exact output, and prints the median and range. Use an otherwise idle
machine; noisy shared hosts and very short native runs limit interpretation.
