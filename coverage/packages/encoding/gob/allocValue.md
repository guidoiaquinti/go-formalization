# Independent review of `encoding/gob.allocValue`

**Verdict: FAITHFUL**

The pinned helper returns `reflect.New(t).Elem()`. A valid heap-allocatable type yields an addressable writable zero value of that exact type, and the nil type panics. The Lean shape theorem specifies the complete projected value, the distinctness theorem covers two consecutive live nonzero-size allocations, and the nil theorem fixes the modeled panic branch. Physical allocator behavior, exact panic text and storage identity for zero-sized values are outside the claim. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/decode.go#L1316-L1318) · [Lean model](../../../../lean/GoLean/Encoding/Gob/AllocValue.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 56 deterministic profiles in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=allocValue`. The independent native control passed seven allocation or panic cases. It checks writable zero values, three live named composite allocations with interleaved writes, two named interface allocations with a typed-nil assignment, a zero-sized named array and a nil type. The third live composite is a supplemental native observation. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/alloc-value/review`. [Reviewer control](../../../../difftest/encoding/gob/alloc-value/review/main.go)

Reusing the preceding allocation's storage, making the result non-settable, and returning normally for a nil type each failed kernel checking. The independent control distinguishes those changes using live pointer identities and writes, permission checks, and immediate recovery.

Evidence SHA-256: `a005ea29985df77cdf52f0e09b0505ea278802677656f6fa7785ccb775f7d9da`
