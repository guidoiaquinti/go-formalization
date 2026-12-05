# Independent review of `compress/lzw.Reader.decode`

**Verdict: FAITHFUL**

The independent review checked pinned literal, existing dictionary and forward-reference expansion, clear, terminal, and invalid events. The branch equations fix dictionary insertion, width and saturation changes, and the 4,096-byte flush. The seeded Go oracle stores fully expanded dictionary strings instead of traversing prefix pointers. The control checks that codes 1, 6, 4, 2, 5 yield bytes [1, 1, 1, 2], and that a source error after 0, 1, 2 retains output and the widened code space.

The scoped Go 1.27.0 darwin/arm64 comparison passed 52,135 cases, including 1,135 boundaries and 17,000 per seed, and the reviewer control passed. PCG seeds were (17, 0), (103, 0), and (2027, 0). [Model](../../../../lean/GoLean/Compress/Lzw/ReaderDecode.lean) · [Comparison](../../../../difftest/compress/lzw/reader-decode/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)

Evidence SHA-256: `b91f65c359c1cfaa19a0cf66a1cfed651b3574ca40a543cff0ef38c850d010ce`

## Previous HOLLOW verdict

## Current independent review

The code-event model follows the source branches, and the registered proofs observe representative width, clear and forward-reference scripts. Their concrete cases do not constrain arbitrary reachable dictionary expansions or the output threshold. For example, changing the flush threshold from 4,096 to 4,097 bytes would still satisfy the current equations. The comparison passed 1,135 boundaries and 17,000 cases each from PCG seed pairs (17, 0), (103, 0), and (2027, 0).

Replayed the registered comparison and control on Go 1.27.0 darwin/arm64. Both passed. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderDecode.lean) · [Comparison](../../../../difftest/compress/lzw/reader-decode/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)

## Earlier independent review

Pinned decode keeps looping through a clear code after resetting the code space, and flushes pending output on a terminal or source error. Lean now checks the forward-reference expansion, reset and width transition on two complete scripts. Removing the repeated head from the forward code fails the new theorem. A separate theorem and native control stop immediately after clear and EOF, before a new dictionary code can hide retained state. This checks invalidation of the last code, reset width and high code, and preservation of the unread literal. Retaining the old last code fails the new theorem. The independent native control also checks width four and a three-byte output flush after a delegated read error. The comparison abstracts byte reads to supplied code events and restricts initial states to the recorded dictionary scope.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct package fixture. 1,135 deterministic boundary profiles and 17,000 per PCG seed (17,0), (103,0), (2027,0), 52,135 profiles.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Reader.decode
```

Previous evidence digest `e54e0c4bd8bda9554be5a785ba737331581cf8b2c6629d0677461020414cf040`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
