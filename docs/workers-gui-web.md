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
than silently scheduling them locally. An automatic pool with no spawned
workers that has not been closed uses the existing local asynchronous
fallback; it is not parallel. A manual pool with no live workers returns an
error instead, so it never falls back to a callback outside its pump. Task
send/serialization failures settle their callback, and an unrepresentable task result is reported as an error when the error can be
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
calls back stalls the lane; there is no timeout or preemption. Keep calls and
callbacks serialized on the owning host context; the scheduler is not a cross-thread lock.

## GUI-thread handoff (opt-in)

Create a worker or pool with `manual: true`, attach it to the window, and
poll or run the window on its owning execution thread:

```oak
// Register :prepare at top level in all contexts before reaching this code.
// window is an already-created GUI window; state is owned by its GUI loop.
pool := worker.pool({ size: 2, manual: true })
attachment := GUI.attachWorkerPump(window, pool)
if type(attachment) = :error -> print(attachment.error)
pool.run(:prepare, input, fn(result) {
    // This callback executes inside GUI.poll on the polling caller.
    // Check error results before replacing host-side presentation data.
    if type(result) = :object & result.type = :error {
        true -> state.error <- result.error
        _ -> state.data <- result
    }
})
// GUI.run calls GUI.poll. Render state.data from onFrame on the same owner.
```

`GUI.poll` pumps each attached manual source for at most 16 events before
polling the platform. A pool distributes its event budget round-robin among
workers. On native, this explicit synchronous handoff delivers worker results
while top-level `GUI.run` is active, without evaluating their callbacks on a
worker goroutine. Polling does not create an OS wakeup; latency depends on how
often the loop polls. The bounded event count does not bound callback runtime.

`handle.pump(limit)` and `pool.pump(limit)` can also be called directly by a
custom host loop, returning the number of events handled. Limits must be
integers from 1 through 256. Use one owner context; do not pump concurrently
or attach both a pool and its member handles to separate loops. A source can
be attached only once. `GUI.detachWorkerPump(window, attachment)` stops
pumping without terminating the source. `GUI.close` detaches sources but
**does not close** them. On shutdown, invalidate any latest lane, detach,
and call `pool.close()` on the owner. Termination and local send failures can
invoke pending callbacks synchronously, including from `close`, so do not
make those calls from a different thread. Worker exit handlers also require a
subsequent pump if the source remains in use.

Manual queues are not bounded and are not drained automatically after
entry evaluation returns. An unpumped or detached worker can accumulate
messages and keep the process alive: close it explicitly. Regular non-manual
workers retain their previous behavior: their native callbacks wait until
top-level entry evaluation returns and then run asynchronously. Do not use
those callbacks to mutate a running GUI.

## GUI and browser boundaries

- Browser workers cannot access page-owned DOM, Canvas or WebGL contexts.
  Send data back and present it on the owning context. With manual workers,
  the host must call `GUI.poll` or `GUI.run` on subsequent browser event-loop
  turns; a tight synchronous loop prevents worker messages arriving. Web
  `GUI.run` returns on idle or after a bounded input batch without a frame-timing
  spin, so the host must schedule the next call. `webFrameBridge` can deliver a completed command
  list to an external host renderer; it does not implement that renderer.
  Shared buffers require cross-origin isolation in browsers.
- Task data must be independent and bounded; handle error results before
  installing them. The handoff does not provide GPU execution, automatic UI
  invalidation, progress reporting, per-task interruption, or task timeouts.
- This path preserves caller-thread execution but does not itself establish
  platform window ownership. Create, poll, draw and close a window on its
  established owning thread. Explicitly synchronizing unrelated Oak
  goroutines and other asynchronous operations remains the application's
  responsibility.

## Verification and performance

`test/fixtures/worker-scheduler.oak` exercises real isolated workers,
bounded dispatch, latest-only delivery, pool closure and uncloneable inputs
and outputs. `worker_test.go` runs it on native; to exercise the same fixture
in Node using the web runtime:

```sh
magnolia build --entry test/fixtures/worker-scheduler.oak --output /tmp/worker-scheduler.js --web
node /tmp/worker-scheduler.js
```

`test/fixtures/worker-gui-pump.oak` exercises actual native workers and the
common GUI polling path during entry evaluation, using a headless window
stand-in. `worker-gui-pump-js.oak` exercises Node workers and the web GUI
loop; build and run it separately with the commands above, substituting its
filename. These do not test a real native window.

`samples/web-worker-graph` exercises the latest-only lane, a real dedicated
browser worker, GUI pumping, the frame bridge and Canvas pixels in headless
Chromium. It implements only the few command types used by the sample; it is
not a complete renderer or a retained UI viewport. Windows and X11 windows
remain unverified for this handoff. Benchmark serialization, worker startup,
computation, queue depth and presentation separately for a representative
workload; no speedup is claimed here.
