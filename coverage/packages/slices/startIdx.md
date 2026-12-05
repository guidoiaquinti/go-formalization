# Independent review of `slices.startIdx`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/StartIdx.lean) · [Comparison](../../../difftest/slices/start-idx/check.go)

Evidence SHA-256: `7c5d4104b57b6b7cd51f8bdc8c3f6ce955b8bfcd79b36cb19baee90b32ad69c2`

## Independent review, 2026-11-28

The source searches for address equality with the needle's first element. The proof specializes the address identity to aligned offsets. The control rejects comparing values, requiring the complete needle to fit, and accepting an empty needle on four, one and two fixtures respectively. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `0d4bd2d26635da80b82633fb447f364f20b254273515a7a930cfcca37591fa15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df66666ab4d77d228b1b5e624d531162b4f4f6eea2cfc608022689fdcf3a778d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4207cc1e01b6ba26b0483f2e8b7f195e65f94314e186b766fac63defc1a02e04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28d3ce4a31a54a61c780355b428cf44119a0d8f43ec3bd8bf453c6f3e5b3c843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fc1af5e6696ebce7eb39954a24a26074ace6e9788c37f6accc0cd3842e29ad8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d08ef65d8d282592152a42fb42bab39d214f0e257b8701ed2764fae94850e12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720834552c84a521d9d53093e3b127bb605253d63a27ad51433806dcf6610fed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3d04ea547fa9074986c8ab1d50d87f62e3d26b06573625fc37dab669b9506fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe6aa7cf8fc391750ff35002c2ecbe79c1f917025735a0e7f011f287c95347e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12e0ad1dcc59e9771f1e8017fd3aea9dd240857f055b89603b12444abc8c6cdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7194cb019da69f37b1679a6905ed6883534c506d80900610a8c6bd1a24f7de9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99c1e9a7b36ede92ef9334063f452436b74cc50136213cef403ba157900fef84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2828ca26018f52164f01aeacfc2633b638f50de7687618396f469a649a792c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49f7c0b006ae14884cd0a284712a3b569744c2c3c702c07dae2bcd1b0bc3129c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a090399862812edcac03ca7a0d3c0ef410eb47b94d743eb2f49527d6d5a26cff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee51419604251d9655dd5723e12141ddbdabf0ba6e8323bd89d88ded17816216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b71a1a8606390a05ab61f778bbf4de1a5e93843711b077a9c5dda6177460963e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `523f0d50379395edaddcfe8177bfe8fd69b67cad6a56f079c6ac9c6b0fa34cdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7340bbd48943bb9118ffed9f0451ecb8a47d1d2322056beaa115082fcf917f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c593bfab3ae1132f7088aee0b073723847ef2f44557e72f84a2d8ea705ef011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0361e75dcf623340c8fcedc7989f595e41ae9cb1410decb4584e5360f712ee2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79214e946496b65be741178462ed9b75b8941e710f190d458ae65b4df5c15973`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bf526058a3fee2294f64cfc5a1bf643ed6409dd3f65e5178f7eae25cd35f3ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49e58d5194da2fc1bef2fd6f56b9a4cdba5073774f47defc438e08c0bd98718b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4700b49b58ba0e376b16667d1898639de2c63ab652f426acc6fc9b4625df06f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7da12554097d7503a14012ea4325aa7d18c8ca0338c55d19e355d9f16870636a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7150172e132712cfcdf8c00e7f44fd3a6f6b8ec1a562e97bea7f7cb25107d4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57f0aef99b66f80dfff902ae3c6d44ed7d44cfba870a4312e029d54eeca94c04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83bd1818865baaf32abb157237b34cba94615e2f11c234d15cb3ee35860b3dc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03030c49de7d46dd7820343868456e399379704590f9cb22f94df1f308f2154a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eda202f7326b02efec941503ef35de25556632b4be42c97e4dee3581a2a5330a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04db6a853b26e8d6daf2f57010e63ce5b68d5e18450157db5d17228cec526111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbd9db48c9ea7368ad4eecd021b1e89e95c1fe9e80d2fa83ccc7d2ce909c1446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ea63bd84357a73e6dc70d8aee8158e4e3adc2af16c00000b6a61cdb7e155802`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf1792e4f370efecb8d5494c3fad9e26d5065cfae0f18a6228cbc06c3c91f69e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad5a4df461d751540cc12f3a8692beca8cf2265621a0a1d637cc009e89766c29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ea8899e16e488e3cf880eca26ece4bf505db96c8b089608fc25e1adbb77420e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d86889cc7228eb8ca6bdf8f895512dc202e3a6128f97946fbb315273a05e983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12d9f5bd0bc19698f262127ffacc32e69d055fffcba3e3a983c53e2acef87ac7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab87474a520e666e4195cca6079ce40037e59d406d1038e1da0d05a44357547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72e26091b9f0629a8cbd99f59d1d5c6e7d0afe84878a5bb0f7866849e2a15206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2f90ff64392775446dfa1b274ce729c094d5a55ddf0b63a30a56310ed94b36f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9863f58895194ec5b5598bc5f5af0fc30bbc458ff577134cf7bcdb39f535fbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdac27034e49b8a76c7794f9022df0c5d278a85520287bb31dcd9ca3f873a511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6fca1552ce14136a4a61600e3df02968ad07caa78b7a554201fc0f260f145a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bab031db1cffe6ae08cc90f7bc2f4a875515575040051a04104244cd75b61310`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1747e9512a9c8188e5353314a78244cfb6406ea4cdebd22ab0f0661ec4a8c7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa49400873a0617b5096138d56d748d894677bf1bcc9a0e50fac135cf870c86c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81b213c6e564b21124e2ef8a7c3e19480c6fbe185fc1f573fde5653123a8020e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `576cd72b8d30fdc9b36f69996ac89089a92c25d345ec80355e0d217a892933cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b54d612ae690487c534619d3c36cc16ed7f14eb1146fc2ce2d4f0cf73ebbc918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23cd8483945201cfac2de72805dba062626a3998f21a5573e9f2c063a4c8db31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb8c4f50efec29a5455ba1066e68d46f1ca30db2f1c1c67d0cc9f8db8f39507a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2c60ba0ed224b3477dcaa95cbd64d3da2bd573c1ad29589a8de7b514248112`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61cfc59dc2186c4cdac1a8c365850b08070b946b0d8dac9213617bf690de6f15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3110bd3ad277b6a25f519a86898053e2d47859e16030949ea54c424247a6bbd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc805265b1f9d7937ddcf692be65ca201e892ec09c4046a824afcac5363befb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `983cfd9655437d5ceb8e93493abcab40003791995b6e20423bfc35e1d40cbb6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7eff53ca4a2b0caa07b79d161222898f7428204736adbbad8b25d8c56b8e3fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2a6622c1d2c5ac67ebcd1665fc1239a1b4b4d03778d35a3690c513c1cd30fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d16197f131444cad4088e1550995784e3e31fc3899b4f5c7869928537f397942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d7ac98ac18c9de222f0c3483712faa724592aa6e082ee6076e47cf752d3ebb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60cfb4bd147c6f9b3ba5a1b35bec44b641d24b8ba3693447e5b405b9b14c0b0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c1fe5b9ab2d6ae0ee04296979895fd890d66f2b4db2589e7a7ca2ef28307701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea6608770b84bb9b49f5053067e5547a8616f209bba9695df66c2c33cf851e6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34161372b0b76caf190c02e5d8657732440e6850dc2c7776a3388f2853d5f99b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cccae01e810731df1d9aeab16a6919ee102af335ac3422b8609a62ff421819d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `195a07d388e6f03e57d7743c82c10a9fc13050f85e6548d93aadb99ef46a1359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7237d72b65039c58166c5d6f25aa375421e986e1e9cf9ee4adfc19f5e5affad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3db9012503d8a37b411b8736d84abbd632d2f61faa17f9910dfad59e95386255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7d6b60fce0d1b42776fa887c337aba1ab95ebb1f251ec2eece34eee4fbad6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4fe54a4f9b9fd813b17f01a5f3529b111feff55b07a6233e551584433e51f72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `131e314bd07189e665eb8cb9e81c7b64752542e7116728976d44e039ddab8771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f3d7d40ac9303e9161ee038402547b9ed0ea4ddc056c0a1207ba6826c3ce85c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49525421b914629b26a3914d550de2c8405ba51ebd82bc5893a5ba7b59204eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `764c44b3366074cf917aab060c368f9283a30f0b70a13633ddd33a7b79f072b4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60527b5700efdc6c0dd84cae36e9809f57f014667833617ffa0ca40fe483197d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0806ab593f85d2e15233155e7bd128a6a353bbab952f9653926d258370e3e0ec`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `160221858c921914fa644693589a4c437b5115500db6acade8163a313d003580`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd8ca7d0a543ac65de0458bcdd8cd9e4e67fa0bc32c865d0cfedda2baa81784f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba7a7600ea460db1af80b79cf34b5ee23c2b85ccc0e90bb743ecbd70f1def884`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c7abe36f12bd1b35be57d74fa4002063e51daa6a7305b2186fe298f7f9cdb29`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6adf2135f90bad7432cdc13c0efe40e8f070b25303eb1dd7adb16c20430eca2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ffccf81de7ec9dd66a627ae6aab24cb9ae6914848a5663472b1c663c67ab550`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f16b6d06aed0f2e77f2f3874214b9feafecff7430d697de07fbf89792b2a4ccc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `efd690c6d1d9cc9374512431e5cf992b29b6333a00acbee52fed69937aa44ec6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1aefdf839dafaa1616892b543f816d2d3aa0381cddecd47b91daced1b638e88`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2042ab374ebc6b604b4fd710ae4ead9a1f5db38073b6d395d82d0e6964e5eae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5914831f82963a22e706e3d809ba127b2f131753fa0991c097ad7881d11ea888`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e158e9ff141bd3288c84f9b2f58edf9e1b2b7f8b9ae5ff2651aa3489a9164f32`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f60a1455ad500b46bcd0559844abbc43b4dbbf8aeadd06c15d8c8280a31cd76d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2804e0e2ba0e2035eac00530f5033d381dffdcebbec9cecbdd2a866de70fd249`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae9ca3297969e2eb24767e40e2f58a15ae9dc1dc5fc73f8e6ef0580836fb1c7f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a933470a9f6aad1d69a3debaf41a6157651b8c3b38419ca05ea1ea3807adf54`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b29b3d6ff1e7ddfa07432ef8b16c7ec48b3b15f71b5f04cdc3dff882cb890025`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `baf632901ee2aa3312c176c0f63821ff30f9dbae7532c76329f50ea72bb6a4a0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b717534f4f2af570077c6920a16f765b46c1f99d4dd19ac45a5901d25afe388`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `676653c22f928689dd38f450b8b4844e0af4614c4862e75a0c093d3e8dbbe21f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1df95bf0c3bd78ba08ba4d4accb2575e925c2ba8b6094dcd35e189a67967db05`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `627a3aad7344c89b0aafb566511c4b9c325272cddaff9da048f0341987ab9cbf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cc40f5ae0f87556c9654b3e7b0a057ebb2344b76a3dfb654109801367a573bf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a88d69195de3881d2e7ee28c3c13b3776b7e77bbb3ee3c4462eee8e21b79e56`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03013411d2f659c3557d35b19e34a5146933422b1aa7991a16d546725ce033c6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a833bcad4b6175844ec50cb882b1b9cfbf835d4d1ff6c404155b7ae3846cc06a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `781d2057a0962028e17b44749232f26f9d0e6bda2368968dee5b17c1b3e731f7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b270da1be8b3f05bfe5d1535a8cf5d0f7e98cade536914cfaee3908730764b8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff66022511a89fcd3ff5469c72613df17c02d3c084d8b1ee6645280a2579a52e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb7f913d27db8e020fe4a4fc2c93ba2df9230e25c7b8ea176171b8f13aa46541`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3405ec85efc628344945964bc10dafe86c90e80e0ab74e2c64d56e2bf3a257d3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `456c0e5818bcc900e3be361a00ecc0ea699c80a51879422c00e662154e2a197d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a05caccb37d635b5c84f5dfc84328f5588c4e4741c36acb61e653fec87765d7`.

