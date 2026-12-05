# Independent review of `bytes.Buffer.AvailableBuffer`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferAvailableBuffer.lean) · [Comparison](../../../difftest/bytes/buffer-available-buffer/check.go)

Evidence SHA-256: `cc605be00fe04e33d3f72e38b32d229d5c1674ccc2f7503fa7569db5f908eec1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `27a53ee28f7a7fd6f31e49252f913ad7dc4f8df609cd9eff43c2e4447427b8d9`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cb18c231f93e72db3acc4b8833fd6408fe8fe82959294f5d3a6c02c1955defb3`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `41ef40c2f6b5dfa9ce76ea3170a90ca1d31e072b52e414a5993e43b583139770`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e6ea4c04b4fd6bbc7a4cbd814dd0addbd0823bdf07627d52878c9372bb9b9426`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e4c9256d7746070cd511be46e5a7a8c91a7120037c49f6e7f5e9d2d3c06b510b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5cbc442d2208379f45b1ac8f8c8e5d02b4539d3bb34e49197385eda69446c74f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `5ad924a8ecd2c9599e00c47ef11d0a014ef30f3affe8c8e447cc48920ba29d63`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `02a033ef93a8fd79ab38373e9b288d915777864886e1230fb2b864fa446ddce5`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `8586609761a0eea7c43257daef2faf5b8aa909da6cd04d911d59c225a56d13cd`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `09271385860796c4f0d8e16a494de8052c64e59fcc654ef36ff351a886082908`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `5e85a18109ca66908979dd20025eb23882e4259b18e330ebb7267a7f60eb8c05`.

I independently replayed 10,408 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 in an isolated worktree. The registered control passed with the mutation results described in this review. The scoped Lean model, Go comparison and control match the integrated files. Previous digest `ab8fb8520acbb96801b893c4e8634487e7b792b22dd01dabf67f423ab0881f83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f02e331be4db38c358e9a64d8e9558fd549379884936195e62439e89ea7a39d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97dc8bf4da1cddb4abe225db5ae3a9f0a1acf872daf5d9d6e9de79b03cc08714`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8dc7f4b9e21d87ea251e97a0ff788628e7553d9b0a3bd2eef40fdd2914b3601`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77da045f08ca999ac9e6534b13dc17e0c926b7b304f1d17ca7f8fcc2afd3177a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9252f3d53d72129f1892c4fa5b8d2dab1998b8cd57404a13aa9f678e225b0a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0935d2e7a8299e2120785b151d91c487719212140098b174cead5ca326d1da8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18a1e93fa3d82ef8ad632358486c3394edf5b82a118cef86e167e729288ddbc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f72350bfe91504b2764746e16e0361dcdc9c25edbb1c5eafb7b38030767c54a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c813ee9ae9446566369de2467180b1e9e2056f19098f8f3c4f38e1ad260cb0ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e0568636e3eeec06d7ecccd82e71cdfd0ec58dd5267a879610934f64a489459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80193cbdc27f90d2c31e86efeaea6ef82b3d5b368e95280d0c9896ec9c3aff17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be0e221b2de6e3800f8fd3be7eee3ba5f02e275c0065ea4a3a3f561d19cb8828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ba46796498453578e825c340081db66eb9daa1ac69be532f22c654c1d7d3bf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0616b126364e71938a932a76e41f85509962113b2ec5f40d73ce97836c560e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ff2862a17090b2536505f328be3d36f6f71e5dfebc74140644b67fdd7f6a15a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7f5f153b1703672eb71420d37fca004a9e6a1345abd99e0d0433178cee16cd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13af537026dbf380e30045f6ef0d1f81a95636a8a1032777b6213eb7daf14b81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f9be2e81f2a42fd8dc27d136b311bc6ad9d72d0b81605de7dea32f8c6f4109e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbdde7e8b9618147287d93aacbc8175e89478f3dc171eb996c8b21902326d8bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77aff5b7d8593c5b8092895afcc73033fd7d3f71e053a45eb47a4a49218f5451`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d73cd8ab03f5a88f6c29823f5297394affe5ec4ac1fafc42c39da029e4b54d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe9e78c6b9651e88ac41517c7268f08250331fd835fb5acb0c7975eeefd38476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ace6cb1ecc5760486153627030f288da9e48ca73822d4324ae515cfebc536d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c23afd413d375ee759b63bf3757880bd71300fbf365916ce4ef77fdebd9042ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `854d0bec822b2acfd3b4d594e6cd2e3e5258cbcd35ee58062391dc063c266d1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a006557512c00a24071ab9ebb57335cc064d6d8119d248dc461c2775d9c4f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e89e373cd5d0457930a85cc2c67e13a954c3c77e69dc24cbe6f68a61798b5f19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f6eea0ba814ea44302d79b990f71476153345473814e492d744df9a214f98dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `660f151881a299c4d76278888954c3234e8b00a383f9ce5d8897f6b61938914e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cb355d68babf19956a5a9c32a81691aabd3cfcb039c32b664f98b438a0908dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dee4ee931fd594a3928f6972f62ec0f6b6dee3e749e84a884fd17bdc165589b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d08dc6a710864cb10f45d9d16ca54489780b5a19c78b3aa1acf26e149336f0ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc8dc43b761596d2856f8dbae9eb58c47a30625219f232ab60ed4600116d2cbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ba749eb8bc3c74a5cacb4226b889c4c43fe1b8f5ddf13817cca4a8c146d7a39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afb24b65b602782bdca832dbf6f1bfcdec0796982d422871f12ba45fb109493a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da3e1ba679bc581d6404c9e1faf7165c64d02ca29fa9a0aa30916ea1159a6773`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb02022ba9baba6858814f4a399761d834b2e3a268e795fa8a0ba8d3f95e1618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e290f18b13370236c0e6c79a05bc354cd43574b82f9e91f936b79d461d47ad80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89c92048ec5807cf605bcee06dbd5e72ba7b60c7f6bb663fa24b1d1cb5ae63f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aac41fc6e3f0841c1d3311f1816304456d580ab399d9074f83e60d1a0c49c9ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9428ee4d9f133b4d7d0b799af3017465ecc4fec57f746ad09ef845d6612d2a7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff5546e446aba76bab5d5475d7e3a76ee0ffcf485a8a93f961cb40d04f22fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad97bbb914aaf83e320ed6ea732ffb3dbf4121e7ebf5bcdfaf8c2252d4b64b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a020be1840a735f4d29f4243adcc76046899868149359e3784f545b8534c428`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89e4c12a60efe559cce9c0c870641c326999bfe0ddb07db940d212ab1f9d4a48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `822fdf25092118e725c28eb9d494f92f340c5dd35e960d1323b56432d05e59c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c8a4ec3ac024f9094ca373f248b632a7c17376c3ce986cf0b1d7e0c706eb9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5175791b502f95172e752b4401cc03efdf3e441c2f64073e4fd0350a4389513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c04291f7c72203405b7a1b472cff8e54c91ca12aefcb8f63783843019c98153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `044ad67481f11ba6c7463b7c10248c4aa091627183ba210edae2528b5603e408`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68b58446aa51ab4d6b69104a26b6da2e60169e4ab82af853fa6cf091a32fb321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26b1feb7b19c5011b37ea02e5813bee4d82d6ba175d5120055204c4f4c18c266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7b6f37bb49e0c5d2f0d7cb39e8d28cfba9cd78d40a6c7734116792ea8964e3`.

Pinned Go 1.27.0 returns `b.buf[len(b.buf):]`, so the view starts at
the stored end independently of the unread offset. Its capacity is
the backing tail length. A zero-capacity view of nonnil storage stays
nonnil, and a zero buffer with nil storage returns nil. A nil receiver
panics. The Lean byte regions preserve these observations.

The wrapper comparison checks append followed by the immediate Write
described in Go's documentation. An append fitting the tail affects
the spare bytes before the write without changing existing unread
bytes. A larger append cannot change the original tail. The checked
Write returns the supplied length and produces the previous unread
bytes followed by the payload. Post-write capacity and allocation
policy remain out of scope. The control did not inspect the retained
view after Write or use storage after transferring it to NewBuffer.

The author checks 10,408 boundaries and 60,000 samples with seeds 17,
2718 and 65537. The independent control passed nine fixed native
darwin/arm64 Go and Lean cases, including nil receiver, nil and nonnil
zero capacity, a partially consumed buffer, exact-fit and overflowing
appends, and empty input. Detaching the view while preserving its
capacity failed two cases. Returning nil for every zero-capacity view
failed two cases.

Run the installed control from the repository root with
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/bytes/buffer-available-buffer/review`
after building the model executable.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
