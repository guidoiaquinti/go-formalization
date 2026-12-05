# Independent review of `compress/lzw.newWriter`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `08ea3f0a81d2a63459914680db7e72d37a3339352cd79587df3eadc2fec30eaf`


## Current independent review

The private constructor allocates fresh state and selects the initialization branch. All 144 constructor profiles passed through the private overlay. The control checks distinct writer pointers, direct sink identity and fresh code state without sink calls.

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-flow/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)


The pinned helper allocates a zeroed writer before initialization. The valid configuration theorem fixes every projected field, and the initializer cases fix invalid configuration state. Native comparison calls the private helper in-package. The shared constructor control checks allocation and destination observations.

Go 1.27.0 on darwin/arm64 agreed with Lean on 144 profiles. The registered reviewer control passed. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-flow/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/writer-flow
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/state-review
```

## Previous review

The private constructor allocates a zeroed receiver before init. The proof fixes all projected state fields for both orders and all valid widths. Removing the increment of the initial high code fails that characterization. Independent Go checks compare distinct receiver pointers and exact initial sink identity.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct constructor fixture. Exhausts 144 profiles over orders -1 through 2, literal widths -1 through 10, and nil, direct and wrapped sinks. No seeds. The registered scope applies to the observed fields, with delegate identity and exact error objects checked natively.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=newWriter
```

Previous evidence digest `717b83a2cd51dab99874e0dd021f6eccc56a6ea6027393671e664f067828bad7`.

Previous evidence digest `206c891138a9e7c122dd165a6d95235e779c1e27feacc892ce76f77394b5330c`.

Previous evidence digest `01b499e9fdcf177d7ac1bbd1a5f4d09bcf37fea5aae9c8c6216076788601ee22`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
