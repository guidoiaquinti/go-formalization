# Independent review of `cmd/compile/internal/types.Type.IsArray`

**Verdict: FAITHFUL**

The pinned predicate returns exact stored kind equality, as checked with positives and independent negative cases.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `897bd97de5f2e13b6e813d735c28eb79c6d78081cc6666c95e0bde28fba95457`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `bae15ac658407efb18a9851786d43d3052a718a36fec333122b72c57d523ac30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45311580b2c1f1cdf9f196fecf8296ca69d816d77ceb3d3e01d3a1c5830d8494`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b44e1427ee2daeb2debb3c3db88253f5b9f179340fa47818e8e22c929fb85354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccf372bdaf8f9f5a99e836ec67a3a07c751c3cba1a68841f5cae163a5303c4dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df3c202720ef14120585d565c982610ac17e572c93d90283959ddd94eb3d7965`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79128ccea5fe81e5d860c6807a21b517146f10b8ef5c63443cf11f7744e70a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2af86d9c333b927ef9662ba7cac76ac81ff4cf6bce5bac1fc64367b1fef519f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78ba557ce1f1d160d2900523694cd6ef261c0e044d4c1b47164c71eb3f1af9b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85177ce5ece7c9a05f76a76bb7ade254ec1dcb08c1b494891adb38156be649d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c77a3ef287326610b7f8f467eba3a43471fe1a9f2c22d5863403c527c661b95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48dfea207a39b0dda6cdb42e73700842f098b7298f025809ae30ef8541db1934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5705e87f37b9253a3ad659cb9cb3b71ccabae68cc04c590b875e19f83622c5e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77f631a459bad5f34c8e6409cb7cf60835175125c33fa7ba4bcf02572819821f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c2368ba898a9c50d41c33e68bd6f48fbe5b68cfd18cd7edd7580f1f1887dce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1243efb59384fd5eb9de29ed1802dadc7333ae8a4b7cfda14a651632286e207d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ab76025ac6605ba4810f48beed5b1a6201789799ccb12be139158c8ea421f09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d8ffbc86fc260c9248c456d26b56a027ca350d9a26e9c1b32a109214b75abe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94d9e27f94ebd97eb52ab6ff717efa7631fa018ac53efebe66de5cecf2377944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `191fdf0188c38a005254d5cec763422d4da0364b2c7420deb944fa0873fa18c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `753b0a0a30e23520ed3744103896ddc9fa8a41c44fac306c61ed0b6f714b185f`.
