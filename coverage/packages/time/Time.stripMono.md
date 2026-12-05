# Independent review of `time.Time.stripMono`

**Verdict: FAITHFUL**

The source decodes wall seconds before clearing the monotonic marker and seconds field. The low 30 nanosecond bits survive and ext receives the wall seconds. The theorem establishes exact retention for unmarked words, including an unmarked synthetic value with otherwise unused bits.

The author scope covers raw packed clock words, opaque location identity, nonnil private receivers and default UTC and Local globals. Zone lookup and concurrent mutation are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 1,000 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a separate native pointer-identity trace passed. The trace distinguishes canonicalization by name, retaining monotonic ext during stripping, and accepting nil in Time.In.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/Location.lean) · [Comparison](../../../difftest/time/location/check.go)

Evidence SHA-256: `37ccc6f3c9172c2c1c29201ce9b293642dac94a14b7fde9e7bbef9aacde67a91`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e0746ca8895b6eca681d1af3b13f9f03a9cf7dea036172f53860a3aa28cbcf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbbbe8cfa2ff9a901556043d50b6c7e6922e1b1426f0b3442fed2f8a5f17d8fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94ab3237652dd828f2631158face3873852b7c84116808eb37ab865cd5d5c2ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1346de2280bbf46c1a0a23272c38f3207441f8ccd0d183d3847e79d658b2d1ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e968106cd72dd7710aadeddba8d754510eba7870ddb3dad0305e3ffc3781ca42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6366357e0adb3875fa4e28c479eece649dbf0a125ef9293bf81c7ca00dc7d98c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eac65641e1cf8f285929ecdfb626e6f17ba68bacf75b682e0064e1d2ad904979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54fc47e9e83dfac5099b58980a7cfeb9f285498ae4d2ee73ad300d574ff5a4f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d3cd97802ef19626e4d11ac0bb4e69a2f376854e3c31a810d1eaae0d2ee314a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e690aba729d6370128b3b293ff137de6f1aa1ace0960edea1cf168c3ef435a9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74d90c30c26d4d4f171f6ddafdfba4d892039389ea3b97bd51118ae688bd412b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22e04afdab217bb3ca1c258cbaf846485eeb38af87a6a8c84ad65402c52169f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8743dd0f2f9ad545488bb8ae0824478745c4e6f8b4bcab8b7476fe26ab4bf140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `865d18a3f9d86ccf3f6d2593f03e6c3a9be14f1a0515852b5cb8184655a6c6f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c08a6c8b0d85958b810a382b76579170bbf8ee5c5f56f9d58ccbe33e056e6e8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `819e50112b96825bf78293bd4ef51ad84f3b6f92775fcc1bda95af64d42df1bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6204fb3680e3f3d80b44b5a66e3cf3760e18dd24c13598da1a975e055aac4482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d09bf99656901b4f4837e196bc3baa757662c08735336c62f84cfd22eaec448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee6fe5a074dc9eee59906cb7688db9bbf1245a7d819fe6152cd9062d1028d32d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d44371c37ded2be857507b3e49e231a28acc6ef3a3e1cd5917cc5cdb2122f014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bfe7eec0ce5c05ed59ba9a0ff54a259a215dd735c5b645947bd09216d5f5ae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4341f828095e58a1489fb16b0b96127cb87859618034642643bd26cf0f5f3228`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd2aa06bc6c5fe1eed6c0e07e00d0baab0343a3977634899c41acd10f25a8b68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `077efe500256fa4b315d58a9ea54086111a7c02c8af6ec1838f22d874afc9092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961aa7fa65bbc4d1afcfb852a44336ed118fb4c0c5bc916945a40e21a5499eef`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model reconstructs marked wall seconds in ext and preserves only the low nanoseconds, leaving unmarked words intact. The literal case with nonzero unmarked spare bits checks that they survive. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,000 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `b5027ae1ec02352d1e5ad5a1d53660df9fcf1d524c4d723d39f5f35dfe0b9242`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
