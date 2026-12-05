# Independent review of `slices.Collect`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/AppendCollect.lean) · [Comparison](../../../difftest/slices/append-collect/check.go)

Evidence SHA-256: `97f6f08c0c1d256bf0542eb633c8378dcd9023510180e5e60b5019d7db855edc`

## Independent review, 2026-11-28

The source delegates to AppendSeq with a nil initial slice. The added control rejects a nonnil result for an empty producer and swallowing its typed panic. The native and Lean differential passed 12 boundaries and 60,000 generated cases. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `106b82f4364dfac4d348699f8a54e107ef14890ee75565ad95f33bc7fbafb5fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48f283ebb86fa058f7a6b691ad3bfc403348a7975ab43c9504c60957dfa05c21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62ab6ec473e2dda03f6122ff042a833d8c5869507a38f74d6672f89a84a5e921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `896b4249bed320c5569b63157eeee3f441c3cdc8477ea8e404ac8a8a5e77f101`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a72df69e0cd1ab19e9aac544bba971d2da498754ed30ae4919810e115aadb2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `291a7cdced0ccd1fcb8e9e91ada33cd5abee36f084dc30e170d367eb0d9266c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86e03de2dd216d2e8b28ecf7661ee87904d5073af4c52641fa0ccbf84f3a3d67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70a549b501bf0fd58142069c1ebf3b9cc814b4da8fe1980dcc6053612a7e493b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbf15757917bf706fbaea158c522be755d582c129ea6d61c686b84d871139399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcf361da21ca0da4b849b42c31f144f0b996ce7292c39c6644f1a208e78f754d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a76770818a34c8dc17d0fe21c4634dd3d00d7b6480cbb5e6db585c6575bbd6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `379dde25d76bce35f3241f7a359896a9257082fb94f544087e8c06716ac959dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daeb4ed1387f7c5849a6ddbfea9640b7af0cd54f526d0d0bf8bac9e10866cf6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaf7f4c93e0654e61afdfc6801ebcc16eb5348e6543dd221f575c4196affe869`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8c66398d648f55c7f2ac2d45a234d2115cdd90f7de032ddb2d2ac5cc884fefd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a9f7a0d7827613565a02ba559cc61e5f51d64351fbd5a8fcc493d2848505145`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104efc7f787c77837562ef7977ba1ad44ee49222376b0d64afc504f79d2eff04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1abf89124b227cdc55bf6d11f15008ecc89caebe09b75adb72a8b65d4e04b7f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `654c255ff9212a9ae0e550f0de0478c6b1804e3b4f6c8e390a738ade891fa043`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b711dc931eab7bc97467c45170a7f88af27ae68aec10a7a68cbf73adfb707a9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bcf646be76081a2c746d304ab44d9b56414d869cdb51e13ca28185c7123ed7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c0dce1bc04fca143d57c7595504ce9a9f0644ca94560b895f57413b6108b81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bd7fb52555ee85d5f9f679aac65bd6d639b5cdba1f8edccc771aa8d380bbfea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f018fb1e49125b5fdbe673bd64cd174a3073f95920ac1e52b3dfdf98102bea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fcfb6b67f866493f09cc12078cec6910578e05dd2db96372884c236a748131f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56b170aff0502376d1fdf5e0d49e9a446ecf69c24e3eaa8418d9c3c9833e23a1`.

Reviewed 4c5474f against Go 1.27.0. Collect invokes AppendSeq with a nil initial slice. An empty producer leaves that slice nil. Nonempty input preserves the exact order and yields are acknowledged before a later producer panic propagates.

The shared control passes five explicit model rows and native checks on named string slices. It tests nil and nonnil emptiness, backing reuse versus growth, acknowledgment, exact panic identity, and original backing after panic. Deferring all writes until producer completion would leave the old spare untouched in the panic fixture.

The complete independent replay passed 12 boundaries and 60,000 samples with seeds 17, 2718 and 65537. Exact capacity of newly allocated storage and dynamic reentrant producer behavior remain outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/slices/append-collect/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
