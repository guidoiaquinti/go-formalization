# Independent review of `io.PipeWriter.Write`

**Verdict: FAITHFUL**

The pinned source and the registered Lean theorem agree for the record's sequential close or scripted transfer scope. After a two-byte acknowledgement on a three-byte write, closing with a custom error returns two and the exact error. The control rejects returning either the offered count or zero. The exact differential and registered control run on Go 1.27.0 darwin/arm64. The differential uses a deterministic corpus without random seeds.

[Model](../../../lean/GoLean/IO/Pipe.lean) · [Comparison](../../../difftest/io/pipe-transfer/check.go) · [Control](../../../difftest/io/pipe-endpoints-review/main.go)

Evidence SHA-256: `fe0cd8f3d11ca25e466900ed4b0c617bb7ea7f3f7d352d085bdc06db861594b4`
