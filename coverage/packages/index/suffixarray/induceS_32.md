# Independent review of `index/suffixarray.induceS_32`

**Verdict: FAITHFUL**

Reviewed author commit `00f00f2` against pinned Go 1.27.0. The right pass clears a negative entry before following its predecessor and scans backward so newly induced S-type positions are processed in order. The bucket cursor is stored when the symbol changes, so the final cached cursor need not appear in the bucket backing. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean matched the suffix-order and cursor oracle on 9,840 fixed and 60,000 generated cases, with seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent fixtures reject eight incorrect state observations and check prepared queues, sign markers, nil or cached frequency, last-cursor behavior, and spare backing. The scope covers valid prepared work for texts of length 2 to 44 with sufficient bucket storage. Substring induction and invalid work layouts remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-final/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-final/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceFinal.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-final/check.go)

Evidence SHA-256: `ee84f28d745884bcf7e608dc632e03c559668ebc1d7ec96af06ff4b387c03560`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f7c282e3752e65cd556bbbb72cabd1f53482732e6098a142b7ff2df9e7b7ff8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `647e32e6da0f67ffaa67c4a5facbf5cb3393568af7384cbe03b883fdb81cabdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a491b915ff989339324c3593f096b77c8912e4965ca3310468bec2b8fe8af26c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3ea56c2dda66dfa4de0872ed9c65cb6de9ff51a75bfca1f68a82b6637c8d922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f789eca0e1b2667d08f26605ebd14c7684f60664eabb643dabb483007814d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcc1edde287b4aa6590240fc23b7dfa0c016820e5ce8de25c1dcdcce82b7c484`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The final right pass decodes negative work entries for int32 symbols and induces predecessors from upper bucket cursors. Equal adjacent symbols use the non-strict comparison. The literal controls check final order, bucket transitions and frequency and spare backing, rejecting eight incorrect field expectations across both passes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,840 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `b8fb902900c49611c286f83bc38fd647c98b7faa71f45f997472b4c2d5590611`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
