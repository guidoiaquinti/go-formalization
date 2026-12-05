# Independent review of `go/constant.ord`

**Verdict: FAITHFUL**

The source type-switch assigns a fixed representation rank. Nil is the default rank -1, and a typed nil string retains the string rank. The latter is a type observation without dereferencing its receiver.

The author scope covers canonical value representations, finite acyclic complex values, Unknown, nil interfaces and typed-nil strings. Scalar payloads are abstract identity tokens and panic is modeled as a generic outcome. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 200 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Eight independent literal controls passed. Reversing kind-check order disagrees on the two nil and Unknown permutations. Swapping components disagrees on the nested projection and scalar promotion controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/complex-components/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ComplexComponents.lean) · [Comparison](../../../../difftest/go/constant/complex-components/check.go)

Evidence SHA-256: `ce851b0f1394eb9cd08181859f9e4268af764b03028ea46105651d2e0b00184f`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `fc697e6b5ff134ba0a0fc6d42face4427584221ee1151ea0e227016246d4441e`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `b42c0b5bdf1e80f43992de9afa113fdbbb36e18123d0d0397cb7509df1d917c5`.

The pinned sequence ranks invalid values below Unknown, with bool and string equal in rank and numeric carriers ascending by representation. The model maps the same constructors to their rank and the Go fixture checks typed nil and ordinary nil separately.

The current replay passed 200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. Ranking nil as Unknown failed a fixed fixture.

Previous fingerprint `3766cbfca9eb3081e548d79bfe24e17fd64f6f9c9b44a2d69db7e5cea80e05aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5da5ac8a9a1920a2c586488399eb55765fb618f2118ce222d3d99ab503408a13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0e72ab3158cfb3592e716953b4a0b9cbaf46a4da36ad01480cf65adc123607b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37e767749037d82cc2fc0397d3a53124d1b74cd92e79dfb2746cf96b54803f4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4baca4899e43f1c9e897f8b306daac0c07a6750a31bd923aa11caf9558e8c3ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3652d35b134dff3ad6ec998bb5f6783d1974275ae48db50de1e344e008f2fcdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4515181cdd6e204ad1043839f4271ae7e02eafdafebc969dbf9cf5964b496e6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13eb004e834d6eeedd192f31bf09673585d81401e830922dc6a11700e45e3d95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e129c8e8facd5e028c9ea94e8393ea8d7ae007ad25331f41b9e8f359dfedb824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a4160292b433295d291cd5adce32e34d53a9ba19af22bb9a01577dde597d7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `591ae0f4946682609c72a8257fec8e5d3140995444e0657aeba4d5bff2037f52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `925032cc5c3cc298e71bcce3bea95fab4ded26cbfa86f07754c894fc0fe3ed91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `871618b31569d8046d80bdec800eaca4ff2896e8341958252d260b41f56ba476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5845eb249f5660e4702bbf7452aa9d300e687174cd170b4c8a23a586b6a4330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bffb21e9b729ab709bdeeb835610e93fb5204eb607f07ba3cbe6afa92b126412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a9135c17961d7e7598319e26cb48035ca4e45026b8ab8548de82c9ae2ba7e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83de47ce5625dae19627f5f075368e3bc9eb00791bd29a56a3fb35dbe4b8deb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2debabb9e6bffdf0b38df1c059aabb94151cea7bf38aab918faf6a6077c5c654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f58446c66dfd250a10fb3c34257aa2597a3d08e2b259a00218676dc99bdc556d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77a3e5c47959d585f3eff826ddd4829accf7a6a7be97ff039f8d8493da29d585`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d9a7c6391ca7386e1ad4d314ede25b02c2fe18cd03bdb74da6c03c7e6f53b62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d6c82c1490f71fcea72bb766fefb7ff393f6ffe11aed0d68c1de8fda64acf1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a8a14d732ddb95834f326c5f803d0645e436452a35b602bfa105637bc69fc5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b88cae9ecaf289e0e5749e98b8772668a0db7490fd3935864bff8ce74ea8bb7`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
