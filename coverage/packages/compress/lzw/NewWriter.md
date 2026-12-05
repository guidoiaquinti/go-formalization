# Independent review of `compress/lzw.NewWriter`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `8d67a8ecd22777cc530302e50c67cdfa96cd0147b11843c3f3917f83c2206202`


## Current independent review

The public constructor delegates to newWriter and returns a fresh concrete writer as io.WriteCloser. The valid configuration theorem fixes its code state. All 144 constructor profiles passed, covering nil, direct and wrapped sinks and invalid order/width cases. The control detects sink replacement, sharing or writing while constructing.

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)


The pinned public wrapper forwards all arguments to the private allocator. The valid configuration theorem fixes every projected initial field, and the initializer cases fix invalid configuration state. The independent overlay checks distinct allocations, sink identity, and zero delegated writes for a direct sink.

Go 1.27.0 on darwin/arm64 agreed with Lean on 144 profiles. The registered reviewer control passed. [Model](../../../../lean/GoLean/Compress/Lzw/WriterState.lean) · [Comparison](../../../../difftest/compress/lzw/writer-state/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/writer-state
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/state-review
```

## Previous review

The public constructor calls newWriter, which allocates a zeroed receiver before init. The new proof fixes all initial projected fields for both orders and all valid widths. Removing the increment of the initial high code fails the characterization. The independent LSB width-eight witness checks two distinct allocations, the sink identity, code state and absence of delegate writes.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0; exhausts order values -1 through 2, literal widths -1 through 10, and nil, direct and wrapped sinks. No seeds. 144 profiles.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=NewWriter
```

Previous evidence digest `2276e782ca07cfb19ea55ad30a2ee318d7581d028c98354861c80c5b43e806aa`.

Previous evidence digest `40fc011a7ec6dfebcebe953c047d72283e345f0644540e52e4dc445548f569f8`.

Previous evidence digest `cef638bd0b39eae38f7418a889ec787b37fad9b5bb1eac614accd57a24428adf`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
