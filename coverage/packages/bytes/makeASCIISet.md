# Independent review of `bytes.makeASCIISet`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/MakeASCIISet.lean) · [Comparison](../../../difftest/bytes/make-ascii-set/check.go)

Evidence SHA-256: `eda982aaeb8d4dff447bddc16251d7881e57168176811691c86215976675ca36`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `738f3a4c7beaa5b198b32334effd046417ea5e9c3fa9218b8d07d4711ad00ab2`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6d28ad5bcd4ac329b966ed64fcd5aee0e8b4b67ad393991bdeec6fc7f94a0036`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b4a06abb6979e4ec81c59d2d58a9085e2154e8502743517ec2c6c1828aea88b3`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7a70fcf3d4fcc73b07f708230ed83b44e2a27741e576c7572eb5f218240109f4`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1e90058a6217ff95c8e665870411ed5554b3aeb0025c2a810897a252734b6f63`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f64e3234f38887b6f28d7d5b3b58f81ab40da5490aac43c3326ef332880ae716`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1fd0cb10b45a1a9039f0d63990c871b84b36a15373a946f6e4e9e7e0a0f15b9c`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `24c02370dffdcc8c0034745acbd930e64ecff93276034b0e5bc25794170424e9`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `6b1bdf7d78e96fab0366c09116dfb1e15abcc883a20b96eae666817e0379f464`.

