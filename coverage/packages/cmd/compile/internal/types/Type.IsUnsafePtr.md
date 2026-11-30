# Independent review of `cmd/compile/internal/types.Type.IsUnsafePtr`

**Verdict: FAITHFUL**

Unsafe pointer matches while regular pointers are a distinct kind.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `95bda9fd625d198028f9dc043d5a807fe3518f0b92460957c470acd55f0c7003`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `034bf0b6d35a213e50a9bcfb543bd30a14b2895bf043a66bd61702672398838f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `660bc6537cfe114c9184c5d77f3fba608c8b801f18c93d3c8beda4f06db402e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `259b31e9287a35b0948281857cc4efe8f85b499478cf7b4d086f7179478075df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab69f5d4ab40e6d1cd2b7d117e0c0df02913d637fd264c39536592cdbd4af2b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d74cc4a4bc4168c79a69e59f4546e6a5186667ac8d699c3a6f13a70f7de9add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53448adfcfa8fa402a94c83a1bf5637cb66cce5b58103523eb5e71a8c3a38795`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `656b69c57715d26d440b0655ec53797547768e4cb1df58660a05d52ae3f7a4c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cfd1f34304a634c8f5a028b07cfb72a4eb12741ed282b6b0a78d0303f425c9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90ccc7ac8941e088bcfa1e824c91ad6e66ddf4944c4594a79bb6461f631483a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `118002589dc804eff0e25c860d1b4b493d5ae90141be3dc3d6f7598e32dfb25d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c01014096ab7c57cfdc129281d9e40a79a37a50680dabdd4baa00db317af8b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85d47501a5b9b2cd05785e691fb8d7e99d1fe3565169aa5b86425878242fd0a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cc5d5b513a992c5515f4dfcdc4f2f2e8b74895bee610b3053b4a094a21d81e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cddaff1492d73e67ac079a970162bca59564a2100cfb8c7a596bb3af8ac8cf5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90d55ff57234869c09e94ca1f425bbfb15ebaa78e7eaf1e85d2cdad23e6cd710`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5a54c80e8a9bd320b59304b362eb00b912b004ac39cc06f8131c0b2a1b51bed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab0605864b6351fadfa63284de6c865c12cfce36b8518db097618ad5734f16ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ae13358d4a8847d601998917732db9bbda9f9c509a8d8466978a6f67e593eb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f81c2e4c3c01fa33b7a2ae49b4d6d4ec1b196cecf8b55e0d349f73a56814b1de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `331c082552f88bf7225ade13e89f5093303ae1b2aced687d4d3d891576106c89`.
