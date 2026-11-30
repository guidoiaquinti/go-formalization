# Independent review of `cmd/compile/internal/types.Type.SetNotInHeap`

**Verdict: FAITHFUL**

The setter replaces bit 0 and preserves all others. The 0x80 and 0xff fixtures retain the unregistered high bit. Dropping that bit changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `a11bf11301fc7ce8e94bedb622b422d06fcd226c0de3cc1a1efef98fc199a5ea`

A no-op setter fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `24a764227229f92c563554d57eecd61862816ae5edc651b365fd3df21a90e779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38f70337ef758c937f11a7e3f62a04be391b27e378a2fe6777cdb9da5d0afa4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d01c14892d90d0884bdde2a4911c0f6d01cfc617526a9f2b7a9adfc0e625e2f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b80f935bb136d3f252e8328996668f017a545150aab84d5d159d30b4daa3c89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8170e37b57f9b0a346edbb3d511c0f2c1156175d2553e3858590b590908f1e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a451b7bf33100fc691d06bac9e1ba8254ebfb065170a5c3408cc5e8770dc6161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bab198bbf75aa7c469b33221ba5eff6068810e7fd27174f776c1a042b22732e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1e0bcf8d9fd1d4d1c8925ac5b0d1e32a5d505a1a10ce15b1437827528256226`.
