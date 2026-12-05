# Independent review of `hash/fnv.sum128a.BlockSize`

**Verdict: FAITHFUL**

The pinned method returns 1 without reading the receiver. The Lean theorem quantifies over both nil and every modeled receiver value. Substituting zero for the return value breaks this theorem. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/hash/fnv/fnv.go#L178) · [Lean model](../../../../lean/GoLean/Hash/Fnv/Sizes.lean)

The comparison and native control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The comparison uses typed nil, new, and written receiver profiles. The independent overlay uses a literal typed nil, a zero-valued receiver, and a high-bit receiver. Each run checks three profiles per declaration, with no seeds. The claim covers the return value only. [Comparison](../../../../difftest/hash/fnv/sizes/check.go) · [Reviewer control](../../../../difftest/hash/fnv/sizes/review/main.go)

```sh
make diff TARGET=hash/fnv PACKAGE=hash/fnv SYMBOL=sum128a.BlockSize
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/hash/fnv/sizes/review
```

Evidence SHA-256: `f95205af0c7d41dd6a36c3ec4211f70b8accef599f127ccfb5b2b7d96f69b688`

Independent revalidation confirmed the pinned receiver-independent literal and replayed the comparison and control on Go 1.27.0, Darwin arm64. Both passed three profiles for this declaration, including typed nil.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
