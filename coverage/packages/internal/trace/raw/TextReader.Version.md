# Independent review of `internal/trace/raw.TextReader.Version`

**Verdict: FAITHFUL**

The independent reviewer checked Go 1.27.0 `textreader.go:63–65` and the `uint32` version type in `internal/trace/version/version.go:15`. The method returns the stored field on a non-nil receiver, and the Lean theorem establishes the corresponding projection for every `UInt32`. Header parsing, nil receivers, and concurrent access are outside the claim.

The reviewer replayed the shared comparison in an isolated snapshot on Darwin ARM64 with Go 1.27.0 and Lean 4.35.0. All 60,258 cases per method passed, including 258 fixed cases and PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The comparison checks both Lean outputs and calls both Go methods directly through an in-package fixture.

The control runs with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/internal/trace/raw/reader-version/control/main.go`. Per method, the eight stored versions were 0, 11, 22, 26, 255, 65536, 2147483648, and 4294967295. The real method gave zero mismatches. Returning the current version unconditionally gave seven mismatches, and narrowing to eight bits gave three.

Evidence SHA-256: `c4f55f4e60df8b118cb2cc9faf28128a229f4b8178685f86adfb557ba9c23583`
