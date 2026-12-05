# Independent review of `slices.pdqsortCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Pdqsort.lean) · [Comparison](../../../difftest/slices/pdqsort/check.go)

Evidence SHA-256: `ad23f46654271cf091f3413d0acba4c4bf87ec5f4875d75f90fbcbe12296c800`

## Independent review, 2026-11-28

The native trace observes insertion before the heap fallback for short ranges and the heap fallback before pivot selection at zero limit. The control rejects both reordered branches. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `be2f14106026a1feeb8be28e16213972600879a527f937f831c41138114c87b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baaf3e7254d44e98947dc33d02ead512fb546a6d4b5ff7ff4d895d1955a3cd8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `527141fad9767b102aae9936413cdfb5f006514b7833b0953dfdeaa38c73e613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45b5a9701369e88f13a78da926b04e805ed985b3e0e95200a041db2efc854ca7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c94162e0231bca92828f3f4fb4080b256822b6930289e56c9d31a977e832b953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7ad43efca2075c2af0a74b67141e39d79b5ba00a09c740f68eda7ada46af25a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f31cf860171468d1aa827f99af3c8d773800aac9945f606ae2731014d630d6df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f55c982d4b9e0503cc48b1189833415b37dec3c0483da706b2e181c5eeafd88f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49249740fb37d013d73ad44325b9c7c6ad27ef7b765e1842951d3dd1f292f648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e572332e339ce102b6eb15d8c5626f368369af534c1a4398a9f83b71f4e735ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a9d26f40cbdc761a178e65ae3202d4bab4b34daa9a2c8164a7ee47543bda414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10d66dfc2b78b6f8473b923d8fca564351b7960adae8237fd5756b4df4c121d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1edab27b286f46fb1f641f4b8884520e94dddaef2af055f80f37fe58b1853fb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00e7c571c2b277182b247a03f5503a696fb4ed3c08c387afbdbd5b6887a36108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aefa2f321026fe25215b570b687323134e1048b3d562f4d6a7fce7077967c926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed9a953ae410e6ccae257ddb5b846005da5f9d35453d5930e6abffff7fe14d2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7db69ffaec7c76806dabe8571d14bd1035068bdb3064ba5540215669d449ff85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d4654ce984d175cad3cec115f0a2552f73b179c75f7442195910a4f2b66835`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721d8a06dd7ab3ed3334b4d039462c2baf9c50b9c5a387ef92273ba152a13c8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe57f6c4bd9308775d8dd27fe4326b80136101de73486670fc11983b09c74df0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bbaff9ce543cb2df8e7834e907093cb706133a1c9964c7394df9d69b5673343`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9d40c6a4f5f2a4b6e528e5ca06615241fe0de6b6e532132b14cd9a77f149055`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `959fcc699b0e5bdafb619109401b9938344ca06b68ea0fcbb01c0c56fa636d48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6ef5fa330bb6e0002b4adf91149dbfc69ac45f1bd976bedb0e3f3e17b58379f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4d23622008b583988c98f882c0a3965acf8896ce5814178440b75f6b3b20bc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9930cba7b40e1b34db2d29c0ba6b7452f2fa9bbcafb0de28ca56f58f5d397b9`.

I checked evidence commit `c759924` against the private Go 1.27.0 source. The model checks the insertion limit before the heap fallback, decrements the limit at an unbalanced iteration, and uses the pinned pivot, optional reversal and partial repair, and predecessor-conditioned equal partition. It resets both optimization flags in each recursive call and carries the correct balance and partition flags into the larger tail range. A valid partition removes at least one element along any recursive path, which justifies the model's fuel. The comparator variant carries one global callback trace into subcalls and preserves committed mutations if a comparison panics.

I ran `go run ./difftest/slices/pdqsort` and reproduced 38,016 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go and compiled Lean. The native check also asserts full multiset preservation, exact suffix, and sorted output and prefix preservation where the predecessor invariant applies. Five independent literal fixtures passed with `go run ./difftest/slices/pdqsort/review`. They distinguish insertion before fallback at length twelve, zero-limit heap dispatch at length thirteen, and reversal before the first post-ninther comparison at length fifty. The last fixture panics at callback 12 and observes the completed reversal plus the pre-panic trace. [Independent control](../../../difftest/slices/pdqsort/review/main.go)

The native replay is darwin/arm64 with int64 backing, valid ranges, representable index arithmetic and fixed non-mutating comparator scripts. Invalid bounds, arbitrary callback mutation and concurrent access are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
