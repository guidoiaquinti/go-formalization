# Independent review of `compress/lzw.Reader.readLSB`

**Verdict: FAITHFUL**

The general equation characterizes zero, one or two byte attempts at every supported width, including exact residual bits after success or source error. The native oracle independently assembles a bit list and checks original error identity. The width-nine control with bytes A5 81 returns code 0x1a5 and leaves seven bits in 0x40. With just A5 it returns the source error after two attempts and retains all eight accumulated bits.

The scoped Go 1.27.0 darwin/arm64 comparison passed 51,960 cases, including 960 boundaries and 17,000 per seed, and the reviewer control passed. PCG seeds were (17, 0), (103, 0), and (2027, 0). [Model](../../../../lean/GoLean/Compress/Lzw/ReaderState.lean) · [Comparison](../../../../difftest/compress/lzw/reader-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

Evidence SHA-256: `002df777478f59d0ea913d6fd84230de38bc9baa6cf26eefbc96b27b29ceec3c`

## Previous HOLLOW verdict

## Current independent review

The three registered equations are fixed evaluations. They do not constrain an arbitrary extraction width, residual bit count or initial bit word. A model that silently discards a nonempty incoming accumulator can satisfy all three equations because each begins with zero pending bits. The replay still passed 960 boundaries and 17,000 cases each from PCG seed pairs (17, 0), (103, 0), and (2027, 0).

Replayed the registered comparison and control on Go 1.27.0 darwin/arm64. Both passed. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderState.lean) · [Comparison](../../../../difftest/compress/lzw/reader-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

## Earlier independent review

The pinned function ORs incoming bytes at the low-bit count, extracts the low-width code and shifts the remainder right. The cross-byte witness consumes a5 81 at width nine and returns 0x1a5 with seven buffered bits. A one-byte prefix followed by an injected failure preserves the accumulated 0xa5 word and returns the exact delegate error. Using MSB extraction fails the cross-byte theorem.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct in-package fixture. 960 boundary profiles and 17,000 per PCG seed (17,0), (103,0), (2027,0), 51,960 per order. The registered scope applies to the observed fields, with delegate identity and exact error objects checked natively.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Reader.readLSB
```

Previous evidence digest `439ffcea36a7745701d422705e24b0bd6d59be4949ef34bd4d840969d662cd28`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
