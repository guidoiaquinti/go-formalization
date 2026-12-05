# Independent review of `go/constant.newRat`

**Verdict: FAITHFUL**

Reviewed author commit `342afee` against Go 1.27.0 `src/go/constant/value.go:273–283`. Allocates a fresh rational at mathematical zero with denominator one.

Pinned Go and Lean matched 140 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal cases matched both. The control detected returning a zero denominator in 4 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/numeric-conversions/review` after building `godiff-go-constant-numeric-conversions`.

Lean represents exact values, float precision and opaque identity. Native checks actual fresh allocation, rounding mode, zero sign and interface identity. Integer-to-rational conversion uses a nonnil initialized source.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericConversions.lean) · [Comparison](../../../../difftest/go/constant/numeric-conversions/check.go)

Evidence SHA-256: `18c3fff1e1bc04d72d923318cc2caac6ff17b2de603a85a7f451d08c8815e0ab`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `d7eec0d96aeba2d220e0bc8f83f4db189a666619e2fe52bc97faac4094929ea8`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `c3f6b865893c43699d7e3394483e268e2a0a5903fc95156badb3d2821bda84a6`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `0aa589e14b8f16ddb2434434be766058086a0c80c70bdfedf1a0b9e0b4dfaa46`.

Go allocates the zero-value big.Rat, whose observed fraction is zero over one. The model represents the canonical terms with an allocation tag, and the Go overlay directly verifies freshness.

The current replay passed 140 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Using a zero denominator failed all four controls.

Previous fingerprint `c02b49469f0799c0e8109995743823950721b65ceeccccd97eaeafa05570f90b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e124d85dc98c0a5a8f21f5fedf54669a2ab7d55e105dd9521052f617b7ea589e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13384c0760c3d6f11efa7e22b7f95fd04b77cd8b1bb62c15fadcddd4d4e8614c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37d0ec362b6d4b0940209044f3231f0cf4c024fa1d1c46b0a1208f1313494e16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `490745fc1726dba72e6e41f5c118bcbf84f4145f25fc4b21a3a211a84c4ff887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fcfe9376bd437ec362122903e3b5c0a5b585b6eded1eff634f043b09b02ee23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f79b4713ec2c312e9f7bd9cd447cbee33f4a181609cf88ce5564e8afb3b4f003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88784e7f778537e5371e6f2368150bbc679c0360778e6b16f5d9f6d9c41e7dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58343dbcc2ad5f98438f276677efb10563d686e36acd84e3a88bd6c5bf3d0081`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83140afb14da072eb65253e17079aee270aee0c4c8a2997d22a00e362fa5276f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c56ac75c4fa52a375a27778557729e21b0eccd7f635a231589ae9daf700ad0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d027034ba03d833b733046215825360b7d24d2c808705e975c42de5f25f719c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7316879cf00284372eacf1b640fb81b79a0d7fc23d352f0b3cfcc109c8cf5bc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baa3c2d2307e26bda52045ff2a342147549684786e67becf38175d59d5113d2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be03ee03769c77aab897a15a797d0eb054e429f33576537eaf3ce842422b9f7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02beb778d785446a6b576c018252180c5b311e2c7bd9c076d58568d9dce0a285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9c003791f47584102266fa81ab8597a43078fb925fd9baeddc8ec54b0ec586a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7e0f0fbeb1074ea9ffa880640b646177585fa3fd533daa9be677e18acec6f32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `757d1b266381c18207b6b04cb88fd389437b00ce9ae97befa0ad1736770d8e19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc00a026a3caae846b41bde7a1f886bdea24f9ee50fcbf02e41795bca874f248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4de5980b1aecc1ff81da5face11952b15c8fa9b20fbab4c5dcfff36552172563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83e245555e12aa308024340db735220a72f79e1f3da82dfb96db2d6f6cda2f3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3d59cf2e0fc02d01d118c4bdee7913f70ec4d67b037f0c13fa49391cd12fd3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26c9807fefd3fc96af4d801a2f5ee1de59fed11464bb968d7685e3c4157f10ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb339eff17d3109334532377be22519a7e9a48f8a6801629ea00ab55a6c6e798`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e473783b4ed9db1127887041cc51c3294d58d4351c1d31f7cff9a0f2e606cf0`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
