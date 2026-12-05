# Independent review of `encoding/gob.setTypeId`

**Verdict: FAITHFUL**

The pinned helper reads the descriptor ID. Every nonzero ID leaves the descriptor and registry unchanged. A zero ID takes the old registry length narrowed to the 32-bit type ID and appends the same descriptor pointer, preserving the prefix pointers. Missing concrete descriptors panic before altering the registry. The three Lean theorems characterize these branches over arbitrary projected registry lists and 32-bit ID words. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L197-L205) · [Lean model](../../../../lean/GoLean/Encoding/Gob/SetTypeId.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 51,255 profiles in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=setTypeId`. The inputs include 255 boundary profiles and 17,000 random ID and layout inputs per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent native control passed seven calls. It checks a repeated call on the same descriptor initially registered at index zero, including exact aliasing through the preserved prefix, then checks the nonzero guard, a distinct concrete array descriptor, and nil and typed-nil panics. The fixture restores saved registry state under the type lock. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/set-type-id/review`. [Reviewer control](../../../../difftest/encoding/gob/set-type-id/review/main.go)

Using the new length as the ID, prepending instead of appending the descriptor, and appending for a nonzero ID each failed kernel checking. Arbitrary internal interface implementations, concurrency, allocation details and wire formats are outside scope.

Evidence SHA-256: `2cb22ca3ba3a886dd97170fb13235938ac30dbb33b7e58a260eb7cfc4c8f5acd`
