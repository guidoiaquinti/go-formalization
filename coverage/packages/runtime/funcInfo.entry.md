# Independent review of `runtime.funcInfo.entry`

**Verdict: FAITHFUL**

The pinned method forwards the unsigned entry offset to its module's text-address mapping. With contiguous native text, the mapping adds the unsigned offset to the native-word text base. The Lean model and theorems characterize no wrap and one wrap, which exhaust the sums of two native-word operands. Replacing the modulus with (2^w+1) failed both kernel proofs. Section remapping, Wasm, nil descriptors and PC discovery remain outside scope. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L900-L902) · [Text mapping](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L695-L716) · [Lean model](../../../lean/GoLean/Runtime/FunctionInfoEntry.lean)

All 60,023 Go–Lean profiles passed on Go 1.27.0 darwin/arm64. They covered three genuine linked PCs, 20 static address boundaries, and 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. All six independent static controls passed on that platform. The controls compare numeric addresses without dereferencing them. Sign extension, forced 32-bit truncation, and saturation each failed two witnesses; omitting the base failed five. The control encodes 32-bit expectations separately, but this review ran on a 64-bit target. [Comparison](../../../difftest/runtime/function-info-entry/check.go) · [Runnable control](../../../difftest/runtime/function-info-entry/control/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=funcInfo.entry
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/function-info-entry/control
```

Evidence SHA-256: `80fd533ca0ce8c0cff6f3c7a77dfe694d04857fba5bc679d245d09c1fb425e93`
