# Independent review of `cmd/compile/internal/types.Sym.SetOnExportList`

**Verdict: FAITHFUL**

Reviewed author commit `9fd4c61` against pinned Go 1.27.0. Sets or clears bit 0 of the stored symbol metadata and preserves every other bit. The native overlay checks the symbol name and link name, and the scoped theorem passed the kernel audit.

Pinned Go and Lean agree exhaustively on all 512 flag-word and replacement-bit combinations on darwin/arm64. Five independent fixtures reject six incorrect observations, including changed high bits or a setter ignoring a clear. The reviewer overlay confirms repeated writes are idempotent and restoring the original bit restores the entire word. The scope covers stored metadata on nonnil symbols. Compilation and downstream interpretation stay outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/types/sym-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/sym-flags/review`.
Evidence SHA-256: `0873e97c4183d1067f57482232f9bbabb4a681ddddecd3246275c45d87c6da7b`

The isolated unrelated high bit rejects a whole-word getter and a no-op setter for each of five flags. All five fixed controls and 512 exhaustive read and update scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `3f96ae8ca50cde7cac383def72ac7b9ea79a06ef3c8aa7fccc75e0078c72850e`.
