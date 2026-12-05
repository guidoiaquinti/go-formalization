# Independent review of `compress/lzw.Reader.init`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `2e024340a711a25ae8a171a84d042deb9d0d5ab1b2fe949aa85a2b2e685b77ef`


## Current independent review

The theorem equations preserve existing state for an unknown order and specify what the selected order changes before a width error and after successful initialization. All 288 zero and dirty receiver profiles passed. The invalid-width control preserves the existing source, buffered bits and pending output.

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderState.lean) · [Comparison](../../../../difftest/compress/lzw/reader-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)


## Current independent review

The pinned source chooses the bit reader before validating width, and changes those fields only after validating their respective arguments. The success and invalid-width equations characterize these updates on an arbitrary incoming state. The 288-profile replay and dirty-state control covered preserved receiver fields.

Replayed the registered comparison and control on Go 1.27.0 darwin/arm64. Both passed. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderState.lean) · [Comparison](../../../../difftest/compress/lzw/reader-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

## Earlier independent review

The pinned source chooses the bit-reader method before testing width, stores unknown-order errors first, and preserves unrelated fields. The new proofs cover both valid and invalid widths with either selected order. A clear-code increment breaks the valid-width proof. The independent witness submits an invalid width to a dirty reader and checks its existing source, bit word, output index and unread bytes.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0; exhausts order values -1 through 2, literal widths -1 through 10, and nil, direct and wrapped sources. No seeds. 288 zero and dirty receiver profiles. The registered scope applies to the observed fields, with delegate identity and exact error objects checked natively.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Reader.init
```

Previous evidence digest `531aca349ccac66682e8337391382bad401f43751ac7549d077c8b9d15f0951f`.

Previous evidence digest `bd35f7f5b8464dba9e7d736b11457b1ee1c71490936305810c5fab73f9f09b03`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
