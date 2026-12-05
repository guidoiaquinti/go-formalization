# Independent review of `compress/lzw.Reader.readMSB`

**Verdict: FAITHFUL**

The general equation characterizes zero, one or two byte attempts at every supported width and fixes the high-end accumulator after success or error. The native oracle checks direct byte-read error identity. The width-nine control with A5 81 returns 0x14b and leaves seven bits in 0x02000000. With just A5 it fails after two attempts and retains 0xa5000000 with eight pending bits.

The scoped Go 1.27.0 darwin/arm64 comparison passed 51,960 cases, including 960 boundaries and 17,000 per seed, and the reviewer control passed. PCG seeds were (17, 0), (103, 0), and (2027, 0). [Model](../../../../lean/GoLean/Compress/Lzw/ReaderState.lean) · [Comparison](../../../../difftest/compress/lzw/reader-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

Evidence SHA-256: `cc6f759d2dea53b21b6c43eba5dce4be73c9e7488ee2707ca650a6308c036510`

## Previous HOLLOW verdict

## Current independent review

The two registered equations fix outcomes at width nine from a zero accumulator. A model that ignores pending bits at entry can still satisfy them. The scoped claim needs a general equation for MSB assembly, residual state and the incomplete-code return. The replay passed 960 boundaries and 17,000 cases each from PCG seed pairs (17, 0), (103, 0), and (2027, 0).

Replayed the registered comparison and control on Go 1.27.0 darwin/arm64. Both passed. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderState.lean) · [Comparison](../../../../difftest/compress/lzw/reader-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

## Earlier independent review

The pinned function ORs incoming bytes at 24 minus the buffered count, extracts the high-width code and shifts the remainder left. The cross-byte witness consumes a5 81 at width nine and returns 0x14b with seven buffered bits. A one-byte prefix followed by failure keeps 0xa5000000 and returns the original delegate error. Clearing failed-read state fails the partial-state theorem.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct in-package fixture. 960 boundary profiles and 17,000 per PCG seed (17,0), (103,0), (2027,0), 51,960 per order. The registered scope applies to the observed fields, with delegate identity and exact error objects checked natively.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Reader.readMSB
```

Previous evidence digest `0befa884d5c66b3f59248b6e0bdfa76f4a0abf2bccbb702e0e53d1fd323fcabe`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
