# Independent review of `go/types.TypeParamList.list`

**Verdict: FAITHFUL**

Reviewed author commit `11c0a2c` against pinned Go 1.27.0. The empty stored slice is returned as nonnil, while the nil receiver returns nil.

Pinned Go and Lean agreed on 60,630 cases using seeds 17, 2718 and 65537. Five independent fixtures rejected nine incorrect results. The Lean model observes type identities, nil slices, bounds outcomes and the ordered prefix of yields. Native Go checks backing identity. Panic details, concurrent mutations and arbitrary callback effects are outside scope.

Run the [reviewer control](../../../../difftest/go/types/type-lists/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/type-lists/review`.

Evidence SHA-256: `0ed89b7beebf55a4b34e3810dee79d3afbd518b0ba1bca01ad41e6816f1eae56`

The current Go 1.27.0 darwin/arm64 replay passed 60,630 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected nine altered outcomes. The check distinguishes preserved slice and element identities, nil and nonnil empty storage, bounds panics, and early termination on callback false.

Previous fingerprint `34f27ba6da9da52952c13a791a324ca5f98e22894ffa3efa919e2c0f430537a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41767d0e80f01e7d42a57760ebda17a1dec8bbaa5c4e5d1d9fb3cefad604f703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8aa62daec4c2f765aa9166f9b9447bbea94a518ee9d629963f57f2affcde46a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d928edda155b89ceea014e4b7b192344484b556fb9123460e144b2f956d118a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e77f8b909ccde97ad4b9e751b88096d850c483166b97506e8d37e663bdbaf95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdd8966f808c01f2e18fe709bea6b040e2026c51eb2eb7e378d18a32572a2dff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d83c107cfba180efbda09c77b35668029c57cb36751c717941a3c30d1d7c0570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f83ad16bc2412cdec385ade0c15269ada61b56969efed9372579c6e087f9cc4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f24511fe5391a98ef438362d1fa6421c54502180d81aa734f8a49d728747c1b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1b7123d51d97a08ad5255f29482fc678ff64ef5775dccba135e69ed72b5c1b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bddb33aeb78b702dfb636187116a644c345e4195570d27444c6ada1de729a74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ed75a001f117d2186cfc450b03ab17e573b08908d3f3a803465d42878bd0249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001304eb1eb4a31b25df9b1bbb833aaa726213075167d5efa2b31ca198cc8138`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b5e6be496a2fc864e248d9ff29062176148ab19b98de3c1b350655f10035b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb2fc29c99a9eb1de1e529632fd02635a5d86324635276dab1cb938a96445de6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b966e711ccee9c1d96a3b1f6abfc6555058209da3a9bc3a1f6f47d1f035fa0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eff8e01beca0416aeac61cd0c8f51f835da9a713518bf8e8decc72e06fb89f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774c65c9caf9606bd4d9e72cfc8287818a1435e9e689f5671856f4a19f37a566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13ace35c4e190415e943860fd320d7c53104a1e74c51faadfb6cfb467354b69b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73fdc0a0601ed98d96fe69ff6cb7094ee952f82fc55db53f719cdf6e9157d409`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `306466966574472665ff8b43f229a0e075018072c086bdcca3885e9491f036a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e2a11c6034370e9fa9fad308c3c8e0e80be667974b3d073fbb60b1abfd3fa57`.
