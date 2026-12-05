# Independent review of `go/constant.ratVal.String`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FloatString.lean) · [Comparison](../../../../difftest/go/constant/float-string/check.go)

Evidence SHA-256: `a125898b2ef08fd519481c440999ae5f2e0488ae7e3c9a05248de8f45d350f6e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2e6f217bb7da6c7b47e4281c99367d7f857f057938be41593c2d5f8f2fd9b2c8`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `facf62258b4973506125aaa0180c17cfa9b429a468ba5d04cc88e665f20bddf6`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ef6b523f45cd626518a6efb0694b8fde181eb5470f8686ba7e639528ea5e7255`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `380d67ce92390acbbca7b9bb5f077a442e1d9feac2d6ea976cfd7a48a4a3b575`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b8cbd09a27e765b7516fb984ccec08d801441996526cd8d306ce21c2b99eb5de`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `05d6eaa77b30184a310034a20c990f86cf615e422f58514cfafcf5218a1b74f8`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4fb2e81d88be42dd91dd7a97329f9949a8ecdc8c0789f778fdd5cb2bd336b972`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0281e638f4c1c83fdc1eda43554191b79704e9101372e8a8aa9756bbe279c7ac`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `36d3283da11017ea4084baf0c77503c8a24c533c3fefcff6f4edfa15333f3358`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0796a040bab3b9b966c9c2014ccd2498ccab3389ffc9912191a583cb38f919f3`.

Pinned Go calls rtof to round a canonical rational to 512 significant bits before float formatting. The model uses that precision and delegates to the float renderer. In the control, the rational 1 + 2^-53 + 2^-600 prints 1 after the intermediate rounding, whereas bypassing it gives 1.0000000000000002. Additional fixtures reject exact fraction text and integer division. The differential matched 252 boundaries and 60,000 sampled private calls on darwin/arm64. Nine literal rows per Lean profile and nine native fixtures covered both rendering declarations, with native amd64 unexecuted locally.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/float-string/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
