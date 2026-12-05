# Independent review of `time.Month.String`

**Verdict: FAITHFUL**

Valid month names cover January through December. Invalid values render with the exact Month diagnostic and unsigned uint64 decimal. Native controls include zero, 13, -1 and minimum native int.

The author scope covers raw byte strings and native signed calendar-name values. Lookup table sizes zero through three are tested. Bounds panic and failure identity are observed where applicable. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 65,536 ordered byte pairs, 1,287 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal controls passed. Longest-prefix selection, folding non-ASCII bytes and treating tabs as spaces each disagree with a corresponding control.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/format-text/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FormatText.lean) · [Comparison](../../../difftest/time/format-text/check.go)

Evidence SHA-256: `fd218a3c794428218bc13b55b2ecba4a22097d33669c9a9a904599174c3dab50`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d3cde49a72fc84b17d14b1745d562aa48408ea64cf4c5bddf5308fb018e902a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae4ca9bb527c6e02a7c5b95f23086c246d418f0b3472da4d0570e76ddccbf8ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8463183ea8f4680d8e1ef8326b13b1f281e57c44b768b7d5480ca88eae3c0b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a38ed224c8a741f726c39024dbd40dc34119afa4f7b1faa46b1eb5ecb359afee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09c6f43bb267b5b5eabd67e63b4d9ed9b97d0a57e9a1e79a89b79f67dc9a046c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c3b3a830b28c6020194ba049f49954a3880ce877a281cd0e4295280a3d40f12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0c18d3a9252a3d06762d68c1ce9bdc668cd3aa3002c2cd3e46715b9ac9dac44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31b6afbc1858cba268ef7a3f749bcafebf41fa67010631a6a54436b22e93cd51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c93d1e81420fcefe4dd6954b95692b348d8499c875e9a11d7da427768bb20a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1183e8554fcfc0135451162bf544f2278a8e2c52d087795431fa46d8aa89b75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca95c1d15dd6351584bbb45aa2625e71d7e510076e1cf4ae6a8a50ea288fe097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69c8068afa522d8b8bf843b907ede39661bc5fbe9313f334ccf66caa88c91293`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1ad4ad0ad977ade1bb553fda92d0de41b29d97ace909d415af33c373a1e8648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `982ccadb536706fa7a8870d1625591e931c806c43e2b0c1e020a19f42d6c7182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9552a782902119108890a60db60cc06c638eec6b119d08bb3ff661db4b4b1dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07795b9582234a9a8f5b682d0ddbf6cfe417a09f38fde1838f80e64b7864199b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e959933caecc3f027abb5a357e03eb6c325933073fcaf9ed3a14bd470b613688`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af2f798bde1cff2a78f1e80730d1458ea3cb68346dc83230bd0534a52613da9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb0768fcfd2af667d70645ca96c9ab0cfd7667d64e5510effbf1854940d42769`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de0a6e37b22c92f9cedfe16b8e027e033e65e863aceb22972e45bc77fe8f4716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d4ea67ae9863bbcc204573154d5d48f79a373def70daaa9d48cb2aadee5ffb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2f7ba0c761ffe7cbabe493f9eecc66021274602a31ee7cfab4d12a9d74b4c4b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Valid native values index civil names. Invalid values are rendered using the uint64 conversion. A temporary signed diagnostic failed the minus-one case. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 66,823 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `3567af665b6d8f2247f4ea4b765b82220a8dea31a0fe2a8c61521ad1005a192c`.
