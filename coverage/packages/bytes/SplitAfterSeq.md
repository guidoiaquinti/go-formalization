# Independent review of `bytes.SplitAfterSeq`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/SplitAfterSeq.lean) · [Comparison](../../../difftest/bytes/split-after-seq/check.go)

Evidence SHA-256: `9e8ba3aa9da783de985858a8ae466d805ab9c4eadda9701fbd12b6383d44c245`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `13d8dd3b234046bc2af678541c0d0ed73f8bc16cdf457986416cc67019849e83`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `79f9bffe75ff7c64055d3e361a8475f65da1fc51a8774aabdd99ac76babcfcc6`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bf9fa7fca7cdd720de99c4fc4fcb4c53627b371e5bcf8d5a3b11c6180b0a6f41`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `00d2cce8d9bd2da7f53811d5b785d5644fc3a163d42f80d4f6dc4f535b9e2d2d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fe67dc7e3fedd8cb89904d08208e99bfcc28233b6a8f7a4cfd2ad8d5dada7c11`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cb8755c76f016d2d3aeb36a48260730dfaef53b04ac0da1200b60b76efb0226d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `21fcbdb8e47f0684a0aba96dd102265abab904a48c5c6a06cb9cab62e9320b69`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2d1376bd9003f4e93d3971b3f88fad185b0301426b5a5fac907917190e95fa50`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `71f6ab8cfadce23d1570387bbfa9d4249236b3faf0206f91aa22a5a2c25e00b6`.

