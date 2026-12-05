# Direct-call domain for `decoder.applyBlack`

The first model assumed that the YCbCr drawing helper converted every standard
ratio. The fixed darwin/arm64 case `1 1 7 5 3 5 4 1 0 251` in the
[comparison](../../../../difftest/image/jpeg/apply-black/check.go) disproved
that claim on Go 1.27.0. The model expected the first pixel to be
`d0 ff 6a 6b`. Go returned `00 00 00 6b` with no error. The same branch
applies to 4:1:0.

`image/internal/imageutil.DrawYCbCr` returns false for those two ratios.
`applyBlack` still overwrites the black channel, leaving the first three
channels at their initialized zero values. The model and fixed cases now
preserve that behavior. Go's four-component SOF validation allows only
the sampling layouts that yield 4:4:4 and 4:2:0, so the direct-call
counterexample does not establish a public decode defect.
