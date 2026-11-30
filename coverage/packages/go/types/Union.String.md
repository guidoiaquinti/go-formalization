# Independent review of `go/types.Union.String`

**Verdict: FAITHFUL**

Reviewed author commit `a8d07c9` against pinned Go 1.27.0. A repeated tilde term distinguishes stable formatting from deduplication. Formatting is scoped to the four registered type spellings. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,100 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject fifteen incorrect observations across the ten declarations. The scope covers the registered term type identities and spellings, ordinary union receivers, and deterministic callback prefixes.

Run the [reviewer control](../../../../difftest/go/types/union-terms/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/union-terms/review`.
Evidence SHA-256: `8ef645ede37dce08e1b3069e94d2e07c7bf93f3f6f8a6dc05d83de7010ccfc4f`

The current Go 1.27.0 darwin/arm64 replay passed 62,100 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed and rejected fifteen altered outcomes. Native checks cover constructor backing, identity, iterator restart and the exact nil sentinels in term formatting.

Previous fingerprint `92de43ce4914ee7c4f0edac764bd7766f5d0995e419890b5021eda4fbb506045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1beca7fc47eed598e11b1b7bb61dc90e75c6cf05eea2c3ee48de9cdad606e528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e09100998e73fb91cc3e8e576bcfc65055036ba22362d847c10686bafe2a1fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9bbcec2e1414c3c6ccf29cf67333a58f0c742ad7b80f5242d9ee42946fb33d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a84dc37d1f31393d79b04df333aed4962a1e20919cc6155a300de055c197049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7e492668072c39f9ea3f3843d2883af81451d1a97b5df403b4c43fef57a6237`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88af7c188cb73de11f2356c1947025deb84d5881c1ee54e990cc1b650872ccaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `226394ec23f04760b678ba87c4c8fadb5e077574d0e9fb9cec85b12d42fc6143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b065f0871092a5e0f38276ae7461eecdc855e38c1af77d3d458b33f70a01c98c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b40b686b80e2d4ea34fd06bf4aa860170e6ceb9afa095d64498cee94c4caa383`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18ed46f5497cc5e020985a10b1863496c897fd34af78b77a09ecea42f2cd48a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5951c26e07d2928fbb5dd7aec214680eb2399975fe55d8b8722c14f62e044679`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef16a5d72192d87e2e58bd712aaa41ccd8bf1f33297d64e5a8dd157edadcde2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af8ef81bb75f1f025f54b9bee3273d1c1b38a1a5df03c3988b1d6047f8bb6d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeb49a12dd3610a5273c503934f86798821c1c371aed98fbf42645ce8a8a5691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3864fa5f037fd9dc463965ee6508712377d47339b2a5db3819d79e864d872be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb84f709a3efa733fad42f3d87010f0c065e6b872de6420fdd6422579fe77b47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ff44fcf5795649d6734519ddc4aca7c4d173aff9d1f2a4ff85feaa2169478e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b173ac0b095e2a9db8e83f6ef3b0bcfde516d7513e50561c206e8258ee2aeea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72fc8fa57e7ebcfc6205bf45e3f6b6d23bbc8a9b2696a56aebf4af8be648f892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee0454921c3ae8feadc2fa9a8550200333ac28899164c4e28e969d4e64474b70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c88093243a465eb7e296ee7bd56efe58936d532e34f5441e562276e7dff2e91f`.
