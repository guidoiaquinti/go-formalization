# Independent review of `reflect.cvtRunesString`

**Verdict: FAITHFUL**

The pinned helper converts the source rune slice to a string and constructs the requested string type with normalized read-only flags and no addressability. The principal equality fixes the entire ordered byte sequence as a concatenation of individual rune encodings, including one replacement encoding per invalid rune. A separate theorem covers nil slices. Both pin the destination and permission metadata. Kernel checking rejected reversing the source, dropping invalid runes, and clearing read-only state. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3663-L3665) · [Lean model](../../../lean/GoLean/Reflect/CvtRunesString.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 52,680 exact comparisons on Darwin/arm64, including 1,680 boundary profiles and 17,000 per PCG seed (17,0), (103,0), and (2027,0). Eight paired controls use literal bytes and the in-package bridge to exercise nil and allocated-empty slices, ordered mixed-width sequences, adjacent invalid runes, surrogate boundaries, and a combining character. They also check a named destination and normalized read-only flags, then mutate the source slice and verify the resulting string still has its original bytes. The Lean model starts from the source snapshot. Memory layout, physical allocation and local 32-bit Go execution remain outside the checked scope. [Comparison](../../../difftest/reflect/cvt-runes-string/check.go) · [Reviewer control](../../../difftest/reflect/cvt-runes-string/review/main.go)

Evidence SHA-256: `b9d871d6af151414e31c791ef858532a468fd45e87c12033e04eee1ffc62a04b`
