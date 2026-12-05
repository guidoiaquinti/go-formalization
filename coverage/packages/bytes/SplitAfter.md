# Independent review of `bytes.SplitAfter`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/SplitAfter.lean) · [Comparison](../../../difftest/bytes/split-after/check.go)

Evidence SHA-256: `9e6b4c3fd86b06f86f93263f957af55f6da6e8d6e4ade6bc4f85b5b0fcbf89f9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d4b3695481ba7182b10b63ce215bf675da0e00508e662eb7847e6e79ec527d20`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3441e45207299b9e61ae288da2a302f36095372f1d84d0b8fa3d08ba0c24842c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6bcf20f0b10246bac481b4d91b357a7287d1d89516512f667a01a901f538c04e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `70e1da06e036c9077ffeb9b38d2219f3c4f7dec3f48668d114bbcd8fdea00e8d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6344196ca5c3e542bb4cc1eb8eb62e9fa6b0da26b82683994a0bb77d24148f6a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a9f49a3e2dba2e35fbeafdec933c78bc97cac6b4efbd5933a96efc7851a7fa09`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b708bc8f491142913c4a75a3c04ea104b8a4d5a1062b894ea2f952e86c1cffdb`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cfbe033696e8dc83470beca4eaa0121dcb19bf9ac4ee6fefb8703de707edcda1`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `b56b7ab1cafc026f3aeb191f74874f13ae44aa338946d8280e035641e25ad1ef`.

