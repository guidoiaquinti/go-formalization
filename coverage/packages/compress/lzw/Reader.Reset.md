# Independent review of `compress/lzw.Reader.Reset`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `40b0eba6b9ea682246230cdaae9ce75b2557da2ab482432eb9a1e201272f2f61`


## Current independent review

The theorem equates reset with initialization on a fresh reader, including an empty pending buffer. All 144 dirty receiver profiles passed. Reset with an unknown order clears the old source, bit state and pending bytes before storing the new error.

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderState.lean) · [Comparison](../../../../difftest/compress/lzw/reader-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)


## Current independent review

The fresh-state equation covers all order and width arguments, including rejection. The 144 dirty receiver profiles and native invalid-order control distinguish retaining a prior source or unread bytes.

Replayed the registered comparison and control on Go 1.27.0 darwin/arm64. Both passed. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderState.lean) · [Comparison](../../../../difftest/compress/lzw/reader-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

## Earlier independent review

The source assigns a zero Reader before init. The fresh-state equality covers every order and width, including invalid ones. Retaining unread data breaks the theorem. The independent invalid-order case checks zeroed bits, source, selector, output index, and pending slice.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0; exhausts order values -1 through 2, literal widths -1 through 10, and nil, direct and wrapped sources. No seeds. 144 dirty receiver profiles. The registered scope applies to the observed fields, with delegate identity and exact error objects checked natively.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Reader.Reset
```

Previous evidence digest `f7e1052448af2311ff4bb45085e73e7862fc337f55988afab3e658d08535929d`.

Previous evidence digest `884bbc8929c6859acde1efb4d108db2226f626fe9640c5673c60118446bc8e49`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
