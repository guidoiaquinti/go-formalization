# Independent review of `go/types.Package.Complete`

**Verdict: FAITHFUL**

Reviewed author commit `d2dee3a` against Go 1.27.0 `src/go/types/package.go`. Returns the stored Boolean flag. Nil receiver panics.

Pinned Go and Lean matched 150 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures agreed in both implementations. The control detected always returning false in 3 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/package-fields/review` after building `godiff-go-types-package-fields`.

Lean uses scope identity tokens. Native compares actual scope identity and observes the constructor's scope and imports. Covered receivers include nil and live packages, including a synthetic live package with no stored scope.

Evidence SHA-256: `4c1fcc2d710fff79c6c19648860002a2a0c4aca2a3884abfa8fe4ea960944dbe`

The current Go 1.27.0 darwin/arm64 replay passed 60,150 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 3, 3, 4, 3, 3, 4, 2]. The comparison checks raw package fields, absent state and the Universe parent and fallback identity.

Previous fingerprint `65e9f6ab28a019268da76a3e5c26e9f0c96f405931e659b4cdf6921f43e0dc49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beb7e0422816e990cacf53b51b2ef351e8eb9e430cb230280987644f57fa6e28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef46156c77d54be9330e7003c33dbfcb8cfd4e988ee9d6b4dbcb4514b0bc41d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31e6e453febd8b0c284b4150f722694e24927d9b8a86fda54080d818ffa82dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `805afcf8df5681e99d7bbc927478da4c61e564e8e134fa50d0e576684768488d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c70ede4d303d6076bd343baa4697dc3c8498bea36ee6ce8a9ae88377a8c5b9f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a664830531b333c16a0e15c8138a02a9e4868609f1eae160861d5d1851c702d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70ee74460ca13e806fa0daaedd4e0befee4e50a02aab2e01aa2af5a18f4e2505`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a485b539d25fca84176dceaec7e2a17594ee328f328fb473b78afe6b5b91af6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9550a52bf27511320abd6e6ad918fe3acbc0297dc92221bbd065bafd36146d5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98cacf27a57cf0e1e809bd5bfaa016cd6c8731fc89f7e31c837dfa454e5f9d3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a27309848712f94677e1a716f061f25480a6807c6a66a2bcda4ee528863c25c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce517daeefc30b6f1081a577e085eca7babb9f9de14f64d619e0224ca79bfd0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e541cdc3a975879e51bc1859b2f8ab38ae82c3622d72143f8b0cc610b28240c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2a89da7ed02b5086881a8081618e728cfd61c83aad6c7fb7bdb452c9d4642c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4295c8ff21ca00f076728187f3b8400c2a972c8dbc71fafcbfe7657cc71cb148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb3309a6bf1c7594d2c9179ea5d18143cfcb8e21ce9d880c47ddbd984a4ef665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c38b75589caa7f2c7b34fafba7ef0db71a4231a695eea789be6da78dc7549513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3b406fe1cc0aeaead0b40875d4cbc10aa262b708ad12b6273dbd5ebccf5d9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409b2d0de57e02bc09193f4916bd92a213fccf0cc5f2d98543deecfc7ce9d3be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f6638dc17aeee796418b83392ff4601042c0164bc7c75d40055cb12e6d85b4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe62040bca62520aaf385e29587d149d7024ced9596de60b5d0ed89d0cd23cba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8930baa40599ed8709348865e8bafa6b02d1af2c42de6337c3d4e5c6d4f7fda0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96322968e0edd997664216846e6d1f969dc4a19a6bdddd248eed6b869f24b7ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daf58123d7ff7750b37ca52886c0eaf8132809a1e7871fe5a16d2040a3a3e2f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bde1afea12f1407803722de35b7408f7e248fe803141b9111cb37dd3216ab44`.
