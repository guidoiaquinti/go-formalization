# Independent review of `go/constant.unknownVal.String`

**Verdict: FAITHFUL**

Reviewed author commit `c483761` against Go 1.27.0 `src/go/constant/value.go`. Returns the lowercase literal unknown for the single receiver value.

Author evidence matched 150 fixed and 60,000 seeded rows at seeds 17, 2718 and 65537. Nine independent literal fixtures matched pinned Go and compiled Lean. The control rejected capitalizing unknown on 9 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/scalars/review` from the repository root after building `godiff-go-constant-scalars`. The replay used native 64-bit int codes.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Scalars.lean) · [Comparison](../../../../difftest/go/constant/scalars/check.go)

Evidence SHA-256: `0b781bf3f87bf14e81b8cd38ab578c90f90f2bca5dea5c196eb2c9319d435fc0`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `ce2a928ab694f622c619a5a9def33180f6996e65b4e24afa20c9de6d51e5f1ec`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `6378656b4aa67a48f8cd4cddbe943945ef695172a422bedbdd7f404d0037b2d2`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `6b8f278384fe90b03d7c751e277c61b0afae068b3ce99b32acf3ebf0571a8314`.

The method returns a lowercase literal. Lean proves the exact spelling and the overlay observes that method on the concrete value.

The current replay passed 150 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Returning the capitalized kind name changed all nine controls.

Previous fingerprint `8d8e6b3462b602b0e42fec21922e613b1d25d9c6508f7e16d0afc2d5354d1d2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d7fd26ef3e060652f20c57df01c79e0ea904884a684267316b75dccb04d13e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `772b4e82b4071352e1b31d7f4aff17b4e42c7c9abf6b6fd67da15c21bbeb929c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `693613efbd342c7b4ed634b396513b341476c3640967e193c53d5f6cccc0088a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d15a956d183352c5663ee260f3f087efc0d490d54434378cfae7b2d3be618af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f6808b27742ab5dafc3776d8566dfc914a05356a5bd49858223910f9f60b41d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab2a4c4f3ca7bae38b698b764ed80e8e3cb1c0b18535a10be8be581cbe46d7af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d554c017345f4452247154554fcbb25bd5930312356b7bbd50ee48aeb915c2c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a40caf57a30b0bd4fc44b5fcbc0f0e6230739ca1e2b756c302fa4da8fc419d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e31464a98eeae3586967ea0cb02fc4540267cb3c775a037a099e98b05f46f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc258e2e0164712584f3524aa22e2fa6cb39aec5985f4538ba51b95e68f8845f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68fc117b2298c798d85f22837f3f8bf3e4d24ef9b7028e452211f22d2fb67dbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6def6f0af920ce3d3cf8ad5bd82db725c5eaa4ac99141dc36c581c5211b694bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f776f7f62fd158270e77a659de69cb302f60135522f370998a96bc5872488bd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fd4814679191425084f1c91d6d2c5cbd565c22bb9ccc026ef1002e85bd2ca2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69d605897fc3964c0c2bd65e14df0ef34ac87ec457688d198b5958e3ab3a6dd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71370a9a1052d9d2289a824128762f6f95fb136cdc51c12f842724dbc464158e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc7de54a38148bb6c745d6f98ad77193e13e70cc38ffe9510146ee185f3bd23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `159eb032c955f1856622fbee33a574de51d1d8f08eb1e8621ca98c6de3dc7a64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85eaf54dd20225b5adb70d3e4b44a6b55bfaf4a8e7cd48e0550175b6e37c5578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0c8c28af125a1c7917507cb79f7352d9bbe61ee2b14c9a25d7a2740c7edab52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aab9cffc5c032bdfdae43e0568f11a1d94e263cfdd1c5d6556193660cf3fc5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ba1c613892e3bc348a919bf1b5ef0f8a1bde98298dd14ad41c429a76daa83e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b80d482298145024c6017c520f3a5866dfd173d6e755f2a0f8d28948448ade7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24dbfedbe68d8b5fb0d58dbc1b44c99f21c629998fd7bb4ac3570b9ecb507e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5c14c7649c5f00684f1367dd44ac1f7963490c3ff8439cc51fd457776a661e8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
