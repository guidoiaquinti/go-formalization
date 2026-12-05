# Independent review of `reflect.makeInt`

**Verdict: FAITHFUL**

The pinned helper stores the low 8, 16, 32, or 64 bits according to the requested type's size. Its initial signed-only evidence was extended to unsigned integer destinations, including `uintptr`, before this verdict. The storage theorem pins width truncation. Separate read equations give two's-complement interpretation for signed kinds and the full residue for unsigned kinds. The metadata theorem fixes the requested type identity and numeric flag word across all eleven integer kinds. The pinned callers pass normalized read-only flags. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3510-L3523) · [Lean model](../../../lean/GoLean/Reflect/MakeInt.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 53,816 exact profiles and sixteen independent paired controls on Darwin/arm64. The main corpus checks 2,816 boundary profiles and 17,000 inputs per PCG seed (17,0), (103,0), and (2027,0). The controls check literal signed and unsigned outputs, named destination types, native `int`, `uint` and `uintptr`, and exact flags for ordinary, private-field and embedded-private sources. Kernel checking rejected widening the one-byte store, ignoring signed interpretation, truncating unsigned readback, discarding permissions, and returning a fixed destination identity. Arbitrary flags, noninteger destinations, physical storage, and local 32-bit Go execution remain outside the checked scope. [Comparison](../../../difftest/reflect/make-int/check.go) · [Reviewer control](../../../difftest/reflect/make-int/review/main.go)

Evidence SHA-256: `1679757e87adb4e9a287a0a6c6eed3d6a60110364479a0cfdaec1815da388754`
