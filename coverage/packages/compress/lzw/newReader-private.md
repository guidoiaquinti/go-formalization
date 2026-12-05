# Independent review of `compress/lzw.newReader`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `cab8fa88f3169798df0cedd138234ec7a14518917e195e42c6d6bc1fbee4702a`


## Current independent review

The private constructor allocates fresh state and selects the initialization branch. All 144 constructor profiles passed through the private overlay. The control checks distinct reader pointers, direct source identity and fresh code state without source consumption.

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderState.lean) · [Comparison](../../../../difftest/compress/lzw/reader-decode/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)


## Current independent review

The fresh-state model delegates configuration to the modeled initialization, and the registered equation fixes all projected fields on success. The direct private comparison covered 144 profiles. The native control distinguishes aliasing the receiver and replacing a directly usable source.

Replayed the registered comparison and control on Go 1.27.0 darwin/arm64. Both passed. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderState.lean) · [Comparison](../../../../difftest/compress/lzw/reader-decode/check.go) · [Reviewer control](../../../../difftest/compress/lzw/state-review/main.go)

## Earlier independent review

Allocates the receiver before init. The new proof fixes all projected state fields after successful setup for both orders and every valid width. Setting clear one too high fails the characterization. The in-package witness checks fresh allocation and identical delegate identity independently of the public constructor.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct private constructor fixture. Exhausts 144 profiles over orders -1 through 2, literal widths -1 through 10, and nil, direct and wrapped sources. No seeds. The registered scope applies to the observed fields, with delegate identity and exact error objects checked natively.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=newReader
```

Previous evidence digest `5128586a74e8a9306549203eedb0dad450986f975877dc923656334fbbdc143d`.

Previous evidence digest `7ddba21b0c3d8344b71ed9e88db9f485fac974025dfed8aefb2a0272eb92e58c`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.
