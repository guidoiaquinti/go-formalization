# Independent review of `cmd/compile/internal/types.Type.SetHasShape`

**Verdict: FAITHFUL**

The setter replaces bit 5 and preserves all others. The 0x80 and 0xff fixtures retain the unregistered high bit. Dropping that bit changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `a929faede49a162d0d1f72604bca437ec1df2bda0d022a9a8f8aa51093d970e3`

A no-op setter fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `81ad0e586856b6d652e122731ea25b72635ee78ce70cefa5cb54fe7d7b737337`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd519f3cc815d7748f52aebf4547df13e4576fad92483ea1be65612d50ceb3ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d131f7bfea72abd430df1f42f60537de2be4fbf81929ea6ffed26cba2335396e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e42778fba44ce27b9269818e36738e665449129c6c39731356e9deeeb0ef547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d4cecc7907719605e2044926b9cc08363f1164b4117cbe07909f1d1b69e652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6647eb731e557cf5e9d967b503f0318d3c20b92c3eaf169acd707f772d6e98b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b25cae1fddb1b3243852a17a381316adbbf5c3b918f8da477440ae94701c89b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b6b0fc6c3d901c2bd5925cd468fe28f5afc9f0dacd733d7c0a7598019fc8998`.
