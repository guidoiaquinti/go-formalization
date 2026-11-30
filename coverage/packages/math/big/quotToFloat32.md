# Independent review of `math/big.quotToFloat32`

**Verdict: FAITHFUL**

Reviewed author commit `e57e69d` against pinned Go 1.27.0. Direct same-package calls cover positive zero at underflow, the half-subnormal tie and the smallest exact subnormal. The sticky-bit scope follows the pinned result. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 1,960 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject eleven incorrect observations. The direct public controls confirm the two underflow exactness documentation mismatches recorded in FINDINGS.md.

Run the [reviewer control](../../../../difftest/math/big/rat-ieee/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-ieee/review`.
Evidence SHA-256: `ac7748019770c02e654416ce509e0496c59ba77c8bc46ef22603be574cc07644`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e00a19f12652dd7e1c7edbe7d2f47c71831fb3f6cfb60c19b70aba87a2ca886f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `030feab3a3725ba2ab617bd92fa6dd992de546ad125d30caac4bb04470aa30de`.

I independently replayed 1,960 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `7c2b73a5363007f6f6547dc1c55472d26df94df3c256bed3c8e156a4520e8470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a6b21db583fa351929297e0b94cd415d519198d5b85b667e536462d4360a1b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b6a83f55a5ef247255caef9aff7e45ebc767fe8e3af926590e76343aa22b2f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b74618b97bdc679ee6de2e5f38dbfacf528e873245a41bf29ce4c8ebf3da02b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `543be6860eaf4469ccb3f3a6d34134cced50102c5f17d5742713dd42fb546b1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fc5967ab902f9e7e084e72099f633ab7d960da24f7f1ffb7ec57eb6dd9bdab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23cf3b336598062dacea65c722c78b97f71c5efab1dd48c642addf2131733d1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a1584b9a303b57adec4852c5cfff3cc07ae378a5115929178aab0cc43e7e480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf06d7335c444b04846873f86032cb2b9f7dee53e4da9fb3247ee91fd4fc3cd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afae399ab6c77d69b26fa4f87a403f27dc4fad02f8cea0ec3ea1432d91f30fdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d5b76c2a7d4924bb7cd0162182c44f80d7b26fe67c5c2826b5d65363fef7550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d24401f37af5dc02199796835632b65ce1f9d9883aad872efb81630d8fb7d55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7fec3dc05e61a398ba048fc6de9d2979475df2e98a0b1e71f2173ff40af22f7`.
