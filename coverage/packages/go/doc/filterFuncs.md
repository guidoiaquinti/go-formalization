# Independent review of `go/doc.filterFuncs`

**Verdict: FAITHFUL**

Evidence SHA-256: `dc2ef2c46789a8241b264def0517cd57fd552cb68b5e24079bc0e79bcfa5f3da`

The theorem proves stable prefix compaction, preservation of the untouched suffix, and ordered callback names through the first failure. The independent native control checked slice aliasing and capacity, a reached nil entry after prior writes, and nil callback behavior on empty input. A pinned-Go source mutation returning a fresh copy failed the alias assertion.

The scoped comparison passed 51,008 profiles on Go 1.27.0, macOS/arm64, including eight fixed cases and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. Callbacks that mutate the input backing array or the Func fields are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/FilterFuncs.lean) · [Comparison](../../../../difftest/go/doc/filter-funcs/check.go) · [Reviewer control](../../../../difftest/go/doc/filter-funcs/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=filterFuncs
```
