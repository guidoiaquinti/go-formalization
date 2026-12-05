# Independent review of `reflect.cvtStringBytes`

**Verdict: FAITHFUL**

The pinned helper converts the source string to a byte slice and constructs a value of the exact requested slice type. The result is non-nil even for empty strings. The helper keeps the normalized read-only marker and clears addressability. The two Lean theorems characterize every result byte and all four projected metadata fields. Physical storage and mutation independence are outside the Lean model. [Go 1.27.0 conversion](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3658-L3660) · [Result construction](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3569-L3574) · [Lean model](../../../lean/GoLean/Reflect/CvtStringBytes.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 51,361 profiles in `make diff TARGET=reflect PACKAGE=reflect SYMBOL=cvtStringBytes`. The corpus includes seven explicit strings across five source modes and three target types, all 256 one-byte strings, and 17,000 arbitrary byte strings per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent native control passed ten cases with mixed raw bytes, an empty string, ordinary and private string locations, and two target slice types. For writable conversions it verified that mutating one output leaves the source and an already produced second output intact. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/cvt-string-bytes/review`. [Reviewer control](../../../difftest/reflect/cvt-string-bytes/review/main.go)

Three separate Lean mutations failed kernel checking. Dropping leading zero bytes failed the byte theorem. Returning nil for empty input or clearing the read-only marker failed metadata. Invalid source and target kinds remain outside the registered claim.

Evidence SHA-256: `86bff5c2abbab9a9256f8ddc73750f2f95b704d1991352940aa33d2c10aed227`