The pinned helper takes the address of the first needle element and compares that address with each visible haystack element in order. Lean represents pointer identities and proves the first matching index, the missing-address outcome and the empty-needle bounds failure. For aligned positive-size elements in a shared backing array, the proof gives the relative element offset. The source assumes the needle aliases the haystack. The comparison also covers safely constructed violations, including a needle whose first element is inside the haystack but whose tail extends past it. Unsafe fabricated pointers and zero-size pointer identity are outside the scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L469-L480) · [Lean model](../../../lean/GoLean/Slices/StartIdx.lean)

Go 1.27.0 and Lean agreed on 4,050 exhaustive eight-slot range pairs and 60,000 sampled cases on darwin/arm64, using seeds 17, 2718 and 65537. The comparison calls the private helper through a test-only bridge. It distinguishes the runtime bounds panic from the exact string panic for a missing address. Equal-valued positive-size elements make an incorrect value comparison observable. [Differential comparison](../../../difftest/slices/start-idx/check.go)

Go passed all seven independent fixtures. Comparing values failed four. Requiring the entire needle to fit rejected the case whose first element is in the haystack and whose tail extends past it. Returning zero for an empty needle failed the two bounds-panic fixtures. [Reviewer control](../../../difftest/slices/start-idx/control/main.go) · [Reviewer fixtures](../../../difftest/slices/start-idx/control/testdata/review_test.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/slices/start-idx/control/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