I independently replayed 65,798 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The isolated model and check match the integrated files, and the registered control passed its distinguishing fixtures. Previous digest `6920cc18da0a4cfbd3d91278a9d3ca62489cc131d51973d72af7e4b2cd63eb77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a55b82aafa4079cc4a42525123db8fadbfee592771eb3ba3fb394caca4b77813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7611603560a5fef4898c82271543c005b573c4dfe13c10f64be66954080b919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b98f68d49df5b25bf17751027dce40ee8b29a6a040ecfdaaf94cfddcccc45bd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbadfc9ab9eb548630167470b3c552703fdf57f72ae8b282be12c9fcf47480fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3dfe06b8b62511b18ad383d77ccb129b39b099461a03c7b33beb8f0bd90723d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c2047776792814bda51b57536100535bfccef76e744cde84161d31a8d23a50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4baae0fa3326dfbf7c3f1e38c4d4d0fc90199b24d7016a8decf553c47fc32099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `080e20abcd30bc3cdf615ad9a0895aa046f8c7e6eca15f4e07d07b1200faa9b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e008fc20a73f61aa38e69c5cbd036fc4961fb66a92f524c5d040c7ea17f331f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54e354151de122243fb864583298e03300f0221a1c85167f833a9f812c26f02b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19d412589f67b6fbf7c6c6b1006fddd8815c62c7e972d4105007d58f54eb3a06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d52bf3f2ea043003f9a507fa467562f76554dc1b54e832122e947b2ed002c5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82985f628254c90852515d86e73cff013658711c0b07af01712f8b22bc7aef51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1129880ce41c4b8d241466200c748ffe652516cf3ca5896976b3410c7e4c184d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93820265096e5ffbaf17e68d861bd874cd356b40f793e08f7b029f24bd0af895`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `820d45a6069f07fff69ae95ff8c5c1166da3fbe3d5f1d7ff87ac550cf484c7c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd1a85b08bdf0ef02833e7c6ac90c54ef710eb9c147be8e5aaa18a3f922e4ea7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2685a13db01f3986ba94d227c67ab92d9466ad51e6a992e206c58b553cba1f42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `279ca8b49917817d03a397b773bec18f591b9d9cbcff05f66a8c396b2735e5ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a06f3062c35df2120083c314284c8ab671221f6271c41cd5b209f7f011a6b1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `080adfc6456c42dfe1071e4d71464d39f289170b68f016ac658e6a67f69d8e23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3be8a08f763d6547d712a70acd68d1933bade43fde6272e7bfa693f3a56cd09e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9330b19424773c5ada4f7eb24608f08de8a7c9652a01564f6775a8cae78cb9ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aea10561388b3877184ce5f1ebf13e2e46eda78b14c562f1530ca6ddd65a520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a3ca1b52ccd05daf4c6044200642b20d695348c0e9681b0b224a1d039c83003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1769d2e3342fba4527f7bebdde40773c769634d4e95560594b9df3b318597330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c21a19754995a89a43ab5b38338206503b02c4772087b43e518b4df9758784`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b618b9d5798aa02c85bb38d5a246a1d0f2c8d567a3bf4b84414a309d7e8c58d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae64a974947646989241db2822903f43ccf3a8900db7f1d7652b1fade6d3fa47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1498f143ea75ee0cf77ec1058d775d01f8ee2f2b6370835384b2aa3880fe94bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95dd72a84e25aed6988231932033cba5e90188ebb940d4e6f8aef0d3a537dc4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd9284d2e78656481d1c8d40e434692d409b7044d03275205a2c435fbb47377a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c52c38e18fcdbafe51b21959fd75f4877417287c55047b86429f29860a424eb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1d21ecba96c1462b14ecedccb49159854a75563521c5b6455fabf38b95518a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a7d2590234229275f4a4f9f1423e5c143258fffaadeed6766cf16b90d697d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c3b95b58c83670eef91e868ba2e5ac4cbde0f05c35ec80f194f2420d5437779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d19becc3f49f5d426814d806e69eecb712aee827ceb8e3b1fc50e78d63fd5d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33fea50de3e69b764639e9f4350544d2973cd13cd76cff0e5e612dcf7a91e92d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0c88f7fba263472075cae9028e2e48d2aa510a71e0510846f33d5a7d2a2ba2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `494e7a28c578defcd46a28134f96a5445cc44877e82ef201e8b524bc8a924e80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78fffabee63511e954eb6398b215bf12726b1cd8e5bd373dc12e34ff6198ccf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b1013babc2c9c496e114e07caf26e0f1ebfce9ac09f977312678b936c4a6c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `993081978943900ce140929dd8ad9bc6369c88c73925a32d95e27f982f07cf29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57bab4c5125616b429ff7004ff0be89ec24e20e8507fc9ba3ec390209fd2a5ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13ae7384d7cfef1d2fcb59766f979d46d2b9cb7b4789bdd1ee3ed2835de09b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4117f26f87d596b808d76b012d01a1df27debc8ab4326ebecfe3b1aad8ad6526`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b05ad91e5df661823c20338871fd0f27261ed54c17de805e9c0edd60aeb93a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff87b6acf5c62c3f54f4e3fd214b36679bbb6e6927d0d51da1838293eba5eec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbbf044913aa4a799d8069c8a524e36b91dfbeb753118902d640a0f65bc2de6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66434dae6ef78fb03b3e9671cdac30ff51c13aab564c8293f41a9b1838fe9c15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bbb0f293b5727c719813bcd700ccdc5238676fe9ef7f83df02830d027398eda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d33e49518e16f299ecfa85292e3e303d8da767ef584c7f65b93026f37cd87f82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e52ad6b13912f2c6e0a621cf6f44031d3b68f33eb93755ad90c242a2c31a45a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02b49e9b5bce27f31948150f1c647803e04c037e15d7cdd825a1c428c4549cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `174f59d36d80b61c6cca5da9fd5137150c8320503479a78f9454593fb8df4a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6ac48e96142514e452965977fd80153a65574ef35ded8f0e4477fc672fe3822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `584dfe8896ac803f6bd83db814b40c8c97312e24376cfdfad8e57f500fc2a8b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b52d4e9ceaae1e3462d3107d9cc29ee522dcb19c46efa0ef24637519e2bf7f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `244122104293e84ced943ad3d50c214c1d44f2e465c9827a5dd21066dc93bca7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a38e6b27c0e3fb7aa10a34fdaf4eba89118f22bb950e458885d9eaf9f7e5a0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e2bb494e37853a712394b5f26c9586e76f2745343f0c0205de99486642341cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe88934c707bcd6f3e08f266213be7e1360e6ea8f5fe88892c0c211dc510fc6`.

I checked Go 1.27.0's private constructor through the same-package bridge. The zero-initialized value table has 256 Boolean entries. Insertion indexes each ASCII byte and stops at the first high byte. The false result retains the populated prefix table, with no entries contributed by the rejected byte or subsequent input. The reusable Lean model and theorems preserve the validity flag, retained prefix and clear upper half.

The pinned comparison covers 65,798 boundaries and 60,000 samples using seeds 17, 2718 and 65537. An independent first-high-byte and prefix-membership oracle checks the flag and all 256 returned entries. It covers embedded NUL, repeated ASCII, ordinary and malformed multibyte input, and cutoffs after every ASCII prefix length.

The independent control passed 12 fixtures through the private Go bridge and Lean. Clearing the table on rejection fails five fixtures. Continuing to collect ASCII after rejection fails five. Inserting the rejected high byte before stopping fails seven.

Run the control from the repository root with `GOTOOLCHAIN=go1.27.0 GOWORK=off GOENV=off CGO_ENABLED=0 go run ./difftest/bytes/make-ascii-set/review`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
