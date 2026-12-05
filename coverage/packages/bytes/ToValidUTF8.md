# Independent review of `bytes.ToValidUTF8`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ToValidUTF8.lean) · [Comparison](../../../difftest/bytes/to-valid-utf8/check.go)

Evidence SHA-256: `c94f5fa75b23633fb1c01b0f374694f790ef86267fc0b248cb8cf3f44ed4d4de`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1bd688296f8d4b5aa10d8ed019dcd147e834cba245627ef0b9515905925f026e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bb416b0ae28706d7322800c0ab1e8125a6fa72ac0d4f9fb08eda30e3cf06b66b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1e76c1d6911566def5c327f687297961620b2ee2fc70367172665e2f895ea000`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d26b2d3d369d05a7c88b0d46f4c3a1a839605f82b97faeff238aad999d5a328e`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3581a739e7db277657062dfb2ffe8becb5d8d04e7afb9c6ea4e852413f42f78b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `276085c5051d793d746b9648724e54163de236e4f97c749e7f44736e50fc2834`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `523242e09109025aafd7ed1f10291317115c7eb5bfa8898ff68b3ade83eb0118`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0e2e39b355447107f1df527372dc3194df2719c70c40d77101a65b935fc98dfc`.

I checked the pinned declaration and its scoped Lean model against the previously reviewed evidence and independently replayed the registered boundary, seeded and reviewer cases. Go 1.27.0 darwin/arm64 and Lean agreed within that scope. The control passed the distinguishing cases recorded below. Sample seeds were 17, 2718 and 65537. Previous digest `cdbaa665db35b6d631413d42b218360cc68aa27b4c8c643c33da43ea143d112b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85541e5e62059cee77bf6a54cfd6d60085b33a2ae9ed8c4bd6fe4976046f81a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7ca4ea3a9ab00661e1010c560c00376a588568ba58d8d793db2ae181e84ec1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0770c2bf15231eca8e24a51602809c318c6a4257854daa4c5d20d5ff3e803d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2a4f2c5bbc6db09cc8ab248dd4bd70b0ede224bba1e12befbbe94a249492ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c599d2b556796f0b7d4a31470764f25faf9c405c54438a3f320a3b6cb08f466b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4f4adeb3feed1dca3b6eca5f8fe9ce2063deaf1a69fe401313b3230bdd5380d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec497955a0f0f567ddaa90a50636a2bf0918f3b82f2f620aff6665e151865926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14364a9bfce913a9d7b2d9d52d1e2270e4cec6c961f9dc6122874f89b3d6b9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c493c0a13021ed812f33e61858fb58eecf96bab7fb9a5cf1cd5f13136be58777`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4ca7a9e6fc6ba4ce825dec24b13ca90bb56ce1e56c54692f99211ed33168b1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d1d02eb9a107dbc357416c0e29ca152abe57c21f7cfbc61b4c2c763441d0f53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d29420789d39ac274d5531df8a7eeab0e6e894972297c1d5ee073c5c93e4c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c139101e62d3f32f55997c56376dac1374d467c0894b64757097716816d52c93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bc285ca1806830b7930a4e3a83d1f76ff8cad4b77b141e34d56fc34b29bc4a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfbfdb9cc5d8d357c2433672d35f2f24b7e958297366a921b452eb349f1f89bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91a18a326f28c98f692e2e1874aed96e3d79b063ab837fc8e58788a1d1f03109`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bd66daea861e3ff9de5e937e65ebe267c04662c00514b5d192dad25a7db392d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0231722cba25aa4a7ae1c388c8ea47f2e083d2a04b8fe10455cc9eb9679b879c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2631d6810fa5cd201b65f669f89c08ae19661c8e9cdadf3774316f619aa1617f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df1949b8cdb11fb574c9cce031d5d4707d2d0fb7331576b7739ec36a1f07a7d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d145d406de7ebe72d61c2bac8dbf40a11b0617f2d6e129e589e65aa4dd89ff9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaeef8684f8f71ec8ae2eb545cc459446bd1186b74add074ca4691749597e4a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68ce901a0bd06061a01e3dc47f6ff142ea7e26d3c70754d2a176bca1b1ae0561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4245b9a735517158148ce6e8c128cd3da176e9b395fd88c62d7634af6b0c4b65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3353474e30176ac9acfee37225a8a910eba71b82a7f83e0a9dec0a76aaeaf208`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e2b108523ea493f6c98c8b1b7755c942ca2c9cb7b7ff09d826888b4e30da0b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2bf042c5a0cec99427152856cdaeec2beff3cb1027dbcd79b572fc75c0d1d9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07b2fdb4d64ce604d06067b19d63d84f0d46ec89782de28d5b3f1f977f0e459c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1aadb9426c0b77e736f4ecdf5d0f50c3f9eac7acf1854c4f25f1f78da1d413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e50ef8c12697a45e215f8ed9ed035cdb47bbd2bf9cc4b7e631a2627efe4f255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `793c8eb0708365b12c8609a4f2cf9e0548f6bf865378cfda0ab56c86cacf3c60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f7d3785762543948b877501b9aad8e239687a2a2b13101f1af480d7befbac6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5216820ccccbd972d3bbd462ffc902a24395476f66941ec413e8841135375050`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `156ac9cf6d2d8917ba84dcb25f6b4bbc4000e11a464e18819fffd458a60eab5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `571e423d4d4f84d6d5b1a1fc3ebbe9f3f7e61ce03ccf01585229eafb0b7f57c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbf091c3c7afed0494f951263a623e4c1cd3141a7793a3236a2ed1b0035227fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc3702206b17ecbd0f117b4407a9c24df9eeac2be167b2433c4faf7535be6041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbfb7a3f960ca6e3bcc30365253c9e67fc65c7f550f699784be59b6a4e56c329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0742c568e2e45baa9f1415cb771d79ca290d147ee0577da096a2ac59011673f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbe6846221004e126cd3c6db9ae55e81b3b3da00007f425b26943fdddfc8e162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e692ea6d70e969a0a748207e18679754bc5b0ac6a272628119e3e321471c65d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14efcf993c9205e0ecf8af5a28606053a264a26ad33b859503f4fc5e146b74a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b76caf0dd05da21bb08f6a6edf36cdf44300170fa2caac3a0ddc7643c08c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9886a5c9865d94f9a86d16f2f6c20941da19ffdc6e68755a795039fc16d64895`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56239a0f5cc84cb0c0d473a12df02bf76548010317721903803f6af89461408c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a86adb00fff736767af8e3e1df54c9d4d6d014525d70ff55e3cc08728b88630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ca41aebb71f984a42ca5685076f00300e97c361fc315f863e571feac89f5a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d74c5b79c97e7aaa578fbc4506cab25ed2878d9f5374284f371313e2d2b68c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c20c59fa104458573935bf1f4a49df8b75d4336f47d684c6c7a54efbd5600ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fb0d08eb49fcd5da3c3ef9a821eb55cbf5d0a9d2066496989515d82fa712450`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa984c760be16a9a798753f9088d56320b9fa59cedf57f7014a0455f785910e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4151f32e72e2143d6ce0e8982a3c09f6f5d578f307448077a47c538239e88b59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `059f36dcf076afcd5a25a572af682db5376debdf70c7e43398f10fd27d313eb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e4804abeb138209583d34ebb3f4cdedd382b99c1c830a8b7d12ab17c72b0bda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58fb7afd49399fd1dc1bf9ec69ddea687fc5c215e58d67bb26b456110b4158c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aca3e948dd73faf07172eb4d6bedac4516ad1ab093b3bd0c268501328fb144e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ac7480ca0e5a6b5f945abf807f0333288b540e039423b5d937b91ac100f357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `047d3ad7762ca59cd7f2fd9d9076583786e2840381475a1fc82e1dc99d636ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04b8b7d4c74d88bab32f97d3bd897c52660d30911946221b68193fdb5898a966`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3b8499a972a8293a5147a7fe38283ca375eccba8322f61060a71956c4273bb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90e53000b64811da7dd747fc050127cc83749689d2e5e772a50f676a43784594`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `369a399a4ea5ee21d7eedf41c565a27217590611a174d7cae3393e3f650d1d3e`.

I checked the Go 1.27.0 scan against the model. The first malformed byte in a run emits the replacement bytes, and later bytes in that run emit nothing. ASCII and valid multibyte sequences each end the run. A valid encoding of U+FFFD remains intact. The replacement may itself be malformed and is copied byte for byte. Go makes a nonnil output and starts with capacity `len(input)+len(replacement)`.

The native comparison covers 4,216 boundaries and 60,000 samples using seeds 17, 2718 and 65537. The forward rune-range oracle distinguishes a valid U+FFFD from a malformed byte and independently checks output and the capacity policy stated in the record. Go and Lean compare the exact initial capacity when the output fits. Once growth is needed, the model records that fact and the driver checks that the resulting capacity covers the output length.

Exact post-growth capacity is observable and remains outside the Lean claim. On darwin/arm64, an input of `"\xffx\xff"` with replacement `"12345678"` produces length 17 and capacity 24. Adding another `"x\xff"` gives length 26 and capacity 32. Clamping these capacities to 17 and 26 would still pass the scoped growth comparison. The reviewer control checks their native capacity against separate append sequences with the intended chunk sizes. Exact allocator growth and backing identity remain outside the model.

Twelve independent native and Lean fixtures passed. Emitting one replacement per malformed byte fails two fixtures. Sanitizing the replacement bytes fails two. Returning nil for an empty output fails three.

Run the control from the repository root with `GOTOOLCHAIN=go1.27.0 GOWORK=off GOENV=off CGO_ENABLED=0 go run ./difftest/bytes/to-valid-utf8/review`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
