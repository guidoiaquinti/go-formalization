# Independent review of `cmd/compile/internal/types.Type.Param`

**Verdict: FAITHFUL**

The indexed parameter projection starts at the parameter partition and preserves identity. Indexing the full list changes three results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `0209b89fe08e6eede8ba874f9e4e576dbc409999cd09c957ec1cf6baa29b9731`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `3a6ad03aeeb58b94697c9be2f426273fb919c6d3c4b9230a280d3ac1c3b393a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87bafe2f6cd095a86c00b18b24c5652abb986e53cc90df1872aa5c70c93c719b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ba48b63179603bf0648b5f9a7778f863ecf90fb21739c3d442dad9ee60c222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d448019b70c0c656e876b38758e8df387af58f04a574337883f771f7111ed9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6550df9a67feb36e679ae376fe0432ee902145608b97cbd2059d86b2cb8aa4a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51dee3972601249d21bab1dbbfc8b8bc0bd64a3934f33f4174ce5874348700b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcd9ece47f4117d66382dfda2c96e0aad063a36e502c83d28d9ae5eae3454d48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ae8b6294aae930d4633e2ab08f7a5dbe31a94e10d8b47656afcc7a45b5c9a91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a0c4d18e727c24180b2a2c7ff53c88361e80c6c6e58afb91c4260388d2c0dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71ab433c21854bd2f10d29d4e5d3b4a79dcb92dfdedcc815feea370021703ae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e7a3d9901e81d0b6f8d3bd4668bdd0bec7fe1c8669deeb6085155f01d43bb5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65f7cbe96bd33c13242bd1a0250e5445fcb48fc18b5d3c7dbe272878ef9007b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7abe00259cf7088ce6756ea2293816d988cf54a4bb322906ffe92f8d123ea519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f32dbbb81a647c0ee47c4c3cb820a711b78c60383658473efd784277172069b`.
