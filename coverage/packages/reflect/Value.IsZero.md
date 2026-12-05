# Independent review of `reflect.Value.IsZero`

**Verdict: FAITHFUL**

Evidence SHA-256: `0ef9364a8dd5723ddab9041bf4d384068f4e94da1398062f05427a0cde72702a`

The pinned method checks scalar zero, nilness, and aggregate members according to the kind. The model's theorems cover invalid values, nil interfaces, signed zero, NaN, and recursive struct and array cases. Its nested theorem distinguishes a nonnil empty slice from a nil slice and an interface containing a typed nil from a nil interface. The direct Go fixtures check those branches. The model is bounded to eight recursion steps and excludes runtime representation optimizations, channel, complex, and unsafe-pointer inputs. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L1674-L1742) · [Lean model](../../../lean/GoLean/Reflect/ValueRelation.lean) · [Comparison](../../../difftest/reflect/value-relation/check.go)

Go 1.27.0 on Darwin arm64 passed the exact selector with 54,515 shared profiles using PCG pairs (17, 512), (103, 512), and (2027, 512). The independent five-case control checks a zero aggregate and two nested deviations, negative zero, and NaN. Reporting zero for every aggregate fails both nested deviations. [Control](controls/ValueConvertZero/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.IsZero
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/reflect/controls/ValueConvertZero
```
