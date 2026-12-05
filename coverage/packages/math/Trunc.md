# Independent review of `math.Trunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Trunc.lean) · [Comparison](../../../difftest/math/trunc/check.go)

Evidence SHA-256: `f0b2e0f6385fb0d88c911fd9a510bbb7b5eee8f16887a3e31a922d0994cbac12`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `68a7da4944f6be4483a2e8ef7184cb21d64e7fd8e0c636d9305dc28a4588fa4d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `107539727ae13bf3c832ee1c0b6d0bb4d120acb3f6fab108aedc13cad0098d5f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8fc299f5f5786dd50a9c5bfe7699213df6844ba5c248e49e05f00b5811aee7ee`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a2fde14e67c94126e914ad55e974bf6b20bf9567a6dbc242010977b98560584e`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `42f5f24e1b0fcf3d39f1ec67b3dbfdb67c9097888a6d84d92977ce0ab140242b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f34632a79cff04dcf1fceeae7e914043f8eb579c2327a6d4ceef1e2da6c9e5e3`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `439ce07ebacdadef5bc2560bef17a46d4c558fe3c23c02aec69e3220f4720466`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6cf12d22d1c811f5c4c807c87730c68832a95ca2e73162fbaf5ae869473164cb`.

I independently replayed 94 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The comparison also passed with compiler intrinsics disabled. The registered control passed. The reviewed source files match the integrated files. Previous digest `4daa723e8d0bf91868fb2eb68274fb4f3c7179045ac494b7bc85b68b683e9236`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b1c4d3164d2fdc2f881a7fa1c76bb502607bfba1a3a126ada3a2d1e8def1a9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e330990328f85cb8915d9c8a9f273ae2fb75288a8125e07d06193f2991d72c06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3d08d6934122a9eff6247d320b69542404f2e321c0a48f7d91168912074345`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6679ea2a94d1b2f4e37a8c5fd2dfa99c6cf87a377307d746813a63f3c991131d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3423969f7ee50db851da926de5c886bdb804e30cce1f716fa3937260c608890c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c90e74b05b8e025278a4fb91d416969e0a7254b242bbd531bf2bb16c5096b751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56b28b6d40c05d2aef1f827ad4402e0b00c7b099fb6ca139e847f1bb4a1a2acd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d91f33219b25d6d69fa4989d2bd12557fbe2e7f0a0188596b46e5cf56a063275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55e7003c5a234bf77471c7ab4463411788bdd86d03ed17488363c6831812b2f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d695a45c46fd15c833be299c5323f6e5bf1f619f2d80b9f26741e070e1e765c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `209cb14bab772910822a9812c8014c95d5d00e3b7f79f86529798288de53ec2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb7749b28ed52c65ddf5319abd270ee32539a8e5afb78e2f5e6b9c55b01776d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d91c25eaf6ba60b2383de794af0845fe02da7aad10cce0f21178a8a3cf2248d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a96671ada40e1d7a56008077a834f4c5c1e2753936c81bf0dfd3ebd10129eb21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bf7154ac2e3f19d8e7a4f2bba7edba52e4979ac8ac7f37b8d5e6c505c8b82b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86668b1c368265bdecbc1bbfa669504bf10f4e43d71000e0b2143df870923ed2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9b32fdcefeb8ee2ceff553a60585815e5284186186f4d560be885820feda979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc74e9392d8409392d7730e16c2611530a53a71389439198315e733a3ee339ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef83281743b0f5ba2ddb92e854b95648d59ab4641ee753973e69947a2acd0c35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9088bbd8de92c823963fb0dd6f8d6f9b9b96a6c55468dd58e5881b91dade24bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfd1cd52f6d1360f1edd7dd3267ee1af6818b423befa0f0d354d082140799832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad56ce3db1af065420ed20819b4d094098271624b7364583f7824b158bc86506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b1668cb250b844255ac2de65546001cbed94aded982ae6c7b5ae535bcb1d1a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `938f68099dcae401fcef999147e8c28b5016abe1a3fa825cff8562c64b03e9b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001431254a007c764e053720b7c01d6597c1ffda5867970b74929309f69deb78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c834ab0b5e6bbd95828fbb39cbaaecc051f2a7ca60f689ad1114fc56487f92f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d64b2ddc704d0c6c9a4be1a61c7c27ba844cc69509ab9f355295dec4221ee4f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e32ece499584e04e84f9e868eafa119f45db368cd184874d0adda520b94c9ec1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb8a950cf8e39593cab49c65646db82272c25d2e0d35d03e498f575929616e48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `614cb32c43f6616fc89dabf9f8d0e02742b5d20d05d1af647ab72562bc3778f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b22e22aa9ab82af1316257a6532527f2759e9705c553fb43153f8c4bdaea6293`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc99eb0e29b0940e5e022b5dcdfe35bd38387014392c56fc38a9dfe353fd0f1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `158777c6689a961c3b4a4819b2fb2afb3340223bc8d2bd7a24dd52635be7bf45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac122281de8c0ce12fe32a80e3c334163c548dd58e791b19b92a4536dfca0255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84c863ad97887e0875629a885fb9d90fe362d697d288640f4ecb119167d3a8dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cb4bbcc195ad64c522576969a89e979c613bb7503dd7c218b92a26755253462`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `263afd4b55c6c8ba35a72c57bb7cc4514bf2a42340a3288e7926f62dee572bfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47761d44b9241b8db5a3bbe3151335b22f048f7893527cb63ec9d54a5f1bd7d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4897631db7afd24b430a633ae7ed989faec7b1c959982feed15aea0693cda13e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea435b255f1bc85a6d8e36c21bef0e3df8c1e4531b16db789fbe2d1fa1796406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91cb6489e7c0724fa02dd5ad2edef42b9bb82a789ddbec2654c3b8e26832c9a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1716b5869a4c1f10d0c5d9c27af4a6219e89a759b8888fe4185334bfa2a9906e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `517f35c8875220bc1cee05991ccab53d8d6726d513fa75a6cff391bd27e36b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063abea2775c747249580b45cb3b1bfbe302f752ba42f5b5b583686e3d4ecbeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474d89e17fa66f7c7eb894b15a0feee9e33fa405d77076c97af82c79efd98840`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f49342d8412a3d6b913b4605b6ec11d0c0671825af1ac8fc626e9f6a420f11e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be9dbdab0965eaec72ab6239bd88cce541cd623c961e6008dc12e8acae6f5b73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `157b28d09f774ccfe46b4827940e9f6cd73be786f86b4d367e74ec97eb6ebe12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db79636e293127726e1259ba739b2a126a6efc3fbd80d3daafb4b4db6416343`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d14cd662a287fa7202d90e1007e9bfbde58b848ab4c5c801f1f79a52bedb04ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ee25314f8e7ce601ac46e454505463e3c0822d832c2938160ded2cfa933e79d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d936dc6e4d074e06e7e8ed8eab48234256292185060612a83b46bf67ac802d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3524a30afc0272e353540009cc461737f95b401ee12c0367eea1e343058cc917`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d87894e3035650e227beca6ead454557fdc0ceb434e4ab23a5bf4230b55c6373`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f449b7722ce08a3096c01f0ff847c227dcc045ccf45c0867b63ac68dfa341ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c5646be1b5a5bace6f8450a355b7ffc3210210dc8a1b21a94d439a0faf0dee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffe605810b3018b2a5029c95dd05b23bed187fb22f1ba897f03e6056d27fbb46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95024129b5db39090def84fa8b87fbbe6a9f45605b5cc8b86f07ca0b5dd653f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644305c1cf102f5168bba3b442e8bb8124c2c6d23ab1c53f1ef0467600fcc10c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6af153f738073286ef9e8f3bba6d00cb1e79e7d4ef046bc2af5308107539e524`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dc32d5db74ef2bca3b2dae7a5b322c2b9178decfa77840353a0152dcab67816`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c07e7a3eabe7b286088bb53502a8ac2ac69d1bbd859170a8e83c3290e4bc7d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bde19a1b459a40478ae0fc3a6e209d4e48a7f1e579a39114338f0215e74d4198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c47229496a3684af92ecd8c834a18e3579f7dee7f07238275c9ca92183b8dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c06711f61864e115de5ca34ce760ac4d7fe8dd3cf2370d1ac3f3d0ec276cc06b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba59aa604159b74e55d54a4a4e7ae83459d75a9ac448333bd3a404f83de8e99b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5c24f48d60b14621009b0fd66bbf67c2a310ba24139c5efe2fac1d6fbf30626`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53d89d58044e8f43d3d35f76c0a743e05adfef8604c6931bca1c3d31fbe06579`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4dec1a2f0edfa90915b9735e385d1cc30f5244dac2b689ece5874817cf4f6bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bc20bb70a8045a55878ff1802e2c08e2fa4c1a607839c8d1e4b9ee46b993bab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5c9e015ad5f04e12c24515abc5730358412120648aa3588ea875313210f6e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45db6b5284bf80756b96d8e06b4a565795284efc5e744d445b7d544de44e397f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24370c7147f958e19949763447496e0d4a3d9a097cac0323998bb229758cf2eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `198f89547da7c6862a21b764eaa516d47c8926dbd913fa04a1abc00ae63084b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d229115d766baf3f8733e78ad36e2f672c6b9f4eb0c8d3f7411441aec4be312`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4bc905fb71f60714ed18d3365ca651f70ba047f252194da6ea34de77f81e6d19`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea2ede4e79683605ba0ef9ab20b93a54eec48d1dd6bb24c6a20f54a403dd63ac`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8065b4330e7bbded4a30328ab4818fef3223da19e14901d21f8289e792f656cc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e9327c09ed351ac130193f9d846f37cca84750c7281cf9ed5f9e574ea2d6b26`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eda58b86a9c6c0b9fc6b93903ad408c3084c412bd0dfdca103fbf5171c151e20`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b4f1da34208505a03a5316562abaa5ae00086b1caf4c9741b217dcb290ecab6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1304553ef8dc1f5354b0a920807c779946d57a89b2e1e988ac3c877f5e7e7bd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9e223d889de4531555a624d909bfea5df313400a5eba287a89590259c1c89c2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6f0db458afc9f139c07163c8bb1b9989d3ba4869c8bca50221dbe972e81554d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5a860120557fbc9e5e68da51e82d5063ed1b6d7cec9025d4812f8b209be16e6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68dd58e0666b79c67f66fd80edaf188d29a072e4fdd52cef053a738cee7356a9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c8353e1d634d0bd24a51bd66bb435c537df0484f1e36650e01b0efe4cf3e788`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76cf50ff248defdb97126de7202bc8e3640b2860f35a7e225559a14b60a61947`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61ee7fc83609a4bc435daf98bb0ffc146cfe2947512a03db4d942a6a7f0f95b5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0926a85abf0f124322ec2832b161065685c0fd96e4933b424cabf893846938ba`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4232ea62e48fbba1526d8f8b42d93198b7e182fc900711feeac68a26bb9daf8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9877c9dbfb80505154a8b751ce7424fb76a6091bb37ec71516955e2b265a3d7d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32d84264f8a6fe31827f8464f529698030a8541c0689a9c204a94acaf4727042`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff1b9fd72cadc63af0327c192f9716a5a8775fb0c582df15374a35929c0de403`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e7d48ef866e858ce2e35fe525aa7cbd3fb72d57cf71dc0fd9615b9686f0ffa9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `667783926ba9b05bd31e07932ff83490994ee826685f244da5b444d29f26522c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `691102efb6d1f8484047a4a0f12f5e2a8cee2ff034628feda65f406a057188dd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f537ca25e7988a35a969c1bfdd1695d6b19e9070168a468168371df4426cf114`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26060a37a84fd11b49b41f3c6b9648b315eea87824629a24ac3668c79836a26b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41d1601aa147a79b7ac165416b2835ae2b77f16541634e207e229f7f6e178022`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `143cce43ff5f93b261f3944129eac88bb075ce7056fddff5905ea778be7f9c0b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2422af68194d03a71776a5922db0fdd0dec77bbe7957b48a05801acdea78744a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ff49c8ce2548682ca0941bd6422e42e208b800fe4340a3749917f75d9b66c09`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3f5283063304bf224142138de90c139e91b76105dfd0f1265f3cad348f24352`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a72a9683b5810c233c73b9f5994b628803d3be1e336b604e9b5e1e81931277be`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6219ba66a42c27f06bbb8d18d867df596e8a7ca19835871b4db08f4d42fad2d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `752ea8cb1a21edf99cac9fb1d19a65c4401f7aedde8fc896f2a4a63c887964c4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c8048695e822902f248718c3e1a750b19de43c3642ee062d1da7fea8c781a73`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5da44137df5d4ff3134962d7c4f1be1b7facf20ea0d10e28e17d2b1f5b844989`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6e8ad4ada810eb263c3daf63f2f0b341e8c5e90c5495e0c1cdefe6beb77b1c8e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a581aec16a1ac63932bb986c6c00051deddce752ccaddc0e8750442d8892d4c6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `243659bb43b0c2951f5b6650200b14c5f236c0a9228d17fca2e15f8d9a8347c4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a9164c530ed05f1556312e08709792a73d2cd3a0496897c6e99f9eb7c63223de`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4c2e17475f3ef70d4fd60368dd1f412271f896d22053bd45fd42ce4d00748825`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `430836b160081a6761021dbebf965d105b3565b2ae40d4a29a3d41c9c1024d91`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f590dcc72602f618849289df2948d6c65b77eb83fb65cfcb0431d4e26612b83c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6c8ffe37f2545780304f6838c46ffcae31a5fd8ca07f72c10e63c5391600dc00`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `968ef916f54c1208ad7d95f7e338014aa7f0834250e94266548b978355700bf0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a622b47aa70d3d868d5b499a62c316494455d3a7ae9271ef9b7540fd1a0acfe0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4c624cfed0f91134cbeddfa9f026ff1d9746861b47a5216ff07fc4be895ced2f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `51983901b541e8d2ff9221cc9172a1f1e15b33ddce47f28ae5e6ba8efe41ecac`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `887cbdf363af4d95e767d4c53da3c8d9da178022fc0fcfac5770aa25bf59eb65`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `253d69faedfe64fe6d47e2ae83098a86e41c998bf4ed94a40bf8315503601043`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0d4f446fac5cfe079565f0a813427840e2fb2c74a35d213e22b486670b519c1e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3d6875dfc2bcb7c89bd6022679ca6d7f2e2499c53fe224be8bc55e3fd8d4ec8b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5624eb7c1b23b90299814fc66621ba0e6fc0b58d5ae1957de6a04819d865da33`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `918bce5c2fbc1f65c7ef51d4fe6dfdb44f638a2c31bf87258fe076de7fbed885`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10487c0c56db55626ba69840edb45bf3f3207ba8711e7093c86f463aeab1c608`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba8d67d13df54d9ce8e9c30656de7f9bc155a8b276f095d07a90222c24266c30`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `9a01f8c509ab7ff6508974ef2b78d72439b8bbc56346ff301c3f47dafa900961`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `da81d5f09698727be9b5e6a04d661d7297537cff832804c4c32ef1cb53cfc222`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `b3e58079a60efcc364fd1383039292b2670fca53ce16f655a05857d997054822`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `995812085f0d34f0ed8d320977b11dfcd3710778817bf53d2462310b2ef4588d`.

On 2026-11-26, a separate Codex reviewer checked the pinned generic implementation against the Lean sign branch, biased exponent extraction and fraction mask. The theorem proves the exact quotient-based word formula. Public Go comparisons cover exact result words for non-NaNs and classifications for NaNs on the native implementation, with architecture code possibly selected even when intrinsics are disabled. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/floor.go#L55-L80)

The differential passed 60,094 words each with normal and intrinsics-disabled compilation on Go 1.27.0, darwin/arm64. It used 94 boundaries and seeds 17, 2718 and 65537. The independent control passed all eight Go cases. Replacing truncation with floor failed twice, including on -1.75. Clearing the result sign when it was zero also failed twice, including on -0.75. [Reviewer program](controls/Trunc/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Trunc/main.go
```
