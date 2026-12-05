# Independent review of `time.legacyTimeTimeAbs`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFields.lean) · [Comparison](../../../difftest/time/zone-fields/check.go)

Evidence SHA-256: `d8f6b7a15df2fd8da384027c55971736c97a8ea3b67ff168d30aee9ac3b2cd0d`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b1086c77f2608723b07691bda04c3dfce2189e1c6ef55e5c321e385968d3d14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efb982e855c1e07f21790f90e031e094a176380da2f889db7f9616661e49b7f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c814db7db282be1121146564afaff2203550ba9a3ef099d37cb12291941338b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d29a7640afe8379e1cd59107fd994286aac211b5e46ce9c69cfff6066c8f187b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8677992be4f17776f52803e36cc5b926fb1a07b08dc0d0bae09dff9424b853f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd51bdc3dbac978715f4f132ee8817625cee1c9c1ecfc0a9c8601b4ec2723f07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ddcdefeebd5d5f362396e069770cd33bdd19769f80f660c42f8f6d4efdcbe6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89b407b95643a5575acc9f12f7dc8d75aa58fffa055d343c2df7cf837f309e28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fee509374b931e5300a491281dcf43dc2e2aadbd3a51768b49b943f3ffcc9db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adeab7876e400209b724834e5e95442fcc773d3c5bffb07ea3d9f1e86b22bc65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898f9b425acd09686e2d206cde7f278257c3ad02cbe8c3636b3305781bb7ae80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdfc2bcfca0afff39fd50679f693243dce840a6dc25a6b61a20e516c744707d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cd10d817762b5fafb319c818cf5ec41d67d69605ecb68425aa1559a6699d41f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `948ee98bcdabf4ca2bd3c6bdf480383b0071d0ebd624210ba970d3f5724b2880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3998b4e06ba6d8c3f145ae45feec6e9231c3cfc85635ab6115d8ceeedb1db9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `301f01fa7cf4a4fd35a422350518a6a582059c22ae2a92ecd1c785b5e6ccae43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cf743e020e909f3e4928d363f4f95f8df02ecbb906cd540cfd5f876c63a0f6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0902c298aa6d9a4dbfce9b3c3df0ca5bc1e15d00f5578824248f7572c64e8d66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `211d222b178ff0ee4d34262a6057789733362ffca0b7ce2733b54b1c2d3040f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5451eec6767deae8457ee226399374748c107595f0be781420ee3fcef957d8a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84d41547baeec6c27f3ef3b12ec567a9969e65c0f6b9e9385872a0c76c89735c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfa692d14b0425c0504e7a39a6d3a1c3d716ba5c7875fb771d3d3f1faa0415bf`.

Shifts local March-epoch seconds to the legacy January epoch with unsigned wraparound. The pinned source uses the resolved location fields for zone queries. A missing bound produces zero Time and a finite bound retains the location. The legacy functions convert between January and March epochs modulo the unsigned word width, use a zero-based day of year, and ignore the full-date flag.

Pinned Go 1.27.0 and compiled Lean agree on 1,452 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise UTC, the epoch and a zone transition, finite cached bounds, sentinel bounds, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/zone-fields/review
```

Previous evidence digest: `1af7be41e70095cc6f5a499ca87d2ac5071c549eb7254e36aeb29b5cdd8ceb0e`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper subtracts 306 days from local March-epoch seconds in uint64. Applying the shift in the opposite direction failed all four witnesses. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,452 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `95a0ca5258a444ba3661a6de08cb711f90d988b90b6dd6bd210e429cc4544e14`.
