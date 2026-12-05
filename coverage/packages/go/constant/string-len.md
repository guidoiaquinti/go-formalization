# Independent review of `go/constant.StringLen`

**Verdict: FAITHFUL**

Reviewed author commit `cf7c39d` against Go 1.27.0 `src/go/constant/value.go`. Uses nonmutating string length, returns zero for Unknown and preserves the exact wrong-kind panic text. A typed nil string faults separately.

Pinned Go and Lean matched 500 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures agreed in both implementations. The control found 1 disagreement(s) when panicking for Unknown. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/string-values/review` after building `godiff-go-constant-string-values`.

The scope covers sequential acyclic trees and shared subtrees, with representable byte counts. Native snapshots check immutable descendants and exact root rewrites. The model abstracts synchronization and takes the formatted argument as an input for wrong-kind errors.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/StringValues.lean) · [Comparison](../../../../difftest/go/constant/string-values/check.go)

Evidence SHA-256: `5c6925da724dc7aee9918036403101ec7ff88e98b14eaddb13441c800fbc69ac`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `d9e28a024c827a553eca806d8d83e57365afc87e1b97831642d935a5e71ee37f`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `0cd8fbbdbac899264b82cec821986b61878ee63555c036185beca7724d3bb3f3`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `e894d3a5554308942ea341c54f938898299e54adfadd5d538e118a216e34328a`.

The dispatcher uses the internal length operation for strings and zero for Unknown. Lean captures the wrong-type suffix and typed-nil behavior, and the overlay checks that the lazy tree remains intact.

The current replay passed 500 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. Panicking on Unknown changed one control.

Previous fingerprint `3318eec67d2231b325201687f78e7057a4cd3724241c7079010963f2b8da3d79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3b0ee5f69b0fd1c18f1d43ef0b7483cdecfb9a7338d120d769c338549b60947`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `768ebb31024f6da158ef467e40594cff03e242552a83f9a3ace334ea395499ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dde70be609428e680adf31609bef8c2257828e65cf4ea83f79bbbcda3846180a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da957ad5bce5166dc24249cf348220d20e6ed1c27f9db70d159dbd41d00c2ff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45da3d2d60a603b33ed377fc0a1533bab66391fe63cd862423349dc90301a9f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a65b67c284606e7eba4af7f57082e08ea49465572097fc838321c107ea87feb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01bc186292bade6b1252cf002f256696c588080279880e1a8702d844b1ac4297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be9c809909ffde78439376b16690cfcabba71815b039ba24fee5e0d43e0beaf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e7aa0ee0827674d41bd63924860aca25129b4493f0d7bc59c4cd4d6b957c371`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58cca54e03805670ee7c4382953fb43529a2d7f63ff00c11ed29c9a915b906dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0411dd621dfbe54b415c0938029bab5d0c80b76492d3584e9c15194a15fd9c3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e340673464adc728ee78b5ace59505096d6a9b0295e8ac6c570b5c9e8eb9e61d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1e112a98e2b1d5c74beb90a22c5a78d20aabf44d6a974006965d25dfdc923a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76be593f663a0c92f9479bec64e228a0a460862bf03de9e61f458bf38352699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53df26d80bb57c12835fb4f73c4da58e73f7538011ad60962919c0174733ec23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ad03fd249908acb1abc99ae075badf36bcf9de46d0a50d846ce047cb9bd7af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02b6a622bf484797a00acbb513ee91c19e13877fe64953c4d551b7d2d178e03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44c9e2abc78c85683062fe7cb63cca860a0eedb7147eac422531c6ec1f6f1e7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cfb69f5174360f341f0a15acef38e75889aefc6d454c7164f0aa00a03c650bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb1b741790c776cef5d781cfb22bfe22ed2a8f7644aaede9e13c4f2b0c41992c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2740c03b9c6c552415a08caf6efd9b88e588113596fbec44bf21c5f298911ad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3379e20d04b79fe60e7420d8f17d094491109ec4140e0864f5a655f883a5404c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ade9423ddb36aff50d64d7b9c4abbd86ca83bb0d8305e35d0f313142746c28fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e43f0f260ac5b0cb6e64d456314c5a1cf5a01a376999dff7487cee2e45955a19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cc5597c389ad9a42a97fe65d478bfd52a23fd8eb9abb61f6e9eb0d7861bc6bc`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
