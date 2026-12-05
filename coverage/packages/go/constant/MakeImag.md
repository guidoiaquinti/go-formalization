# Independent review of `go/constant.MakeImag`

**Verdict: FAITHFUL**

Supported real numeric representations become the imaginary component of a complex value with compact integer zero in the real component. Unknown passes through. The control distinguishes this branch from accepting an already-complex or a typed nil string value.

The author scope covers canonical value representations, finite acyclic complex values, Unknown, nil interfaces and typed-nil strings. Scalar payloads are abstract identity tokens and panic is modeled as a generic outcome. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 200 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Eight independent literal controls passed. Reversing kind-check order disagrees on the two nil and Unknown permutations. Swapping components disagrees on the nested projection and scalar promotion controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/complex-components/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ComplexComponents.lean) · [Comparison](../../../../difftest/go/constant/complex-components/check.go)

Evidence SHA-256: `c6df9f23a6929e81fa1cb0791082c38c2ff3a67c7cd4a6bd8c2becae9c4c1570`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `83aba7667782e6d13d6691e5134e637a6c475682c9b10fbbbf49cd178e9131ed`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `d6b8cb500d2a0307c3041b4c39582080bfb0336947b444417e332ef46c7f8a35`.

The pinned type switch retains the input real numeric Value as the imaginary component and inserts a concrete compact zero in the real position. The model also observes Unknown propagation and wrong-kind panic class.

The current replay passed 200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. Putting the input in the real position failed a rational fixture.

Previous fingerprint `57016c227ee27ef8cb05743d1c05fe830f910d3f3411a49b16b4fd52faf2d9a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e1c2717dae7b1acc4b22b0dc5ce6a58ea3307a075db0e9258e52024a27439c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c23a59b7411959c93ae014ede6b5fc2d4b89c077264f2c34f6740fb5fe234c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5458e69ae5f55099a4aa343e320050ecd5bee29408d21b1e33dfa5e834e78f44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b98995915aa427baf97275672cfeb1d148a31ede51b3daca5b09b0534a5f5dfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21550c68b0e6322b16148782058badc12e12eb270d2659e8927715099c1a5094`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c1a4af18726e27e0247238bd9f8fbe1f518e2365ac5a968129d5957daac41a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd9fcfacafbe89d447a7b1393a6e17936206df2d3d5ce3761a3e4f397f8daad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `377b2a1023be5100857ec80ec8bfcdbe24727f1bcba3809ae09cdc7b614a3809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df0221b470f0a522cafacc64bee3c7f5a03a6ffe3020044dddd096045d631028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `666099ba55ee90884eec9c87a39648f6da7c1c3471e05255236f60f74b82e9b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac843526cfd800eb3ee26f581a137a1d2c6aab2912f742238ef35618c3c5a282`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca4ef516fe1a3752898e472c91ae685760fcbaeac644ffa4c10ab6a78f45c398`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1abd966f0a8d56442ee1e0bc10e3d109083c451c208fed94bb340ea35dcb654b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e202fafe173a9dcf69f48d25fe1f39db75045d49501463c14a6fc039d54447d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `681c00768165c4de4542f5d1d4938ad0b6c5e2e1620a741cc3df19aeadb69ad0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fd45a43528c6e1c7b3741b1fd4bba608509e71ccb36754dd9f2edbf1431bac7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0270633bd2d3a3fc63e6b60d2f69bbeb09d03a769ecd60f31b0229431161907e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c388612eee23df80ea99261c71665bc32a5508c51c2c895ff6a3212fd4285db4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1063a595cd2a20a29fe02fb5b9ee965451786de827ea11265b92d7e3059102e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e8b1ebee38e302a522bcb3e24f55e6224a24054e8cb31bd2f0d4354670a4a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04be17f146873f29c01f9c048d299db379aa21b703f09afbc9340826fe881163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aff9d769f0f66c30c35190cc10340dcbb985730e67f05a8ec983fb2a4a60b79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26751edc6aee0e522c4a4a5b2a991b32847c321ca12f68f1b3bf16dbde32fa47`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
