# Independent review of `hash/fnv.sum32.Clone`

**Verdict: FAITHFUL**

The pinned method copies the full accumulator to a new digest and returns nil error. The Lean theorem establishes the copied accumulator, preserved original value, and success for every non-nil state. Allocation identity and nil-receiver panics are outside the Lean claim.

The shared comparison passed 50,007 cases per variant on Go 1.27.0, Darwin arm64. It covered six fixed states and 50,001 seeded cases using PCG pairs (17,18), (103,104), and (2027,2028). The independent control mutates both objects and rejected a receiver-aliasing mutant on each of the six variants.

[Lean model](../../../../lean/GoLean/Hash/Fnv/Clone.lean) · [Comparison](../../../../difftest/hash/fnv/clone/check.go) · [Reviewer control](controls/Clone/main.go)

```sh
make diff TARGET=hash/fnv PACKAGE=hash/fnv SYMBOL=sum32.Clone
```

Evidence SHA-256: `5cd34b9ce4191aa3e5fb055f63359fec0c871be5e9fb81ececadd6c91e6bfbfc`

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
