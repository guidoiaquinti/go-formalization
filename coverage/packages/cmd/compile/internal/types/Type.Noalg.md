# Independent review of `cmd/compile/internal/types.Type.Noalg`

**Verdict: FAITHFUL**

The getter reads bit 1 and leaves the underlying flag word intact. Reading the next bit instead changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `ed267ca67b5507abebf836ef6f7e84a4e78041b9c5b684f268ddd7face4137df`

A getter that tests the whole word fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `101230bec27b8065c2d1fbc9ae4b38652cf3a0a937d4ce2aa7337c9f9805ca9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d13c92faca9959966a0a69f7d77bd15657ecbba89e590e7de902fba65e6c9b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4902d4e18dd41102e64d744b53d898fd679814e4d2da0cebdf3087708d0e198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43e5c4cbf82fe21a3e846126a9a5249796de8f2703abd2f8fd48d72fc050a283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bca346437229c63b169d20d4069da59be93bfca7325f0d44a75ec4fdb15df26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ebf8563a113cc1977a852291d0d5100072fca4f1d31dda6b7c38ce2e8b10000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c258ccb04ab75f04c7a8ee2dd6ce6d9a003fe35440db65bfd00d44288d7db55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eca46f2621957d12a447b6a470e3bca8c6a3063f694a113fbf6790a5b3c525bd`.
