# Independent review of `time.Time.locabs`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `9ba1daeb8490073f8fdf8b80f6d6bf8b3213eef8fa77fabb4de90893bdeb4d69`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f39e98ef0633fccf03c07bcc3ff960e2ba31af6ba6eb9c003b3cad6ff57b8e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3da7e784e813af5e902c875aef2716cfaf402378a26fa5b3b8241938c04cf94a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61759b19deee210fc6301c43aeed8948d10f6eca313a38edfb0425396ea616b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20413f315c7ed901e1282bef838ade537fc36508175d0819d63d2af0b8ee3927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feed45318efe8adbc59e88b0c12ecba20a6c4706420cf0ee96b4ef15594fabb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a83f335feb51601c5183ab80a70fa408475c5b4b19bf3ac1eff6f34293fe73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd8adbb8ba477b060417abd6314b3c117f16470aad5bd91a57325af4220ec9d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94a3a081ec6f6d035e33fc3f920a6ed6ed91f3ab0e2d0a88b4af81d3628d23cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af7e9e0ddba1f0f2772e20fc4c19a01cf3fefe03ec94f7cf83e4e58bcaa6bcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1709fea65095d61c926ae6d5290469c2bd4f4f532d66217dd54af4e289e46c67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57d30b86d8fad447b71a612aeb3ea43607f33349b8824792b99c7b8b81c39b24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6491b3731966c7cdf70c5c077d705a55db30a8ff273cd14e9c50d702c0d1b586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ba3c796b8580873583bd07da90149d9074942134e80bbb0508fcffe368634a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb1b74dbf75d2c46ddfff59471f0fd20275526906964f3c06f57f190b06d005c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7d5777bdda11d5e0f2ffcefee8e4df073dddf30c7369b4c39b3b03d2b8c1575`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c286cd43e02d096cfcc20bfdaac63bc7c53bc1eacc3bd74ec7e1ef000768d388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cccfe4cdf5892b47556211089110e926ee133c6528c0cfd640ee28e2e3ea873`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d550fb7e44ba2809757a2331ed391fa1c188200ece9536cca1a244cd454d8cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7898b4e19145661430f318e0801dd13acfe068d2fb66c582b8a4549e037f8581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d112e7721baae9ad085dc90b5543f7085e6c9e0fd1f593dec4091f9f490f458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `487f432512db781d77fecef5233bddbfe26a8ad0d76567ea3db86787c3de809c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9ef0efcde72e9a5a89814609f6e22ce9348216aa1193bcf91b1d045bdac1db7`.

Returns the selected zone name and offset along with the same local absolute seconds. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `d6b464273540555ec389b440fda0afc4b30300dbcde4a3e55f06d2e1f0d22f59`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method returns the zone name and offset used for the wrapped absolute seconds. Cached, resolved and UTC outputs differ in the independent controls. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ec1d542b07321490b69de2da84a4c43e5ba5b72e8563aaec83416d3992ac6bf8`.
