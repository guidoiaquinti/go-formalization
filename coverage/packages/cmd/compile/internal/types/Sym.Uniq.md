# Independent review of `cmd/compile/internal/types.Sym.Uniq`

**Verdict: FAITHFUL**

Reviewed author commit `9fd4c61` against pinned Go 1.27.0. Reads bit 1 of the stored symbol metadata. The native overlay checks the symbol name and link name, and the scoped theorem passed the kernel audit.

Pinned Go and Lean agree exhaustively on all 512 flag-word and replacement-bit combinations on darwin/arm64. Five independent fixtures reject six incorrect observations, including changed high bits or a setter ignoring a clear. The reviewer overlay confirms repeated writes are idempotent and restoring the original bit restores the entire word. The scope covers stored metadata on nonnil symbols. Compilation and downstream interpretation stay outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/types/sym-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/sym-flags/review`.
Evidence SHA-256: `253aa386731ec1742266e3de5da3b019c2b016d595c9f8c436dddd059dcd4e9b`

The isolated unrelated high bit rejects a whole-word getter and a no-op setter for each of five flags. All five fixed controls and 512 exhaustive read and update scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `2a21e9bed9d59d78e0b4498088784a339acde63d62bfddff0d60970e7b4d383c`.
