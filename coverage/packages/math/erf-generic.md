# Independent review of `math.erf`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Erf.lean) · [Comparison](../../../difftest/math/erf/check.go)

Evidence SHA-256: `12fc76c5887b9f430ac8e0ec476bfb38b67df671a159a118407b60e5ec7c997a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d54f1de143941d292b9cf162c993033644f445ce0b26757c93e668747d3b0562`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `026b5ada98e8876d0ad511db3a36a75afbaf712990beb9fe189f95d0cfbadabe`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e21d78f7cc5f17587a004bc6fedf69afad3ea1c04d53b4c5efc1fd2bf7166d5a`.

I independently replayed 90 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The limits and independently measured reference differences in the existing review still apply. Previous digest `5d966358d666f0aac31c2aa803e0e35e2f53520dc7a00871e6e5a57f02e96df2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99e69d6a6cec7a9f63b8b8bafc8c731e3024e38177699bb12a128374b18fda86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `375bf67d77df65e047ae1b9c66b5c9a533ac18ebc8c71ec8179a56c4f3c797ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75a96343482dec661f557decadb2a547f25bf09e14fbeafd525f178b382688ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afd5745c8de2e4be2a8b70026bd2460fcc4afc507803241b9967a66f45b0fdc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cede6f2486d21f8331e57babe3dc6ccf3b8b5ebac2c33b5136289ea8b34f40a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b396c09fac2a862648a642e7c5ec55965728a8a4ba53b157a20caa079680c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e3d925e6b30c871ce71a0c6c7dc9775868e100ebd38970911d8ee58c30c3356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07bf3b6e5032705f9c747aae327513efc874d72b01a1e1577ab8d63dd8a4f36e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77d0ba8a412ec908a1a5f6331c16b5518c2a1ea1420ed24dfa6d7a8981d6765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7089ec12511b7126f8b9a6be75eac88b8f4c968632140dae2d2b4c1b9a5847d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `248ed3ea2db2d46ec7250c4a007aae078897752b75a2b98235c774bd0eb151c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2052abc12f911966042a72e276d0898f498ae1b15955812500f5228f5070ff3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69c5b8025aa3215bf4df3950474c3c226e40c555f5224e1d10545407f85eeb91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7356ea493e084c143f78c69348ea3d4a115a4baebcefffbefae7794f568d1de8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46c503f79f283dfc52a195108bb0fb22a7aa7c1c1eeef520a18ee1869c8d2339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47681c9bb96b12a985cca182b74087435e90a353da2c5d56c69d2da0ea60e55f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dc2976302b1e23e2e79525ab5099cacf639916937e819495504a106a0f65f2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f54125c292836d5994d32540b09777a89fa6da253e579fd9ee1d1a7d506881e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39234df88056e6e539f724898f5e4d4acd37fde6f1eebcbb374c93ec8cee5399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95be7f15f1dd352e4917302de39d16584de681fb508480d3c553f96cee7efc80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e016a037ca067659efe6eb00c30ebb17575eb13b9a69c643316988ee2bb1852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f7d59437b0c1e50dcd09b1a74a7210be119e73dd4ab052abb3b4f3d8d82e9cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d76de74b675e408d0de780a80f72fa8f10d954d57e4628a0baec14c90df1392b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f101f0261b4cf9683c29d7b622073f63b187f6b73165a4ee13cdf7447f1e4160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `070f0517718794092effa8bd0b38480ef102fb4ec443202b61bb143b645adff8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f707630f1d07bc9939bb645deebf258c7ca08a3cb9f46778552db123c663772d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c5c0d52629bd34ed0f56775dc3ecf41b9e0b76ff15052a0fb602124d1c8865e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7456136ebeda8709829186fa82a429ef8cd7d200de4a1ed31c28809724cd16a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beadd71726bd549e73d8664556fe9233e41c7ea564990d43c407ca8c55dc0ae9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b51eff6329afa58b8e81a5b5e748425a2ad016f5be6e54a5afd6aa0afb3a370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c41bbbf92d0a22ce79133bdf2fbd25561fa6ff9226e6c362e057539b2d4f6b19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74b5b842f0b6bce6ecf01e720482c58e17be43b5c77b697ea760a664d4159e04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21c39e2d642ba81336c9d623f5e62625de9e96a802542f73045b72b0a94c5c6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75600a40a5f0675dbfc9a1873436dabaf631c3666040993af797875f5fb0a5a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22908e136aaf08b7fd627573d5514de94a7bda02541cf02673950ca88b220b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7930af90d9a095fb3189cdc7428074f61041ac6c8c1be82679ad28595e5535a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6502f1c4ab12fc179fc9e88e37412ad2bdd7068f9bdd34cdbea73067950cb55b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b5c31f7b40c43142bb547285f212bb8ea1857c98da44b2d9211237a6eec2fb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b155316590f13653969b7f45d4bf1a43a711fb936b8e8cb15ab78fa65d71c1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a57b562c223a89412108adc0b82dc31de366a1e830f816b2702b8076655ff4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ba9dcd35a2e7f035e301552910feee1354424dd25f1414bb4c234dacf5baae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f36f8a7c106838ac0fe26ca77df2e5074ba0618e44331623318366382f44727b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3578ecc70c2a647cb8f451506f797eac81c2f9a9630443faf21ad88b2611ef90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75d42306c17830623ec35f8b2f995cfe84e051bf4ee92b245aa4f0e401e4e705`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ecb43fa4436febfdd27463189c69cd29f7276f01267348a9dc186e01d02c99a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17977c915f199ff9f9c3f97907460076415d98f642e1d71214af2fe37223f335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ffd6a6a0bec6b033a3bc24e2d697b4c0f8abd4bd7aee8e66e9f04e1cd5e1de2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `615e0fade1d0e0a6a7dbbf4a885d58620637431791be280f4c06b60866223098`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be06011821fa4d114ee622055eb9842330370ddc1fcdd51c47a46778338996d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `685e1932f5353feb1e3dce3d977e1afe08a69f002a02d5012d447c0573b30e45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee177f2067062afc7503a5ad98358cc74fae7c454f337e24b2b7d1e6e6b9c31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cd6ad770ce4624f7daba4292d717be1c323a6bc3ef98ea9e62063f59e7aecb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9c6ac71d23f61361d8d691a7632acc75496025ed841814367b8a675390d7bc3`.

I compared the private pinned Go implementation with the Lean model. The model preserves signed zero, maps infinities to signed one, and classifies NaNs. It reproduces the very-tiny scaled expression, both central rational approximations, and the tail's coefficient switch and two rounded exponential calls.

The darwin/arm64 same-package replay passed 90 boundaries and 60,000 words from seeds 17, 2718 and 65537. The largest distance to the registered numerical reference was one binary64 step. The independent control checked 44 exact native observations and 220 Lean profile rows using separately calculated 384-bit reference words. It distinguishes the scaled subnormal probes, an early saturation threshold, and cancellation from using `1 - Erfc(x)`, with four, twelve and fifteen failed fixtures respectively.

At input word `0x3ff6c2d5940ad8fb`, the simulated split and fused amd64 Exp paths differ by one output step and agree with the independent reference tolerance. Native amd64 and s390x remain unverified locally.

```sh
make verify TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/math/erf/review-generic
```

[Model](../../../lean/GoLean/Math/Erf.lean) · [Comparison](../../../difftest/math/erf/check.go) · [Independent control](../../../difftest/math/erf/review-generic/main.go)
