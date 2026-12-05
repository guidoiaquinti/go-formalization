# Independent review of `go/doc.filterTypes`

**Verdict: FAITHFUL**

Evidence SHA-256: `d747d565cda48e58841faba5914d34b3eb8f201760ce7af1558101ba8fe85cbd`

The Lean theorems characterize stable outer compaction, preservation of members after a direct match, and partial state after filtering variables panics. The independent native control checked both direct-match short-circuiting and a panic after the constants slice was committed. A pinned-Go source mutation that filtered variables first failed the committed-state assertion.

The scoped comparison passed 51,010 profiles on Go 1.27.0, macOS/arm64, including ten boundaries and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. The model requires disjoint Type records and member backing arrays, and callbacks that leave the input unchanged. Concrete addresses and panic payloads are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/FilterTypes.lean) · [Comparison](../../../../difftest/go/doc/filter-types/check.go) · [Reviewer control](../../../../difftest/go/doc/filter-types/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=filterTypes
```
