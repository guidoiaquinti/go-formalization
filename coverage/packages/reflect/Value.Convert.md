# Independent review of `reflect.Value.Convert`

**Verdict: FAITHFUL**

Evidence SHA-256: `f72dc20ed446ed1dd3822b5b806ebf4400a93f4492e5b7ace5446d17918585bf`

The pinned method rejects a nil target and missing conversion operation, then dispatches to the operation that builds the target value. The finite model describes the result's target type, payload, nil status, and storage relation. The theorems check integer narrowing, failures for a nil target and a short slice, the nil distinction for slices, and the difference between array copies and pointer aliases. The Go comparison uses concrete type, dynamic interface payload, and backing-storage observations to check those distinctions. Arbitrary type relations and nonfinite or out-of-range float-to-integer conversions are outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3262-L3272) · [Lean model](../../../lean/GoLean/Reflect/ValueRelation.lean) · [Comparison](../../../difftest/reflect/value-relation/check.go)

Go 1.27.0 on Darwin arm64 passed the exact selector with 54,515 shared profiles using PCG pairs (17, 512), (103, 512), and (2027, 512). The independent control checks five conversions. It distinguishes nil and nonnil empty slices, checks a named result type and payload after narrowing, and mutates the source to distinguish the copied array from the alias. Treating every empty slice as nil fails one case. [Control](controls/ValueConvertZero/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.Convert
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/reflect/controls/ValueConvertZero
```
