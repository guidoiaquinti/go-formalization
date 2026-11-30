# Independent review of `math/big.Rat.Sign`

**Verdict: FAITHFUL**

Reviewed author commit `352c8ce` against pinned Go 1.27.0. The independent cases distinguish a negative reduced fraction, positive fractions and an uninitialized zero.

Pinned Go, Lean and the Euclidean reduction oracle matched 4,056 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Four independent fixtures rejected eight incorrect results. The scope uses canonical inputs and separate receiver and operand storage. Native checks exercise receiver identity and copying. Limb layout and allocator behavior are outside scope.

Run the [reviewer control](../../../../difftest/math/big/rat-construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-construct/review`.

Evidence SHA-256: `5bd6a272ba6f464ab1f168fc4e718f754560f95f7163ec9d060d38136b579d7e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `052368fb407418698548fd3d161a45daba53e3c2382fc42637573aa1d8bc2133`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `703326804b6a5510b4538490e962786f93792f639042eadd1a7e3aa2b77b3cb0`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cff878ad152d45c9534df2c16ec216987a73a0b28100f3ceec683cc6cf4b61bb`.

I independently replayed 4,056 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `bf19e1c84881f122208b79b2af63ef7f0ac5b1973181b270632b9257325b3c87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14e840a23fd2a86ea9d1ee7cdf5a950ca1631e26b1c29038058bf57fedb8c0fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebed6b7aea2ee42c36a6d34f641ea92d53650b048fa1a884fc5ee4bb4aea5d03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7446ee22fb710e700de70974d80c3284f786cc88aa43302350c000d5f2cc5a0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `188adf85366f35713f585b68da1cd68502ed03485ee46a79e495dfe1ac5b6f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b893d4c9aebc04703247834b55a937734a10615fcec07ab9dd2c5a20561a88b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `858db6f50b947fc3302b463beb0c0397915abd0e36b3b5f6c2b56b86fdb747e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c533c0a7bfe589a557dc14b50cb1f0494f22e60494e62581dbec08bc26950817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ba156ce8a9ed733301a306a0f4caa6b525c4ebc5591d45913c99b642ca6e370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ba7df0f2281955a5b3e9eea681cb522c6b5b3bfb9e96cf5d59700760fbc0b3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cda907d270c4ca75c0c9b7874232092465af2e8f656e96e90724f9b903b8b45b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69c9ac8099ee03a436ebe0b0877c18e4ab1ef74583852c59910b6080e081a31c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27cc3d04c0dd9aa6fdd90f4e8d8017cc292af1dcfd35d16e9de5622abaaabdc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29e77791cd9ea16a2978bc850990f80ab161a51e06b0d8f05c7cddb46bdd3a0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d57cf78d13762306ade246c2d12cf087427c1842eb218b25f4ca0bf36e2f8ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50b8367d2816c5afdce36ac84de1d04f99e9973501ac07e04cf6ca5c324abaf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a2ece438ecd16d10d1e97c9797915fc055adf1d7d2533680c8d8477754be238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7885d69cf480982d2dcd5cb3de9fcc07a634fefa7d574b714e861ffdc66abc87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2d5dd3dd0eb98a694f04b5ea6d1344417259a67ed832ed68ccf4ff7d6508e09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efb57b2f15e0689e7d36a0e90d163137fd04bf97d5b9b7e5f6d0e707055fa4ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9c3de6742439accf2ae41c5e9c264b5a26d8018981acf962b3ae2d5107cec86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b25cd098f6ef825996d74f274b18e5e191acfe2642472d444c8120d79fb886b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7382ec57df586f92d4631d46310a4705536314e07e8036141722bfe263d76b0`.
