# Independent review of `bytes.Split`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/Split.lean) · [Comparison](../../../difftest/bytes/split/check.go)

Evidence SHA-256: `72360827ad450b37e026df65cb36d897e7f8a7f9b3ec53517eb58b57fe39b2c4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8d3dbd3aab767af3e71bde164c8a5cdead8b03d6e2c1d2995ed2947e4f171231`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `462557006daeefae1da0191d16a7eb8431742ebebb933b08064f94ae1064b38b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e0496e4b7c433f53f5029bb88ec18be95d243fc564a3d2acdf61df994b136205`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a68628eac64cf1071debe83ae8cbeeb9e3b9a284fd88c90b227ec32080b258b7`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5e7e1598aa1fccf8251570cf84198eaa4078050fdc006cd26941329920f113a0`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cf1be1e6d69593e61f637911aa51a195a4bed90744e73ee4ff2c2fe229e54607`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f33bf4f43464bdfd03f2e9507ecf75c149d79278d3f851d0e6e90d1573a46c1d`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3864a6f28573c5e938c28eec3a5cdd25322648429c0d58dc74d6635ccce1a912`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `5797fbfcf8f23395a383aca2e4b626f416339c97ed15580449ec5f573fec3f69`.

I compared the scoped model and theorem with the pinned Go implementation and independently replayed 1,150 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 in the isolated worktree with Go 1.27.0 darwin/arm64. The registered control passed. The recorded scope and mutation observations still apply. Previous digest `d890b4d351704445fa273254ebf976172ad689e838809ac751963fa104fc1789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f114017da9383d0e0707df1ffa1a0509f84a4a5c13141d1f3f9d2e4bea05f71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a481190cb7376c30d38de6defc4e41f04266ca362d594648f3b4f6f0fca487cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fd1ff4453da831943184e89db7378b048c08db14953eac77be2852bbc8faf0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7531cbf9263f369362c0cce65ced44f5d832a1c37266e631166c0eab3a691a5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77b2c2a87cc5de726e3ea38efb638af9e46c83fbcb6687c5c9bc79bd19e45408`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7f2c3298bb0fd458ec9e73e1eb2987c5622ba855e93eb348e2ebdfde9af22da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9d2b67df19daf856abf28f18cd3ad372fe3bcdaaa2e070740c5e82221b2eff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c086c17d9dc4d0ae14cb2ee490a8e13a118d9ce515b79e1d8497bb6f17264657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee4300aa1f8dd1f17433a32040afa988339e1277786fcf7b6b4539e306a74b40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67e94c5d0d9a4059c3a6689d7f1134138dedf18a0693a46f6af53c02a40d09d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `128a39d6cc3fbc78b96baed17eb8f46860361ec7157be4e1e8f8d55e3a3f9c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d96adb198b652662d2d9fbe304253d01cacc193f0311545e5268c1bfce4350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be15f14097bba8202a7fca68b7943c6487912dfb3a89e723cdbd4b0cdcb35c25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b477c0dcf97212180d15bdecdfd908e118ca696bec2a238bc79c42ec3eff1abf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24905e5b237d8bd3c0b35e16633a3d1d86701bbb5911fb3fe183874b1c1a0a6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `675d69a3ec21617da29f22f551461e9196577aa0aacf40fc180d968ccef82d91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `922a982139638d40ec314503f7eb1c189d0d91464499ee596e98ed549b3aa234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fb13102323bebf660dba38a6c266108f21feb157f4ecee3da33cea1e325bfa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8a0def423a9ec6a7c562f58ae67b76f4729cba3dbc399159ef8d00722c27fa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5a8670176b1bf7de68b8b01916dd444db14837822e88408528c6c4fdb27f748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf401096934263ff49729b36d976a55b7eec5d56741422a7acad80b4d6de25a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a73eaa86853d91acb00b585c7a5723eb3b21f64c196bb4d284b3879795563ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cac01efbb7ea64b8c588387baaadc75db3cd01290e45bc3e486106dfa5db69c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c8ac64a239a27530dbcb1ae28e5eba07ac5b47d15a9db48d629c3927405787c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7460198d7a84b54929113608e754b6bf5288f2473798672c03ac0920d61c0d29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f949264d28d1167b74eacdaa4ef98077412b136772fbe2c316162dffcbebe17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e85f39a4b1ea24ea57d7eed0f2e543c57824397b73ced7f9d91083bf5813a763`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bed9764dbc8d994599f9002bd20de1ca7615f65b49a86b78be13e2bbdc15a493`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccb700933936ff2c979223f48a14d426e44cb609f2c0169e34944e444add7780`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9b29a4bbe57cac052d82c807d96a1d97d21df2fe449b0c88de55929e58bd0c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8356e7f9354e6ee0fd119e25d5196924e053b585041e5a68a89adb0e942e1541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f3c187696cfec6c61e1b10b6b8004406aa8dd83886f582d40644399d57ce0f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8d01f2b43ae9d9239a39c2cf745210c8b8d8b64195712e1147177527a80a6a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd398fa2809c395939bec377eb099b06a6636bab04e7d50e223b40595da40b73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2bfda8f8d5016cc6260b0615127bbca484fe8d2b6766843a620cee402f8f982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c97c67830a0333dc862a50c6f165c73c4a1eab8a3ef558362d4d3c40a2c44abe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe81996a9a80555ae6b0653740e5407e4bb98f7d9a92e4e440745e056b6a96f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8772cd0d2e1336130903f6c79bfc6c193d517b8e34dcedf35941d5250efbf924`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ef98227ee1bbd2830d18f8de42eba8a51e45e47a3eb22b866242f5afa30cf5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a0545bd6d16909c5aeac82c42c17ddd7a56ce1792208757fc5647b6e714f369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86031ccd967692bc474b3072759b71c0204b40cb9d1fa67b8dbda2456210ffc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2a01736ca0be3adb32480b63fa054050e753fb24516dd24beac2c09e47f7305`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cb762c79d4fa2c0ed859f919046fb6ba068c7d3a784956cd11ed242d75d6e8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b7377378e35a0aaed7cca7bc2472e3eae78b24bda4a78b57e055ba0cb8c12dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c509ab252061f1bcf190f1f2513741527d9b66e0e00de9a759be4ecd19b61488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba00c8066be3fda69beb88fd4e64a18c39af093afcbad796c785006a3b71a983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `415af9edab0dda9a433653d643e943cfd122c85a16783939fbca60e31886a0ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e292795b0a359b2f3d1b8322d654fad4b67687badd49696a4ffd6f840bf7c870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fef4c8a7ab6acd878532df45d67b1da2f53bb6fa586975783245cd6c6c4f93e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69165bef1898ee5cc89f8c31c54ac31ffa8d91255b11b2178ca61f2da8ba23aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee2d7d0dad9bce754454bb0ec9a503c7a0a7e2b48384fa5ec4209c13208e83ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `061d431ad8993f450342eb49cedf6fd337fb8feedef5e316b3c6189ec78014d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7b098b5ecbcac8359ec0013dd3652632a0d172db591e2fe607edd385fc15a79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b7ecb8903fa2f7053b58bbcbf322fa0682e898437979716752bd3bb82d00de7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be9d760128452b8c85c4185bad0e5c958363f60441be5c150666ca57bc757bf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `951869b036d267861c93e1c16f0e3a15e2f11cc63b0934a90adceff2cc9f76ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474064683ccac6bf534cb076789d7b94fdc702e2d54ae1491839f40a85396412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `462c5cc64bfe61a47edb737c78cbc584a97cc5c4ca3f2c33d747ce6aac6eb85a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47a5e20eb0d344d22aba9ba9d62e624318d0059958a349c5ab5fe50483f4ca99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `533c13fca07a34828536bbff169a05da8e66d5c5a9c56739f69fc9e1bfba58c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e649f33b10724d1f661174b49c89b0c872f4c46e4453b89b46d24f875ac60935`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e15e248ea4fdc775dedca0c1b31733c94a4c7d814ed5783c2685afa705582d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4c8b18d5355eca941044b1f8adb4dfe8c08a73725af93956de9644cee899c8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65c8d4687a83753c60588cfea42bb26a702392852d5a36b41199896d2ca8ea3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8862041da6e1d0e6587f7cf920aaec32c18464e1c1763771ea8d10a4c0dd15ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc8fbc4e88ba8f20b16c84d8d5ce6410505a63c53da33f0db0701d8275b3a7b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53974d5251fb586115001a935f6906e599902a96c0da9023506e14cfa837b0b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48ead79251547444e3767af50e8dd192a59d6fbce71e97bc8b57d0edb9cb0bff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97f4f03d5cbf30643e5ef05efa4d7e9b7cf56f1d6099dc6d165e132c60ea6a71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13b148c4ff9c57899d648086574fb0695d50788e752d1ef7e623c7f69f61a080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a3a71cc65744f75d48f26e1d18cd3b0d7db57629f5ee13356aa9f5736093a16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71e763492379244e6058402187ded245df79e653f191336d28590419f38ca149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7122209416d03f1a70790e454ade1c6614b411b7fc43508145e82fa75136a9a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d62417a717e4a1f6d105fe25899b1d2f2ee3d9fd7ed4e28f1fe5f80f674ee8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd54a74222e2c60bd19bcceb23c6d3ffb37a4537a015861f8ea8b80f0213b28`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf4a68109efb175561a61888a170ffcdb06cdb90be3b99542566dad7269faea2`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f8c8b4abc707c9f3ce27cb83da7403eef81d3af3ae04159ef1f9e3915cb5c38`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e9cc68555a042877f69bae3342278fe9d5667734a298e0a1f9dd5044ca0521c`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d1527359d04a492144c0911de4502a642c9227e9ab9e974d3c5abeb519341a0`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd3a8a43a8ebc81854c36ac546c36d052c9ce64cba6e3d33213985dd21f8f034`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79eeca090e6478940b69048b27cf1b37451ac16ce8e487483c41194b566f844c`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e81d7d3a7856c2d5512b7334491e84ad643c3c9f3a9ba1987d8406a2f2c23fe`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bf400b6e3fd72316d1b21ef4d2cdb03ef38938b585bad4b0ad5c82764ecc8a2`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d665a7eddff3ec3fd0764fec002b0d1565c8adefcb10988b2d5e5e68d5c6c644`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91550f5917218dabc80aef66db5c62296b9876dcbdcc1114c1c0f299dca0565a`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88aa6d10ed69c2d0958ac47acb9ff1005b1de9a07b9e1b52859a129ce34f75c1`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `efb4b34dfae73bd01e0c2c68bc35f7554ec6d0bb9d2ae52d53c3a338f32fdabc`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8d9d24138e3f6b484efbce2b77c54647eacb8bb143af412ec5ccac7082d6ea7`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d3018a1e12b3cd23a4f951ed9411fdbab38f96fcd291c34532efa4c57d3b167`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `061f8bef9f7074f9f81fbd6c1b9fce8dbf6fdc0cfe52bb3a11ab4f28ae3f1e6b`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8fcfd3b98283d5198fefe55e7fd58db6d54fff45bb4089170d3568fba2bac9ad`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92a7c24f7642f43e48e7e22c301ad3cbad2afde69ac48f3c6784ecb0b2d5aad4`.

The pinned wrapper selects the unbounded splitter with zero retained separator bytes. The Lean model proves equivalence to SplitN with limit -1 and proves that the outer result is nonnil. The comparison checks exact raw byte fragments and inner capacity, including the spare capacity of the raw suffix. Inner nilness and subsequent mutation through aliases are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/bytes/bytes.go#L374-L430)

The direct comparison on darwin/arm64 matched Go, Lean, and the fragment oracle on 1,150 boundaries and 60,000 samples with seeds 17, 2718, and 65537. It includes nil input, empty slices with spare capacity, and malformed UTF-8. Run `go run difftest/bytes/split/check.go` after building the registered executable.

The independent control passed seven fixtures. Capping every fragment at its length failed four. Normalizing malformed UTF-8 before splitting failed one. Run `go run coverage/packages/bytes/controls/Split/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
