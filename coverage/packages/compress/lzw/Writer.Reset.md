# Independent review of `compress/lzw.Writer.Reset`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `194bb47dde9fd821d6aac8bf30be8798bb4fbe9e3ffdc684426dac85f50daf2b`


## Current independent review

The theorem equates reset with initialization on a fresh writer, including a cleared table marker. All 144 dirty receiver profiles passed. Reset with an unknown order clears the old sink, bit state and dictionary marker before storing the new error.

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)


The model starts from a zero receiver just as the source assignment does. The fresh-state theorem applies to all modeled arguments. The invalid-order control distinguishes retention of old bits, destination, dictionary and saved code.

Go 1.27.0 on darwin/arm64 agreed with Lean on 144 profiles. The registered reviewer control passed. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/writer-state
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/state-review
```

## Previous review

The source assigns a zero Writer before init. The fresh-state equality covers every order and width, including invalid ones. Retaining a dictionary entry breaks the theorem. The independent invalid-order case checks zeroed bits, selector, destination, dictionary and saved code.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0; exhausts order values -1 through 2, literal widths -1 through 10, and nil, direct and wrapped sinks. No seeds. 144 dirty receiver profiles. The registered scope applies to the observed fields, with delegate identity and exact error objects checked natively.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Writer.Reset
```

Previous evidence digest `e71f2bb6fd83418213b16bb6868c1d3436b9730c3b9f0428035cfd5e04db833a`.

Previous evidence digest `1f813e6bc6aed79a8a7ab7f2c074eaeb79c0873378da811ee5902e56e7b01fda`.

Previous evidence digest `8a1f7d7f7de977f0f322a9d755f73c8a5b66dd9fc32d089324cac76c76b1ba10`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
