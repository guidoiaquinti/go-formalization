# Independent review of `go/constant.Val`

**Verdict: FAITHFUL**

Reviewed author commit `00c5d3e` against pinned Go 1.27.0. The literal controls distinguish an ordinary nil interface from the three typed nil pointers and from the typed nil string panic. A split UTF-8 sequence, NUL and a malformed byte verify exact flattening. The native identity control writes through the returned big-number pointers and observes the original backing values. All five Lean theorems passed the scoped axiom audit.

Pinned Go and Lean agree on 352 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject ten incorrect observations. String fixtures exercise one concatenation of two leaves and retain the registered concurrency and allocation scope.

Run the [reviewer control](../../../../difftest/go/constant/val/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/val/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Val.lean) · [Comparison](../../../../difftest/go/constant/val/check.go)

Evidence SHA-256: `a83e58fdabeed5aa240c25758f319086c62c4d8c948d5354e44e7cf63ad5992f`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `69db98ea6dcb4b1b7b1cc5cf848638f2f42500e3f90dc3e65a41e303174b8fea`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `df152b7666da98cf454ab1bc719aaf43abe1dc475f4ebb05fb105d1b4ea49975`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `b80c370d93f22fd52f9039fcbb7f7f2a79b3061cc3cafa6d865e3045de13f2f1`.

The source returns the concrete Go scalar or the stored big-number pointer, and delegates strings to flattening. The Lean model retains a reference tag even for a typed nil pointer. Native mutation of the returned big-number values checks exact storage identity.

The current replay passed 352 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. The control rejects ten altered observations, including treating a typed nil big-number pointer as a nil interface.

Previous fingerprint `f75cb31d7435795f815a89617e907d09c8aa765533c4bb838def8d2831ba5bab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a6ea8a5130a71947589285f7e7500cd758098eae1b10edddcf5cd3c021dd9d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fcb6dc9a973e6006f82c5ad442c47a62507f8669e1a6696fc174acd9404cdb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2fee1e0878ef8ba67d55271be865fa1f1f72e2259da7c19275887faebf69ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630ed449cf17060ea2e63d2823ba0a20024bfd4fa196564c213175eead05dab5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `471a76029553cbe79d8ece8ce80beed2e76fcbb72abd2c2a704c3fe7ea6392b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ddf0722f98c8c69bdf063657923ed0693f8f238942c1f03626fb1194705e23f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4787fcdac3e98a885820ee65b29096e4eb2f1007582513254e823e135b8381a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4d0b44e83082d47a4251805561431b35597a88ebc40c7e04fdc52a4701fd599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b52ad430c3805ed4a8febf4436d24f54582b1cae09acb312de467028beb25f46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4d5d0778329b722d789f4ff954857726b845d83e3b80a57fbcd1d9bae3a7400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11ae132a1b72ba13f026f802cbd1de5e4a0fbc957929c95fdc2e1f4d86c195ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d326a1650a6be5b91647f48128f94a65bc99eed7d7bea397ede84051e42c226a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a9e3deb234b38b364d17b01e6bd89bfb7096f54a93d00fc0f66c2c161f9a464`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d60b48b73bd4c02e614e9860356986433ba71cc184c935a1c8107978a0e19d77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67a013b9662f214eb4d17a33e941441ccf8e0c887d7c478f44e4bed1e23e336c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dba1d15ec0b9075bf395edf346aa7cb0f33601a7572670db6771bdb4e0f362de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c81c49a01f3d649a310b7145bb1816ef76627e31237893ea031c53ac2a90b79a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
