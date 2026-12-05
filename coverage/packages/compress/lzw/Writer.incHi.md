# Independent review of `compress/lzw.Writer.incHi`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `ac006b6a50d7f85ec5e0315f05f9a9995ea2b4b3664716beff516ce066bf6770`


## Current independent review

The four general equations cover ordinary increment, width growth, and saturation with either callback result. The control checks the attempted clear and preserves the populated dictionary on failure, then checks the reset to index 5, width 3, and overflow 8 on success. All 336 state profiles passed.

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/WriterFlow.lean) · [Comparison](../../../../difftest/compress/lzw/writer-flow/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)


The independent reviewer checked the source order of index increment, width growth, clear emission and reset. The four general equations determine the entire observed state and the attempted code and its width. All 336 deterministic profiles passed. The control starts at index 4094 with a populated table. Clear failure preserves the table and incremented index. Successful clear resets the index to 5, width to 3, overflow to 8, and empties the table.

The comparison and control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Writer.incHi`. [Model](../../../../lean/GoLean/Compress/Lzw/WriterFlow.lean) · [Comparison](../../../../difftest/compress/lzw/writer-flow/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)

Previous evidence digest `044d7bf56338cbc745a4365260656b8e09792c2607a8fbbaebe26f9ca63a63fa`.

## Previous HOLLOW verdict

The successful saturation theorem checks dictionary clearing and the failure theorem checks one concrete rejected clear. A change that returns the wrong width on an ordinary overflow can satisfy both. The general ordinary and overflowing transitions, plus all successful saturation code, width and overflow fields, need theorems. The independent control confirms retention on rejected clear and reset on successful clear.

Go 1.27.0 on darwin/arm64 agreed with Lean on 336 deterministic profiles. The registered reviewer control passed. [Model](../../../../lean/GoLean/Compress/Lzw/WriterFlow.lean) · [Comparison](../../../../difftest/compress/lzw/writer-flow/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/writer-flow
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/flow-review
```

## Previous review

The pinned function increments hi, grows width at an overflow, and clears the dictionary only after a successful clear-code callback at saturation. The independent control makes the first saturation clear fail and checks retained dictionary and incremented hi, then reruns from the same boundary with a successful callback and checks the reset. Clearing the dictionary even on callback failure fails the new theorem.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct fixture. 336 deterministic state combinations. No seeds.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Writer.incHi
```

Previous evidence digest `44a6b7416f89558cc5f080a2fddb105bb57f1e03e0f28d1188e312c91b05704d`.

Previous evidence digest `e60657e9dc6411dd6199c1a23dd939d904f81e8a6c52fbcc0c459138dd74f3dd`.

Previous evidence digest `25b025a45aa1c552068272a9d9249e5e5c0084a0b5287cf93a40884af2bdf70d`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
