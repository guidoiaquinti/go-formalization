# Independent review of `go/types.NewParam`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Delegates with ParamVar kind and preserves the constructor metadata and fresh identity.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected selecting PackageVar in 4 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `354a126118c0377f71721c4100a96d477352cb5af08709acb49c58a2edc0fa88`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `4b4d74af8419a5f9f491db607d6a7db1b773e693586dcc4d0d3e6349d31886fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b82242eec751d31caae41bbd36c41ecb7475639d12c1b920ea052a614d6a1af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `051cad56b2cb36fd646cdbfdd25e671551d82d7f5402e4e73d1a0f634736ded8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a234ace8310f69c90d84ec28daa79302ddd57815b9069656718e41fe9d052e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4bc4902655fd03c5b3cd46569dd4c3f7462ce263560c81f4402030058c1a1a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8f1f7e5d39e57afabdd7b74c156319a4228c447f6be618869672cef4c1863ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644792b538c1ad75a611834fbca10af73e1f0f45fe023e7d097b8530adfbe59a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `263427e82a92f07c63a10e338a03d968be58866496ecbcff09abba10ec527266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e45c40d24bfee0880fbcce2c2b1afc7728b0fd48d4408629f036d528b397490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51a1c1330a933747ab254d6a3617dff330e2e3145e55ce6055543d229ff8e838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ace957fb916b74a1fe3532dbec6e403d3598ea66e06fad13260bcf17f7f18fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e6d7ddfaee7d031a783436baf58061c6e2355d621b65e8223349bfeec9a4e4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fcd06e6fb72e4582e6348dfa8b5964848a480c7880431d04bb991368e4d3170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e3a87408371c3b78cfff9e5555f8d2ad0f7b808d4ad7716b538d3df576ed97c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c31669f8ebc743a860c2b65435a65aed72dc1970a653f650ce93df7c616d18b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dba00c686fed94c2a56c3e66dd71e4fbafb12594e24d5e5ffb6147e214b530d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ebb9a15bdc1abb3bf10858ac7df9f3b9047a948fdd5ce78c99111ad1ddc6234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78b5b1d4bcb145d61402df5bde782fa967a57e2412e0a153eed74e5a7dce2a0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5920d921d784f6d78782092fef6a5593428baf4ea5e1515267811fcd94a3861f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83dd63935acf551133070a2703b269fd05f72e90b6f50dd1259fa971c0316551`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `182929a9bf1629988ec06eff0e07637a5b4a2d554ba4fae7cf341841cf78987d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0414b42e773f2d5a3e3f5248983449c71e9b15ac1a58b7b253de6552e55d1895`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea9ac3a9edf51903d061eacd1d812c7564133bf53a518c10b561343fae00b214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a9ebebbef75bf49e970ea46c23c89b2002f5b27e431caa5380d1965dbadc69e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4b5ebdc07e21eb50d8985ee3738092353ebe43e07aa77cd678618e53e0589c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4461316befb14bcaa1483d4bfa12f2328b3da2d5302086cd51044f9a15e5f53a`.
