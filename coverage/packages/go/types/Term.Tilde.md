# Independent review of `go/types.Term.Tilde`

**Verdict: FAITHFUL**

Reviewed author commit `a8d07c9` against pinned Go 1.27.0. Both flag values are present in the literal controls, including a tilde on a nil-type term. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,100 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject fifteen incorrect observations across the ten declarations. The scope covers the registered term type identities and spellings, ordinary union receivers, and deterministic callback prefixes.

Run the [reviewer control](../../../../difftest/go/types/union-terms/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/union-terms/review`.
Evidence SHA-256: `63410917b5cb99b6afa23b0a6b6fe3452f820bbc83622a2ebdac0aed4b522b53`

The current Go 1.27.0 darwin/arm64 replay passed 62,100 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed and rejected fifteen altered outcomes. Native checks cover constructor backing, identity, iterator restart and the exact nil sentinels in term formatting.

Previous fingerprint `584fe7ad68a4b2797dadf57a515a6a1c7368e433b9ce0d30332ab7b00f67d5a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8388c5818f1f4a6c3aac4896ec1ede1aa193864e6e1c24b61ef1d2822102a0ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a60f56eda5ae4046be05860ecdb4d58fe6c45617e6f5fa5f1862873ade4c585`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aae027d16951dd43c5c89e8c7f62d9f8818860d27c59974bba49b324a89a89e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8bfc21e5b5d044405f3522318380002dd3dfff769f737275d67d203f2b7d0fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1597d8591387b842508f92006bd83a888ac06dd5d36fec0d5dc888932381dcf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6257aa110ec3de0227478662c43281cf6ab521078155070a7c3ac0793b2f2865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cade0b1c7dd741463a987c5d60b8080a1186ab23b6cf4157f623ca81100174fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4b855d0702cfe6fc5ae6dab185d5d5f57e761ec39581865cbfe735d477750e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3373fc5725851d12950f61214bba196c002956296a191d6d6783bdc5aa029d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26350626ee20f72b9ccaf0da65896fd025026bab61d5197d51c44030bb5ac6af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `834937a35eb2321e21b9fa6d7894e89b094dd2473e27b42bf888221a302ef87c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5bc93d1a00c2e999562a983436bb96e959c985a50cb08eab94475c9e62dc6a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63c52b6366e7374be0fbb5f2ac4812efac8bb2daeae5c88bbb98a94819fbda99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `447d28732df645f01872aecc44be23ad12e9e34c3d787b9da37874a1382563df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46daeea3198907caf3a73bfeb358dcde2baea7a65d41a4f8db2e6e25ad58add3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b94c14b7315df011dc4a7e7cf4d1b7ad7d481cb24c0e65b1f252e17678a33436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d6b95b7d11f128e6681b01b32b7bd5c00686c9d8d7c4555d6458790222b047f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75921e9acbb3942bae02cb14fc02c56656abb0534ce67e242ec5c80b8cba058d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e0bef8053ccf010e4806a99209a0dbcd12af3c4b6a48cf16f13e2e6086c3b3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3a548f9b85f74487486d4744a16e569019b9c956ceae358d4aa3479281ec283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a6e923331cbc00e871a45764127c74675b907ee478dd366a91d601621d1ea4`.
