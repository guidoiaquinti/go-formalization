# Independent review of `math/big.nat.sqrt`

**Verdict: FAITHFUL**

Reviewed author commit `b86aac4` against Go 1.27.0. The model and theorem describe the value returned by native integer Newton iteration. Literal cases bracket the square of 2^64, including the greatest input below that square. Native tests cover shared and distinct input storage and both stack modes. The corresponding theorem passed the scoped kernel audit.

Pinned Go and Lean agreed on 2,112 fixed and 60,000 generated rows on darwin/arm64 using seeds 17, 2718 and 65537. Seven independent literal rows reject fourteen incorrect observations, exercising signed and unsigned endpoint boundaries, coefficient symmetry and limits, aliasing, panic and consecutive square thresholds. Word storage and allocation stay outside the value-model scope. Long nonzero range products, large reduced binomial arguments, roots beyond 256 bits and other native platforms were not tested.

Run the [reviewer control](../../../../difftest/math/big/int-combin/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-combin/review`.
Evidence SHA-256: `c51889a68b290107ebf51659b34ed3d86dd66e4792e90bb4f58baa60af911976`

I independently replayed 2,112 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `02b3a9ce4168bcef173230876996eb1102f16b5a5a68debf5fefa627103f59c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228e3e635292ce5845f85bf55ce53ee33b91ec5fc996ff28e12eda0deb31399b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b876d0bd81eb25c04f6e297e3f5688a5d1e9013a6ae7a9c5970419a1cca78bd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec5f120fe5c6864fd671ad42a82fccc2b1d6ae6210fb1f0b59a0c81d9b63ec5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d92a2e859051a216add0cf15b6f3d5da1fa5d5910f991d4202fa216c23f5e863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c90f18bb895ef121d695de5c56cf1b758f4520edf319029694a458bebea3318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fa8231d3fb3b06f861d37a41e7294745f72345201fb74d48263d67b484a6804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27f7c548b5b8ffa9e7f46dda14efa9bc6563df9046cc4735d0070b30fa173269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a3fe46696b53e796ebfa79be7ccf81ad31d31f96b10104e74fb03608360ecff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38315da81e2328889475cc5c2d6efb22d7f85390cbe19f0fc3959af42b82c4d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82f4805d4346634ca6b4b5d5699ba71ccfbef7474e8372a57d5a685fea793b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e55add09b3f429a4f957d0d636f10c8ead78e586984ceb4fa72b3ec40fc7486`.
