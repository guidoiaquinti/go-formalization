# Independent review of `time.Time.nsec`

**Verdict: FAITHFUL**

The source narrows the low 30 bits to int32. This fits without sign change, including the all-ones packed witness at 1,073,741,823. The theorem checks that witness.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `89ff5c52ebbab7a69f704ce7a7e26877270cc697e5ec9ceaf6b30589c4d82799`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad7e2f59af194b896d917671ed698fb0291376d2958452e568fa04f8b43c4820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `064eb23a8a8e6c8e927889364673b2d61ea1476e2d78b3471d38a95256d697a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6414565dec53a5d88c83218c0bc0354e812d7383ffc1a105b94a1391608d6e6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56be9dbd9028acfc4363fda48bab0d8245680d27eaa1ce2d36529572b1260141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `584307529e38ffaf1e95ede588b43d1a603017f69ba37d4f0f06864aa2ddf20f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaaa5c65a4033fd77120f1346b1cf9f9cf21adea7ce5a653d504eb1d06c52e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a272e6189671f79e220df7870798746d83ae45f9e1e982227fef76c26e74e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `336fd1268e2f14b350942d88cb3cdd424e536eb32aa456d5d8ab863c871291af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ba7d4c59300c9cc8b849d5da407662e85634cdb62ef1788c3ae15938c661f73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `948c561f55104606217e20a105daef4588af110c6e0580f452d7cf7c6a10c244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b2b6ae6d13bb2d7e9da65d7e4f2aae86e4cc81c89a493cf6159a77a5546c7c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c342321bba2119b4e0c342a503c9691ad24cd38c8c2a27f6f6d379444eb391e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `741ca6449b055a66d19539d189b9f957c6a04609f985d5bac9a26432ac6d0f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ecb45bd856365d8bb1560ed7fd3f35432a54154423dbdc2b9597b63eca00272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9a1a3524105d3c8d1b7645ce5f24f826058c36e5bee01fb3542ef6aef0da845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82c615360396003516710938e81ee54639207ef6d5748eb9293457a7511d2090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31171e1ef8eb346c1f6fd6a869fee20f3f3dc1df905651f80f05fc604e938d38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9a489df7d1039c3044f2fc8f73f29bb0581776f14948eddc3b751b855c17872`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7c988ac27859fa1cc95252b56dbf866584ba75e2bf28a7657b0b7df04e220cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55058f6b8ab2f2261f9af9eec08f5f4a0a209f2bdb877aad3897492f209c3581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfae357220d5a25c782c967dff1fc0a6f0e9f9959042a949a1b403ac4a8f4c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53e6585967594bfee1c2d98cd2027714c4df9d37bf881322b60c8692c2fe9fb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec249ea226e73214fc67cb6b05971e3ba6404daae1f0efa930b2ec8d4aaacd6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8218030c98480afe9f5537d1cf88775c8bb4a6254eb19e9f9c2c728fa794144`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b027cb0175e8c42df6028c82fd26ce24ea06094c3db66d74d97d429a39a07120`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The low 30 bits are extracted even when the synthetic nanosecond field exceeds 999,999,999. The fixed packed-word cases distinguish using a decimal norm or reading high bits. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `09feb53ff05c10cf74030c9f3fe473c7ad5e888a6d265eba3666d7033395da9d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
