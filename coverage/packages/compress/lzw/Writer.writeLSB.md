# Independent review of `compress/lzw.Writer.writeLSB`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `43d441321f0b01bee5e4c80003802cade4430708867feed68fbd30f9d2162f6c`


## Current independent review

The general specification records each attempted byte and retains the failed byte in the accumulator. The control attempts 0x95 and 0x57 and retains nine bits with accumulator 0x157 after the second write fails. The bit-stream comparator passed 52,440 profiles, including 1,440 boundaries and 17,000 per PCG pair (17, 0), (103, 0), and (2027, 0).

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)


The independent reviewer checked that the source combines the aligned code and shifts the buffer only after a successful byte write. The theorem covers zero, one and two attempts with exact residual state on failure over every registered width and pending count. The bit-stream oracle passed 52,440 profiles, including 1,440 boundaries and 17,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0). The second-byte failure control attempts 0x95 and 0x57 and retains nine bits with accumulator 0x157.

The comparison and control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Writer.writeLSB`. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

Previous evidence digest `1821e4a530ea13ba7868398e35a80989a9bb883bfef6726e1e3c4ed6e444af92`.

## Previous HOLLOW verdict

The executable compares emitted byte attempts and pending state. The registered theorems constrain two literal inputs. Altering the first-byte failure path for a width-eight code with an empty buffer could preserve both theorems. The general relationship between the initial concatenated bits, emitted bytes and returned pending state, for successful and failed attempts, needs a theorem. The second-byte failure control confirms the fixed trace 95 57 and pending state.

Go 1.27.0 on darwin/arm64 agreed with Lean on 52,440 profiles, including 1,440 boundaries and 17,000 per PCG seed pair (17, 0), (103, 0), and (2027, 0). The registered reviewer control passed. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/writer-state
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/state-review
```

## Previous review

The pinned function places the new code above the current low pending bits and writes complete bytes low-first. The independent second-byte failure witness checks that 95 57 were attempted, the first byte was consumed, the failed byte remains pending and the original delegate error is returned. Clearing failed-write state fails the theorem.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct in-package fixture. 1,440 boundary profiles and 17,000 per PCG seed (17,0), (103,0), (2027,0), 52,440 per order. The registered scope applies to the observed fields, with delegate identity and exact error objects checked natively.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Writer.writeLSB
```

Previous evidence digest `6528277fcb6d0ce62ed8bfeb4fc3a4173755984ec82047994f74f7eb378d1651`.

Previous evidence digest `266fb5a4da3763f3afe9a93393e9dd2c31e13df242a2dbc7b35ce82be3e08794`.

Previous evidence digest `026ed124a3f6699fb2776ea467fb487fbd7e58f1313cfe248470fca2f2533950`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
