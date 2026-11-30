# Independent review of `go/types.Union.Underlying`

**Verdict: FAITHFUL**

Reviewed author commit `a8d07c9` against pinned Go 1.27.0. The native control requires the exact receiver as its Type result. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,100 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject fifteen incorrect observations across the ten declarations. The scope covers the registered term type identities and spellings, ordinary union receivers, and deterministic callback prefixes.

Run the [reviewer control](../../../../difftest/go/types/union-terms/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/union-terms/review`.
Evidence SHA-256: `4785b008a320b4de2e8617c0cee5d67547532ea0c6f2e47b0e7e02e26f08a3ad`

The current Go 1.27.0 darwin/arm64 replay passed 62,100 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed and rejected fifteen altered outcomes. Native checks cover constructor backing, identity, iterator restart and the exact nil sentinels in term formatting.

Previous fingerprint `63d50b2891b9cf9229e9369fc89dfd3f8be06ec59b4950bc4ed9a76de7ff9a4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e8f78bbcf1275e1cdf79adbcbf1c3c7e76f0db80dd4465bcd77af27246aa04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dc5fd68b650e65d39581839cb799dd58d2e01915d6703e8d1fe45b1d2188953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11fdc0a39906a3bb8e43fd4043c16271a57bd10c6985f23f3ae85930a2a36b1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e2f373598cedec928db32805a2737d49489971d63a463ca7a77e965e73f84c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0784c57cd3b74b63db9ea5122d13ec18ac30441360060cced2ab37eab18c70d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdd1f3e8ceb8a22edc5fa4dbb5a869d70225b8a105d6d1e0021fed61a41c411d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6601237520b7b4f7f8ede71ca9093b2dc0f2467a30a39cb80723740eefa6ddeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab2abadfb67d964c0fa4c90bffdb161b8a9ffdfd4205471b91735e9e9eb1a0ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d26067c90183aff363be74d84523ddefd49842a1478263c8a68bcd465d912f03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65528aeb698a94a62033d65641a5d3c468309b23e57f6fb81059237b93ff6046`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd833fc684a751877863903639e4106245d65072a2718a9a5ca94956201a5e33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aae20d46a55dfa87c9fc868bb08528f28463bab9eaca508ccf801b07fc0c9423`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df820228a606fb47d14ab172f3c750988c570e62d958e1e4c8a068547dc5483e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbc8f0476284fa5cabb609eb370c72dc9863aca093fbd45f905997bcec286bb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cc0ccae05410e1017f12b29048d4437ab12a48b36501c768803e0f8bd1fb65d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e17f7d62bc94a50e4bed42496a2daa57ac266fa7fe8364a84d8c29dbe5920f2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52723762d29083b996fefd25b1b06eae9743b337b14333b4a5c5c86e1d4bb80c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98489978c67e7bca12ebe50fc885422b591d1a84246afff5dcfbafc2b70c9fff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22cf2a1d6e808baf5836ea5801d4ce2c1df0ee1be5dbf23d980f90eb797dd430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf94305e12fcece84b02f830bcb18e1c8e6affa2f59426ce6228377a405c6a48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc497bc9ce385a404f05309ac83206ed3006a44ce08c39af06e0ab1389a69538`.
