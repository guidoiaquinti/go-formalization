# Independent review of `cmd/compile/internal/types.Sym.OnExportList`

**Verdict: FAITHFUL**

Reviewed author commit `9fd4c61` against pinned Go 1.27.0. Reads bit 0 of the stored symbol metadata. The native overlay checks the symbol name and link name, and the scoped theorem passed the kernel audit.

Pinned Go and Lean agree exhaustively on all 512 flag-word and replacement-bit combinations on darwin/arm64. Five independent fixtures reject six incorrect observations, including changed high bits or a setter ignoring a clear. The reviewer overlay confirms repeated writes are idempotent and restoring the original bit restores the entire word. The scope covers stored metadata on nonnil symbols. Compilation and downstream interpretation stay outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/types/sym-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/sym-flags/review`.
Evidence SHA-256: `eb42c3d9a51615257549db0f9cf81a1d69223cd2aa2c183295814d4eee6e217a`

The isolated unrelated high bit rejects a whole-word getter and a no-op setter for each of five flags. All five fixed controls and 512 exhaustive read and update scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `7556ae66fb7e3cfa7c90d885c2f66c7727fa4d5df20e0394147f099434a5a6b5`.
