# Independent review of `go/constant.i64toi`

**Verdict: FAITHFUL**

Reviewed author commit `342afee` against Go 1.27.0 `src/go/constant/value.go:273–283`. Converts the full signed word exactly and allocates a fresh big.Int.

Pinned Go and Lean matched 140 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal cases matched both. The control detected narrowing to int32 in 2 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/numeric-conversions/review` after building `godiff-go-constant-numeric-conversions`.

Lean represents exact values, float precision and opaque identity. Native checks actual fresh allocation, rounding mode, zero sign and interface identity. Integer-to-rational conversion uses a nonnil initialized source.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericConversions.lean) · [Comparison](../../../../difftest/go/constant/numeric-conversions/check.go)

Evidence SHA-256: `698d8fb43e7aacd84d0d0164e811d35e42dda6739e6521e5a0b3a14396141e7c`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `0086e94da101dc7254bff56654f7f78f049fea3f5e44e5e0f337a1978a565b11`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `3afe6b8e4fe3c34a6f13e6e8423c290885f5e42d465c1ab10bcd91ca4b6dfb01`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `97733f591d20534a23f0368d836cb4618541142d3befec79a4e26975960a23e9`.

The helper allocates a big.Int and copies the signed 64-bit value. The model states exactness for an arbitrary signed value in scope, and the overlay checks distinct pointers.

The current replay passed 140 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Truncation to a signed 32-bit value failed two controls.

Previous fingerprint `2a00a2131f2ca18fc81947ae1259b058b96f83c400a6b3b949a1d214099b49c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efa2718f3b13096321b2e11cc2560e241897bdf55b3b197c6d6c3a298a3c9dee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbe52619154f2e31f34cb933b7dd6de689e05eda88dd2991409f789e4b2f1ee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73a77c5068e5846ad360f5302c40e0f781065777488251319a5f134331f7db6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a6ec094bf9667fbb44409bedf6905df637c70d57cc02aae9aa33616353ee481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `239d9af438a4f8c9748119697eb4e6a77d54268089e384d91336bd7449d88217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4126df1e96e5e5fd92db3ccf174c4e63e6a577f4ece8e18288d44a6cdb4da634`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a41c5d418b3afcf7a42f713b77d6e1527ed6238b953338aa74ffbca583eff8c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f83bb1bbad7d440045ce13ac63fac2ffd2f714f8d2d1a205a0898ee5babf2477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dca65acab6c2676f740806df932127c495b1474837d6051fadff1d065fb624ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a208fdf31dfffd4c88c2c5f6df3b113130cacac7dbdd9bd5182bc0bff555d128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cca13289e35287ba88ca01736e8bb665f26309a70c83beec957375b43a1d367`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07e81cd83417d240504152c6c0b6257a0f2ce284d516ea7ee5902cf40255779c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d3a011dd1da564472f86d2b80bfd4cd1bd44a7f8dd1e4164b892e38bffaed6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8839326b38f42455aedcffc06f670043d43c4547b28ddc6b8a5d8d182dc18b63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b4c38f61d227f5caa65d53fb8bd2f60ff78759dfec42ce34f3070659a3b662a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bafaea68bfba37d25e1f34d4492e4861c659ec5647ef7db582786b96a693e089`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33000e22495605150db2971fb0dcc7fb94101b1ca2f3cbc009edd6077f268e03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `640c52aae13bc1ee8f67ea1d3fb53ea527af5ca4473b019d5a019532521fb35f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64c4ae36f3b6b8dc1a3c548be070412526a3a3991b06a4102613a972357b94a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2654b7a0b04485942a5f00b463e385e3af203e52ce063340c3c4b224c1602e50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9b9b1ca30378806d8c11d2e0e1dd8038ec70fcfe1c683d01e1cc27b2a90d97a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b7de4002f191bd6ebcf3c776bb81594320e83b972ca407f3d78cce2ccbd926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bd327fa613902ab45c757fadd347cfa6a968f8a05e7505cb4472e046d4f085d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52d10ecbade3caa59afe1ffa8015975e1955727de30cf25bcda6c71b178361fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2e2b13fb6040f32374c015c123b3dac3d600f6451d236fa984fd68fe3a94a25`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
