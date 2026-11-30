# Independent review of `go/types.Map.Key`

**Verdict: FAITHFUL**

Reviewed author commit `2bb9659` against Go 1.27.0 `src/go/types/map.go`. Reads the stored key interface. The paired distinct key and element fixtures check the field selection. Nil receiver faults and zero object returns a nil Type.

Pinned Go and Lean matched 300 representative profile rows and 60,000 samples using seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The reviewer control detected reading the element field instead in 2 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/container-types/review` after building `godiff-go-types-container-types`.

Lean uses caller-provided identities to represent identity and reference preservation. The pinned native driver separately checks fresh allocations, typed-nil inputs and receiver behavior.

Evidence SHA-256: `798a752d15837b976bfc82c9bed48558016017c647b7d430bcf4405df97ad194`

The current Go 1.27.0 darwin/arm64 replay passed 60,300 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 3, 4, 3, 4, 2, 3, 4]. Native checks distinguish a nil interface, a typed nil, a shared input identity and a newly allocated container.

Previous fingerprint `e51b6d588e933e3a4aa37cceb5386a8e035083a58329a6328b80d84f33a9385d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aba7346a6016e17d86d345d387f775b06deb3efe54d56ec4f1a7729fe414480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66b048be6d7392bf3a44e0af747b5bd2c7de19ffaf1c5860743c9df9b07025db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a2b57dd8886574e7315628c807970a38622156d1288790a5ee2b6401b75e12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da36878596d0c00516ab91a9bbb8832faa19827df2fec74253d438b20e4533e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b1b597ee41a4c5d61ec1464f35d2f205526c6d24a8e3f1e173653f0777abe82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad7e5314474546e7d8328bd026cebe674c03f593e680029b06f81607197ccfaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e033e79319df1ce8cd32e451017551c6c0651fe2d3d60d9e51240b7c42d1de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3384214c6fdb670e69bdd3a563ffe6d4387b17813cf444d705805eb5cbacd1cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd6a27e2e7dc75229ec549776906d3fcfaf2440338554b8d7819134d6676cfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8904342d1e5120a4475ba9aaa61bbf098203c681ad52454b4d97cb96905255b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366779be9c019529317e829a203adb7b29c5d0abe53fe3f63bc57c8fce8f9c5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8469e08545080c35fbbebf8b7ba95f5c25bc9e9afe6158dd685281c783c0d122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcd4a2c368674070f7acbebadf14c6efd1226fe5a3ad002287fa7ad57f7bb79b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `209b35e7e01d29748a2411edf8fa82a3feab187ac4e89a08bdcb5d1e15dd91de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bde9086a49bb9b2f813816283acd75f48c80e0e28a7ccf04af9bfd5e47c99b53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb4074083327ee1590d79b50b792f777aff56ad0b3f3bedac522f9a4d2d85c55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7790a1e07d1f4829e987e9646da561d99987c51bfed73913991409ceb023e98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `962ba4320ace716fc1346f2848ab2d106bb951d6018899bd270683ade4dc2bf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55c5d7ade7e3cbda88c5965b4689f7f27aa012a9330ba2d714f13424bd0b103c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b54cb785257d1995d640bdf10b5142dce3712d9a1fc515f4d722915c4a4ac45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `974d5cdf3dbbaaffcd5bf3d98972252bbeb9ea03970a38b88db3c73a548ccc72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c86ef3d7d1dbde4148ec2f22f0ed0c18d102fda2e49828fa8d38397ed762f0d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d600111dabc1ea00e78aa71667a1928b2915c10f961e21e7a825e97b5dccb5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d3841db0fbfd645bb6571b38005c81a52dc945c3cd81805ceaef3bf1c18e064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ebb1c7d30d7606d549ce4e44abfa481abd971d5ef8d63a8b2137874f3ac2d97`.
