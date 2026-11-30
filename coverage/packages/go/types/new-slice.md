# Independent review of `go/types.NewSlice`

**Verdict: FAITHFUL**

Reviewed author commit `2bb9659` against Go 1.27.0 `src/go/types/slice.go`. Each call allocates a fresh identity and stores the precise element interface.

Pinned Go and Lean matched 300 representative profile rows and 60,000 samples using seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The reviewer control detected reusing the same slice identity in 4 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/container-types/review` after building `godiff-go-types-container-types`.

Lean uses caller-provided identities to represent identity and reference preservation. The pinned native driver separately checks fresh allocations, typed-nil inputs and receiver behavior.

Evidence SHA-256: `d28e5366b0150fe136440478bfe520dcc337cd85a879da6d3692c190f71d9d1e`

The current Go 1.27.0 darwin/arm64 replay passed 60,300 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 3, 4, 3, 4, 2, 3, 4]. Native checks distinguish a nil interface, a typed nil, a shared input identity and a newly allocated container.

Previous fingerprint `d2f306d5acf1779cfa536e818ee6dbfb12435df254cdade47f4d15dcb03ed71b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60519a8dbfea2a945f3945c390b5b5e91ac18a946d5f210446117fa69ad75073`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0285c9f53dd9eca4e7e13d35fa01834bda49c3411688d02009097060320d8592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66dc01814492259c5716fc5d32ff18343432600337d62de50ab272d7f0d108d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0afd487aa01e714812c467146441253e9ba608e2fa8c8e00a151f458d873f691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c22372a613d60614a186d9743539df497ea0a44b4707efc541c3659089dde30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab1f5a59d033b7f9d3cef51d7ddc93bf22dbc2ac8eb57d859741c0a781dfb303`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `726194e8db34bb25cd41c75e8f20f84957f6b80880bfc789b2e78971b5d692d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `240de80037ed247723c3cb67e2d08dbe2b13a427e3ae488fa7f74cc7fb6c4bc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca00b898c82fdd563ddea5e8e7e4cbb36f95c685c5f756fbeadacebd48040ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f29b70192a7b6d67dba53507b68dde49428c506bf6123f1c45b19086b8ba9f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4986780baea36902479a55b151a37156217e13feabfdae9e661f055c550f8f23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5228d315aaa17cc4bb9a6a3223c98e4817d67e4f3247481201868a8ef5fab24b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `123ed0154f2bad0454caa3844e6551aa51c3363b515e467425b59c5b52d7a6fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9571e4ee8bf257a7d65a6b36045fb3190d7ff5527ec0ffe8ce0b2d96f4d10ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d733726edf0b7a7ac716367a1e253c0e96141039e8ec66fc11a54b2c2424ff6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55b1facbe2cfd70be2258a290b4e4c6110c63efad4707da49f824d263f578acc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `782e3d765fd8f9dba0903450e1020f727230153d54f53fd2b9fc3b0ae5c0f15b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232cced9da300f1c3e36d36e7d746df36e5fb9817b3bece7b7ad2217d15990c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca98ea63b5d9b3cc570880cfea1208fdae15d76dfb84d9f928dd81b28aaddf49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `007211a2a09d9e8f0caa58fd0ca1f2a5eb7a70f3c409ec04697fd7b9798a51a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `567a8685cba32db7c5db2beb141b32448e717a7cee178b20b7e839c79bab61ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab219c3edd8e54725a70a8f7910e4fd5f65a3e3e5eb61dd54b64e1db49c7ab95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eff344ab1866de6df4986d35b9931ebc9453eec1d673417befd6156c92ad111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3a0fadfe2e4e20f52e0c17a3580b40ffa03681fb162c5e5de948cee79d5b20a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2efad5c9e480b5c024796adf52359bbd6dcc7459e9bd8d0aeec410ed2d6601c`.
