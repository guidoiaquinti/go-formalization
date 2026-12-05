# Independent review of `time.Time.MarshalBinary`

**Verdict: FAITHFUL**

Reviewed author commit `b42b924` against pinned Go 1.27.0. The UTC sentinel is the final pair 255,255. A non-UTC offset of -61 seconds yields the offset error, and the native adapter asserts a nil result.

Pinned Go and Lean passed 2,048 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures reject ten incorrect observations. The decoder scope uses ordinary valid records and malformed headers. The Local fixture uses a fixed offset, and allocation growth capacity is outside scope.

Run the [reviewer control](../../../difftest/time/binary-format/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/binary-format/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/BinaryFormat.lean) · [Comparison](../../../difftest/time/binary-format/check.go)

Evidence SHA-256: `5b0636ff931b537e19cad5924845f868de3554b1e85ff589626b2ebc140e733b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ba3e7b8069f4fc3941710d887291a78fe7309456e28c7298ab0497566bfdb2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `824a2bee971e33d248fec12dda4568384a3f693a09f6fbfe18ff249f6ddc7765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99ed9c16122c93b3dedbc1c474f235a59cc7a530fad82429bd86ef62b9571f2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3ff423d2e37de110a81f73aa3b3d9b858b4dc0e811175dfeeebf7bfc4f05c33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b3031334123786cae8073d1619e7c28e3d7a3554d611863c2a9b2a44269c8d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff4e859ed7a83af99a4324e9f95ad73a8183d6abee696399e70875649a46ef4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f0083dfc66068f701b587c93c11a70d9b119c476308f0b15c5735c8a6d61fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27d67fe1b0dec16365324c215c203001ad0906436973b4c86a4045de35895cf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b346b558c4e86d05a69cf0cb0123e68a2578716fc893bd9acee3411bf530e37d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dd4aa87c9d4fee01fcb66ba68fba93de335eb02f918727814091cc05d0db267`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e81be7a67cad1515a8a6a49784329b7c8599d9c814e7a490d86a92c06583ffa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9189e5f884c53439cff9e7e9b27916e2eb35c8e5a0978dfbc520d8aaa3602d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c886c8b0a5ecef9389451bfbdb5f199f20da95d5d96f029a0153749e6461a9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7088ec2bf4d4fd1193f445e79583d0c0d9ff813b8716df9636c3fbce919d7fa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bcd350b017d2afc9771fb27ce20c9aad2a1443f50a39038899ddaeb75cf91a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2619355ec2f146406d4af968221a71b2f534c8318946c3ee8c2b32d5050bee62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb632d913ac586055202f7296b516b7724b330018268b5faec03938e0db3a2e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25a6cbb892e753be2b445922003d344da28b655871add246ed69a707dbed62d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `899a590958f14aa337c25903e024cce10981744cbda80c4f32f1c660ff43ab16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cc3391ee4d8a0f4a9751ac5bdf903e19e7b0418b8d162254a88690582211a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2b97708135a81ff8f58ba7596d7e449d639072d91f3a8378846719b9401f4e`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wrapper starts from an empty buffer and returns nil on serialization error. Exact bytes and error text were checked independently. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,048 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `fda9d4c61e451e332f7fad2f1c22b6670a57293c541b166c213ff9bf59aacdbd`.
