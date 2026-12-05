# Independent review of `reflect.rtype.OverflowInt`

**Verdict: FAITHFUL**

The repaired proof ties each signed descriptor class to its exact signed interval using literal bounds independent of the modeled width accessor. A separate theorem fixes the diagnostic for each unsupported descriptor name. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L882-L891) · [Lean model](../../../lean/GoLean/Reflect/TypeOverflowInt.lean)

The differential check passed all 60,118 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Fifteen reviewer cases check signed minima and maxima, adjacent out-of-range values where representable, and rejection of an unsigned descriptor. Reducing the modeled width by one bit now breaks the descriptor-range proof for each of the four widths, including the original 8-to-7 mutation. Both fitting endpoints contradict the reduced range for every width. [Comparison](../../../difftest/reflect/type-overflow-int/check.go) · [Reviewer control](../../../difftest/reflect/type-overflow-int/review/main.go)

The review covers genuine non-nil descriptors and resolved widths. Metadata construction and invalid descriptors are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.OverflowInt
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-overflow-int/review
```

Evidence SHA-256: `c26d9e76bd653aa7094e8055b2c7ee764639245ad04e3042468ffee034ccabe4`
