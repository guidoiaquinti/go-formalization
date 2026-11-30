# Independent review of `go/types.Term.Type`

**Verdict: FAITHFUL**

Reviewed author commit `a8d07c9` against pinned Go 1.27.0. The standalone *int term detects replacement with int. The native fixture also checks an exact pointer for an initialized term. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,100 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject fifteen incorrect observations across the ten declarations. The scope covers the registered term type identities and spellings, ordinary union receivers, and deterministic callback prefixes.

Run the [reviewer control](../../../../difftest/go/types/union-terms/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/union-terms/review`.
Evidence SHA-256: `6af5b94a78d90ec667e9ffceb3c2783f70715809d230df8291b96108c38d22c8`

The current Go 1.27.0 darwin/arm64 replay passed 62,100 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed and rejected fifteen altered outcomes. Native checks cover constructor backing, identity, iterator restart and the exact nil sentinels in term formatting.

Previous fingerprint `7eff4ea36d910dfe7770192d8d6e15ed47e0599531e4435a1a07b1defa14ab86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d321feaca5340b5d06f59e999bf5ad669125e820bca5a2e463df095f8453b27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c04b0929f082add43fc50337960a3e3c269633bd344999f16ff393dd9e975dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99f1d5ad58d65546d9903984929e1eb93cb7781a6699be13ecbdef2bd70f576d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9a1835d2de47b82c4c2b064ac703f3f5f7501309a878ddaf2ac2ddd9ad799f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `998f9dec8d8a0597e0d875f6790675f6f5d75c5a24b2e8ff57282543f9bcd7bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5452eb83b4b496d1a8226a5b2ee7371f7b54ec2eca83a73812a803327e0a1b4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5cd4b71793cf8d3e1533854356959da16735860840265717a0e20df41d03311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6bfaae30beafd5a15bbe5524833ef7782b04876f177b2abdad7e4f49c550b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b064b5c98e736fcc9760898d676352dfb2f7156616ace65fc5dbb326a267477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88b5431789e68e969e9c524f31e9eea991c2e9a53a7f5c9038ef49ccff2c70ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b20e00ffd5863d295cd155ffdd6657f6ef59fd20ebb1e047b581577dcab19cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `567f67d373c9e939404251937a4d9aa5e73a14ba99a595a44cf769ed81a11fa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0da5adfe0cc6501aae46fb448b1477de235298882c8df3bd180072796e0ca7ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97b9c1327378ab728e9e56e2dca1a8c59ccfd942c6290479be4719d8c83980da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d24ffe095cf9c14ed71dc63d27c1da77bc7ad096195c30dbc5eb3ff4d0ce3413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c570e265ab064afda754814fd148e593bbb5fab40323e7208ccccb86ad2348a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcd6b28ed75b140cfbf8e19f7da4587384541df308c5c07ec9cfb657c522e1b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f45e41c09dc79d317f32de1c71a652fc5235cbfd89183288be23dd2b4aefba3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb5c920034366446df3cd86c1aa77eede43eb05546918ccab987275a5e325527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd1417a4cfc75169114cdd3e5af59fcf3a8cce99f0b451cad869ed85fe0d6291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `884980434ae5592141dd6a2c28537cccdbeb17ea6d29332242dbfc3984963f91`.