I compared the scoped model and theorem with the pinned Go implementation and independently replayed 1,150 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 in the isolated worktree with Go 1.27.0 darwin/arm64. The registered control passed. The recorded scope and mutation observations still apply. Previous digest `d95f17c099ec3ae3c5f8794b12d45efba969d77193056d48fa718339a4a6ac66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c22baa2dd03b1e24a5cd86327ff98285ea4989a220f3e14897bce99baf181a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37a8c557370c13890136f6308561544bb7937149ae2c70883eba9669aed9efe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `208ebd4c7be126abd2fd4238ac171e7d4bfac06f7a48a510c495f1ea82a6be82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1989c993750abef7fb1465da0160fd63fc06a323916bbe352a6410ff4c7c1838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec75f84425dbdbcbe1eb6005071c7c9913ff4fb960f6525d64a731ba5a1922a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c2297440623dcc5834cb83e402d2b8fb20f6378c663fddd06805df554a1ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aeef98dc713e7a0ebfb550aba53e56694629415720f33707e7701ed4bbda8cc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d47a2550af2781d4cbab92f142f01257e0466002b6ef4c13ff09b16878153a7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d79a652f69dd1e54134eecca17d4cb197a00736fade92917699f4b294a736b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29574ea130e48f94525a771734b42e6b659081e78059cc2f4febf37e76bd2c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad2b404f98da4275d547b90f6eda699865b881b8b2f7352152984946148b2c4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `183eea5db8f07fd1a6b5196489c976e625a6c97f9aa7e87d39f3c6c94370b62d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a189206e1a4761ab9f1f5017d01ea33f53fb56029a4fd85943827b258e5f10dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a67f57e4fae8b03dc40c704f1dd2e19a5d037be394f93535cffc17fa6dd2067`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `435fb1c1af673530bb085c04b81d191539d527bedb8cfd4da994b50b0f0243f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a09ada968c1eb775e4a0ea0688b5a44648d8795b3d0f59162deeb1c596ee61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09cd074955c2ebb4b459be993b7bf252ce8e86bb9408f2546e2d57ac36e585e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `335e6d303a20a198d87195302e07361061abfce6bc1b67be1904e7be32cfd82a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78414e48c7c0fbb88f8ba794895e3067a7db1a36c9b761e7faa5e511490a162c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `399b8d80af0c12819046ff56a5a1747e85b276e6d878973edc9e9575270abcfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1fa740b6f1bdc9c1768309b92bc731b5c264e57e134925891b2048057c864d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f70e2b8d2dd008657aa1356e65418232c07a0a109c3bdc74a97aace321e345f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fececda282e28be5b25db33381a256680e04f0f7eaca506610cb022f98dc95a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `062b50d1f8fb394db0a6978d08302b4cd212fb3e588231699325126147f5680a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ea09466422aed7667c194199575028133676d99bdc9db34d5da8cbd188ad91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `016fa3a43eaf278b07f654861e636efa4227433b904b365a29202ea7a0e073af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b747c34d3335384c321ca643116c1c6afa76e9e997fdee07310431b67efb4837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d79bcf312ec3862a198ec3e0ea84e1f85575ff4e21bfae585d6ea1efbbc52cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d75fc7fa4c756c44c78eceefe0ccd7ea1595852d6e449bc3275b477d42afd455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `345624c17d2ea89d8c71bccb6f28f306f7a125e4f9a2978c5a76af778c3cc50e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c8243b4293c56b9acbf9937a8b5a71328a22853ff21184311b960943fdd59a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52e7b2558d919995b20116c9c3a2311ee49913d0987a96981cac4f91ea704b7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5af6dd76c21069e898e353a1dd2470e0585e15992723c192ff27e601b068012a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6239122ce0c1c8b68552872f5e98f1991d1ba7f37762fcfe6af8f5ded3a28c39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e9491b36f1f26a33202d74feece71be055627dc14e3c8a9bb52de7ff6faccb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c7ae24e3333d85f9b990c491b6c5c180863e40101177d6c98c9e401ee8940c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `965faa04606d6b8f018f8794fcf29af8681e70674b6f25fbccd6396e4172b943`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d09400ccede32aed6817d211a229c35e9f99a6422622ab51857b32af9da068c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b25c9e91310b8b085a3502e01d67eff077212b8f80e26676a1e4bc79803fd91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07597b8557f8a172905e1ea05236a55014441285070208a1c922870491fc437e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64bfb1d4564356a2f7c0cab5a01eaf5fdd756ed123f9382794ddfbb2736e3ed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f23c5184031b8d9944898b0afdbfc6874ee80d49273cbd19d8c7efd2f4564c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6039fc63bcf086d457e841aaffd36ec5cceb9b01ac76d279173f4f22b06e53b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dda4cd171aca78afc743d1359a6a2bbf3e4ee8b0067fb534fdfb3e4f2ecd2678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f22780e6dfad0ad226f9a03564dd6a678260960b2e1d0e75c83be9562bc90480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c284ce62a4675dfe7be00577e0ff3d646132f5600905bf548341d6cf6da75c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3da4ea53eb33fc18d154dd88b22bfee01b980f40d4ce9fa195e9395801f0e3be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb1bd9c4dbd53bf75d39d871d487bc3edf387807619bfc4048c9c8fe2fe6fd13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e52317d5fae816008c8dacd58aca3080fe65843b5eee2eef6665e676f235d60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c2d1469a6bbbf275ce5a6de89bf1682b388cf69bf2cf069b00adb941414e584`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b061891c49f10a404ab99f9b28879d4eba97ab8c85c36267a076025e68079f1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed33b19846af6a297cabce3963bf990692673dd353270a297c97a6dc2ac915d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8028e9e9f4db74f3f10b13ad1b257dfd95b6f7375639e7f0128e9ea997452ed9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24c81a41607bc8322bbe9270f523b75792986f725f389abb15ccc0f71fbf7678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `708b08e954142ae3a2d8aa78883473bdf289e01c9a30ec199ce5de2ebc94cfd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c71b1a30f66431a155002aa17878e570cefe76793d7d4147bd440c8b0f0cc448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `121ff9ac33db05f4674430bf0fbf6fad668ac18c4e223d7e87ccd3891874bea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afd6ee5c479c5e8fbe6836be7122e24ce3a673b752e99f866c6fc04c4457beb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a21c11205b68769dcedfdfa8b28429cada8b32ce3c77a0baeb05a75694ac258f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `358500a2f15616973066e85dc197aeacd144f11668cce8d0a3fc1cb0cca15507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da5a5e9c809d1746795e7c9d6de7e1f9f4a64b199a57dec06c0693b6e776500b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46514296ccc2ef3f8d43d419054afe0de9edbb46b840af8c68677f24e310610d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77196b7323f527e3c7d0edf789dbb9743bf0a474c711c9ca79db8c3fbcb76db4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d81063cc2ed4c9731e4f6a2a420d1e2b591ffb23817564df3b963136a7f7926a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af4601e24259065b157e2217025f14f81ecb23df7f14e1c6e4507eff0711481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a8ee3845887b6f6781dfdb2a5d0adb9ada2d406a15d13e951c77c16a6530632`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e9b4f056cd3460c473135201eaedb04f29b9bd36887db5782fd9d81c70c5c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51e4876f6d15207d1d72d341471fe22181d02421e6a0d995aea2ffdcde43de4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21d2e0e02528911160a34a28ede0b66fb7971180097a5c36ba6aa22f95f265d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b33351b88a731eed60820c4699a75fefe7ff85a2d1afc8efe986684b143f7bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a6602adf7335d52959a427d1b1640867f4e4aff54edbe234fe5f15faf101e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0e985a8f357cc725d3b9c8b7d5394fbf9a4fd5fb6f5f1d18f1c4cf8bcec0982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba9293e5ba4734e32b776c88a17ad740833f22a5933cb3670dea72ad2ae9e76a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0297cf727f702af4d963263128c5434e3cbe8bcf3253283dffd24c088416c39c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0c56e8fed1722351917beff9079b4acf6ad0a53cdedb62d75eb6cf9b34a7f7e`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e41e4560b34a72375d1ea6e2ce59942720b0a41973029500b610666ca3da8e96`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c136674a887a197bd257841eb9bab31929a812da733857f8d9b945e90406ab8e`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `701b2c258b0134c7410f5104b40d07648927d37ced608638112d76b932dde9ef`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3fcbe568ea9c7f634b883f2269fdb9399d7dfdaefd17c02563cc517f491a2977`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90afa991102f8739a1c16fa09bb9e19050fe0dae5fa808f6bd2175265b475cc7`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62f2258d2f31a7f24f08639b61f82905d0bd3c5e8d9e7896ecc0de8338ea028f`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `add1142346b4c1bceb0445d329c28bfa331a8e83b53f03a3221c2efe3ddd3166`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18ef918c36031b1b5b5b4f601f12ccf26e07c82cd33ed982320be94396a90aa3`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b69600830881894608b93bda77726f6175ec74660f1206ac7d8215a0446433a8`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c41a8fe120684de99bdb034f1e813edd6b2c86e037f5179a4ecdbd4c821d7c6`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d4f75c73fcf21940c7215ba552cfd3187330866de452001a13cf7bf9f9f36df`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `790798e218e27513581441ceb2afe0fee3b676684d64f6c93f65feb3e20b31b4`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97936d8e9de2235bd04ac4dcfd84a348998281752995330754c536285c9efa72`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e646b471f387fc743bfdc664a3cb8b87f673eb5d9b6b7dcce022785980caa7ad`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e5f5e49d8073619cc2f60a73af78c45cf7699e6c07a38a5e90259ffed4e44cc`.

The pinned wrapper uses an unbounded split and retains each matched separator. The Lean model proves equivalence with SplitAfterN at limit -1 and that the outer result is nonnil. The comparison checks raw bytes and fragment capacities, including spare capacity in the final raw suffix. Later alias mutation is outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/bytes/bytes.go#L374-L442)

The direct darwin/arm64 comparison passed 1,150 boundaries and 60,000 samples with seeds 17, 2718, and 65537. It includes nil input, empty separators, and malformed UTF-8. Run `go run difftest/bytes/split-after/check.go` after building the registered executable.

The independent control passed seven fixtures. Capping all fragments failed four and normalizing malformed UTF-8 failed one. Run `go run coverage/packages/bytes/controls/SplitAfter/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
