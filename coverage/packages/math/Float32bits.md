# Independent review of `math.Float32bits`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Float32Bits.lean) · [Comparison](../../../difftest/math/float32bits/check.go)

Evidence SHA-256: `c7ffd4451a035227d29bf55a52e640e0a300eda9ad612d9839d469375c75ed1e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d628da325e69d6fc13a2babe806677238ba49f00bd5e2fdf68d892c6645903a5`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a9f1537d7a8a95f348e82ebb08441d13fb2fdfbac76e7a863e7135294440d683`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1a37297b23472dcd649ff619432396c0cd5d4a110fcdfd47b8062be306545fa2`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f59144bd0e4628c1d1468b0867edbd1ae87db7c6316d3c5bf0b41fc4e165fe2d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `64717750adc3dfb4e49ae89302f0575988120de067a6083950b15bc51ec8a7ad`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ea048a70c217ce1ff7b67639c0833ac6ee833d287d5ac6130836f7d96667d255`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ac662ff88568f33ee6f2145fc4968059968d4473fb5dd837be1d06eee1603715`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `baa6a94ee9007fde5198d44dfbabe0a19bdd0c3620a98a80d4a281d9a5632c14`.

I independently replayed 24 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `d66b8e0904671128f12d3147fc147303ba5b1aebd713827ece60e8bb07c1973f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a42a1233508ebe879305fe852e946daf0617a8035fd37ccf461964ef8b2f9d96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09a794e5c1f09fd17b3da06520dc604b4932ed7119aedebe689ac46341d1df3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `764a1e503981b5da58c2178a4fddb597d26a85afe11e520c844875423211dbdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52c6a5321d91b7470c9fe1f1d80c13d0d86710573e3287ef211c6767f22acc32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f795edcb7a2a60bcc296ca04f3c8fdc007793a58f5f3b99588463789e8658113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee8e1f36d918107747fe85007e0211c883150f2fe0ef6ed4e45dfe15a0fbf4d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `824bc2f8e121abe62bf93eef8e50125fd9277eb014200e3dc5f5f1ea614ac58f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92035f05e97ebeac2949b065e04f96e92fe3905bd2343ace531d4194e8c0ddfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5386088787e8ae3ef64423a8863b389af71d7a1ce1a07095dd9f308f45627ddc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78c65cd2eac4ae372e7b593f3cf6ce387e42e967ed8c780d710ac96126b5167f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e055b527236eb845f2de98e5e455b2703d3edf379b2ed7bdc1d7ef6d947ae8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `562ad009280bbbc1e33223c17926340111839ccfef0c7094c6ee0e88456e1869`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f472651722adc6079bf071c8ad5eb774d8890e654bb6bb52dddb93431a4c0a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8df71af1fe5dc64098eac544c85c2a05e666f969096ac83eb6832b20289f60b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66da2aae59adcf01e33efdd62f7388259745049d71202ab8fdb88cbb71f33d40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `296e604e88e5432072d97a391a38bd65b80834a6c3a4dfa58d7a79867d1e7910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c032e1ef7c1c9aea55a3a0f7afd7ebd5abb02f8fd8f4dde6a0b7e327171a5070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae67ab579ea9129ccd213f72e689d1860da11a34c981d0107718df21c3ce2e59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24806c6ebc202fdf7e209ba1797c2c85b6bec9fb6c74dd1069dcec1fca88b631`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9c26f737c368d20f92c5d020165cb2a66ab8b1ebd0533ab92e64908aec79be2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec2b388d786ae4b0ebb34eea3b8619a4ba32c86331f2fe9fc2deb3201a98ef81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a04766fbea68aee4e1d14e33998a1d896f74f4423ec1bc561f3afa3b905da04b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `518e14e132dd5333f0f571ba94507e0912196274b2b02ffd7383a3e6ba86ba66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6d90f55d839f456808f1e5245902d901e147ab592fc03c92705da3d913c82c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84e31b00f4d59cd5ffb5752832c351d43734cf85535a05e21104128ba46ba80e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6ee57c4c10e8cbd6185f0297586b9566ad8db4022b1570d0d68381b93615c20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c8ce6fc9cdaca5e2b0523ad13e6cd8823df4fe0d96cec49ece62ae3bfadc166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2199295a0880492357a7b78d46f66727388a7421fba6d3cbf7af46dc949916dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `166102acac85969485bb8fd23814fbb6f8893033a2ddad061dd0dbe920fe54ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dad94a1f4cac4826a3ddb2a4f7ab995a31702cbcc386ea7e728287c10f30701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac4817605daae9dbaec8b4a503583edf0a172ef568f72eddce389305ad7c8688`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26042f1d29e27d2fa973b1fb2181f146dc1ef5d7970b6fb01cefae724bc5dab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a510f936bde377504dbc4c6d42e95a5f00b8608dcb5bfad4c7016e7b6d0b4b08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b70d14fa1ed70bb5f03e69f5c581bf687b9096e543c29131684286301a404e94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c89db4ddfde8f7a2502b5c9c3888db648494dcce43ef77b891742890146e653c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c43462c33286f0d508d713ec5630aebae425c88072bb5bd25920e786b781d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a51aea24881f77c9cb28cb709df5a8f090854907ece0b069d7ffa210a172c2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8df33fa6608bfe5aaf6a0382253a13c458b15a13a431c98e80dba5c4ef694b17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2657a3e86d0c732d50bcd36d2280f54631867cabe3e71fb59d11d18b66691f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3071780087eb3e369ccf49cfa65ad5d07a8c2347f00acdf2701888dcb59e432f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9a7cf83778a56fb871aa6ff04b62d58398326f1682949e56fa5e51e445519f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d93c94f2394af795f10b5d2c9a8d8dc3a7d77c197cedcbcc76402ee6dd04eede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d0779880e18c2a8cb0e1c5fdbeb3bb7d76ffd00c88145de5b22bc2e41f606a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `706a2d51ed61b2616cb3826d05d2199ce43a523f40910f62280b2a42c1300d64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f42fa08aa5d04e191425222179429976b5128e8acd6847364e4bd1d127c1d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08c153e9b7dc0b75a4baefde234c69d6ced70bdcda5677700ae70feaa7952b81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b239fd6b8bae28bef294efc095b9db0cde9cf5681b2363c53196b7f9ce9c3fbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b12ec119572da00a67226128d5c3130aa8f5cafd0b0770ad6414bfcc054aa90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca043377d57975a66faa0ad0a2521aa1a106da708d2ee99b988c457ef22f472a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13fb07d7597b1fea06ad0100dcb2771102da8903c22e15292355021c4d11137f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e46a9d914722d48f7affa2da52ba65f47992ac02004b3838cfe6fde9f84b337`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ca9a621243a790f4236961571bdf7eea69d3d2de0f0f6d13d180777ae4ed2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6393002275c26ca756b72487d601e7319e91a3c4199a9de8ea799e02d024a1b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df5c8a794a1b2f8c86425ae9c6d17ea6b39ff9c50336592121f08c2421367155`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acc4f8884247609c51895a4d7a034200f010b55d31290a5c6c319a8473432f92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `393db42d7e690eb98b6396ed58960af5c1e0c556c419d92e253eacb210d66395`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caf08a706a8a5fbee177a03534315451cd911fbacd63305975c84db1e0d3ccd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `114868161b48fb7805518633fbad1acf0710faa8f14ac11a0c9a8848f6569068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2377e67f737e04f5af7e82f3cb3b1f2f025b84a187596387bcf9c149ffa95474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `002efc1669bcc6e8513d083dca3f30c2b0f545c2f2404402619e223a1ba775f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a47123065978bd198fdaa4247d8bfc7504e8aaadd908f2434e9257431b2cb3f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc6e27e13441d2d5f7abf5f7d0b23f083380433c34a0e2d72af39ec26694f605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d55706e70a0480f72b35d846e50840e3bec0ed6be809c382e2c7f5054edfc17c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `857577cfd9d7be31123a374efe0c32f67a8427146adc80bf9db82df867b706b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dd9cd483ea8281305069e90e1f0b9e32a11016c383e7bf4d584a85e925bd56c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02d4e809d547d0bb351f86a5c6fec1a7e54fd080ae5d284f8d3e17e427f692f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0847ca331ee64ffc845cb37d77c0d98333030db8e69888c45f896b29884c3a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `694db2791c0c27238bd72e7b42110c304b42ea73f9244260047c2f4d3082026b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2325252cbe4cc8c0505cafea242b9d92dbaaaa023a5117ea7bbd8dbecbe9e092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63a29a823ad253fdbdf22d84da08122c54105fa3050c2b7caa74326fc0327ec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef3033114b974912140438f7c727923232346097171565b5276b393b738889af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aa57ef555debcf7141e72ad41cf613195a07525736b49cd70b4bfb74908051a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe0caf6e1e54885a2a3bd5270b3934eb7856eaeb70468e2aa498328ce45fa147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c9a84dcae2550264cbe4bacbc7cdf020a7d3fb48ebd66f2984db92d70cc5130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d3e7d9dc8079c0c838cfd2731c24a74fb669cf491f40bc134a2ccbe6512d74a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5b44563a89f316958700c288aff0e335d3877587a971aa9890ceaab2d363ea0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9a8a35711d8e0a946420117e8f832489ad6194af12e6abf28925ed3c7c34aff`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `937a6f400dbdb3f9b476bff588f97c7b190e5ad77fc9d4e2776d4c6ed44cb685`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a1bf52ccd1b71f425363ce13779e3943faba6aa99ee519be34633b2b7071597`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e0497f06cba049d3b7d23a39c7e519a76e22c96274c277f2ffa9bd98a6ab806`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bcd0998e7f323995434198063025fd80c869f8458bd97ce99166e22d1d9bdde7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `deee6baea58dff6c194dfd1d5630f7ea76e77624360f7dc5d68b66c5fdce4b92`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ec0b207b4f658aa1072fc83b41c64cc6fb014011e5d5624e87a85a936af6ca7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c709a9420d51d4bf12b9eec63ed1f0ce700e5f7243786400071052bae0acfa25`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ba9cb58652840ed8d4b58886a0ce9dab090fd23133fa9d8a0949610cf984c2e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0abb290e39fbe430b457aa3a49d1cfb42126095301eacba238d047d8560f8008`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1070e8a56876fcd2b39b003f9db2897ae82caf723863b92bd04bfa576701341a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c70abd8af20c52d77f5d7e94be58b559ec30aa40d16ac9f50cb255d0dbaa717`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3df796e7cde91b983f8ce9ad804839af6410677df3a173e119982b9849cf70d0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8874b675cd6c1e5765ef901a4e7222b2a1184e0c38b80add1dc7dee07414db35`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e880f254ca26c96f36d890dff64e1f474051cae81aa19bd9ac7f8d1cdd921eb7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c26dcfbe02a8c30f487b4ed31cb0552002d86fc8ae888d6f973f156ebdbc51d3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1c583cbe2d5b5fbc4bdda4afe6bf475fcdab6e1c13a567eeb0310226f416479`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d96869ead1c80fb50acc1e15ea5094008cc2831f01a0ecbaca4b333e686ebea`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88bdae32b4da5b36e15007d3c128f3b8ff726288ed8965d1e9dd2451391cccf1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f409f085faba78fb1d91305df3c90f63724fe219ead6d55677249795b639eb8e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20b6a060fa1ced85b4e3b7189f0fa7c69d1171919a9a005baef16e3fb0772df4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c26e8697e50484bf1105f0043f640244b6c77555aab8366942725df22c472bdc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec05582ba8f962ca5ac7ec35e8e1300afa6aed36716df923e61e958d511b9761`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb14324230bacc94590687126e2d704f8027cddacb48dff7235ddc9835f98899`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4369a8c28546a04debc5025135223f712c821f33efda32c47d4ac16a2b985cce`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15aeb633989882bdd1194d6093f9dff8a97d463edcf78ad3011fa9ffe2e0e70b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `626ba39047758117930a87db8d0feb0a50688fe86985397162391dfb45ba3dcc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8963f6f50f694819adac50e16b3a6d20634a2cc35c57c59dcd2fb9e8c2f20a59`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80ca20440e2e80b3b4360edcaf5d978c37a01c6fc81137764496f182500ea4b1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `448c780509f2e51e6221f07dc1feb0ca34fa06d53c935eaceb14dff25d730c49`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02d0251aa7b9b92b2ab6120fe0e0f47188d0e3ddfa0ff909e3cbb1dc12ad9cf1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d5960966e66e976d9d2f7e30098be4938e5e25b1a89d7d82efcafead6164885`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bbb75a3e0f507a4de4e800e4fec964c2e343cf0ca3f8e647898471d573eeb1fe`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7aef4daf8c50040867a69b6a4e441856cefd81c1c71de4a2f8bf0de766e39e25`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `18bf016777442a73e548be770c8072c0c63d6958e2879f85d29645ea98eec35e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5a9fe2348613b2f7834ff1fedbe0db11b37b2da448045668dc0e2d90c83fd63b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7a2f6d2776d202b1eaced86b2883c6b33bfb18bb811fa1c94ac4c386d3e3c032`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `045df9089afaccbf5b6a222a3c3514bb827cff6744f34c47e6dd5ec04ed86ad1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `206e5c2dfec961e10e24acdb94d80e2b16ebe55d28c39004ccebf7226fecc0a4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `96e287151ac5b3cd4bd6ee3777be22fa565562dbce799415fdccec17446f1c10`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0059a8cdf41e30448478b8e16e4cc1dfb0ec66c03bd20e2d14bc9055d7f73651`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7437cf0147bee5dcb636cb6df7d12b873b3935996c7ddece03a6ca743a7e868d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6c3bfacdb8a7be347fcb52d661caf13dcb84db6bae28ce41ec5a2eeba1b7c284`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5b47bb20386492dcc9b68e0581cd95550b09c1a6471e4de6e8e84a498964a454`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e97d40d6bf7319354e35e34fd859a10b000829b2f032e665465fd76f7feb1073`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a2856dbda3a9e32ca541ffd0006a13a424c07613f6e795126a8090573579c974`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `18b34c6b9f389412130d105d6e2cfb2ebae23623c12d3e4af7ce977fde275f8f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f7622ee3147d20f47b5502333ce46905f3b994ada490f6e1b832d2dac59f73ca`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ec44c2285e185244e6ea79b0c8d22c927e5e6fd5912036516259d3d88290085c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a3119c14399609371df9f61e2a957cd0953b19fa3be136d4d237e7a4d6c9b17b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `10aacef885c89b4b9b89ba8d5c6f40f0f6670f913e35697a649c0f060d16da83`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `335d0550867d10db0944bb596b781df4d8644b14623c7a49322dd1b96d9096c2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b95e6e0f00af1f03bc91b588ade098acd0a4686d09f5aaf8ae6c7c4655152fee`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `3941599de1708f15a5367eeae100815429c9c902aea25de88ea8f87f30429f4d`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `fe9b8eb297a574e814d6139f4561ac754ca038c362e35fece8c749f26c2fe1aa`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `dfa43c110cd7113fde5a1c9e44dd5491dd3f30c0b828dbf7322b2ca173dd0d66`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `c694356e815a3190e6365ac4820978e89777e92feec5118f7b671dfb17af63a9`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `850b26e2aad718965fc311252db689ff5332deedebd91b950a529af6c941cf79`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `fb684206b47c2657eeb1efd0de2e4c85b8181a7fc223f6da3fb94b547c573a9a`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `eb8d04525a86b71916be0f8130c9bbfd69c22d8873a2cef2cfd94ca67c6f97df`.

I independently checked the pinned correspondence and replayed the normalized `math` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `933de5dd5e90ea6367cc282177c406e911f54e75a64c6be42d200a9a6d52613e`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `9ef4af4f7d3f5ec5900fa780de950c588d7f58ac5265b502915d312ca7682ec2`.

On 2026-11-26, a separate Codex reviewer checked that the pinned pointer conversion reads the native float word as uint32. The theorem preserves the exact encoded word and proves the inverse round trip. The model represents native layout by the stored word, and the Go check exercises storage using native-endian bytes independently of the two conversion functions. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/unsafe.go#L21-L24)

The direct comparison and round trip agreed on 60,024 inputs per mode on Go 1.27.0, darwin/arm64. This includes normal and intrinsics-disabled compilation, 24 boundaries, and samples from seeds 17, 2718 and 65537. The control observed zero real failures on eight words. A mutant that canonicalizes NaNs to 0x7fc00000 failed on 0xffc00002 and 0x7f800001. [Reviewer program](controls/Float32/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Float32/main.go
```
