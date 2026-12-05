# Independent review of `time.Time.Add`

**Verdict: FAITHFUL**

The source splits the signed duration with truncation toward zero, performs one nanosecond carry or borrow, and advances wall seconds through addSec. A retained monotonic word advances by the original duration. Overflow of that word strips the marker and stores the advanced wall seconds. The literal controls check both packed boundaries and the native trace checks raw words and a preserved location pointer after monotonic overflow.

The author scope follows raw signed and packed Go fields, including synthetic words, and represents locations by opaque tags. Pinned native Go checks location identity where applicable. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 5,184 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent literal fixtures and a separate native boundary transcript passed. The controls distinguish unconditional wall subtraction, unchecked arithmetic on the monotonic word, and skipping the wall round trip.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-arithmetic/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockArithmetic.lean) · [Comparison](../../../difftest/time/clock-arithmetic/check.go)

Evidence SHA-256: `090422ed395f8084fa3202432ec938f7551268c2181142881cf20dd507ee4e34`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45338c96d5c54592021303f0645c5921a71988d96fc3ea51c8bd78c0c5ace219`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f9fe7c32cff936c73113311933e81db3263aa2aebc8c22d548394cc392b32ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3c76c99abf08c4dc823dae2b7e2b2389e066a5736b792332136722123882512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b075353a8c1539f15414c90f3d7723aea84fc7f68deca312cd074b5d733d3ea4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3c0705df23c1955f43943f4bcb3f1d76894684024c82e7607738c8d18e398dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `891225f0c06e2e9b8e4c1ff44d1dca04493d0059cb9506884251dcfab0ed9ebb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7164654df5a4e54d138486bf2b9816b38dfcb62b7755db8b242ee93973f173b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ce30501c885dfa280c2c359965278a9e4960790c4a05fdaf2a9cc94cf26c75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5144cf3b919f961009311e1e2f133f911bdaf2f81177e0e1557004720cd6638e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66ea45e45855ce9afd266281387b8cf1af3478c4b2a21203a8036e272d9b6f28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db960d07fc55ad7753a0652d2b92e6349d8d1cbff329d58206464528ace117f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7d31c8e3b5ccb93d5647aa63dd3e9dd0bd053eae525ba0facadb7adbe6b085f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a79bedf5bc1bf486571dd0848d114b3e9fbe5cc87032a6b25494548c23d7e101`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb0b54728b5428beae1cb6997bbe1304adc7651d51b605259757060e420db14e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67184f3bbb01c208e1846acf887e995aee0d403fa8777e2dffc6e70e0bf912c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aac322ff546ad68033018c1f39fe0efefb1e42df8a307b29dbb51969152a1d0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29bda8315ed9d6ce966ddc8e8c0f17cbaefc1205d6ffb9c58e47a2faa1b2bc96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f83c78e711f7a939eb98f8bf5cf35428fb750e71f5d61914cfda797d4c5f43d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `706193728997b5792c9226a9178c631bc1110e3853a5e20e4146e7c5966a0696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cce1842a49d5dca864ae5c268016aad4e7abaa0bd27cf39b25bd83b60ea119e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e827780c33be2a93879a2550c12bce9c29a7d7db3a575639b4e82679053c5d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61cdc7173a615938fd8c4b241629440aff7be4432f35644bed51f293743b3e38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a1a7f6b3aab87e83c11d9f9da8646b4bd21c5c2b67be54bda6a58da9fb9789e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b165be3260ea17e32b539850d3a9610d8cf3c4a326388a1f981b7dca4d5ad40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca3af9b61a1439d1e6b9128a3147140a5cb1759e60a0584aec0c74a8577652fd`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model normalizes signed nanosecond carry and borrow, then advances retained monotonic state. Fixed cases observe loss of the marker when either the packed seconds or the monotonic reading overflows. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,184 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8f522aa7bd72590d2bf61188540198c5847999fab4a429a1fc4852c2e4b59b65`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
