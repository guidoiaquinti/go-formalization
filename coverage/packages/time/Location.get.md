# Independent review of `time.Location.get`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocationLookup.lean) · [Comparison](../../../difftest/time/location-lookup/check.go)

Evidence SHA-256: `e6c097dbea7ef438d6205805a3e916b041a9c208ac80dad76c0932b229303920`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b903d09d768db39629a9f07e65ad0bedf983af6d65c2fdaee3c806f9409aa27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5d26bb1a75f2d59bef77a85ce71c662d62fa92a0f9ed2f26bb8d5910a37e841`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f06b87e114d1f066b0b9fdee8d8cb86b56ff429bf23f04b7a9e6bc784287d7fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32aae61477a732854da114930ad48520be17ec5039d0be76b33b7542f5391d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e60a011bd5de32dbedfe48b3625aebd9f47b2ee6e50088aecb8c662bca5357b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `221b155441933226c2871d4b61304c9e45112567dc3881406586576a1b5a6992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9299e52cd35ddfe978460f72b80aa1a4cbe817387f3ec339c99747f149c235e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53d1f9e593f27ffb80f83a5b6721a6bea313e15b4f362fe57178881c42b5b75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb5b61f507ee071c3ad7aa746f4fdecfe0132707487fb650dfe14380b32bc3ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `281708f925ff3b07fc0cfaaa0ae5e08dd667461ac6a0c351e30199310a84ebdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e3b8e4f5404679361bacf35b206481ec3c18a54d0fcee05ddb7a3ff867b47a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a559d6a56e8cdef7d85eb320bf7c09e264f3c9a77438a5ad4dc8ff2b818f1af9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc0c7f7b7e0cf5692525615af26f51974344260d791443f0502adbade02466c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b9d43ab80541c73225a28ef508db20849772685048b98c0abe205aa6d1391b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f47ac5c4f1b0f8efd382df1cdd219389899fb629113f70f13fa414513c731d64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6985162434464f85594e94d67197e89b7f69cf58d767d22f761eed9335767ca5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `431873790838c1192a0f743260023cdcb3fcf84facb28db78ba7d3342cd08f3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f53540f842d8ad2c389e81b4ee92b5fb18ec3329c0358145237c553cd67f889d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c0cab0c8dec0190b72e2d1d63cc816d834d2a163766fcb9e82841673e64545d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `788921cfb66f88e782f12d47cc73e47a5298f30d25f5396c1c431175c59e22c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4de16484a22eab20f8ceee9c62fd9d1e5132045626d86ecd00d58c49820724e5`.

Selects UTC for a nil location and otherwise preserves the resolved location identity. The pinned source resolves nil to the UTC object, then derives lookup results from a matching cache entry, a selected transition, or a valid extension after the last transition. Name lookup uses the offset from the successful round trip, with the first matching stored name as fallback.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise nil and explicit references, raw location name bytes, the closest prior standard zone, cache endpoints, extension takeover, and duplicate-name fallback. The reviewer checks reject a changed result for each declaration. The claim covers valid resolved location tables. Environment-driven Local initialization and loading external zone data are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location-lookup/review
```

Previous evidence digest: `e28c70eec43110dd02ffb81ff35577283291e4c3fcdafb3136addd5c85c6ea2b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Resolved location identities are returned unchanged, with a nil location resolving to UTC. Native bridge fixtures check both pointer classes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,608 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `d96462434e652a811b2f074e5c1f1fe9d9e2ec19d58b0be011d7b45eb9fcc9f1`.
