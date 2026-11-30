# Independent review of `compress/flate.CorruptInputError.Error`

**Verdict: FAITHFUL**

The source converts the signed int64 offset to base ten and appends it to the exact corrupt-input prefix. The theorem fixes the negative-one case and controls include both signed endpoints.

The pinned Go 1.27.0 and Lean comparisons replayed 280 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. The scoped Lean axiom audit passed. The model is scoped to signed offsets, raw strings and the measured nil and nested callback outcomes.

Nine independent controls exercise all four methods with pinned native Go and Lean. Using unsigned decimal formatting disagrees on 4 rows. Replacing malformed UTF-8 disagrees on 3 rows. Formatting the nested error through fmt, which turns its panic into text, disagrees on 1 row.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/error-text/review
```

Evidence SHA-256: `07d1624c7d26f01dd45c4609877a3fe6e280c7c007bcb045ec7a7fd331fe677f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `930addcdcc9828a64c4a2429d1506ee44a7f1bdf23028a72d77336b6638deafd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0b02157577d1481c33c01d28b01f092527d9c98abc7af09a94d47b7945bb2e3c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fd9a055427c7527e1e841b0e4e16d2edcafb64a6537540eb9d90cd5ee2f02a37`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `15bd8bd7c8ac232cfc6a3c8312a44c7f9b2df2b3e11a2cd716a6a1f05761b891`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f008db07a803d0ed8dcce1b841564b4f70b963f8334b90388affa0fa68fe9fd`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d049fabbc27c8030294e5e1bbb6d74ac77c2e535beff565adfe1058f622b26c`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0146c69712640e5835cd17a9c62c052283723afd456a04b92553e8be5572bbba`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `bb9611b3818084dc2f8d0ec7e8fc0e0e181cdd9a40a22578325db6fd0647881e`.

I independently replayed 280 boundary rows and 60,000 sampled rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed its literal fixtures and mutation checks. The scoped model, differential and reviewer control match the integrated files. Previous digest `c044dffc49ee3ae35e705ce0c44e9322861c7d58c16a80f830acd6f58984ebbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5865e3d7d481afb02a527c6d9906ff6f68f5e169b831692f9126508ef553e766`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c51cd3c2b6f2c6d051f65a8a27594cb880aff3f20ea0206a222ba0ccd09d0690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a30df259ec780e6c8dd89d9d3be662a56b32b2080d24622453b3c3f966e634e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee990a47cdd182d83402628fbfdb7feba0344836d3030a8424c417f1f64cae94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de26136766c5c12f74d91d39095b127be82786786874f603e55a5d391e106e20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `254cc984098d5d4935856843e48558de5b9927fd1048f5c5c8d904df6d0d2822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `350b3b11975a3148f150e7f7437b0faf5a14e7fe9ce23b630939d40d62f65daa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37af3c9d6543bfdf4ab014e9823d38c909a437faf897d53d1d1fa8842c70a558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90c05e67f8969384d94e0ac2321f224cd40a6e96114eaadc0988a873b6dfe874`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `081e6f580bdd6c35a39f7e191d0b6c7bbf217d38e3b562da4bf3eb1b4d23565e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `562e78c62efa905582619cbcff98b533bd66a3b0905fbe99611de2fa25d2009b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3f92e76665bf520c74ca121b3cc76261691e1a195d2cf3566301a1093f3dff5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d44d8266a93941b56de2afa18471ba4a531d972e184dc80e4e1bc180887d6dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b08e3554498a7c740a9341827815b9ee8f35de5ca2ee330de1f5cb17146a9fa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d915df058d721b7332eee570901b04c30acebebd75cdf1a50dfccad5c226a8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a3bb3b8213c8ddb082b0418c9d6a5a44eb1d87cb7190ea851e71c0456c0189b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ddccc37de38d4e8f9f6f0a50073d15ce50ee93b2a81f93b5dbfb883d6c27388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c7a8960d72eb663fc9420f3d685cc55046848af885f64036c4023cd0a7ef811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4bb830d03d05a222912b278a0fce6ed4bfe29b261314ace6e18d5e845a590b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b9b106b51ee782d5078ffeb81bcb2cd442e55aa1b7f846b32687c0b86b9d67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2afc467734d597d9673a091a57488803f2cafcc0c915f0dd23342a64ed0f2fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae2942a86350442ab6c38f3e769de32b5f462b0407c7f284c6b2cb15157455d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cde057be6aa4da00544cf9b14651d0434633b4e075cb3aa1c1e4416fe8db82fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8b71a85c7290f61800b10280ad05c9bcbeac9e4f9fbcb854b29866855b76a1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c91f09da3b64ee1234ac090778c55a30c7ec0f067c9327582d1efd705d1e3fa4`.
