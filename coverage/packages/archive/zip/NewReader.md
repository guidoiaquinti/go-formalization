# Independent review of `archive/zip.NewReader`

**Verdict: FAITHFUL**

Negative size rejects the call before touching ReaderAt. The controls distinguish the exact injected read sentinel, the insecure sentinel with a retained reader, and ordinary format rejection.

Pinned Go 1.27.0 and compiled Lean passed 113 fixed lifecycle cases on darwin/arm64. Nine independent literal controls passed and rejected nine altered outcomes. The registered theorem passed the scoped kernel audit.

Run the [review control](../../../../difftest/archive/zip/reader-constructors/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/reader-constructors/review`.

Evidence SHA-256: `f8d2400368be88dcb5b79ec973d165436285b1b187aeb733ac06437baf975f2b`
