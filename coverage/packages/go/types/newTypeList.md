# Independent review of `go/types.newTypeList`

**Verdict: FAITHFUL**

Reviewed author commit `11c0a2c` against pinned Go 1.27.0. Empty inputs return nil. Nonempty construction retains the original slice backing, checked by native element-address equality.

Pinned Go and Lean agreed on 60,630 cases using seeds 17, 2718 and 65537. Five independent fixtures rejected nine incorrect results. The Lean model observes type identities, nil slices, bounds outcomes and the ordered prefix of yields. Native Go checks backing identity. Panic details, concurrent mutations and arbitrary callback effects are outside scope.

Run the [reviewer control](../../../../difftest/go/types/type-lists/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/type-lists/review`.

Evidence SHA-256: `e9b5106d7bed0fd06f445f184222201d77aa2e5d319e735a88d2f8f70c6f0beb`

The current Go 1.27.0 darwin/arm64 replay passed 60,630 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected nine altered outcomes. The check distinguishes preserved slice and element identities, nil and nonnil empty storage, bounds panics, and early termination on callback false.

Previous fingerprint `69df1fc74f6e68f57d58e9b1094f99bbe0bc38efce3df23f760b65594ced7142`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6e249482f2e35350c28321d18bfc09263bb9f412e926eef118a41aa6921036e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f416241555f4db0cd5199e80b888e28f949b7650085d619225c970df648a16cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `424500f99b06d73bc96a0d84047829b82dec78fad6435b343e9f4dbe87055d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63446b1761baa514386ba6b32127b671d6bf59e90e8a49e01d66619d3dd9331e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4099cca1df1aaf43ad1cc015e2c6fe78a08f3a84837c5c73c3b3750345eb498e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75cccfc9bbddc7e49009710ff6ca4a2473545208e358bfdc86d9ba987b9278db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ae9d005a6025801ecff71a197d714bf871e6341dd88e8eebac6dd2a4e15dc32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55d2c3e01f7a4333dc5fa1604439c8e3fb36e8b795d340d84dbc006a70035f09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c38f4fc7bf07eaa3a33bab4734ab5315b9cb89f831093d48acb1cb1660bb43b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eae001a690b1f5d9df627947b5f5ecd19c4b2ddd91ef0ac327db082e6683feb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80a49615202b3ac9d4bd87cfec29ea11e9297a4431b16438db317a58bc863350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb654011e470447ef89279039112c6b9ea28ad67b1e09a5eae5c61813f720c44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eb7117149fb55ad5e06d44dbb627d0219ce749779a42a728f24e791b8ff06a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8938ea5912ed8bf8347a3b2ea41d167d9a4e9e3aa3c404e79df817bc882ed0a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a16c82ffbba21c6fccf91e95b89158903cc28b70fc741587b9558ea16063d4c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c0f2c7b0b7bc6b23dafdb76023304bfcf9b14fc69d48062b65dbf4f1bc02cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86d55a0ac9ca1beaaffa3fb47541d5d4d83c48c7e6c686658dd2b348308f0f69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ed65e8a0dd15eb261cdb4d2a45e76293e0a8a1eaabc178eb0bc2d4ca30fc52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8faca47a3ae0091a5e4dce1593d676fe0af8a075ef01d507b24593a3b9b35625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `928746f442167f27f9a2ebbecd441e946c537616116bd5402f522e2369e80145`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0836b74e1c7684594c670fb324c9350257c5ab7ee2e1aaae7e2e95a4ace23c46`.
