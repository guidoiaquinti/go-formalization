# Independent review of `time.getnum3`

**Verdict: FAITHFUL**

Reviewed author tip `211ea0b` against Go 1.27.0 `src/time/format.go`. Consumes at most three digits and checks fixed width before returning the exact unconsumed suffix. Failure preserves the input and uses the native sentinel.

Pinned Go and Lean matched 32,256 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed. The control detected limiting consumption to two digits in 1 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/parse-components/review` after building `godiff-time-parse-components`.

Scope covers raw string and slice values for generic helpers and the native signed word for conversion. Native checks exact sentinels and result bytes, with panic payload and slice backing outside scope.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ParseComponents.lean) · [Comparison](../../../difftest/time/parse-components/check.go)

Evidence SHA-256: `01506233521112c55d725f9c9babaefb2cfd5f0461d2a828b2426171f986004d`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4661b52b6b7a7f2bff2bbf4a32c0c26793dde093bb13a3c35b0d34edb9ecfa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ea6a5cd42f13786be7cf1cdc82ccaa5b4624b01f876cf53d6fc65145eadf20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c18b6a5bfd8c9249ba8df451c71e3f4503d08ce2561023addfb66f3c2c6eac5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `406bdfccc0e8e81462f7e03b96bcab807b64e93f517f5a062c217b57efe6cdb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2006710588ef4cff2272e169edf2ec194dbc827569933f3c9db677917b895ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e7b059e12e5dbd853fa090bc9d3563169ab849d12073a1d56488a778c04bb8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d408fcac09bdf798cb1bc606274578fd9e920936cc1e0c96a2cac23bb1c2dde4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5c0e41006dbf49260873e2e280e1cc8347a6a19f722c7c74fb742e5501d7515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc992ac79d52a4171eeff07622aaa6d7e95cc9adbf43d8566a8bbbb1556e816e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8f36298eefcec601fcd13a5897b92826c60359af0b534c16fad0770acee1058`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `761cb1f976d249e80831c9cbbd48950820b2a5fd4f2b8e7e3cc85b1102052343`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a1c8d1e97e9a898b79f2ae8a57c292d771617e7d5ade96da887f65a3ac50e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54971cb858243f8f8e77db9016453402bee1e3d22b454a86293b76e110c43ff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dd97d14952f74788bed5374645cdfdff7f2820f0d17e8904988901df2fd1a5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74d4b039cbcb58ca1fa5ab5772f2fd1eb9932163433b12fde91467d1feb768e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb6033101d9868563e301eb14c0abf1964af9e3d11f9a614a2883791430a2d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49b80994dd425ce33c60e14eb9605b658c6c4c3fbc2bcec1915a79950dd5c11b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d92ebc988b06a96148db46117ade19c4e8a1be5c8b159e387f159acdf5e90c6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f367709974993168fba5f495503c0889c412784dbf778fa7bfa40a6597fdafdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `714dca9d06e7cc27aa856eb5117a548c6702e341499208f6c3007cf0cc591106`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c84e75dfc2437c14afcea822c24c33f89905911849cb6db980b01007b27c850`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a2d2bda277fd957da9961d3fee802193328e118399d89e5481b4e21ec11e30b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `176079994fba6d10b196da3cff866a70107dc8fdab149b4f8667b5c886550b6a`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper consumes up to three digits or requires all three in fixed mode. A two-digit limit disagreed with the 1234 fixture. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,256 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ca356601b47157d7b3f4209586c44ff017c235dfe2e50d5a4e99807782de570e`.
