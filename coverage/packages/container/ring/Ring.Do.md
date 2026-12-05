# Independent review of `container/ring.Ring.Do`

**Verdict: FAITHFUL**

## Current revalidation

Reviewed the receiver-rooted callback prefix, survival of the panic marker in Go, and lazy initialization only after the first callback returns. All 51,008 profiles and the first- and second-callback panic controls passed. The claim covers prescribed callback panics and excludes nil or mutating callbacks. Replayed on Go 1.27.0 darwin/arm64. The sampled cases used PCG seeds (17,0), (103,0), and (2027,0).

Evidence SHA-256: `77c4802e9268e23385073e8692edb1c757730f5c90628f446e1136277f1d9e34`

Independent revalidation passed 51,008 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The samples used PCG seeds 17, 103 and 2027 on stream 0. The Lean kernel rejected a model mutation that changed the result by initializing a fresh ring before the first callback panic.


The nil receiver makes no calls. Otherwise Go calls the receiver callback before the first `Next`, then follows the forward links until it returns to the receiver. The Lean model represents the rooted value sequence and prescribed panic index. Its theorem establishes the call prefix, panic flag and condition for lazy initialization. The native oracle observes the visited integer payloads and whether a lazy singleton installs both links. Callback mutation, nil callbacks and malformed rings remain outside scope.

On Go 1.27.0 darwin/arm64, the exact comparison passed 51,008 `Ring.Do` profiles inside the shared 153,024-profile driver. Eight explicit boundaries and 17,000 random profiles per PCG seed (17,0), (103,0), and (2027,0) exercise nil and lazy nodes, forward traversal and callback panic positions. The independent overlay asserts that the original panic marker survives. With a lazy singleton it verifies that a first-callback panic leaves both raw links nil. In a linked ring it requires the receiver and its forward neighbor, then stops at the second panic. A model mutation initializing the lazy node before the first callback fails `ringDo_calls`.

Run `make diff TARGET=container/ring PACKAGE=container/ring SYMBOL=Ring.Do` or `go run ./difftest/container/ring/ring-operations/review-do`.

An independent reviewer replayed all four registered comparisons (307,536 total profiles) and all eight reviewer controls on Go 1.27.0, darwin/arm64. All passed.

I rechecked the pinned source, theorem and native evidence after the Link and Unlink proof change. The four registered comparisons passed 307,536 total profiles and all eight reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `559d42dc962754704aca693f512c8553ee9ace2d829e798477e124f2d95355ca`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
