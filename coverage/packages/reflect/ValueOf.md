# Independent review of `reflect.ValueOf`

**Verdict: FAITHFUL**

Evidence SHA-256: `da67afe9a7241bb1109637614172f17f9dc780873407b659def202b0e4a1ecb8`

The pinned method returns a zero Value for a nil interface. Otherwise unpackEface preserves the dynamic descriptor and data without granting addressability. The Lean model proves these results for nil interfaces, scalar payloads, and typed references in its fixture projection. The comparison checks actual Go type identity and Interface payload, addressability, settable status, reference nilness, and pointer or slice backing identity. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3157-L3165) · [Lean model](../../../lean/GoLean/Reflect/ValueOf.lean) · [Comparison](../../../difftest/reflect/value-of/check.go)

The exact check passed 51,060 cases on Go 1.27.0 Darwin arm64. It included 60 fixed cases and 17,000 per PCG pair (17, 512), (103, 512), and (2027, 512). The independent control checks five inputs spanning a nil interface, a typed nil, a named scalar, and live pointer and slice values. It verifies aliasing after mutating the source. Collapsing typed nil to invalid fails one case and marking nonnil Values addressable fails four. The modeled reference identities are fixture-local. [Control](controls/ValueOf/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=ValueOf
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/reflect/controls/ValueOf
```
