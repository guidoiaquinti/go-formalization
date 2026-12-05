# Independent review of `compress/lzw.Writer.init`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `ec0215b5b6b4ca9961f23e7491ae7b6805ff3d95eed4e453d2aadd72ed30d159`


## Current independent review

The equations distinguish unknown order, a selected method with invalid width, and full initialization. All 288 zero and dirty receiver profiles passed. The invalid-width control preserves the old sink, order, bits and dictionary marker.

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)


The pinned switch selects the packing method first and rejects an unknown order before inspecting width. The valid and bad-width theorems characterize the projected replacement fields and retained receiver state. The unknown-order control confirms precedence and the dirty-receiver control checks retention with a valid order and invalid width.

Go 1.27.0 on darwin/arm64 agreed with Lean on 288 profiles. The registered reviewer control passed. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/writer-state
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/state-review
```

## Previous review

The pinned source selects the bit-writer method before validating width. Invalid widths preserve the stored order, dictionary and prior bit state. The new proofs characterize both width branches for either selected order. Removing the initial high-code increment fails the successful initialization proof. The dirty-receiver witness checks error text and preservation of sink, dictionary marker, bit word and order.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0; exhausts order values -1 through 2, literal widths -1 through 10, and nil, direct and wrapped sinks. No seeds. 288 zero and dirty receiver profiles. The registered scope applies to the observed fields, with delegate identity and exact error objects checked natively.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Writer.init
```

Previous evidence digest `cb8e7be3e20323ac18b8b7787fcd5f199f253bc66e070441dbeffddb7f955a61`.

Previous evidence digest `de3bb60b76276f45dd8efe6dd338a57b21432d8575d8b729d9db8f0850fb715c`.

Previous evidence digest `e7d1dea1996e78a3fc21f3e6273ebbb9587d750c282c4482b614275be1aa76dc`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
