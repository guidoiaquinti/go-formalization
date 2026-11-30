# Independent review of `net/url.unhex`

**Verdict: FAITHFUL**

Evidence SHA-256: `6c029944a81c728446625dd94b0a5cfe72875e54effeaa7f840a215d4dcab190`

Go uses the high-bit and low-nibble arithmetic directly. Lean uses the corresponding byte-width arithmetic, and the exhaustive check covers the valid-ASCII precondition and the separate pinned out-of-domain observations.

The current replay passed 65,636 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. A supplemental check rejected digit-only subtraction on uppercase A.

Previous fingerprint `ecf165fccd36a294584821192518a4d94517c29961af38f6c4cac82070e75a6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b48fbef5bc4326fc899e6e5b4a8254b1deeb377092228cff3acb903815a74ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6c9e2e4ff8413c4ee1fec9b9dd91ee7cf1aa07fb8aa668f7192b626f0a4f543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7343f2e121f7f9b7950330a488d7153c913c7546883d53e730a3bb5768578e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `608dd71d76a03e5a033919cc9d135c64444b88a83957abddd8fa73767fb9501e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76977302c32c2e74a01d5d20ca5000deaf080121db9d009ca6ebde7836c3a06b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1c8964b249a2105eb16dbc2e77abadd666010ee48614d37ba2dd9d54adb9bd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08a5dd43f07f74e85e85db9cf6fc8c2847f4fcbb4d404d430e37601cc608e2b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `266db697f82e5f94aa5397dfad2ef7d811e1d6e3940992281841ca6fa26faaf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1792ad8ace132602c52c32492ad7537a70c76df806fd99f17fb7183ac8a17402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72bb1ccb76dd0e0670bf9fad8975957647228ee1f2e8e1aeb7fea25f819d7759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab2e90cd54b03ab2b144c5727de4bb56badf6f116c91af9982c37950b22662d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `722c7121905ab796f15db7e2324ea39bb45df6cf06d8fa26467407545e9270a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371cc669b0b2becb0c8576d6a49595505370a4e6f3953fcaef50ef6fcf7e868e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e53f57a762acd101cb8146a0b23561689d9d4630be0f0e443c5c5855598115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6fe47617b1ac596b56f0fc5ac90b6a69e07e874c7e1a1f511e26df603a916a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `951662118cce4a99737c85aa90bbc8ed80331964fd8104404d12e88feeb293b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `727d5e123f6ce26da9b653c34ba31e586a79f08a12335ef9f58361b7b5fd7b15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97effdc81c354aebb4f247f70eee238a74cd45e1685eb46886cca88ee30eb7b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15c9236d44a8a8bc5383b55a2bba91883b0bbfd2cdf27de4e1b25ea422fd55d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b389035e7500d4b33d06d32876e9abbbef04cfb2e2ac75c9e00ca503b91968b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed319b73f51805794151a0341e963f756d33a649b2a416597690a0819e692854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c28b19fe1448b9de1c80edb159dc687d9d46022ff5c370b350fb6b0c06902c0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ab4ce4b4d893c408fe1c792081edc15cedc8c3914e946cc9668094fee8df6c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fff075188c5c6b42b84248f160eb8a3d36a12522c7eb13ee93bd1188ad3c273f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f1eebba5bd95e4c7813f096fc085b11a27a35a36883c4ac23f0ab0d126dd40`.

I checked the pinned Go 1.27.0 declaration and lookup table against the Lean model and exact native comparison. On valid hex digits, the arithmetic yields the exact nibble. Capital and lowercase F produce fifteen. Native outputs for non-hex bytes are observed as an implementation detail.

I ran `go run ./difftest/net/url/escape/review` on darwin/arm64. Nine independent literal rows matched all six native declarations and compiled Lean. Four mutation witnesses distinguish overly broad hex classification, plus conversion for a combined mask, escaping the path-segment plus and lowercase hex output. The author comparison passed all 65,536 byte and mode combinations, 100 additional boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/url/escape/review/main.go)

The claim concerns bytes and observable output. Allocation failure and output storage identity are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
