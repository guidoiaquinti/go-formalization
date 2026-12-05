# Independent review of `unicode/utf16.DecodeRune`

**Verdict: FAITHFUL**

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 121 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. The registered independent control passed and rejected the altered outcome described below. Checked the pinned branch behavior against the registered Lean theorem.

[Model](../../../../lean/GoLean/Unicode/Utf16/DecodeRune.lean) · [Comparison](../../../../difftest/unicode/utf16/decoderune/check.go)

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `8eb43463444bc5e04378cfbd3bfada45cecebec5c4812df4abb9133cfd0203a6`

## Current revalidation

The ordered high-low range guard and bounded payload arithmetic establish supplementary decoding and replacement behavior. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 121 boundary cases and 60,000 scenarios using seeds 17, 2718, and 65537. The reviewer control passed.

Previous fingerprint `391c154593bc7fe085bcb377bdf7da62d9f6ceea501f0e4d82806005fa04d730`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaf6ac2e5e71c1e736bc3d32d79cf9ed06c4f5f6835a5045fd993acddefff30a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1534b3635e3febcdbdc8661ec8cd8a1e6beeb3758c6352537203df87e792060b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `862a09556981bc19ba22dc2050c7c0c60650884ee7ec9c6cb69eafb20750b7a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fd87819d279eb91982f5452186727fea950d43a78043b6427d03e603087e296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bb22f9de878713be6c6279a579c2faefde7e881e12693dc1e0a7aa9bb67870a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `740a530b550e84ad99ff9b9cf845b16d8aed115f0aadf5ddbd07c06772928e6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fdb349409d046fddf68064052b5c281eac34b7dd2faea1ebfca752cb3036cf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17eacfb2a11f5092cd28f8671d9fa26916d4f54772b8e189038e74957949b9a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `822fe1de986d450a1ab5ba88fbe8e78d7b15b1f5aa13e80f7215a6308a83a103`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49f52f0e9133fa338918bea4a420163fe7bef18447441d5711b97a1b05e0fc9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab8905d4495776cf3297f050e401cc7dd64e811c40cf579a77ca3ad63802e4b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40aba8d20cdc098958cfb26c5c4386bcf2bc3881722f8aba26c1c1a928ff3278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a12b9582b01cf02f5a5a7f97870c86f32698a5111d3eb734b7498f1dc7132f29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec2b8950bcba22989475f324e32a6567b73de09245020fa844da4d12c77dab98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `414f3071be252fe0b36f0489e83f52ebe18e74eeb4485268108d6b46faa1e03c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5189d9032f46cda185264b19c8f048f0dc8eaa46d5bc8e3fd11d316cc03ca47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d52eeb5b055a39f8120b8d4a97af5097b51c9c9da6c1f7ec822864a92f7271e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75cb269d2d90be54fa06babfa4c23309c2916ecf4b58d6650fe51e6f8bb738ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f00b2c25424ea95b96087e1cca83e5d5e06eff5c581863efeecf91c0e00d4af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52862d357c3a529577d7e8629faeef8a0b667d45bd51ce165cbcfb054e7f0b6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26245e825fff3215d719b80da123ef91e46451aa4783707a1efeb9840ce567b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c22e2a13c1ef39f01ad50878cf50ef1303224f9c21ceaa0a113b71bac1b4fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `374d1f038d6758de338f91c0aedbf9ee78c0faff3ac22d824fd8de2022f5c558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e894b73c310d84453c2e0daa329db1f07798e24b5cf73f4d226a555278d9415`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60050ca43df565b2a6f4a88bd7e3496729d4f82ee507f71cd1cc92e8422ad3f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09fe3212bd94296435e75f96b48eaf8553f9a10d09e627bad23d352d06eedc17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cab4018d6965b4b03d89fac4663726eb7ff1cba1edb8de01f9dd1304ddd3e689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed22378bdef9b3f2b9389074ab1cf3b2ed1f9bff55dbe7338bf8a54747001f38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c77242cef3d0b79201ebf9d68ab89b7fc0de793c15c447bc67e646783b0babe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7570f2c8949eb84c553a7791bbbb7120655118283539cbc564c4990fe8f3e002`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `638175f500bea2474bbd9573014876dd2459c5e55a9ff16c387aa2b0b7262888`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `633bacd8a66a1e8dc4c1d5c22474d904d5a44023e6d8486668c76038f76e7948`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8015adf67d9fa59270d65a379355c097deb67f9094a7be63a452ebfcc48c39b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be1996b31ebf6d25dd3c6dcb3c283570ef0daad4721815ec69fdd7fa531118c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a9c4037c7d76176b3c5e55b2cfee5703e211e83a1178f6aaa5749685a291407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79fe60e35d7f19bef54902cc5d26a58b726c178544fcba65a6cc3632e1a51a42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `237961ab85660431688489715503768e4239306342cfe9456be78e6aac6dbfc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6db8edf71e91be7c33d062cea48a5cfb16be6100466dadff3376d9f25c6e1519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dd2bee2b01dac28543b7899dd4c0f63442be45fe763033f549d0ad1e253d82c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8844ecbb2b9dd8a49ba7b30e2b968052da87521a9d78435ccb311e749c324dad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba562904757a726873570a27c5c04f1a988b392cdaece3f7a9d7ce46072d4f90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `504c92bc894286a987f97bf96ff18886edf65013c384aa262462d8eaa819f6a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5763d9cbb167509ab580890dd317a7b1a54804b20240a3f1e71025c59f9118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdc02f20d99be1c0e2e7fc4eab0b910d58c35260dd412f7108645d3fe523b694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37f4211bc60695e6cb056e4662b3c3eefe5de9af402012551d3030347dce6203`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb754d2d5dc58c6eeae48523ab5b68d741ff55fd0e2e7dd507d93f7fbd4b73b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb5b7115a72506b8593245a0b6bbfd736659daa9bf7ff09a4ce7443a03658033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a1dd753f107294c8a87f2ee42ef414fe70429492a303cbcf215e6deccf8fe3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3efe5b16bbdf20d5106e8690a8d2ed8e501c1da784827e597200400c480d5dc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a3bfe6eb9ea3f67d83d9ef3f86de3490a0c36461250cb02618bc7a141c3e772`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcb3b540fa33bc4d2330a44ea2cc1fc92ae35d8e1dc28d566a5f3d1be50b306a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27ce60c4130e0c3cab414b57376b15e1610b56e0bc153d744d5ab83bd5ec3d23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f957006d9166ba94eee568e599e3eaead42c5ab5538ebcf7b004b119c026da1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d961c23ef9a54799468bdbc1c7d5831dac210040cbd86dfb4f516fcc1e905863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9149ee74a9af5e548525473e59f6891cb55473286f48108d4981c5f87b3f173f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02e2fa4cd1ebe2d823793a49efc8c83ea5b5105ed019bf9563a0181320c4a4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f811f331178e1cb78cf8a3e3eec83213b0024aaebee12a3f9a39c750e4503cbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35714a12c66893c527780d435ad99d64450e0b54a09ad9df2586eabb4c1befcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `976c660deefe924538a9ab871039196094fe1f77371161179ea009fd1b963e2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30fc47718506615e65d4fd23198f6458a80177b500c9680fdedef3e35eb0ff68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `996a9c476b3ff0171b6cd9819d734e51c7c6d36f3e9b1c6ed830a7880173e6cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `426667ab08e759dc347387ee150e956340d428a9dfa2af61661927da7f239d06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d7fbd8f36c4c1ba0b9beca0e2074de4311c20ba9714528d2f275f3d73a0179c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83341d2c937fe201cc6bc9caeffc4dec025d31052c306fffc065b166c802dcd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35e6225cd0dcb7dbbd3c2fa8c1f6b03db3b5302f9c02cf46d262b44471dd04cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19be149985a7d71009f1c3a94843383b940142c26b02d4eeea04a5a424d88f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da18a77fdc4e7e98383cdddb6f59e30b434a291a3c65c19b029de8d96a3761f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1919ad392c6a1cfe0ae67f32969895e975bc3fe284affda584acb048c47ac4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1af029c340a69c545a7e278e181e1629c05986943f1a7cc10875496396498896`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7c75a134e333fc4351ffd6abccdea99da2a9ec72712a86647f4b592ba229e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72f70b0be3b8a8e8decd557e2cb1a0478299773b905caf86b543e06c2e777528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9ee9319d2da8f770f17457fdb25a85fc6294c8b5c846c4fd9135a20a18e1a12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c424a75d913550c01883a7ca08729a06d77c8575a0cea4841bcb5505e93e2f07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b2f550ad48218ec74a12fa6c0ffa7f175396fae0f0621cb43ad6ae52e535cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c05983967f0905c02cb52d588514e127256267fbf0958e6b95bc58e9ad3188d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58e2b04e9f96a7fd6bc444a0f4330b36aec5fa801720574741d65698a9b5b2c8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cf66a1f0dc1c4ccbd358b34de42c120f54bc3252771c5b58d737d657c446e51`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4fee514cfc0ec95115d7971f5353e02fd7b7cbad9ec64f4d7934d74efc3cead`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27ae5e893c187e8b097783260055a1c4dd311e3390e31e9d0e59ade202ec98fe`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59d9c9ff1b33a662baee48de1a11701abea934623399659671733e3185e3535f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `509a221280aa34e44b18a0a5ac26871af1e738f294e91d12f7e6acda0e27cb1c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f5f2b4fabca9ccfb7fb0e04532161bcd309ad6154762659b938546b8290edc92`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af5d2f7e3f9c365c6492a922a97e04c6f26780e6a5c8de061ec9a16e005d77fb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e7341b0800af3f3cdc9f7ecdc7b62633d1a5f048bc1cc46fddb763126683b9a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2295364ccee1bce8b974d5079c618e316ba5df0c16e61955e0d8b46089adcb87`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f100be4db00185ffd1a8d1b6192627762b2c5d02e5669b93a8feddc22280767`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2a6d7b8bd6e2c3d047df707a482e1ff34737589c63487686daf10a4796c60e1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d0448789f35421d3d83373ee7820f977d694283ae4ce81c42bd69723af45e0a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eac9c398c6aff223b1589cb533f0cee2b4a43aa7e353a79d040fd3a6c49f2186`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79b9676158952541d79c42e95d0e06bb5af3b8b8cf68999127d9ef6a4469cb72`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8715ef5fa6664b45a7d4b584db85573707c943cdef342263e6f8df562ae2a539`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db90bd833cb246c0b28bd8c5c1f7c52edf9438ff48411d1d64d716453fb56010`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `363bd3702708bf7bde7ab397f43e574658c70ca80769ccd628bc37b80ce0658c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f40a0d39950e72a8dfeae6345ba661a1b05656ef02a7d45e173fede961439d75`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3dfe6de29530ba7b7c36938abe07f95fdadddb45da31adb5370c19e161b1a873`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09c41a232415cd8d6dd94c04c345b58ee0eaf1cd19f63d241bad510e165aba30`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d0696a60c10175d169c483aa54c054c8ce6fe5d7bff5d004746142fa132ebeb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `087169da70288dc25a2f99bc2555514531ef5acf48ab79d19472bbb46d2d2af5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e8f1e1f25505516b775c9aca2c3641521420e9c4226c05dfc01ba09ae8c01c7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1da9c45efe45feeb1292178585bee096129bae3b592233dbe5258a4e5c022c4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `edcefe2962cd91029fe841a5bd4566b0e9c69d2d5f457a3c684f8ee88bf78567`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c8cc9b954db36c5a9167eae95cb7849b2d6915f8d17e463da9cfcebe660f07f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d6a5b75af65774d0457cc2391fa2cd6211e6128a2f66ccb367cf7c5d53ba8fd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aadeb98a8be90badae4e2e39a5c7b569742b5cf04e9d76948b3e19bf62473bd8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `903286d4849341cab426967c28a229ef07e0ba7f64d80965280821535ebd59a5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7aa71129c0cce4d4af678ceff7ba1657da17e21bc9b17c297ce37f1f36686a0d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11e0cf4f7f8847d256819eca87b2de0416437d740f5b3e42e178509fdc796f3c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb7347273f57545d8f4d76c6b026b2a7bae4a29a19ef3677632c269b7ad9d5b6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff59f65d673eaa1417a1b7998037c9556030b433532e212b900532f390c785c1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `121abc8c7bb1cbed3f6366c0af58c1d0e20329294817c748faa0a6764ec71c48`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cb68c19ba8895abf1c617c89697b903977ca6bb1fe485f78416bfa10970ca5cd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `da596f237b2287fe6cc382d3c3b77949f85c96d9c8bf764247747770bff0f611`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `444bc0a58d89610043e547e993f2cb8b7dead670012bb73002a29385093770a9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d20dae4c7e63f537dd440ed46c40454fd32e24dd98d0b1eac3763c942f601440`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3801debe1c27d0173d467adccb25c9caffc5349cd23b8fb489b7b4b2c26b2094`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bbb59b1c2ce49d8909831a3243dcbe98a11a0e0919ce4fd990af3879777eb046`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `712a7337243c16b2660a665621cdcf0869edf5e80322b30f1f1f1189cea61cd2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5b04064f42cb0a04db4b17b28e72fbea5da78a558d86bbe5ea88aa466a390853`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `285185222ee81d555ec5f2c94896204066481f6d5fee7fd9b68e76a238bdc591`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b87081ae03f3e24a14db81c4292ceab5aad07158f2d0e0dd344b17ef9fe877bc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `19bdb59aed55dad53064b9797d5627b497eb0146948c196094cf31662f8e2f3f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `550f90af521a26c0f0b3cca475f439b39f2460d38fc961e8e63e3b973282ff8e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b98d2a041f72a7186564749e9a833d7f99d5bdc932b0e935f3a787645ecebd25`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `672d1a54258a912bbdcc23745edd3b003f9441f848e1aa6cdbf0076340f1646e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `569e044553b1b8db10e2715d974c9d02bf35d191773026edb965792803eb41f9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d7d14a56eb9f94ec6cbddd9daf70431a9aa24aeffc68a258ad8bb137a9101762`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `07c17b8845348670d67baecb8a70bf2204f44219211807d1909910d5df848171`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b704798a85487197704a537959af5bfe87592c3f7506d8d5d3a936e606fec02a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b410d80b0a7c1d4e3b9d0acffb988d21b125f784020aa9e9b41b8eab01caaadc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `64529311262c88fe7fb0bde7fe016ce417eea187081749d09d9d72ce74e519ad`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `fa612ab670213df1280cdb28f9d7d5f0a9d0231b88962af031f589e9ec5242f9`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `e2b28639a32c4f811c53409ed0506da38cfa334bf4dc2e439454f85949de1d82`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `50ebb0b59833a9bce580b22169b945563c28f5c394e93a9cd8a63a6c0e7c3659`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `53bbcd2a16a65bea9055ba04a2dac315d82dfe7fd7bdfa3f4c00e97eb4bc1059`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `a51801752edfb6d980459a57f37be5c9fd956afed4319a787470d8af7f1365ac`.

The original reviewer confirmed identical evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `8be3c107c96854cbdb15f8c7a7bfc8f92f70c7c5cdcaf4be5fd23e96520f1385`.

The original reviewer confirmed identical evidence and the integrated replay of all eight comparisons and both controls, then computed the current fingerprint. The preceding digest was `1aea43fd5c0e21197c551289c7f4ecb0111688e6a3f290e614b3f5988d624b82`.

The original reviewer confirmed identical evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `95f569ce12a4b1f490791398e5768bb56666b8a8ea8c0974728e6036a192e3d5`.

The original reviewer confirmed identical UTF-16 evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `4a438f0dcee43a50d48de6508029fc1a5522c6015234b7cbeb576306c03fedb5`.

The original reviewer confirmed byte-for-byte identity of the reviewed evidence and reproduced the eight comparison and two control results after integration. The preceding digest was `9a004b50900692d63143c63fd7c11cefdc1d1afe824279000744e98e9b367371`.

The original reviewer confirmed identical UTF-16 evidence, checked the integrated replay of eight comparisons and two controls, and computed the current digest. The preceding digest was `ec27bb479b2842f00cf4820911f8a0b241aa5ff9f805c6ef88369876d2d1fa25`.

The independent reviewer computed this digest on the integrated checkout. The isolated review digest was `a82bade566aaabd50e42225bdca0fad6fe28585eab4190ba9a6d037b62cf6fe6`.

On 2026-11-26, a reviewer who did not author the model checked the Go 1.27.0 source, Lean theorem and differential harness. The model follows the two ordered surrogate ranges and source shift and OR. The high payload occupies the bits above the low payload, so the theorem derives the exact weighted sum and the replacement result outside the ordered blocks. The driver checks this complete result with an arithmetic oracle. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf16/utf16.go#L34-L42)

Pinned Go and Lean agreed on 121 crossed boundaries and 60,000 sampled pairs on darwin/arm64. The sampled cases use seeds 17, 2718 and 65537. The pair 0xD801, 0xDC02 must decode to U+10402. Omitting the factor of 1024 on the first payload gives U+10003 and the control rejects it. [Reviewer program](controls/main.go)

```sh
make proof
make diff TARGET=unicode/utf16
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/unicode/utf16/controls/main.go
```

## Independent re-review on 2026-11-28

Reviewed the pinned Go source, Lean model and theorem, differential oracle, and reviewer control. The Go bounds and Lean bounds select the same high-low block pair. For valid payloads, the high payload shifted by ten and the low payload occupy disjoint bits. The arithmetic oracle checks the full sum and fallback. The control rejects omitting the scale factor at D801 DC02.

`make diff TARGET=unicode/utf16` passed on Go 1.27.0 darwin/arm64 with Lean 4.35.0. This declaration agreed on 121 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537. Its reviewer control matched Go and rejected the stated mutant.

Previous evidence fingerprint `8c65af0afbcca6f86e975b4c03ee20cc1b69a23cb042d28091b22e65dcd7a3bd`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent review refresh

I checked the current Go 1.27.0 source, Lean theorem, differential
driver and existing control. The theorem specifies the exact weighted payload sum for ordered high and low surrogates and U+FFFD for every other signed input. The pinned control rejects leaving the high payload unscaled for D801 DC02.
The shared reviewer control passed on Go 1.27.0 darwin/arm64. The
integrated target verification passed before this review refresh.

## Exact independent replay

The pinned Go and compiled Lean comparison passed 121 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed. A temporary Lean mutation that modeled omitting the high-surrogate payload shift failed the proof. [Comparison](../../../../difftest/unicode/utf16/decoderune/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf16/controls/main.go)
