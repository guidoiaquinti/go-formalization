# Independent review of `slices.EqualFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/EqualFunc.lean) · [Comparison](../../../difftest/slices/equal-func/check.go)

Evidence SHA-256: `2477c3d8100873fe3d113b9dd2cb119b3052a20b88064e3fd27a4ab964f87964`

## Independent review, 2026-11-28

The source checks lengths before calling the comparator and stops on false or panic. The control observes callback calls and rejects trying a comparison on unequal lengths. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `432d7f861067f6d1367cf3bbdfa5f0fafc35abaf4935adc2e1539ab98a26a9e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dc0d62f06b98fbfb85b99fbac993db49fd747ea5bc2749f4f75b937001b9599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f87005ed8c78e2773752829ea5a76c71349ce64aa29d44cb088922badee01a14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `866f8baf412f8ce3aade2c75a990a65ee2ee80b7f45260a8e416d93679d78d25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b55b4a5fb85f27cbc4e753fdc407ffc7521ea7ffea37431dc89763a831d677f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df40e124ba61f1124182e6d3531785fb2faee21b0a3080d8bcb280e8c3644d0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0f70adceb409508cd2c8b71bf989f730ad9651d4dbd2c42876eccf24040a4b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `926336d0b2900b6cdcd309f4658ad1bb4de9f3e8dd0c65ace14dacec7d125f22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99ef0f05760cc93bd296dfb284c13ebbc6ef9cd0c9bf90c836007aaac0ae37b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76ccc2b815af4184087326ef37b478c3a251341949fe5e51fe1a516c4e461b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72dd7c7905d8d67ebac28a34257596d52bf7e58d5f01eb2e8b8d9dfb7b1be5a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99ac4c224d43514c70227876c6866a7d992369d8e7c4fe37ed9e5bd4a6d27dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6bc7cd2b66712a6d9a3370c269d1a29a120974f1b4bce4af379af9e96fa8341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74d7ff9cf14ed96563be833f48ed205f616d9eba41657ecf165cf07dc95d2c3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9ed7e9a09cc44c14228dc92b26e1f7702d6dfbc6efb1087e3da16c8dc1503e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b315415b8689338dc41c29c35034dbe5f7f9d8e8e7b0e61d1631681fe59cbd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f07e63c6bd406a4f253dbf63e935816fdc8790151005e4702077b604151be238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e0fb4d948e46a441fdca928efa59c9d28a3c2ca17ba4a4c70885b1f7f007a74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b38d65c5470b561be42bba4418f336c6617e6c53d13fca25f5d7ce09f481fae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `137a7c383f057aed7b861f2d5f45e35a519d99b8a0b0182d13b3df3e4a2091e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d16caeb818bf1572e8af99a033ae64fe2d246b1298d26c97a2e1beb26de83bc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bdb46fedf4b1165d9c2f951803cec4f82dde14431f5462a1aa5eb9fa96018e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf561b10ec9368f6bb3e514fc4ab33a37fe7569abac6ee9dfb1c507d05c0840d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66db92ac925b391dedd724d557dfaacbb30f7739d20239f505d78915c00c5b5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6a246b05d9d15294ddfd44646ec303325b14766efdeb472213b936a2fc2a3c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c7c35f83aaac6a7a02b2cccb27ee26940221356276dffc07c190b3dd6485b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab6640260e689b0e775bd0ad0e29f3faf910ad96ed42442e6c0f38ecba771c46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02f4ad2786b07e2ae0c8ef1692a93f21aa7de3e46b7589799540929f14c06b07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebfda3dcc3d697b1b38b8ec8f8c769461a65a913c972e18968837eb94e2ecd1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c6df035c91445337ab913c8767a1ec26f6c2dc25a8e2f45b4a52742d19acd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `585d94a2e0a36522c964e9e03643127d36dc1ef8dc61a0244ba79acb8136101a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `598c95fc238d6841a794afbcb92b5f2efd5c67efbb42bfe8b6385c53ed36e6c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6d75387cb64351f32a95b01319e0e266cf4d5aecba577e98afbb626ae6b8ceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f41defcaf7bb8f3d282fc3856fc3b81dc12ada763be540a65b9793d5ce3177b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c21b19008f47b81d8fcea28e2d4c8aa92661e3f0edaa9e94460f1f89464dac6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bca3e2edb6d5f0d26d56d3af17451ba5a24e2b8b1b1f1228d9a8463e426c7ad8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80e7b5c5c83564a19b938e583e3b5f294a9d6a7d65a940ad118d39040a765a56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73b6c2fd63884d8545bbbec580d5fc445b493eb4cb0a96103419994043cf2323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94f582a28621a109d7a458fa7513f348b081ae50baec79a1cbd5d294d71de9ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05601d5b8a8f3e31039b4d77d08221b9c539a26812dfe4a230f91ab98b0a621a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53058376edaa1ccdb581df9a004ba9c3e8afa4139489eda810c39cb7384398ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `088c685db8e123e51c264c27ccde8ad9db632c1888be45571a776a8817296fbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12b00838e52943382f3460ca7ac8e47c55bf9201259fb3d6412e1df7cd9ced5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd88e02089c918e41228baa0593286013ede7ff71640e9cc31cd113d7b86c29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2de50800122ffd2d95db47f13e936606b4b97c3b893edc729dd0913ee4223aad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7f268772d16c05fa8c5047a08c1ca08c3c9037a66a16fcff9728956d82e20cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6491dbfd203bfa7a67d3aa3597d06394a7586e2b20caac1532a746752aa19db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5f10c82072a345c7933e78d034e2c23bc33f5c16e51d1e1fd6861b8487d0deb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2edd54a5e2cb460bd7e4050509bcc3ea0676914fc38df73c61a546497fb9b576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95d454fb5bb7ab82663c83d06f430dd6e7e9f0b4e2784e9e8715df8716f54cfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `202c3e0ccca935be1512801d0428507fff5314d65497e70904a2c6e2a82e08a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d300b64afc14b86927a60fe5291e764a8c25b19ff2d535b2aaeac7eb49b34c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caac13ade008ac2ade5e7c8db8f5e066f6b060b1ee126bf2d73cf738e74f9278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af666b36e88b9b7ba74262a3e31529591fe957c7078b4d9f2924ce11b5b82987`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8027ff98c9c2d25bc7d54178cc7f8f39c00de573022ae05d5c4bc0d2c11f7327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36251aba056a5eb77024eb0ad17742c0f93ab21746e8ae35ac213c6c38525323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae1fe37ef0b5394d3af7b02e45dee67abe6b2d67581c3e63054f6de43d61ed4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fd122893eb057caae94263d2d25f4a5ff25333bafd815d475b6535e3a11a345`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33337aee587fd7b3c24ec4f36520058c04d441a2174e1181dc7e1b16ebe90e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a81b2c043e7e38013069c09ae1ae4a7df2a36998bb7e043687ffbb834a559df3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92d1550d8aead20ae2a11497143520d49b415a5347eb869ae1753a3bdb636e47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `233a9a90721f11ec5aa4f0542e85a69b25c0bda773304409513704f150b78590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `901e9fce6bdf437171c469badf7af02206fbe7b740f781df2cf3e1fcb3936eb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8765c323004c73298474f61cb852e121f4f1c909d2a1b069f7ad4f9d9e0db952`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35b94355b79abc428a01c0dd8aadde87fcee9d4e40f88fa158579690bb933845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b0371284a9b69d4109169db541fbd982fc3db27f1065c45b631e25fd21e64f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86ca78f88e0416ffc00d35dc1a3937bcd56ccf4624dc553925dce412f1abdfd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af9780124e656bbe888553f61b3e04b5481febb3e2d436ef3ae4c5196bff567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e46c0e66df04370478bab5b4f53ac771668ed37624d24a88014a8e4ee5f587c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `265c80cf45f6a8aa93adaa323a43c8c2dc40b8046cf5dcc5e4c73bd1481a7dfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9023ad40a6f9e6ca51a96cec55f7cacf42c604033ada7fc1f6af854777c2f171`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `085c46159530bbe42c010a00e032e76e6b47b4984b3f8a8559e73a19094433bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c3bf998c41a3c6efb1aa590373ae84f2269a8f1ffb1bcfa6f1438322885aba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `699598b15e1644c7b2f28f88c07a45d52bfdf2145f12c9858b726cd88f3da5f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6baf3db2859172c4a5a9fcfafd82eac519d894c3dbb5ad3509a2d1a203d276a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4a44f4a4c31c5f97c3fc9d4fc0118a8a735d261d18b4b775b1ab7ecad50e420`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `381e0717a6bc1cef97bf870f97ba3ad4f5a477922f7df52bc40b443bc3955f9c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aaf9719ec23c9e99994290e7a387708d16de863c53b33d35b1559027950b1a35`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecf7f0ff1add25fa7b18fe3b836255bbee6b572c95b473761d57fdfab9113528`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cba26766ad99ab64611a2bd2c42d886d7cd06b53d2a93796bf24060877a415de`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8be1aec4d12f2dbe559074a07d217d5f30f21cce5d7d159447752369c8f2d10`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d983c2dafc7749a9515623a3081ebc5880b040c9a320f3b6804a76626cb89050`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `894b2ed24817fdc5c1f03ebe12eec55231e879b40c1d19603cba1118db17eea6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c9cabb475aed70d97b174338843867d66f0fca9ce076453698060b6ca77f471`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a1d635d6ed6f3bf1d716d602be045242f236a2e7326b37f04798a088d0b612b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6844127d778a8e143eec09d14649ca6486cf73a38975b6b4205f08e191178bf1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2be21525c453915db88c6af2a390ecbd7a81ce678cfd0e077f6c6dabb18fcb10`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3af7595366f49332eae0d76a1614446853b14074cc94381c52e0961312476b91`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f09b22fb68a725f6a7549dfbe24ad2ce98144b783feaf03b78abe19123e8c169`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e1c4e774b809d16b552cb2ce0333cc29e6e408fec1ed357a6ad2ed24aba7c98`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89b8ff9b5f03fdb45fa01e9705e6982958fa0b02e68cf03fa96189bc69030dd9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ce9f8a853389f2d0d9c15056f43596a0e64a22d0d05e08b07e1e4be1d86f918`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccc8568f62ef20f960b1d6b60a5f833e904bdbea19b086b1971f62f5475ff6c2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4534bdefe5c332853eec74b32044622c9ae9c492494f0ff733906cfd9c6b8799`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d601d819981075f18fe1fc71aca95de9c6f8a9ec7814ff3c7894568734665eb4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d534a566b4ce3c03a9571fa71d74b81d23d6d4179f4683f3d8c0370e6335e1f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6f17784a404d3a1b8bdee96728ba990d4eda1ea2ff853b923bdf2034b01f647`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c5e2eb0ae60399ac5345532c8ed6ef4e0bc923ae13eef25ce2774b3efe3ee2c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45d142c51931da3e44f8df5bf62c753b954fcd1e4831f7bfc7e5addffd27d2a4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea708e3bb9b530dc5ab81ccb145173f6ab85a34d0b468241917527e4d658b4f2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7f980db2065f02e4c1a6a1a494030dd99cf1ba8bdf4845356402d48e3beb22c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5fb5e053016a6b8a5108fdd96edcefd906e81cc500a72bcca1b2aace36e2b6e5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1eb6d241b988ad83d7ca4a47329b0b56e4aa700d0b2518c58c16197d7df3bbe4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a36bb2bb7861efd06c6b84ccad9ee1c089241188a38c1c64e151756bb2690b27`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff563c5a09361fedd3a753ba40983f32912e3baf06093eb5025d6a8eddd58397`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e8292b3623bcbd43791755fe854062bf21079855006dcc0a1de267f2b262a5c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da36ebdd9737ff2871f5dfe0de392733506b19d16c62bd882921e02cf1b8165c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da3cbcf47b72fbb47983af221091afb58513070bc66b1d02f60f1315828101b9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c7f0f646038a2adfd9bcf437ee80f9aa4d007a7dba6ef7442843920034a2699`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6a99ba1170de2f0b837a830f889e00e100ae484c2963ec95e0aa3a860d49ea8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3328a3aad04558c13b665c40543aa079c49cc5fe29015ef87eb4d35f55d02c7f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `074a871ecd5eb446c4c41c311ec5bbd16a909d025a224dfbca2f643ae298faa7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81efb991324436b84b68f0024eedd732f70ba4819a912c4dc43052a3c1f752fd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c26a050e99570cbd7abbafd9a7cbdffdd2bb710ce7276f774c2c913f785b234`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7aa337ab2535937f6a184e7e068356cb0775400d2e9960b95ccd027e54a2171f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e312d340d5bca9736be4b6da28d3f5b1052106360d13c19b994b40fdd5dfb2e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `066251a2000f7b7f214e62c3db25f9313bfbd7cbeaca3c9864c5824f1b176456`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b47cc80bff33bde490e57f6c258319a388f77648b5f19d444cf8137243bfc03f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc75751b3042c0ec805396fcf38b8f89c0a05e541ab309682c06053c7b9c57e0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `251a530e91126c0e5d141009b47b3995dafa3046af136d4f8700b518f0fd83a0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c933cb4c253a5517a04a48fdc576350cd3f87ea287410bf7acdb791e7991a6ff`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82571ec58fc822eb422e3e1922882a019d87a65b3708d4f07b336216de813f6a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1578abaead559208115dd77555010e0c3ebd3e90326aa0834b9635d6238bb6e6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40c7835a7a3c7ab223a4d58e925c4744ecf11e103ff81a6d13c33f8380d37c45`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d899fac31792197480e6d276e21a851663a5b16f7da8f04285ae16bb510dcdf6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8774723c1f3177cbcc1dfce085ea0122244a94f226e479dd994e7924d28f028`.

I checked the pinned Go 1.27.0 length guard and forward callback loop against `sliceEqualFunc`. The Lean implementation searches the aligned pairs for the first comparator returning false or panicking. The pure theorem requires equal lengths and a true result on every pair. The mismatch theorem gives false with zero calls for every modeled comparator. The Go driver also checks call count and order and preserves the panic marker's identity. The scope uses fixed elements and excludes nil comparators.

I ran `go run difftest/slices/equal-func/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean agreed on nine boundaries and 20,000 scripted cases per seed 17, 2718, and 65537. The shared reviewer control runs `go run coverage/packages/slices/controls/CompareEqual/main.go`. It asserts zero calls for unequal lengths, one call for the first false result, and the exact panic payload. A mutant checks the common prefix before rejecting unequal lengths and makes one extra comparator call for [2, 5] and ["two"].

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
