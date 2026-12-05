# Independent review of `math/rand/v2.absInt32`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/AbsInt32.lean) · [Comparison](../../../../../difftest/math/rand/v2/abs-int32/check.go)

Evidence SHA-256: `1aa63f7b6d9f64570eca3b68240523ddaf303c3862cfde4e5a6cd838f4295c8d`

## Independent review, 2026-11-28

The pinned Go function branches on the sign, makes a signed negation for negative values and casts the result to uint32. Lean preserves the 32-bit wrapping so the minimum signed input still produces magnitude 2147483648. Its theorems verify sign-bit recovery and the exact minimum result. The independent fixed controls reject identity, saturation and clearing the sign bit on two, one and two fixtures.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The comparison checked nine boundaries and 60,000 samples. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `59b6b627607919f4ebf8cc9db585238b50c0a107a9f9540caa779811aa246855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eea7371dd3d4a5c04d1360fee9bf3a36b1528ed935d45dcc093cc72386186f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7caa7d3650defc53e1c5eb11968b1fc1bc1c6943e7959dbeffec79283c0bef92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a01fd935c4d7dfc0f7d249a79e78ad2780f68146abe667ca65d7152909ee55c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5befc08a19bfa8273a903e628abbaa34a48d42c04e5afdc583c22179cb1b234e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eb266c182bd3a3369dad1dd93ebe71e5365a49a6be0924019c9cd75b5f7f636`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `642e63f70613d6b21ab4589e2cc7f1e02ee8e4b4ddb578e9b0c06618936567ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1204a982416e429cda6ab5ba81ae4a97042f147a7a1df46b8464ee083a5933fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dff80bf322fe042ab1729d2dabaa529007cd2209977cbd3e37f3edadce7c0dff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a03c9207ba5fcfa183b41a6edcee7760f0390258081961a10c732775ddd1ff5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f437c3dda703dd2ea2609f5f79892245f447b2fb6a7cb1abfecf4aa86b1d62de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d3b107e660d4a552f3569065d0a6460607ae08ef687eb4da9c8ede8dc15dc7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2209f475ba5bdc142cb32acce125a974c4d9b6448315689376877d437087aa87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1696fc2de098d48660e25fd774b8872a7ef92bb0961c81bb982ab48b54fea5c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c19b51ab743cc73e8cc35141881b1873759798675e05c05ed4ea2ea090af1ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58da0bca798f07deb420bd3b8ef3eb0e13d49a94d2c7aa9d49dbec5cc2ad02a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `428c6573e1442a023e84040a6a4aaf131e059c8676c8e9cf197f00a461363320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9834c538a4e9ad82b9ab599f5adf1fa9ab6fc429badb232b61e7fb83c9457de8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92801adffc4661e3efac6c974197c531573221d7c648ca5f6b94af9ecfe0f9c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbaf896b58549ae78971eddb8591187506c4bfc21a9f41f6f67046a3e022c0c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `161effcaef2295c5da30c2320c14c48f219af3c4dcc1d2b78375f28d2fe4d6fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a8624d35f882db47ca85db25c7fb3d68b21ed02e2a417a41b2dbb623c8a05a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f7da9a4315ffb2c72b2590a2824dbbe7619f00c21eebaa7b4ba07250d376fb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73c882976230bbe16fc9ebdfbbd532b266becaa9c2bd96289b13a065d02f8599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `648b59cb1804e39f78d673ed4e8d2543125be9e07267e6ee499df687bd349764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1a012bfd2a976defadf03616de9a2712ffd2478cea39b351339224268b4ef54`.

I reviewed evidence commit `60ea45d` against Go 1.27.0 `src/math/rand/v2/normal.go`. The sign test is the most significant bit of the input. Go's signed negation and conversion to `uint32` preserve the word representation of the wrapped value, which yields 2147483648 for the minimum signed input. Lean proves that applying the original sign recovers all 32 input bits and that the minimum input yields 2147483648. The widened signed oracle checks exact magnitude separately.

I ran `go run ./difftest/math/rand/v2/abs-int32` on darwin/arm64 and reproduced nine boundaries and 20,000 sampled words per seed for 17, 2718 and 65537. The comparison calls the pinned private declaration using the package's test overlay and replays the same words against the compiled Lean model. The model accepts all `int32` inputs.

I ran `go run ./difftest/math/rand/v2/abs-int32/review` on six independent literal cases, including the minimum signed input and equal-magnitude inputs of opposite signs. The checks found two wrong results when returning the input word unchanged, one with saturation at the maximum signed input and two when clearing the sign bit. [Independent control](../../../../../difftest/math/rand/v2/abs-int32/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
