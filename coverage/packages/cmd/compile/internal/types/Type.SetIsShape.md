# Independent review of `cmd/compile/internal/types.Type.SetIsShape`

**Verdict: FAITHFUL**

The setter replaces bit 4 and preserves all others. The 0x80 and 0xff fixtures retain the unregistered high bit. Dropping that bit changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `d92225bee84e05d4d29cc83a1477e4f98dedfb1f5189d32c8f5be4915e6332f6`

A no-op setter fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `e78daaeac043026d0d8ce30a3f91062e749924d049ac4590e48bf7f71a9d2c6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40725d2449af960d069740e65315b9c8a6cf49593396ff3dcca108a62f950d11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66fd5240494dda8c4c277e26de1d77183a822a22084c66fb44ff530fd9237336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `822ee44effbc75a93a14a2e6bd7252485cd9f961ada000946d488f4321986972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c43d8deae7e1cb6ac14cefd54c6ddccb24b575bd3ce56c014766349f7858ba9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff42462a864cf0c680404f19220d2a1283b9d2b91a80a1aa3a8c8dff105b756d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db7b87b09b6e11426593ff8ef9d72191700ba3b0824f4678b07c3943c2d13bbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `561d3b01932bb883bfeb3b792894c724c60cd990621a5063f2bbc9859b690a8a`.
