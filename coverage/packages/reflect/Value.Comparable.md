# Independent review of `reflect.Value.Comparable`

**Verdict: FAITHFUL**

Evidence SHA-256: `191c8e77f9f370b06bd57acb5bd8848a2debb7eaab488b6831b4201e895a6c7b`

The pinned method unwraps populated interfaces, checks actual struct fields, and checks array elements recursively for interface, array, and struct element kinds. The other array kinds use static element-type comparability. The Lean model and registered theorems distinguish those array cases and model recursive comparability for the bounded fixture shapes. Its finite type catalog and recursion depth bound the result. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3299-L3335) · [Lean model](../../../lean/GoLean/Reflect/ValueRelation.lean) · [Comparison](../../../difftest/reflect/value-relation/check.go)

The exact check passed 54,512 profiles on Go 1.27.0 Darwin arm64, including 16 focused relation profiles and PCG seed pairs (17, 512), (103, 512), and (2027, 512). In particular, Go reports that two statically uncomparable empty arrays are comparable. The driver asserts the pinned result and the native result independently. The independent nine-case control exercises those two arrays, actual interface members, and other branches. A mutant that reads only the dynamic type's static comparability fails four cases. [Go finding](../../../FINDINGS.md#reflect-valuecomparable-accepts-zero-length-arrays-with-incomparable-aggregate-elements) · [Control](controls/ValueRelation/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.Comparable
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/reflect/controls/ValueRelation
```
