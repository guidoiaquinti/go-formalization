# Independent review of `net/netip.ParsePrefix`

**Verdict: FAITHFUL**

Reviewed author commit `752e268` against Go 1.27.0 `src/net/netip/netip.go`. Splits at the last slash, rejects zones and noncanonical prefix lengths, and retains host bits. The controls reject masking host bits and accepting leading zeros. An oversized decimal distinguishes 32-bit conversion error from 64-bit prefix bounds.

Pinned Go and Lean matched 574 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. Nine independent literal fixtures matched both. Eight altered outputs disagreed once each, and two separate Lean rows exercised 32- and 64-bit prefix conversion. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/parse-endpoint/review` after building `godiff-netip-parse-endpoint`.

Failure comparison uses structured categories. Successful values compare family, bytes, raw zone and numeric field. Receiver checks use nonnil destinations.

Evidence SHA-256: `96ab56e3e73621728aa7ed3e64f113244899a729e13cac6c55052651c8454014`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47e1f947c8fa18e1b05d0b8dfc56c35bab254bb33dd0591adb584007051e3bae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81b83b9d6508391eceaea94608f9d8200af3009aa7079aa118c00218f7de3602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aecdb18022c2094109f9e413de3026fa64c2d9ccf32e905e054a74f76f82f1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `982da4d582f33bf5641155f19c60a1e34f53b87ea0d4c0dbcddd9866a791e2fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f024d29d306e1addf71598c30383ebae6de583f314c9b741d4c4ed4ef177f350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2132e5dc25a9f35e242e3ff68c25ba4a5d641ee2642b6e1f32e8b75091548cb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfd4b39d1b475af0779c023f0aa3c5fbaaed205ab6822346e33a80a6953d9ce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb0a94b2819ea5d0ea3c8db1ab205f636d255fb88dd7f29cc99f5f8eabe70fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0f7f7abfa6be6b232db021201c6e0a6994268c1d4ed0f97c9356d319614efb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb857169e08bcfc1c44c690e0f1916d4f68bfec9e3d61748e262d07d222cdb2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `388769a76725884e5234fd643fa2e21f4b8c7d96fc76150e515fa9a3699e5be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d051d9bbd73aeb55b13b8fc127c3b76ec659616c0f6a529a877337ca1981778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7d751e0e2d4ec0f503dfe4dcacbe6db302c16f466b02dc13885f4ad7bf8badd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a311ddbfc3a2853123c6f32310b8f765fa52d7138576ab4793e222c057866a81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29b3f99117fa4dbd01939696b834b3a5f1381976e7d941341bf229a45ba2dd29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf423aa33868f745cee9ae3c2f813a6fbd9381dfcbe2cab91e899f20304140fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5757449eac228824b73ffc2ec671c44c8498f755726fe8337ce151b0489c63e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `239c527757a75dd2afdfba1911c9ff06e136658dc903c0980e2cbb2aae98fc09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99e22a4bf3acef6b861cb65719159607bcb225b206d7dc879c15f977be8bca1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `548ed69b08cf400875dd46a31bdbc62ad847a82f9143fbcd9d346a50308724d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fa3080b4a3b60ba6d0018350c602f5a6bd25fc2fe849f4dfb474e1c1b018aea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `354ab8f659ab12118bae6a1450eaa64597db227391315b91d7f95f3fcfc2e125`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a32f30c9dca01ecb66d707c2089f1fa9156a7cc2647a7ce8d570922afceeb9f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db1083ea7290fd701281537dd4c633e2a380804dae7785d8a52b4268806d7a92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `651d7badd7580cc64032fb2ad434e3e89c882a916ccb04392e20c1e3a903dffe`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source uses the last slash, rejects a zone and noncanonical lengths, and retains host bits. Masking host bits during parsing failed the control. The differential replay agreed on 574 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `e2d896395e62718f2b1bd6f9c4eddf3af7962a3dc1eceef5f032e46214d98f70`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
