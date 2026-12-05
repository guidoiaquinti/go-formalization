# Independent review of `reflect.makeRunes`

**Verdict: FAITHFUL**

The pinned helper stores the supplied rune slice header in a result of the requested type, then clears addressability and adds the supplied permissions. The result theorem fixes the full optional header, target identity, and normalized flag word. For any in-bounds position, the alias theorem pins the rune to storage at the supplied backing ID and offset. The equation preserves the stored signed value, including any rune outside the Unicode scalar range. Kernel checking rejected forcing backing ID 1, dropping the offset, and clamping negative runes. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3576-L3581) · [Pinned slice assignment](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L2206-L2212) · [Lean model](../../../lean/GoLean/Reflect/MakeRunes.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 2,704 exact profiles and four independent paired controls on Darwin/arm64. The controls use distinct backing IDs and literal expectations for nil, a capped interior slice, a read-only interior slice, and a nonnil empty slice with spare capacity. They confirm that negative, surrogate and out-of-range rune values are preserved. They observe writes from the source and verify that a write through a writable result resliced to its capacity reaches the original storage at the right position. Unnormalized flags, invalid targets, concurrency, and physical allocation remain outside scope. [Comparison](../../../difftest/reflect/make-runes/check.go) · [Reviewer control](../../../difftest/reflect/make-runes/review/main.go)

Evidence SHA-256: `bc056b921170f93e811059d1424381ab836164c172cd0c94b9f8d2bddec38ce2`
