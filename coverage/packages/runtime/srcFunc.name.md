# Independent review of `runtime.srcFunc.name`

**Verdict: FAITHFUL**

The pinned method checks for missing module metadata before delegating the recorded offset to the module's name lookup. The model preserves that branch and uses the separately modeled module lookup for the reserved zero offset and raw bytes before the first NUL. The theorem quantifies over arbitrary valid NUL-terminated names and offsets. Forcing the Lean delegate's offset to zero failed to compile the general byte theorem. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L979-L984) · [Module lookup](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L757-L762) · [Model](../../../lean/GoLean/Runtime/SourceFunctionName.lean)

All 60,007 Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The run covered seven boundary cases and 20,000 cases per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. Nine additional Go controls used two padded static name tables, a nonzero offset with absent metadata, zero offsets with nonempty byte-zero prefixes, a raw non-UTF-8 byte, and offsets into a name and at its terminator. All nine passed. Dropping the metadata guard failed one case, decoding the reserved offset failed two, using the wrong table failed one, and reading past the terminator failed five. Invalid offsets, unterminated tables, and string backing storage remain outside scope. [Comparison](../../../difftest/runtime/source-function-name/check.go) · [Runnable control](../../../difftest/runtime/source-function-name/control/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=srcFunc.name
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/source-function-name/control
```

Evidence SHA-256: `36e21cceeab6e769f94058fa49f9f7ff0ecded053193bbb633c67cbfc1aa87d3`
