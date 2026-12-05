# Independent review of `runtime.moduledata.textOff`

**Verdict: FAITHFUL**

The native helper begins with the contiguous offset truncated to 32 bits. With multiple ordered sections, a gap before a later section returns false. A hit returns the relocated offset; only the final section includes its upper endpoint. A PC beyond the final section retains the contiguous result. The Lean theorems characterize these branches on the registered bounded inputs. Making nonfinal endpoints inclusive and returning the fallback for a gap before the last section each failed a proof. Wasm, section-end address overflow, and malformed mappings remain outside scope. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L719-L754) · [Lean model](../../../lean/GoLean/Runtime/ModuleTextOff.lean)

All 60,013 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64, including 13 boundaries and 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. All 14 independent literal probes passed. A detached ordered four-section fixture covers adjacent and separated ranges, relative virtual offsets, the final endpoint, and the fallback beyond it. Contiguous probes also check subtraction below the base and truncation above 32 bits. The right-inclusive, final-exclusive, gap-fallback, reject-after-last, and clamp-below-base mutations failed three, one, three, one, and one probes respectively. None of the numeric addresses are dereferenced. [Comparison](../../../difftest/runtime/module-text-off/check.go) · [Runnable control](../../../difftest/runtime/module-text-off/control/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=moduledata.textOff
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/module-text-off/control
```

Evidence SHA-256: `76f0d26e6ae823af8fb39d77de70358c6b318a343a1947601e578e646bdddb25`
