# Independent review of `go/constant.stringVal.String`

**Verdict: FAITHFUL**

Reviewed author commit `ee01fa5` against pinned Go 1.27.0. The limit applies to runes in the quoted result. The fixture with 70 ASCII letters stays whole, while 71 accented letters exercise truncation to 69 quoted runes plus three dots.

Pinned native Go and Lean matched 1,824 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures rejected six incorrect outcomes. The Lean scope takes delegated quote results and successful component renderings as inputs. The native overlay checks concrete quoting, lazy flattening and slice reuse within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/display/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/display/review`.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Display.lean) · [Comparison](../../../../difftest/go/constant/display/check.go)

Evidence SHA-256: `3fecb383743e5dfe3d5d75017b77e861fb0483c134255402bd9163f75d8e4ade`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `9db0e1f16e030ef117fef09138a22bd4f2a8be94b052bb4a234901eb4d3e6029`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `167dd09a95da4175c453382fa6fae1f9bdfbaf3ad09ed5e95b54b2d31288ca9c`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `da64ff9143822555e293be006c7b189db5c8135833fe3690c09e339af355294c`.

The source quotes the flattened tree before counting runes. The model receives those quoted runes and keeps 69 before appending three dots only when the count exceeds 72.

The current replay passed 1,824 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Returning the unshortened quote failed the long multibyte fixture.

Previous fingerprint `6e4e033500d47e81bd47e8b5dcd3bee8b1d82a922d29cdde5b9a0ab6f126e007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `301af6a6a1845e6a4058dcbe03a8e90f1f57cd3ab7aac3f8dac27b093fed3e03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c210ac1a62ee4666a85bb0d095af041cb408d5af2d2f6d671e7ca16641d5b030`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7872bca45bd594ea7797ef9edfce5045223c5f2feda88abe55c3c105cf2f4a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f017da97f01d0d75867d40e642c2ee680ac8feb3e519b67ce601eed1fefd1889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1683b34d1669023c195eec9d819fa15c02f1f9ffa7e84bab34d80f08d9ba1a40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ce282a3e6949a80bf5dcaecaa46bf3ff953f1688d7da2ae0b11dfb590063fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83381d70100f369580027fca64fcf5b401bbcf2ea5a2bdd168f7dc68b8d21c75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1259f9e6a26059d78e23dced4588d33e3871f479544b52e3dade4f9612eeb7fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f4f0518cf8bc39e26ad30ff25c0ac2f09eb19d9eae4f767fc0e88d3f5d3e170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a6baf3568f5418bcc07cfb9c413010907d4819fe9108d1cd2dfe37bfbfe92de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `469d055bc66c2839c6b4b10d61de1e8661a64fd4d643d63499741b9ab5d49148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `687e5c13a7acace57492e8e073d4769eab246971531269fb134da8f86e378a89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4a130c017848d6177206ceabbbbd0c0fc75b3ea7fe605ef90a2f91c13a1bf6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b162c950a5825162e272a4fc2d9f4574e79ef0c8131576c8ffd68e5554632e8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d0e7177b0ba8406cac5bfbada205db321c03815236079972002532b4ed7d61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a785046e529b9e79831f9044a8a73745242fd261779084efedfea6ff44a9755`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b90c2209518bf33f3a37edb785410353ef5e1e5aa929eade3b289e7e0602e25f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac575ec3e9436306c87878a0817aadfb19b564f5dece158f025ef18357da6ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9052d5a3573f5387d2257f4e20d2c686cb68057e14749604dd633838903d3c4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83939b3d20ccd8be2298c51cd143d187773b1faae26ed4b5c7da7bc22ab4551d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `885aa9014039cdbefd76e921335d8c1a4b02d749ad1ec5b6d10498cd2f7ab4b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24e6f967527ff026c6d37c8f4c0ccdd7670f321a6eba2bd0f9cb99369f0236ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f28e54f0278010fbfa1ce0717ae2e97f841042f20d1a8bec6fdfbf571043546d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
