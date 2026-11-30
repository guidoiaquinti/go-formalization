# Independent review of `math/big.Rat.SetInt`

**Verdict: FAITHFUL**

Reviewed author commit `352c8ce` against pinned Go 1.27.0. The result retains its integral value when the independent source integer is later modified.

Pinned Go, Lean and the Euclidean reduction oracle matched 4,056 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Four independent fixtures rejected eight incorrect results. The scope uses canonical inputs and separate receiver and operand storage. Native checks exercise receiver identity and copying. Limb layout and allocator behavior are outside scope.

Run the [reviewer control](../../../../difftest/math/big/rat-construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-construct/review`.

Evidence SHA-256: `8f84a903654b7b295ffca7f0b045addb709af8f63a7e8c2496fd4ba953d19c3a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `548f09a10d763f0030802be8af1bfa0902503b6415c83e43ad89abbb6a6047cb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `08e27d3ea42762d4d4cb9f585d85fb77ebd3f8af21938299592729b2fa345d07`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f504bdbc1c71ce0a8b0d3ce72a92c535f3612650cd42f4741ea2adf4c32e6216`.

I independently replayed 4,056 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `08536b64a8326efa1a38580f4fbbd03b0b9057843c2f66d4026197ef0a40f4fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09f36086391b1be9121c6a40d326babfb4f690131d9a4547aa1768f7599cace7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `999ffcea01f9fcfc9fb2141c6faa038ba59f894aa09f51e67dccba49fc33244a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eba4cad584702ba1b0755c3f19707f37da418f1212a5a9f9005649e1d009001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdd2142087ce8639bef3b34b5660a30d99be2a2e3f029572e4a3720658d5ee90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77617a814628b414a4b1592850e339ea6ab18f043daa7b1b19074e3a2baf23f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e82f7b207bef47db7b309e57f476a1f0c7fcb8f079189f9f8784296a6748aa6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e89f848974389576ac13058c399f52c26d9604ee612b7944b25e3abf01e674b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `434018e9a9f2211c0f9a973c6a6219c6a0fd82532239bc5c36cc61df64d6db0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f7d68087cea20adccdde4301ed1aeb3f3596c43e9674ae920d2ae3ad2346496`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1684ce80c7c028eeefe3d29ff624db787ff875be57a45a6beea32a6269f2abe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `212cd5cb0ef59b90dd122398173e1fc975c3f189c1ca44b9a8e0d9fc2456e8e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf5736429533db9b0ae6cf94ad5aef7b1a66726773ddd62153001e7e24151362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dd61bd4ac30b6da7b62cc9ce001e1004b9c9ac2b52c4b35e06ca2369da29cd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `856df40e0af3aab2fd40c097ca41dccaf73655e1ad056126875be874261fe732`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b1bce669bc8562cf1c3fc802ba67b023c0162b71d9bda2c0c9e9a14145cbbc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5095dae92e1f0ca4f72b1ff2d0d935791c395b9958eb9883f94b46936c407b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28384202818782267015f9f4e5233629f8d22daaa610d18fc69e229d8a5f615d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4158720dbea48722d8cea1e3f8c006a259542ba372e659601c44daeeabcfc3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1749c02b77e7f46032ab819c426b87c63cd1438e9d5bdea2913ef9e5aa0ebf1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb73977bf478251eed3174835bdb0de0db5b115ba2af3317be13a3ab5defea20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b90e5b578661860b26ad02fc739c64467680b07aa1c9335c6dfb12ced6f2ba71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22d15d362e41bdc7bb6dcdee020221b042d040bd7de3babb6384ffe0dedd8506`.
