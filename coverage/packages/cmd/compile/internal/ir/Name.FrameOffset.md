# Independent review of `cmd/compile/internal/ir.Name.FrameOffset`

**Verdict: FAITHFUL**

Reviewed author commit `6fe481d` against pinned Go 1.27.0. The accessor preserves both signed int64 extremes. The registered projection or replacement theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 147 fixed and 65,536 field combinations, with offsets sampled at seeds 17, 2718, 65537 and 104729. Four independent literal fixtures reject nine incorrect observations. They distinguish a nil receiver, separate same-valued receivers, unsigned high bits and independent field changes. The native replay covers raw metadata on darwin/arm64. Later compiler behavior consuming those metadata fields remains outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-fields/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-fields/review`.
Evidence SHA-256: `5e049486b77ff5dafd1ae0d7bbda479e008cc390e20cdf56964d518d1f2e9a41`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `4e95248ea008630e40cf7b398252d24e279a2934ba6eea1a9fc71636e331c179`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `934d78ce5fa1d30ffe5352260081f2fe0022c37ab8446825bedf48819ec2ee1a`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `49766ae4894338373815b7fc311c44e1da7a91338f9a0880b2c293d8646a4307`.

The method projects Offset_, a signed int64. Lean stores its exact signed value and the fixture checks negative and extreme offsets.

The replay passed 147 fixed rows and 65,536 further rows spanning the pragma and operation widths, with offsets sampled using seeds 17, 2718, 65537 and 104729. Four literal controls passed on darwin/arm64 and rejected nine changed observations.

Previous fingerprint `5d9d0014273acab2696279e44683ddb2c3c5e2c4b87b9a4fda2f3d3ec6b91d92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7a6905199d8487a70c59c93658eefdd4433370fae30b24b3bf197d0eaff35d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `310a3524a8fc19369a6156997c712494a93a3aac9d9c3b5eaf72ebc2297b40e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcebfd3656978ccfdb662ef947506831761fdd868d0a9aa7ee4d850ddf9cbc68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `088a3a91d6854633e684413af319dd49ff4b4b1acea72c5bad1bc2d4cc4a9cfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a022de4ef1bf78c625105389d033e83b411f1e6d43f38ea29a803645b6b9a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccec43b290383c446889be706fbffe06e20c0f91ffbcf5b279d0a3d288edcd17`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
