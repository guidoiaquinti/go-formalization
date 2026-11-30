# Independent review of `cmd/compile/internal/types.Type.Recur`

**Verdict: FAITHFUL**

The getter reads bit 3 and leaves the underlying flag word intact. Reading the next bit instead changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `68ce33082651bf061bc9b7b23249921f0f8c1c15c7bb3c63799ebd16ea1530ca`

A getter that tests the whole word fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `a30975255f1f9dec874098bc2a527178f0d3a089b81ae2ab20d9a3266d91735a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4901b5ee23081f340f394f820d0f52640537d612235b31e2392be60070e4e424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `138c9e0f67fb9ae319e2981727a0c167afac2516320dc4980e17cb93f29d3a39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eea226b38b187f5dadbae9edee8ae345f6766a81762a4216402964005a2b4a6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dad6b767ec8d560b1255a3cdef3bb98b34842f19c67efdee443d00425e53c347`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3012ebccc81b984cef638467424df82a239955c8f1825bb66c0168413703bfc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40582b3ab127953e0447d864080a4d6a80457e675d23ec9627a5218df4168e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b075f9034e216cce1a223a3b5f13bb34372032ab0e73cef50882d2adac055fe5`.
