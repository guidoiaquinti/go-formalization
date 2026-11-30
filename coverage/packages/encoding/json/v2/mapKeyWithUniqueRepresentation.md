# Independent review of `encoding/json/v2.mapKeyWithUniqueRepresentation`

**Verdict: FAITHFUL**

Evidence SHA-256: `ae20ce5fc458707afaca1932d83b548bcb5470e0fcfa450229a4370a3a44c88f`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_default.go:1085–1100`. Uses a fixed switch over the pinned reflect.Kind values. Literal checks cover boolean, signed and unsigned endpoints, Uintptr, the next Float32 discriminant, strings with both invalid-UTF-8 settings, and unrelated types or out-of-range words. The wide-word case rejects accidental low-byte truncation.

On darwin/arm64, the focused Lean build and all 60,256 native and Lean rows passed using seeds 17, 2718 and 65537. Ten independent literal cases rejected ten alternatives. [Independent control](../../../../../difftest/encoding/json/v2/kinds/review/main.go)
