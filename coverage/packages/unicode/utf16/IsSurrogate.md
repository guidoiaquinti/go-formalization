# Independent review of `unicode/utf16.IsSurrogate`

**Verdict: FAITHFUL**

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 65,543 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. The registered independent control passed and rejected the altered outcome described below. Checked the pinned branch behavior against the registered Lean theorem.

[Model](../../../../lean/GoLean/Unicode/Utf16/IsSurrogate.lean) · [Comparison](../../../../difftest/unicode/utf16/issurrogate/check.go)

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `437c4f36a49bd6b813a6780c9b65bcd45eb75833d66103b198dcf915b47ba6e1`

## Current revalidation

The signed range agrees with the two surrogate blocks. The replay includes every BMP code point. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 65,543 boundary cases and 60,000 scenarios using seeds 17, 2718, and 65537. The reviewer control passed.

Previous fingerprint `7ce1d1962ca13a6a2ffa35cdbdfbd3e460c2d6a3035ab349da5c7e7fe2ce6da9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `121dd2c30db5974503c88e9a7567438735793233bffb9f9a29cbf6a64dde4255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95e3a3aa1107b7fd721fbb0a6f9f443902053b258914579404ac16891211a978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f82b4947a3bee8705ef61e1455bf9718315beadf54be5366aef72f738081f73a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1367c5470a4b71a5f9daf624fd49379b3f106d8e640eecc0584e64baed731d25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b0f16e5689dd250e3f0628018f20981719664db7b8227a873e22025cd36d20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0c427c7f7aeaa870d22e7a57b52d4a2553a6ac3b2b304ba5a9524de963b9e3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8a8c12b3af483a7e846e363ca24c8657cd085d15c5abd55126b2ce627abec7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb26fe388f8b3855f939c65e856d3033b4ab0dc2a81fd7b920990129aaca58e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdcc6ddd849634966d43c75464db541e3c7deccccdf218f76cff32295853f2ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc085910ae29d322ade175bcb44033f5c48446e043d8170917c80fa68a73b3fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c372cf4fe188617914b4d3d4856b929d7be914c074e7dc24df9d316d3852c43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e2f0a4814566d63df009f7832a6738c159104bdc1e261458a06ea59e625d64a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a491a9d52daa4653d33a1504bab6a5dedee78c2aeefcf90d3bb14edf79d7ab4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0778e6b1badc9cf24f6c145f01ec5b483cec39512f6ea1fac180af4ac4138977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1526c057abe7e24cb93d9e868fdb9f18571420f5d1ee0fb29c7001c7c0e53ead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a730d911873b64f80af8a06291bb73f097848c60d21a295be62690a0c01a531e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f54c1e21de9599807b7b447012eb4253241730264a6f4973b7210c295448eecb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e54b8c310f51a219db7f274820f10d8369ffa4bcd4f2b2c9497fb253ac1dfbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2cba476775eb6e053bfdd5b6b258b401fea69a7d1f834f669ba77a104588e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e1ab1fd4468b4abdbc84e5881c233324db7255ed478b104ac9aecd151d394d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `436891eec014a68167de5cd1ff58a2eafbb2cf8c7852184b3db9bf0bc1b87670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd54e733f10e18306fa6a45642259082b499b256097cc376e1fdd015b9595eaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d30771b879e197c2ec8fc62990e515ce48da4dd72fe40a40a62a88967016fa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4fd676f9ecb9e9ab7e348d0a5d67e7e8199f1e9c93cf861adfa6e6c309f9352`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de60882fd2f9bec8236ead638feb2ce5fcaa59e97893451daeb6980672154cb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `087fa9e024d561da22d22714e4d3a632563173da08e330e9e235f08502c825b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d3394fb695530e70caf820f85b639d9d1965dd293172c6d7988266e24b073c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d12517971cc3db9d9fc821ec47a360685dbe9032d224b01ab3948735522f0b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e5a788b6f411623d5c28d2634170f38a00d8099a3ece397fb925406b194c8c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad874c2d9f7dc8e6288232d891e04b2c448a39ac77cef8a1687a298c89c6bd11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad9d7bd32a233b6dcaf3f8905eeb5591494b16dc775f89ef6e9c02215c4c2e6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3d963f42067249f98808ca5af23aee7846a39aa24496def3cf18dccb0b16a74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17a62ae162e5f88adddfd20f7470defe337f161b2b1749f2e1338d6e81238d11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8fc8656f4a5966beed738e0faf92c1a69b45f59c7660ee4ee877ecd8729e450`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf4bc6aad3d332cf7b361477b03c4070fd1a0a17b6e69ac05dddd3e2318cacb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `407447df227c4ad204a8542a1dacaac9b7cbe8c4ff3e952d51f0bc48177cb604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35b4d99c20f04353378bc97830326633a77a2e176e4cc742e609992e1ca23a84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ccd97fe38a574ab4654cff48da32690f8827bfe450eaafe54e5e55f6f615bb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7394b8533c4afc3b2db385c8cb2de2112aa9092fcd65a18dd2aa7aaaafd3b127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20e3a730c10da1273d1a075fcc39b20a8cfef840833b2616cf12dc411ec1a129`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9329736614d044258492194868ac3b82f6245e3e08457264a87a0cad7ac309d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d2fb299acc3b2740771ba0af7e8613010caffe8f5a6b97df521dd22e5b497a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73d927a663b445e8915d169845a6b26c06778ca5011891aebf841d8cbd43018d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a320c4431f2274708797c423efd683aa1edeaecc6ac483d087cdad7f07472805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c6f9418ceb1a9bcd7b83485757fae5b57adf6bfc341a6b7fb4effb9238912bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d1f719cab0cef99fe9e176e4dd8b65ca4d033c7195ec27f39e678d4b0edd95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e98ea494a90d3625237578dcf32259ba53120842b83fac84ab3f9c7f2ca256a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7ef8611fb70c86693979d2e6e560d6f97490d8fc24d57084659c4834a172a64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `811a8f9f374f585eb31800aedc321d7f5976516ff057e3a3f119d716f18e7bf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9de7d2d5414fdd38317998f8d37a0a478866374aae0872b31e5d7bcc3ddf42c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2b193eed0aa7eece0717bd8a60698d1785e83fce8666c23d287c3cb022e2ec7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36dccec8c861a9c4bf4f4e30813eb315bee9582f8e5a373d4554f7bcd25863f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09742e7c3d13adcd5c9f5306c281efb7329975cf76e6c068ff4ec2cd50945892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f01bc70f929e68cabb7f810cac1006fe6e332b94e67055af9ecdcce08328137b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94f2e450ea0f73d4136066cd110d2af2ea7c68e9133efdad4e12f273b1ea0e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a9a4f6b01eb7c42d1ac8026ab601f3328e97f6004942d812d4de337afa8726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97d993223e490eb3e1052969ab4f33968a9ab04b84e1c805699ed3c2aade4a90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb9f455012b58c3995d95f7f2168b1e3ec71e14a6c5555eb8ec030a8d6187bc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0945398fe26e06a00b45bb2c3c88104e6ac80de80499308e0b1261fdc2e8580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2eddf1b8ad5f68eb5d4a8f9f9fa4d610713e03161b6f07f89d326601785019c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be025cbe4d71d96d411f99983dd5c99846928807b2f4c744b40b7a94986acfb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb6a54ba015b16901e9059a9f8e231ba4cadc4af0c9ac0b7b04c9dd1312bb6fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `142ba7a539492dd860afe10eeeb6bafa6ec46fd276aaa7cc822e83e4fb046e45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b9b4f02ff6d47b2f3fc0697e4836af087ef6f201be95593688c10ee5de868e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9fdcb3378c282e219ec192d2868a495d1342137fada4a7cf605878be9e442ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `780c3939a2654f907502b06828f5dbb5aaf4a108d5a92f97ede042b595ed2583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0616eb0a9203cdc17a208beee89dc70bfc8b0cabec5dd8d38487fe6202168fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b238106f40323536d8799b85e45afe1d164f3f9c8cc5db3ed8d1a7b1eea5efe2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2877fdf7268a78fc6ff149d3ae57ebaaf9f68c56ed0790723435425717671527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1afeeb82b980c526f8fc1206454ab899fb3eaf21d39697ddf348c5abe1a08700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4795fd2c94c7cb8556cc87f0a45974c3d30cef861b154c1ebf3ce2361289a3e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddbdeb101a3e46eac2d1b497fb8ea57ed2485e9b2bd64826fe25f609266c5d44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42eb3fa13d18173fb542ca4dc5a590bd2d39455248cc5a7f513b74b4c1ea53dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c63836b71f958fccff4d01980253077fea1f5bb6c1f6f343e874405c94a729b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc588e309ff598bc1e68a1f673759dfba1b663fb394b49ae78daf0a0c984838e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8e5293ced2bdc8cb01b78df9011143f62502af647b887c8739f301d3a0bdfc3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b95f8ce545bf35d74e729997c69cca76f13cb094b603b08ada11f340067217b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19d73a7fe1d2097af96ecb558fa9b63377f2f5893eafd1936ead23c52ca5f7c8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bbfc1a200e432fa46530adf97aada1c6a0e7c1296e9602327f959ced4e481c8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec783205b20d34c229293c123dcef71b66679f0b4954f522c6d23cf6ac4c27da`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df4ab3930f498515e5e5fe77b1d0a37e99f652d58ef92d13e34f944cb5635fba`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `194b6fa2cac322ca131ce17772ef71d03a94c056c0e1fbf1f6eb1a9708665e6d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d3b8ae61222f2d772ac6e2ad99b9853306ad78588d0344bc9d3aa01c26b4fd8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cce0911d898ce4c0a3276014630d5c3cd42928713289cf3ba555855dc7d055b9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7b1db781ee825416343161ad7bcc920811cebf3dfc6fd7f5bb57fb336d7d419`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dedae2758ae77536fd2a83f925ed1b200463d9ec88af37b07099a44a0266eb28`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c96d8b3ac0915834245690e7d14082e11352983331626ddd886eebb2e7cbd16`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed3013b35d2be58aebeaad5c6e1e5151e4a59018cb7eb95852b34ad17b5bca4e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6150685cebdaefef4599ccdd3df6c3a82954e760d946569fbb95feb4a34e20cc`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `598496c9c020d056e8dfe997025bc52911a4b7c68f39bde0b72b90966fe0e248`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe5b61ba4e2c894af7398c8c73707b8e00b75d1d012bbbf0be72f40509c30454`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d98b57c24e91f1e45cf960f1a05c6d0a5677d840cc51bc899da65924ed571884`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ee09cfeaf1fd65df7f34b9435fc322ca03129520cecfd49df04962cdd257aa3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c3e8ff82951b7944fe2295c04e6b7bc416d2bd1e3b745b3e8f41844f5245acb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b864045aae212e68a660531cdc8b11308f05d6b872b039c7eb6d63a5991a88ba`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5232563538452104cdb96a7398886e1b8c746e8d505fa804ab6eaeac171e2561`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4bf5ddf3dbeb9cceb888f9a52dd71f3088e4030a0c9200f93e8ca7b632eeebae`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3bdb6ba5370a055acfd7457efcf41ca16cb220f92500c45c1f57836dc7257c6e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf7d62875b1a8c01f75ddd5f57110d5f028884ed03210c19ee28eac83f55b2fc`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7f40473fdc0af52e7ef77a64a1a148af6e6c5a5e7fa4266eceab8f653d6120d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd5224be30812d0d73727554d344f81c871d84a52448e148c4018170dc91d49d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `400c50981781551c7d021551153d92619ea29ed73c636770be40cad009c11582`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f522af5bb54783ffdc37aa8096677c0cf3fd95beb46ede9cf3e5df5cdf8c005d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6842348a8181a7557dbda3fb2d33415f8fdb0638811ca9994ceabd8a5efeb769`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `621742fada2736cd63e1046cf9acac20d6d5da8d4f00d49ec178b335b626fc4e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `051bfcd991cf20a9f07054e41524304074fe5e7b5901db340dbafbf8245b5c3a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d8c6a74727b5bfdb3ba4bc86ce347b1ff34c61c67d5782b8d7474cf40cf99f1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `745142905d8f5004497e6d8a5f3c95a45f25ae93981f3ddff8e2c7db71328d73`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc09157e27d868d59167967c96c295054151ede806bdf4efee799cb434e3c293`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `226dc7288647b2dbf099d869c6b528226bb6c8c45b0202c64f725e252ca21f42`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e30f5c5244fc735707ec6d7162e41ce42497fcdb888fdea8978106c983384e46`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `86e9128abb13cb7b0583896cbba90aacda6ba6ac2c0dc3dfd579e6e60b63ca60`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `eb195359fb21a12fde738cf05ea3c545c79c6a8449ccf7960b4bb1601ea27b4a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d45dd2c2e80f7b8835753ef2337d7b8588685adc741274a3b1cc1cee47f0f733`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3251d4c1b695ecc99b6362588a5bb2910c3d3500e8795eda7e19bac8a4df035a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a8a5ed447e5a620eb0bbb3cca6365be89f2ab2dccc959c5ca6fd6048a1af4a55`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1ba25ecd930f53b7fe043217269f2b7cf4e29cb542bd7ca44a1d307d60cbe28a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9fc48daa85ae81a07aafbbf212c45d90cae41d56d53b201da662480af690b7bf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `634a057b056b6efc74c6951dc51375af63c29d41fdeaccbed0e4cc8dd469c51d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f84c9972ef3761e6b60e5370574c88b196e8c35d502432bcb0109584ef052a67`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ebd47652c102d675e4137baae8e71b71c2c5b6e6448a4392b5df5e1d42f0d581`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `282e4d4248b398644b47e13bc2ddd996bc0ece62283cac0502c415965b7e012a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `faf14978b94788e4b6676f8e4645740e2248ed0c78d1dcb2e0e409ca3c1b992d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2f416e651bc8fa71643e152b845289c2e3f30f0a512180fba907a7019b62ccff`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c205c81b21f1cbf30c84d412bb5082b72b2f94bdc9e7385b6821c2e199cd8829`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `79ad3ce3e5c73291dcb0905c70916434d13abb6bbba734df8bb177f7abe10708`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `efa39989e2c974e6889bff97e4ad910054ba31f7c5a5bcd7cfbf2bf8914e1dca`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `af1b8bd4ebcafbc902bffb574a6ca8f55433de9649d3f4885283c0cc59d471a1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `895da3f9e65ada9d521a57ce02fadb590e8245d7af77c509c37ba1c73e985337`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cd9f6c04fc0cc305c56613b61e0eb38963af7b08a50006f32326615122590583`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `b3e986f081e9da33c88a6a1600571134f086cb1b684ca163903d6862821d8a02`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `4412d1a616676e88339b474920036222450e2e7f5c685a87b0ceab9f734cf76f`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `ad6af4124e4895339316048027506764b65190a2bc8e710a775cebb5467ede80`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `dc841898338fc1cc1439c9c07ecbd07267aabceb9244a839aa24cabf0a3799d8`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `fa8485fd4281a29027e01db299ebdab028a5435c98503b8850729a8dcc403362`.

The original reviewer confirmed identical evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `e2081d3f8a12beb789c1614d91f23a66c93fd9142283d27131e11f2e92c6881e`.

The original reviewer confirmed identical evidence and the integrated replay of all eight comparisons and both controls, then computed the current fingerprint. The preceding digest was `7532245f56a49cea0df6990e213b431ef5e9d02c210771ecfd7e88f4e5889049`.

The original reviewer confirmed identical evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `94da38541eaf1d2f277396aaf316ed55b77b1dedc0ec899cd824f3041088b47f`.

The original reviewer confirmed identical UTF-16 evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `b204d2870ba82938288cf969a075720b22b006f02000e52e8cca79aeb2064785`.

The original reviewer confirmed byte-for-byte identity of the reviewed evidence and reproduced the eight comparison and two control results after integration. The preceding digest was `271380956dc03a953d79cd14bb92e1ca1b007a0916fd8962ce598512dceed71c`.

The original reviewer confirmed identical UTF-16 evidence, checked the integrated replay of eight comparisons and two controls, and computed the current digest. The preceding digest was `f850bc38be69e477876e69171372575e54c6cb4315cd70de03ecce120267bd45`.

The independent reviewer computed this digest on the integrated checkout. The isolated review digest was `12bb75dda8df5f42be247950f3bb6023315f7a284b583b5c6ee53c561b606b59`.

On 2026-11-26, a reviewer who did not author the model checked the Go 1.27.0 source, Lean theorem and differential harness. Go tests the half-open interval from U+D800 to U+E000. Lean uses the same interval and proves equivalence to signed floor-division blocks 54 and 55. The driver implements the quotient with an arithmetic right shift and checks the complete Boolean result. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf16/utf16.go#L17-L32)

Pinned Go and Lean agreed on 65,543 boundary inputs including the entire BMP and 60,000 sampled signed runes on darwin/arm64. The sampled cases use seeds 17, 2718 and 65537. At U+E000, Go returns false. An inclusive upper endpoint returns true and the control rejects it. [Reviewer program](controls/main.go)

```sh
make proof
make diff TARGET=unicode/utf16
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/unicode/utf16/controls/main.go
```

## Independent re-review on 2026-11-28

Reviewed the pinned Go source, Lean model and theorem, differential oracle, and reviewer control. The Go half-open interval matches the Lean model. The theorem relates it to floor-division blocks 54 and 55, which the driver evaluates with arithmetic right shift. The control rejects an inclusive upper endpoint at U+E000.

`make diff TARGET=unicode/utf16` passed on Go 1.27.0 darwin/arm64 with Lean 4.35.0. This declaration agreed on 65,543 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537. Its reviewer control matched Go and rejected the stated mutant.

Previous evidence fingerprint `6b230a0988c0d3568130baa8db5c980d857f54e994b4e9916dec87c26176dd9c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent re-review on 2026-12-03

The pinned half-open interval agrees with the theorem identifying quotient blocks 54 and 55 under signed division. The exact replay passed 65,543 boundary inputs including the full BMP and 60,000 sampled runes. The shared control still rejects accepting U+E000.

The isolated replay used the integrated Lean 4.35.0 executable and pinned Go 1.27.0 on darwin/arm64. The sampled cases used seeds 17, 2718 and 65537.

## Exact independent replay

The pinned Go and compiled Lean comparison passed 65,543 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed. A temporary Lean mutation that modeled including U+E000 in the surrogate range failed the proof. [Comparison](../../../../difftest/unicode/utf16/issurrogate/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf16/controls/main.go)
