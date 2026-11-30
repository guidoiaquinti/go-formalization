# Independent review of `runtime.markBits.advance`

**Verdict: FAITHFUL**

Evidence SHA-256: `265ff9bb24d245d50f796ced6c61102b42c1b64ef08f0ea5262a33d977156cd0`

Reviewed pinned Go 1.27.0 `src/runtime/mbitmap.go:1295–1303`. Crosses to the next byte only for exactly 128, then resets the mask to one. Multi-bit masks with the top bit set take the ordinary byte-shift path. Exact cases check both a 32-bit boundary and uintptr rollover while crossing bytes.

The focused Lean build and all 65,536 byte/mask pairs passed on pinned darwin/arm64, with the index drawn from eight rotating uint64 boundary values. The independent control passed six Lean literals and six alternate checks, four native single-step cases, and one native trace over two adjacent live bytes with a third sentinel. Concurrency and memory ordering remain outside the isolated model. [Independent control](../../../difftest/runtime/mark-bits/review/main.go)
