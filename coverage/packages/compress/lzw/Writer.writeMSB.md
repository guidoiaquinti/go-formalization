# Independent review of `compress/lzw.Writer.writeMSB`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `0ffa2c5018eacfd7309d15956d449746144cd64b05730a27a55027867534013c`


## Current independent review

The general specification records each attempted high byte and retains the failed byte and its bit count. The control attempts 0xad and 0x5e and retains nine bits with accumulator 0x5e000000 after the second write fails. The bit-stream comparator passed 52,440 profiles, including 1,440 boundaries and 17,000 per PCG pair (17, 0), (103, 0), and (2027, 0).

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)


The independent reviewer checked that the source combines the aligned code, takes the high byte, and shifts only on successful writes. The theorem covers zero, one and two attempts with exact residual state on failure over every registered width and pending count. The bit-stream oracle passed 52,440 profiles, including 1,440 boundaries and 17,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0). The second-byte failure control attempts 0xad and 0x5e and retains nine bits with accumulator 0x5e000000.

The comparison and control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Writer.writeMSB`. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

Previous evidence digest `f64ae4de95bbfa6846cf07b432e8b1c40e048bdf6575cab95c99b83d5f5d6e82`.

## Previous HOLLOW verdict

The executable compares emitted byte attempts and pending state. Both theorems are fixed failures. For example, corrupting the residual pending width after a successful whole-byte write would leave both theorem statements true. The full success and failure packing recurrences remain unproved. The second-byte failure control confirms the fixed trace ad 5e and pending state.

Go 1.27.0 on darwin/arm64 agreed with Lean on 52,440 profiles, including 1,440 boundaries and 17,000 per PCG seed pair (17, 0), (103, 0), and (2027, 0). The registered reviewer control passed. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/writer-state
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/state-review
```

## Previous review

The pinned function aligns the new code below the pending high bits and writes complete bytes high-first. The second-byte failure witness checks that ad 5e were attempted, the first byte was consumed, the failed byte remains pending and the original delegate error is returned. Clearing failed-write state fails the theorem.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct in-package fixture. 1,440 boundary profiles and 17,000 per PCG seed (17,0), (103,0), (2027,0), 52,440 per order. The registered scope applies to the observed fields, with delegate identity and exact error objects checked natively.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Writer.writeMSB
```

Previous evidence digest `07d2bea302550beefa3da7f9bf7eca71b1ed03964b979fc2da01c721cbede4c0`.

Previous evidence digest `5be02898302c6b1d61130d5a2e745c747e8a244aab905656261bed73723dbaea`.

Previous evidence digest `f6401c4dd7d19bc3cf32723a7d4c0ca3632099e4e8e445a1c4e0c95f71226dca`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
