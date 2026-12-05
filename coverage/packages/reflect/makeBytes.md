# Independent review of `reflect.makeBytes`

**Verdict: FAITHFUL**

The initial review was HOLLOW. Its alias theorem applied the same reader on each side, and its differential driver always used backing ID 1. A scratch reader forced to use backing ID 1 compiled both theorems and passed all 13,072 original comparisons. When the input header used backing ID 7 and storage returned the backing ID as a byte, the mutant returned 1 instead of 7.

The repaired alias theorem specifies the byte directly using the original backing ID and slice offset at every in-bounds position, independently of the model's reader. The result theorem fixes the full optional slice header, target identity, and normalized result flags. The repaired driver varies the modeled backing ID. Kernel checking now rejects the forced-backing mutation and dropping the slice offset. With the alias theorem removed for a scratch executable, the forced-backing mutation also fails the independent control. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3569-L3574) · [Lean model](../../../lean/GoLean/Reflect/MakeBytes.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 13,072 exact profiles and four independent paired controls on Darwin/arm64. The controls use distinct backing IDs and literal expectations for nil, a capped interior slice, a read-only interior slice, and a nonnil empty slice with spare capacity. They observe writes from the source, and for writable views check that a write through the resliced result reaches the original storage at the correct offset without crossing the capacity boundary. Unnormalized flags, invalid targets, concurrency, and physical allocation remain outside scope. [Comparison](../../../difftest/reflect/make-bytes/check.go) · [Reviewer control](../../../difftest/reflect/make-bytes/review/main.go)

Evidence SHA-256: `23f89fef423c58cb3e28396f8863b8ccb4d96c34b16f7a261e00b437a4fbef09`
