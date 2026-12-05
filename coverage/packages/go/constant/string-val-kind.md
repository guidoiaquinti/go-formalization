# Independent review of `go/constant.stringVal.Kind`

**Verdict: FAITHFUL**

Reviewed author commit `cf7c39d` against Go 1.27.0 `src/go/constant/value.go`. Returns code two even on a typed nil string receiver because the method never dereferences it.

Pinned Go and Lean matched 500 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures agreed in both implementations. The control found 1 disagreement(s) when faulting on a nil receiver. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/string-values/review` after building `godiff-go-constant-string-values`.

The scope covers sequential acyclic trees and shared subtrees, with representable byte counts. Native snapshots check immutable descendants and exact root rewrites. The model abstracts synchronization and takes the formatted argument as an input for wrong-kind errors.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/StringValues.lean) · [Comparison](../../../../difftest/go/constant/string-values/check.go)

Evidence SHA-256: `725d03213b36c7f9c1c61c34a5951aa0469ed4ab660835ed90715beceaca2faa`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `ed0c82164fa52a69eb54e6c4a97ceed8326cf7dd8491fc528931b86e1d833a0d`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `c998f24a0250a07ba0cb061a763fe8bf1d529213376652e64431a1b9496c6e3e`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `92477db2c0e75edb5e61703ea90799a4054ff3ee10603b1b5e5926a785e1ff88`.

The method has no receiver access and returns the String code even on a typed nil. Lean states that result for any receiver and the overlay directly checks it.

The current replay passed 500 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. Panicking for a nil receiver changed one control.

Previous fingerprint `2cb262043a4b7ee3691ece1bf954fc351306a4373962f88fb35961deb70fd5f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7dbc9405084a9e0cae29100391bdeebb5547827ac76f299c4e327e984e33009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86e793885b16dc5ba4064a1611a41453e2534a73ffa42f5f82c257556112d160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d573f0ab496f5f2b4b52fd5a7aed90df35904c60ed1a8232b75ecba8fced944b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e33ab18a1df702a9a013ef59ebca29bea2840330307dfa01ccaf6b11c623a6cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d9330702e3b3644cf8f742ee825e614894d07ba7a3c67681760723079aa86a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28f7913ec75ed69b28b03c42e799c7955511d1e0454ae4f97499a183355b1711`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c96ed61727fe9266ad6e62a672cecbe94aee16a482c485e623f2c84e4d6078f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36703d1f30003de7e729c45eeca3982d38bf632caa761f22af1c43df05750d76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f5dccbf575f781f01f76fe14972c8f5fc87712fffd27a6bdf5a817e85e6b45f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26e7d24e4461c680b6d77c776e7f0e2d7c353c0a5e68f8e10f6f1e412695795a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a518d2a23f871ad25a29af91430feb8968c3669dc4aae6db02bff4c476649966`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f204bbb326d6f17eaeb74a54cc4fb6bd5f1c42f0f60c73773efe147b512b23db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57fc00a905a8a83406faf69426d805711fac9ba45917103559253db2a51d19e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bef60b3d2cb0ed58b3f26077ce5f985178b9dd6f3123a374018f73b7a5a4d4aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18bb1c4fab3da6124973b3be6b7056d349c6ee4254079ddfe289078b5b64ef4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a46624d2fd5a286c6a6b116ab2f46c1db39b4d6091eebaa05194f13462cc118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879c6b375be53c7ea0bbd7a7a34095aea524b858119e6ad2bcf7add369d90cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4eb746c36fe154874a9561d2d4de84cb92ff2a688188ccab62dec69cb6b2170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93e12467d190b8bd336797319df1cae266039fca7cb6bddeacdddb856c698dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bea429043a1c60b9fed0e8269b8e8e48db6b2943d7de8e840f50a7a7608dd4cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f134fa2bce8ee143540db0154c2387f709ac0515d59575636befa25d81848e3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6089d6119cbaca3377ad7f022e405289740e3163c0daccb5e2cb6088f949f85d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac5e8a8fdd4d0c911d3bb90d0dcd6e22c4e5ff26f46ee0795aff649d80a27e52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de98f290bad1a90482e72caa73117ee572f342e07b3085bc155bcfbde4e25478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51e4abf3e3996857e37753c386679935de9392798d5ef9f8e7b388e390f2a12c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
