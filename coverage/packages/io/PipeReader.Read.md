# Independent review of `io.PipeReader.Read`

**Verdict: FAITHFUL**

The pinned source and the registered Lean theorem agree for the record's sequential close or scripted transfer scope. With a three-byte write and a two-byte subslice, the independent control checks the exact two copied bytes and unchanged guards. It rejects a reordered payload. The exact differential and registered control run on Go 1.27.0 darwin/arm64. The differential uses a deterministic corpus without random seeds.

[Model](../../../lean/GoLean/IO/Pipe.lean) · [Comparison](../../../difftest/io/pipe-transfer/check.go) · [Control](../../../difftest/io/pipe-endpoints-review/main.go)

Evidence SHA-256: `b5b7257c5128bf37c82bfd8d14cdbb16b4768646518da2f4fa2c76761b755535`