I compared the scoped model and theorem with the pinned Go implementation and independently replayed 4,088 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 in the isolated worktree with Go 1.27.0 darwin/arm64. The registered control passed. The recorded scope and mutation observations still apply. Previous digest `ccdac95682c634f7887b3fdd03aacc7c2b3c08f9897e6146840962d6e5611f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d882499021a9ef4606c9041082ce751aed71baec4451ecbdfa9f66df5620efa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dee1d53b5fa2e59067ed70c23287a9134ce17bc6a32abff818073227642704b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61c1c99fbcfc2dcc9471956375f714441d83929668aa32c2ccb04d56bfe762d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16441c3253dc19c0fbd24c03c81c673754cec343ff7560f1e1aef6940b65ae95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e17bb1052ca5debd10e1bab5026f348b0e9a9aca7d7f852fbcb5a2d5cc19186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71db246c16654af34cfeb0e486fffa5eeee2dc33196f2a8ceb46cd5ba3381782`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `788e421ec0064291a50b68c0e4ecb3b9f183cf2a7195a58832e8b5e0071f1197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6855c8ceecfab67dfd1b609109181b0d9ee6e528febe77d27317fa0999291a76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `452af4b98a05eeac158921ff664d3a7055eaca73aea6875026fb0b5ea92723da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a39062d3be4e3e6421ca88a8ada16c01f684a29d8ac9e7d853a73f1c68f4919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c2c89cc50cf39eeb39aa16a36081f46883d923c9696b8a2f6ef877dc4c7696c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e26a9ae1753259e2b75a8a63063012c511cbac82857b20169b509bd3913d69a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac7727414a856db19073c40e9c07ba062fe99c3df5e8fd7975c5cf6771f74a54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `017ef1a62b12cae6605cbef3690a0205e4b81073575581327641d75fe18bee9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3874a7dfdaa54e60ebaaf39ffce714d06f310641afba81c3cfb08f3e242488d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49bb7a4c52a0888d8953fa2a637d9f84c29b23fb41f08d3126f94f89cf26316f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4149a0c64811a17e4dad0d41a59260a14f55ec6382c2d591e6f2a637b5115d44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b00815d989d58872b815545996fb435fe00a27115a474f6ad799491029b2f09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29b7db4b4bd31b565e146a36d6b55f7165ae6888b9d59e52a83a37348d19ebb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `599ee7d328d04ff7941cb1f90879ac0823f7c6f3d5013c8c007309646c4b3510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba24d365986758d9ec20d194cd7e5bf8d7f81a0505d5d6a1c493ecc6236c52b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38c93da1f7a52968abeb5d1c0030ed04e649bea5ad25b92b1adad0d4af3329a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56bad1283ffc82ba5405ab08d6499ff9f779e36edc337001581d12e5a5d3a358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e31d12a782d5b9fb985bb847106aa2be7a20827893f4c08d49f8bfeb2a6ad3f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cf8722982b28a241078c4ffee82b5c712bf8847d2826728f8ad544f7b81bac2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a7dd22fea0854d3e8977e9fddf1c03dc65b257c660383c055bb543376c39eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7c2083bc7359ab01fae7e39421fb4efcd0183cdbe0407646e83c4e3c0641f09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0dd4afdd09df25faee7fc27fbffcbe2ca511ff0029e80e0ba27976e13f8df42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dda670358727db6199c6f36695b8e5837f155f24b87cb5a64f3f7d8620416a87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49c5314d2bc982fc32c37a1fcec286f99e5e4222518bfc1d745741060398bb29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5d41f53870e707464e145b2c04b8a05bd99f0dc293d846ac6bdb00a79e20f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b4630150c5de30050a40d300f9cc9fe0025e8f6a5e14b551cbaa5abc20a4305`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82be71fc7c429222787e72cd3690fb196bda18d48cd53ddaa3af1c7982326068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888ac37c7f51a0373842dd1a83add024d1408294e4fab6b551c566416649b418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a18ad920fb27aff51cfd4f04c2ae260af8150b3447c2e352e06bced22e711d22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f679219ab7e18cb602e091105fb69d8611d31f96c15cfb4d5fdcfd414f15fd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `404d899e361b7bb3c0498aabb059db1f29d28743e30aa4fb06ca7bfb0aa4fc0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9305db29e005371d3b0484f6b1ca7db1f7d3292198a45cae514a804c6336218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75df45823ca3f9ddd926eea2ca84c3c98749a88392f62d36923b02ba7f28fe9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faee3c44589d2b7fd57e75c54e15f526fbb3ca1ae6836db7a2da04d79bb24603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7755b08d1d3d63781492d581cf4b9b487c5ab0ead3197f83190b438bcc3cb719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0f7a415c7b7cea44f212a2c445177c1f38c038094e8f45faf94a14eac7c34a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `106e5e61995aa80706c48561c015507879cbbea9b945873c72b1e7140bb957b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81bed429465dbf0f13788ade3919f7a3400911af9eefb51b2259e966462f14cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b6f80be1de9401aedc60a2b4851a5ab081ee0f94e696a959959df1036edf6a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb644e8b77cd20b6b4673bdb0fab206ccefd192cfb3898cd3f742ee35694d1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8e48f59c5aa800a2cd24d1a120a6c3d92e38b5178747884bde5c2f9e0de0056`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10b47a8cd68d50143f3feb24e25614cf362f5dd792822bb5375a8a9b5438991b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eed5dbe34dd61684b4df2afeca438cfdfc0083bada35b80d1f94a87d16142ded`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dbe53ad317fd175bb980ecbdb255add4466315baa3f57d27a34655bf1e788e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bcd60ab3dc06016f5a17702a0cb9f36fbe278ff7320f0d2c8d4e8f79178af33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c58b3c3b3316cf0ec0ab1fde9be1c2995e2e954207ef8f0aa05b153cc06a1d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f5895aad9f385c8327543424c6b4f4479b3392f66ac5abd6b517e087adb7a14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44a260c65ca6ae45681fc2478f2d0e9b93b1eb85345cd6b40ba3181c9faf926b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b20733331cc57319268f33b9c8a1b4fb6a3cf9bf43b294c83020b74978120cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba2e315500bcab4e7ea0c7410917a98f5943755b033a441332cefba4e18e5649`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77a08e6de19e5ece501415b8bd3f754c8dce53647133ab82c317e26dbe530a8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8408a7eb704fd036ca873e27da2200a811cf7c0f51c37fd1db48f6b4ba159b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2f47b95409934ebd1c82bb8cfe5a55454c941494ce6f55d6bfd97c9f0a8f594`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `320ca25268e86aeef1d41d34e648eaeecf1ffb2c71b905e4faacfe7b45e16bc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fca3f037afa12576bacf2668802aaf42e4ce86926864dc4278ed57d63bcfdd3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c425cd4acf59057fa46deb9e2acafa8e395df3d046af015bf4ad48e44a1b330a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53914562bda6c38748245405c98e9b6ac90d2f473a911f3f4b068558b58890c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f3c869d42657abfd9a34e2b213db008e69f486780f5baa8390c33622feee2e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13589ff3da6b2c2f1c8aa58417766989a92821410d700b8865d2b454e5e71b36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9f35aabad0aec7c20efd92f085487f2b6dced04e2fcd6f0b36df1509ab1ac69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0155b54045946d1d6bd22f21da49dff10d6cfb3d145d4679c1e1bb678afe464f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `907f8a0db3f0a630e026be9fc50364cfeb7e71efa9fabd13846319ee64ea3430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28dd655befd86ce8b1d45e107a5543f2398e6c498c0327ccfd0c241a267dfaa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb046ce3f2cf455fa655e070631d570e438f324321d7ba24f0254780663aef33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23bb4062ff91506f26cdd10b0a095303bd21a4ca8a0abe5861565fa039f5dfa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e612f15ddf8d7c55b2aeeabc09c4e257de87bd3e46937b2881a182d7cf5b30dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96c63c022d823fced43b15c810b0298cef8a0f583924eb56cc92b601cb190254`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d6f591892e393f9960f8c5c61b7c530f647608aecac3262dee415560f3e0d02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc64e374bb117d615fda517ebb2008fc283cbe6253f3a3e65222d3dae5f1b87d`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49173d384f017d30248aed0bb9275eb60ac59a02f948dcba4680c58bd4687e70`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a6fe71b83129f959e8c6c1df11f8b14b0ff668ad7f5909f79fdc4e6fd3ea6e5`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25d8521ead91afb82fd7f21fb052a8e647be899342cd5aa8e7e85a1876827ac6`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a5c887263d2ffd6271becb8ed79fcbc57d7b5b8c00e0273231d8b63d90e5393`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b6262bd52f83fb4b7e808e46351b8d5abc8d70c92dcff69689b1ce71b8cfab4`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22709eeb9069c4317d10fea8cfcfa380414019a1e3132a36f1cd34c47c0304d0`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aca98b33c3bee0feb6b29b68834d6f28bb08475f182b1c7e48bc379d359a3338`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5494a8da0064865b880d0705be3aed013d24f2fdf3e4c8a6175ca27eb3b107d`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb91df7f30b7bfe759f85cbf53ffa5eaebfbc6c6fd7dd95b51e5c24c936791e7`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42cce7c7839a82a970313c1901af264162e4a636c0bed4db90691c6c6bab5726`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b01e8db8356a497ecd6d48177fa8f00be743802448bf6d0b6a90e44c18bf286`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec2c7a489a82d3e425eab9a43efdbd0b24b32ed384d668302e059be33b329b19`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2818542658443e7dad8bc680aa388bd79e0fd421120c053936559a96cf72a77c`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92ba0c3869330cabe85c2f68e09119c285192d53eae55bb9c0f5a14f7b711fa7`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1840e0d75971dece8ea12c22bcceea1b5304056aceb9e625919fa59013b517e9`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59a29aeaad694c25c0b051b7196f0d0155dcd16668e1ccfcbaaf67001d739d15`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69949ef266f839e7a725b91b215dd398ce8253975df15d6e62baef75ba2a70ae`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c65f726afd29f0eee9ada7e4a36252a203a30a720bc17715baf4524ec1a88d6d`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8d8f0f4c385fa43e761f295582a741216be85ba9c03a1aebfad4d3ca15d9624`.

The pinned iterator keeps the matched separator in each fragment and uses a full slice expression to cap the fragment's capacity. The Lean model proves the cap and shows that the first match retains its separator while an immediate stop preserves captured input. The comparison checks the pinned single-use iterator's observed reinvocation behavior. Direct mutation through aliases remains outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/bytes/iter.go#L36-L77)

The direct darwin/arm64 comparison passed 4,088 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. It checked exact bytes and capacities, early stops, and whether an append affected source or spare backing bytes. Run `go run difftest/bytes/split-after-seq/check.go` after building the registered executable.

The independent control passed six fixtures, including empty separators and malformed UTF-8. Allowing append through an uncapped fragment failed five fixtures. Omitting the matched separators failed three. Run `go run coverage/packages/bytes/controls/SplitAfterSeq/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
