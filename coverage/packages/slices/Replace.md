# Independent review of `slices.Replace`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Replace.lean) · [Comparison](../../../difftest/slices/replace/check.go)

Evidence SHA-256: `a52aa45548c515bb5e0cc40136083e583a802e165e3b8766dba2027a47aeebec`

## Independent review, 2026-11-28

The source branches on replacement length and capacity, clears the former tail after shrinking, and uses distinct overlap copy orders to keep both original inputs available. The check observes backing and returned values over every modeled branch, with eighteen boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `54361d65c86491212f8f94a31e613977bab6f26df5ff41c0736bce1562915df3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f194570aefde95c9b2b27969b7f69037cf1259c3837b4b18c790a71f646039c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b62623d4bc2c8c6832c0aa6ee2d51942a4728431edf78d2d976b3ccfbcc7c6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `456b0ae1bc523728866be10fcc360810c688a9659a4ea953f1ecaacff9978327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dbd3d4c5310ccb3dac05673a66b60d6b73e9a7ba1f0c489a5739b1ae26e84a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03d069d85f2e4057c61b7164568efb02cd71d81f782298a77384c122b5cdb3e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f46d727ba4e1715304769db56a2f84371d07254e3f519f7a80f1a3d55048fa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e1bdaea2986355588fd320e22b126dea9417659cd6c6cb8b5da908c33c3f923`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f4272cf262d6971d153af191b69d3d817c435ebe43c1c1080bd86dfbc6ae95f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68bc45de48354485015eda94e544a81a29f958d4565148566fc8353124ccd5a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7f9dad7eb4eb6142148d198ce6c260ec67586ad31bc0b53a5d1358e9babe432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf097da89a5aa6ebc28c59e359bd6368318a72e9cf7f36f640de8e05cffec2c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7d1633b3ff1792dde0231765b766e1e9a8fa1643106455746ef19836d06397f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8582168a712e3ef2a2e559ffe28a66d02c4b275ca214c2e73666245115bfeb61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f93a66e852de5776444941b2c998d0ffe236ece7ddf229cea652788e61e78e16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0263ac84597a0767d9aa9df16d12d1140d23ae88953a5eb8751ced50f0b918a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f466ecc7bdf0185447aa0a88a7509f8591c0e03558073f63e01944dda698973`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c7cbe23d66601a9c380b060d92767345a370f7acb9a4675687b42d861f5de29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd3efc2909331ba9a45ff4108ba5fe41b36ddb2258cb54e5fdeea1c7a1653610`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d39b385e849fe7cadb9ce0b36c141aa17856a9c7b3979dba5ce81ccfc88c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cac492723a3bb64e501add1a16400133387eaa74987a686c9d410af400a2145`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36f36bb9766287a7d8680bdebd5a57f5e38838b8f08e46c4bc7ed3d50dad858f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e34e6c95e590ce502d761df03e03e857b17f0006d29c5ec30d4909cb2eef70e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e81d282c795f4570ac2b22255194308881e1957911d980aba402490f5b1ce1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b48c391166c795e73c9f475865559e90b089d6604268b8e592c5a0e516c0c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98bd74e705981c8fdae5287a38f104a5ab44fef841057aa0675cb39a76257fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88f0f5c56525f08841af5ec8ce5dc491acc6d8511d88d897631e3f73f503c8c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f93fa199503356d8c4e42f082a626c7acff27a68b12e948c0b5d41d645d024d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89d7c994ca3859d6bf80f4acc5f7145119e1bd4203fb4a341c8d7e9d3a84248f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `904cc6ae1f53ba813da3073eb7c4635c51058a0ea12e638634b8196ebc0bf0d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cad0e2da68898ebd32088b6ae46e5a8f7dfdd1d61e43b5e72f006a94095e8ae9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5468c0c9552f2900a11a8147306ca838a2d6c5f2855c3f3610b48ffa96a3d9e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `224d6fd4c2125c84b53cb637b98045f5ecea83c59afefb443e7b65b98d8d0d75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f1704c010aa6b9dea8a9ca21c69702007f5bf01fdc70c645a291c2eea9d7e57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b31ed83b3ee9111b847716a98fe3c90a19e9cfcd130b50ef161b07fff35fed8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cad4191deae758c54d9e7230b31ef16003bd6e8b5ad42e79a401be33b9e7d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a14d07491e8739f0441c253a3ab3e40911d2b87fc5accbc5805ba5663dcae71a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aa373c38efd3943ecc818001b19dfbeb9ee72f1b88eadd119e6075b63bb651d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `847495c96c8a7d682d0f1c080de560520c2ab4e2a4c99ab03d16e86b0bd77203`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `049c4fa7bb6b21f12e6683baf47a797148beea7b789208c301060a9fe5091c1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `512b54b23d1c06aac171971b47bdd1be966218070b57cab3e3324b1dc5af2f2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861b831b077eb34f34747a99a222278b1433d646148533da5e35df7a3595c13a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a0190ade55d2a06352c0e25205d41b8d0f435c7b4a491eb4c34bfa78c4bbb6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31387c051cc8ae235e13ebf6dd391ffd4e237a108fbdc76430c17fc5688c3a28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `875cc430baed23296c0901cd56c2e879b265dbc1bf7a4841659e4ac77de622dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c5885a7677982669657832cbc625b0d7f9ff0de39ac4ac2dbfc947d2e350a01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e4be6ab7658d59dcd4112dff945895c9d6614ed7a95caebde2a8dda0de60168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bb034132de08d8bbe375848823ad4880016e195276ae9d0ef4ede6222561458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c30555deec035462f646b0dec9e36fc737520fb9d931e5db76739710890945b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5530519a3fd44b58005e42bc494d53eb95c494561e3a884ea3fcb2edff35551`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ea0f89658b13879754fb3d2cbbe234bff7d9521245408cac999cd70e020bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d361f68cc2acfb732371c3a5fbc625e2a19b5d6e02a1ddc2ee5a585b835dd99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62710281d778e69da6c79e2aa28cbc1c87b77db0988e0e94e2c3f63846fd94cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8bb164ef6c1ff6eb33c4060847434137b8e6faad32649746511e8d973317d85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e48c1f9ffac22deeab2a749dc422e38d69a26429861c9742ab5fffa835a4e9fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90a00604139753b4cab1f32f2912975d054bee0d0756a7240f8135ba633ddf03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `005c010f17c24ef24007efb25d5a060f187c43f79a0df7300af458a89ff8b446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0afb355dca95b603138ad38df4d8899e49c92cf52d4229343a33aff7b4167c8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea912e56e7f4bc177c31eb99678168ec3752e4b25586145f9a2c6971e820492a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aafb0f7d4833a5b75405f0af82beed450f105aa105845813f81ad794d0fc8e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `652c76d819e5b142053f1d543aea6bcac20c59b3a990b799bddc2404f03c8c12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbc69eba0cf0e1d7e42fe670829005011b272912a8475915c8f6c45e42a1dba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6984007d792dd1eb05573d31d42382524ccbc02dfb757ae7e281ac1e754f7e09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6fd893398d86ae9ad659090a37914e3cf62cfd0134612f12982f6b221fb76dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2779e4b4e1131ad86cfbdf040b2278036315f7e7750983ace73f2731583cb89e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c35b93bfcacee52e7dfa654a18129e39d13026b5137bd3502fad3173410ea439`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d44a9e7e9294d164d168e42e5da2396b02d82556c30637eecc0759043c31118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c17992311246b139d7b1973ac1255765fff29fd2e12e7cdb590caf9e02c4fbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fa3be2ee9dad7735bd79591c756c5b1ddda5050bb218acfe5337a9642a44a77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `583d2ed864f4047f8603cccd8db8bcadd106265db28dee9705caa8d480d42575`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f1238161ea465f1ddd677d3e78d0f55b01a5e07f47faf2d48ef888bb23436bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d79b50be80bfbfa7f6c0b9acedc1245925aa8ed5c4fa13a85d93bbe36a2dba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0898d52b0995ad283ea9f864801f88032e434b6d057ed0939859950b48ef8c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `177c1f58b244afe17bcb43c35c43c798843d88bb1857e3c0f4ef15d328eefd9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `855e77b2fb2aab04cf18bfbfe06928945df3510b1fe97478a81e59b13ae94236`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9f864ab2863bf377a3297072d821c6544ae178349dde12f3b8e870aca614546`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `668d4cd5ce80d97b3d9e01063edc17772f2b987debb0c601454969b4121b97f8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e6b0d13b4dda06cad55dfb22e0bd871398886f6be753632a0170cfa3ca56bde`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28c3685b0a7c005e5adb2977fb3d283d195a66c500a3a12f04e017286da68495`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `749ab6a0c9958d9b1563a7be6a5615c02f548beed4e8ec05cc8bbb55ea69842d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f9bc5b8ebb6c99b6d4effb2b20b77f322a8e566ed9a1ed0f6ff161be83711ed`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `afbb8c1251ef3abbd8309b6864e2a9f34654b3c32ff487bf70f8a17258062099`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f63d1bb974308ce90fddc78f2a54cd4b1e892563b8472baeb123b8184dedbae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c214abad2e9f10ec837230f2bed675ee38e0e0cddfbc8ec60a51952ce6498418`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acde21215e82c5f6cf4e1c6775f724ef50c026ba3601f631a28acc4258e3b752`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92952deabfacbb55f71d2e19f9e1128114fd89176a2cb22d55fc4422c7ef58e6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2546aecbf14404762699a36abc0b234b11a7c94131545e0ff2371ec89108ac5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18d44882788aed176db903f66f9f9d1c5f7e9cd182ea7816bcb2af6bca196a85`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1196fdf1afe7acba4daa750c508da7ba9b88a8eedd8ec0e9a3d8c1cf4d62b9fe`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b58c5ba7ff01742cf748ffb50929086645d7622c9edd0cce854526e5af7330f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85737c9880a4b2f584f1e6de36c00caa2871a8c745ae7bc39b10683587660561`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac0d0e9b71978f6a521bfb8a5a3615ee344b7ee690c0dd879e99a7a7e3f9ab40`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b230fb2f4dbb45337a548f20ba856ca3d6980a26ed2c39e3c8fea2d5d760a34`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5b64812534fb65008fefdcd7d6cae8c3e9eec0203846daf0b54ba5d013b280f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b7adad8a40413c395e4e4d09a4aab0d30d866cc093e865d2eeb28340c9c3dea`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5397b2b96123892cfe877dba6a06358db3acc8a25d399776b8658b86ecff3ad1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bcfb5460c4c7f86aa77626ff53d72708c3ff5f10a4c536651e50106ab4032096`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10a5c562cb1c0aa1856d28ce7cc89e0530ad4aed81052ac42b586e6a84a0a64a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02936cc039e2dba76f957ab815827d6376027dd1873c0a14b91f4d538a497233`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6557f727fe673b4268a48a2694098f279d45474255e326338c9fd20be26c3fd8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ad4b2eb6346199fce86bec6a2264f204278e388254cae2b7dd7398bccba8a7e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f12f2f9182c56d86130cba4021a8298d433cdc669bdb0beec8252d46e1abb00`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0db70d43f939a0badb8d4b115465b15d1dededd1d654c33b53f29efd311d87d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d9b0f54c1e26f8a6e3dfa19d4fff20e2383c196028a7afe0e1e0a5dd7869a6f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c145364033514d0cea1a90a3dc7f2b07c23c03a83041eca8f8c172474d17021`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec000b13f3e4047b20f89653bf29d22e5827eee23d75305327875e630722aee6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `705dcb0ef91f961d42bb12eea31383fe97d25b4f800ec8d25aabcc9ceed3126c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `515dec905c1ff6bbaca68f5501aa20f28145d2673b611ce77e864f3dc493a551`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8305a42525b6104f6b046b8ef6cf220cc84222e2d399b951afd6cfb75391a81d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d7a4f84039701381817cbabf2f5858b4fd8781a232e56eba2603262a32d1cb0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd0866b6825c2de368c4114fd9ef5f15b0c7965d093cb750aea4b50f3ee98eb2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50fe57a94f6c2cbeec9fb861a506eef5123e4b8177547a88065435a868d8eac2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `256398a6112ad08ca3a3c0c1c8e7dcf31b88bbd55276a2f36949200e71464c43`.

Go checks the slice indices before writing and delegates empty intervals to Insert. It appends when replacing through the end, allocates if the new length exceeds capacity, and otherwise chooses copy order by how the input aliases the destination. For an upper bound beyond visible length but within capacity, the initial two-index slice can succeed. The call to Insert or evaluation of the suffix then panics before any writes. The Lean model preserves the distinct overlap branches, including the split-copy rotations and the case where the aliased source contains the entire old suffix. The theorems cover bounds failure, Insert delegation, allocation and whole-slice shrink clearing. The remaining copy paths are checked differentially for aligned aliases and independent variadic inputs. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L262-L348) · [Lean model](../../../lean/GoLean/Slices/Replace.lean)

Go 1.27.0 and Lean agreed on 18 boundaries and 60,000 samples on darwin/arm64, using seeds 17, 2718 and 65537. The oracle snapshots the old slice and aliased input before predicting the result. The driver checks the backing state, guard cells, nilness and storage identity, plus the recovered bounds panic class. The scope assumes a valid slice view, a nonzero-size element, an in-capacity aligned source alias or disjoint input, representable lengths and successful allocation. Exact allocator rounding and panic diagnostics are outside the claim. [Differential comparison](../../../difftest/slices/replace/check.go)

Go passed all seven independent fixtures. Shifting the suffix first lost the final aliased input value in one expansion fixture. Omitting obsolete-cell clearing failed both shrink fixtures. Treating an empty edit as a return before checking bounds failed the out-of-range empty interval. [Reviewer control](controls/Replace/main.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/slices/controls/Replace/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
