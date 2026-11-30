# Independent review of `go/types.Union.Len`

**Verdict: FAITHFUL**

Reviewed author commit `a8d07c9` against pinned Go 1.27.0. The fixture with a repeated term retains length three, and the backing replacement retains length two. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,100 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject fifteen incorrect observations across the ten declarations. The scope covers the registered term type identities and spellings, ordinary union receivers, and deterministic callback prefixes.

Run the [reviewer control](../../../../difftest/go/types/union-terms/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/union-terms/review`.
Evidence SHA-256: `0882be94de6c7bf5e05179cea3d7c65871b61ae3b7802d9ad6de381864f7e13b`

The current Go 1.27.0 darwin/arm64 replay passed 62,100 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed and rejected fifteen altered outcomes. Native checks cover constructor backing, identity, iterator restart and the exact nil sentinels in term formatting.

Previous fingerprint `6e78adc4854b23976b5a095c86b455df41baac2a71a945b27cd056ba3410529a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9427452f6bffc976f62300cb43ca3953bdd90801dea400afed07d9efb31f51ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea7420297866a405a69b0c7405a0146517cd70b082f2dddb2dd4e94f164b89cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd940f42293ac66d6cc329b93578bc67758e529cb08bbca3ce79d033ac6a533d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfea5ec7699bcfa59861ac2febb07f31cd3fba66411312ef6dbddf9bb2d3c5c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcaea84c28405c36df9ea7cb070b5811565537c67a7ae5273515cee2aeb023be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac89fee232c180d046740e2701e19bc4013dcb708a9ab030dc61b2ca215a7bfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2cfb3ca9a82388955d6b65508bfd92d8dea0eda273eadefa981a751ef918af3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a75bd3f407b37a8f372a7c23fd89728612cb536424a96c413d413ea2b4475b80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e170aec5757cd4be2520283b5988a76d05790965c9f0bbea42ddd7adc74e7a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae12253c46cd54b9dd1408f9ab827e448cc5771147a00bcd1710330e2285d166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f7c7d113da7f266f3979ac10b6ec1fa2f8be6cb654fbce9acd618156f790f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85b08e411a1b686132b200940a269a59ea43230772de2e22455bac9707f80669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f5f18dad0615f705bd4247482a4cae09a1b6bb068dfcf10eef9af107dc6c327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7d874b4a2b2d658962e46248bcf4c2d9506351229675c09153d1f9b66cb9890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7cfbf2c765dd0349ea3e2f997bc1bd3092f131661b83cbb3f05a3615bbc1fb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c07447d302e2684ff73faeecfec41c0633a889d29fbebb44366d767f88a7d2ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ef41903cce3d4647747459f738a5adcdb850d7d1aa826a1aa7bffbc0b1ac777`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e356bf54cc027b9ec2631e73da8a40cc367fd8cd6ae6331123eebd4a2df5878`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58204fa19d28c39fc58f871d931f01a0f4ae53bdf3c41a23b23eb6651e17e3bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b24a5ddcf891ecb5fe8d5e57b2977bb582feee70193d773352cb1bea989f0b46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9257e27c082d82a8baeb77d8458122d2c2f3a34b32bc4cbfbe68dd05092d2d8b`.
