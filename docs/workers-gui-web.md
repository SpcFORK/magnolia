# Workers for GUI and web workloads

`worker` can run named tasks in isolated native, Node or browser worker
contexts. This is useful for preparing serializable data such as graph
samples, mesh vertices, decoded or transformed data, or image pixels while
the host remains responsible for UI state and presentation. Register tasks at
top level, since each worker loads the same entry program. Pass data, not
functions, windows, GPU handles or mutable UI trees. Copies and scheduling
have costs; parallel work is not automatically faster.

## Bounded batches

```oak
worker := import('worker')
worker.task(:square, fn(n) n * n)
if worker.main?() {
    true -> {
        pool := worker.pool({ size: 2 })
        pool.mapBounded(:square, [1, 2, 3, 4], 2, fn(results) {
            print(string(results) + '\n') // [1, 4, 9, 16]
            pool.close()
        })
    }
}
```

`pool.mapBounded(name, payloads, limit, callback)` issues at most `limit`
requests at once **for that invocation**, replacing each completed request
until finished. It preserves input order and includes task errors as result
values; it does not stop the batch on error. The limit must be a positive
integer. Empty lists complete immediately. Input and result lists still use
memory proportional to the full batch. Concurrent batches, ordinary `run`
requests, and `map` are not part of this limit; `map` remains eager. The
standalone `worker.mapBounded(executor, name, payloads, limit, callback)`
accepts any executor exposing `run(name, payload, callback)`; the executor
must invoke its callback for every request. Callbacks may be synchronous.

Closing a pool fails outstanding and subsequently issued requests rather
than silently scheduling them locally. A pool with no spawned workers that
has not been closed still uses the existing local asynchronous fallback; it
is not parallel. Task send/serialization failures settle their callback, and
an unrepresentable task result is reported as an error when the error can be
sent back. If the transport itself is broken, delivery cannot be guaranteed.

## Latest-only preview preparation

```oak
// pool and :prepare must already exist. updatePreviewData should only update
// host-side data; actual GUI drawing belongs in the host's frame callback.
lane := worker.latest(pool, :prepare, fn(version, result) {
    updatePreviewData(version, result)
})
lane.submit({ width: 320, height: 180 })
lane.submit({ width: 640, height: 360 })
// lane.cancel() invalidates pending and in-flight results.
// lane.close() also rejects future submissions; close the pool separately.
```

The lane permits one active request and retains only the newest queued
payload. It delivers a result only when its version is still current.
`submit` returns a monotonically increasing version, or an error after close.
`cancel` and `close` discard pending work and invalidate active results; they
do **not** interrupt active computation or terminate the executor. `busy?()`
reports whether a request is active. A completion callback may run before
`submit` returns when the executor completes synchronously. A task that never
calls back stalls the lane; there is no timeout or preemption. Keep calls and callbacks serialized
on the owning host context; the scheduler is not a cross-thread lock.

## GUI and browser boundaries

- Browser workers do not access the DOM, Canvas elements or WebGL contexts
  owned by the page. Send data back, install it on the page, then render on
  the owning context. The existing Magnolia web GUI command stream needs its
  external host bridge; this module does not provide one or automatically
  request a frame. Shared buffers require cross-origin isolation in browsers.
- Native worker listener callbacks currently wait for top-level entry
  evaluation to finish, then run asynchronously. Native `GUI.run` owns a
  blocking loop, so these callbacks cannot deliver preview results during
  that loop. They must not manipulate window or GUI state from their callback
  goroutines. A GUI-thread polling/wakeup handoff is future work; the examples
  above are **not** a working native live-preview integration.
- Worker tasks should be independent and bounded, and error results should be
  handled before installing data. Closing a window should invalidate pending
  results and close owned workers. Neither API provides GPU execution,
  automatic UI invalidation, progress reporting or task timeouts.

## Verification and performance

`test/fixtures/worker-scheduler.oak` exercises real isolated workers,
bounded dispatch, latest-only delivery, pool closure and uncloneable inputs
and outputs. `worker_test.go` runs it on native; to exercise the same fixture
in Node using the web runtime:

```sh
magnolia build --entry test/fixtures/worker-scheduler.oak --output /tmp/worker-scheduler.js --web
node /tmp/worker-scheduler.js
```

The existing `samples/web-workers` harness covers real browser worker
contexts when Chromium and its dependencies are available. The scheduler
fixture has not been verified in an actual browser or GUI window. Benchmark
serialization, worker startup, computation, queue depth and presentation
separately for a representative workload; no speedup is claimed here.
