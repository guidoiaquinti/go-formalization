# Independent review of `go/types.NewStruct`

**Verdict: FAITHFUL**

The source checks each field in order, skipping duplicate checks for blank names. Nil fields and duplicate declaration identities fail before checking the number of tags. It stores the input slice headers and completes an absent field list. Reviewer fixtures distinguish same-named exports from unexported declarations in separate package paths.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `31ab788beffc31c3c64db205f8e816c8ed6b2f3d5e6e2da2dbf72ebf6b8222b3`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `64f1401c9fdfd217a4eafe0d6a3234220602e81f41fb93d9481a8acfb29b60f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b780622b9b167b331799b3012ce06aeb9401e68473c88341d9d44f942e0fe95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `287f23b88fa23f1bb1a1de430a07729a6efffe2881deb50d9fa82732a5d1e26f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `238e7de8852d2bbd968bdc6751b7da3633726e023f449585e888523ecf9bc4ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9a793f3a87029e3a67dcb11bfa4c79a5bb5a9b7601c9c92a148a07af5186f2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e6cfac5426fe64a708c07a443fdee9f637ad1509411b7966eab19c24057d826`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1df34596ceb3f3b16be617abe2fe7b39546ded3ee71bf6ecbe7e584f1099bc68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b90d849a529accdc282301ff4c73fd05cd05aa9e0119638e0ad1801b20e853eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f446ae320ce8636815991b2613f239c716f8f2183e7913aa7a9d3b7b11ca6350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6acaf2df2d7f8e725d975333ea4bd05aec1493bbda9664399210057fa984742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c865ce035d046edf03d71843395d803106a638230c5256bf86f1db3bb2e7c41d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74021cb67001d7a12ae13c970ebe8e989e9a1e6210aae5436edacf814194af4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fac3481062832505eb3f20872eb96db5f8f8cfc920aeeacd349901752dbd24a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8438b079918abab116e24a13777c8ae7cead248b948f0e63e6c35c4ce6e85c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `089733e6c54b7ddc4a7022144a10279e5e0d765e53fa7ee6e54ccb13240b9d7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e82932c1775e8a8f219ee0ae09fb2ed91ad84062ea830f19ae4ed9adc86f0c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `100c632cc9215a70fd43ad1565e48ca510a879aefc2063fb7367c903439e4de8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddb19d87c7c951a3160b28588601a7a3f1e30f0e94803b1e8b72df20a1c05364`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6725c8d4cb9f88cb72ee66b8694b6c806c77f997f8e94f497e8d041100490be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c68576f7c29f69ec04be136fc37bb883a5246bdc19a9c39d4621dbca59f1389c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644edc1a58f294b8266b479fb02b585f2289a120c977d04dc5bb407679bdd509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0553c7da4b5f9aaa90de3a87e08371fc4a69caa0bb7e6d48c585b3955aafaec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a1087d1c95f288a7bb44b86643d55595cecc4d116b8ae07c9453b7212434cfc`.
