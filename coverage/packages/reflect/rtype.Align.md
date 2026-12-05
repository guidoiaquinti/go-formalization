# Independent review of `reflect.rtype.Align`

**Verdict: FAITHFUL**

The pinned source forwards to the ABI accessor that widens the variable-alignment byte. The two Lean theorems identify that exact byte and establish that the separate field-alignment byte does not affect the result. The read-only native bridge projects both bytes from genuine descriptors. No tested native descriptor had different values for those bytes, so their independence is a source and kernel proof property rather than a native distinction. Nil types and descriptor layout are outside scope.

The exact author comparison covers 45 deterministic profiles including native scalar, composite and atomic alignments and synthesized array and struct types. It compares with compiler-derived variable alignment on the target architecture. The lead ran the scoped differential.

The independent Go control checks eight genuine descriptors against non-generic compiler Alignof expressions, including a zero-length atomic array, nested zero-size arrays and a byte-first aggregate with an atomic field. The pinned compiler preserves eight-byte atomic alignment in the enclosing types. Returning the type's size failed six controls. Taking alignment from the first struct field failed three.

Run `make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Align` and `go run difftest/reflect/type-align/review/main.go`.

Evidence SHA-256: `988ec564ef84854f74f5ade07fe395ce035d22ffd32995961966b95a038049eb`
