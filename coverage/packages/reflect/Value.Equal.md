# Independent review of `reflect.Value.Equal`

**Verdict: FAITHFUL**

Evidence SHA-256: `6f35dbc8f5a58a41a093df958fc713808db6ee1c7aab8ae0c6486361b04aa1c3`

The pinned method unwraps interfaces before comparing dynamic type identity. For modeled arrays and structs it visits members in order and stops at the first mismatch or panic. Empty arrays with uncomparable element types panic. The Lean theorems and Go fixtures cover the dynamic type guard, the empty-array branch, and both possible orderings of a leading struct mismatch and an uncomparable member. The finite type catalog and recursion depth bound the model. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3338-L3408) · [Lean model](../../../lean/GoLean/Reflect/ValueRelation.lean) · [Comparison](../../../difftest/reflect/value-relation/check.go)

The exact check passed 54,512 profiles on Go 1.27.0 Darwin arm64, including 16 focused relation profiles and PCG seed pairs (17, 512), (103, 512), and (2027, 512). The independent nine-case control verifies that equal numbers with different dynamic types compare unequal and that a leading unequal field can finish comparison before a panic. It rejects a mutant that checks numeric kind alone and a mutant that rejects a statically uncomparable aggregate before examining its fields. Each mutant fails one case. [Control](controls/ValueRelation/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.Equal
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/reflect/controls/ValueRelation
```
