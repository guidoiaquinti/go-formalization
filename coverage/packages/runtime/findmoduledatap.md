# Independent review of `runtime.findmoduledatap`

**Verdict: FAITHFUL**

The pinned helper scans from the first linked module and returns the first descriptor satisfying `minpc ≤ pc < maxpc`. Lean's first-match theorem applies to any ordered prefix of misses followed by a hit, and its no-match theorem covers complete misses. Making the upper endpoint inclusive failed the no-match proof. Continuing past a match to return the last matching module failed the first-match proof. Neither the checks nor the controls change runtime module metadata or dereference inputs as addresses. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L864-L871) · [Lean model](../../../lean/GoLean/Runtime/FindModuleData.lean)

All 60,006 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64, with one linked nonempty range, six boundary cases, and 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. All four independent envelope probes passed. Excluding the global lower endpoint, including the global upper endpoint, and returning the first module for outside PCs each failed their targeted probes. Native overlap and concurrent module-loading behavior remain outside the comparison. [Comparison](../../../difftest/runtime/find-module-data/check.go) · [Runnable control](../../../difftest/runtime/find-module-data/control/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=findmoduledatap
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/find-module-data/control
```

Evidence SHA-256: `c704fae806c12661777040ec37c56bdf7d9b6f75c346eeee92c4f1b6ecb7a141`
