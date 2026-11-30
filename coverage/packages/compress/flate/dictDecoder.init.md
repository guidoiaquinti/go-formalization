# Independent review of `compress/flate.dictDecoder.init`

**Verdict: FAITHFUL**

The pinned source resets stale cursor and full state, retains the old slice storage whenever its capacity suffices, and sizes the visible slice before copying. An oversized preset contributes its final fitting bytes. A short preset leaves the unfilled part of reused backing intact, and fresh backing is zero-filled outside the copied bytes. The reader and writer positions are equal. Both reset to zero with full set when the copied size fills the visible window, including when that size is zero.

The exact author scope is a nonnil decoder with valid prior geometry, feasible nonnegative sizes, and a disjoint preset. The native overlay inspects the complete old and new backing and compares allocation identity for nonempty storage. At zero capacity it distinguishes nil from nonnil views and abstracts identity between distinct zero-capacity allocations. The Lean theorems check zero-size state and cursor equality. The scoped audit found only permitted axiom dependencies.

Pinned Go 1.27.0 and Lean passed 900 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal controls passed on both implementations. Taking the preset prefix instead of its suffix disagrees on 2 cases. Basing reuse on visible length disagrees on 2, and suppressing the full flag at size zero disagrees on 3.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/dictionary-init/review
```

Evidence SHA-256: `208d72f22e7a3d421ef3fb58cf4ab6ba02b622cfab7eaed2f0418252b674e6cd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ef3b50cac4f4ed9c3e7bcffd5db0958efff8cc967e3f5c3efa43b0038a3f2e41`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f2ef25bf3034306a761205422972d9b5ce7c716bf9778b12780c9a67e02818a9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e00481cee5ec60cb930f278b75a41d45d2f10e4615b5b627ffff63dd964e57ab`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cbf17900890a09e2e5538da1b2700a046c92ea7c5c6b2358f18605f6c3d55315`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bca204817262b4cc2ea9218913fce0533a175c2cfbda31212528451a9b396ebd`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b7ac58a4d901d2e9455a4478d0d4f012a5efccf0546c0ce28607f9927b193621`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `633a47182f32fa70545ef29aa7bf1c01bc4f845e08b4f033603287605cf62e4e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `99a650b1e6c880c5c82e934a48913a859c06027da453243cc9b8641736f9a262`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `8411bc3d2f3e946d2a9abde0a1048a2c2ab0b4d585fbca7ddd2b6840c765e325`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cf3a6bdc26a4d4387e22c8449de063890a25f3dfaa184a1285f3475ff258d19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f1fa80b1e6dfa1bf411a073e8ff273d202cb9911c6019cab64ce4a4c071aa01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `242280b7c498e29672ff0cb1fda792a8816c7c27577bc666020af6a96256500d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b2d21bfb05b0c28a335581b5cd70cb7930281d2518c1caaf1c1a6208b55c2a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a18aff0eb020ec8df8af07f013f5f5980fc3a2322cfe229397a4e30427f66943`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc40f23968d0f86607e05ffc231c5a45be32cfb8e6ae23579fe91fd6225f33ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c84773221773efd71daefff33ad958622368dfaf96573ef9ea5431edcec64e70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c37976e5d9eee7b80732f1c15517c47d5e955eb7c18dbdf0b889f3bef8c1811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e9cdb4ece545555f8d20d847692e5704901e5b9f981754b25a7075656eb72ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7d541c504a6df48213aeda1fd8cf3aaa4413f2b381133a2a303683bfe3ed14a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e62533cba2e5c533a6b3d01da2c2920dd3f67a303a535f9d1bbd6d997e91d73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `822d5c961cc3df5939fcc5e2ba096f70ce687f20bc78c2d51d80bc51731753de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c31132b6a21cac451c82ee31eb267b82e7237b1218a1fd3db5ba238ab3293be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `499182c3371c0fb991baba2ae172383b23cb36a094da836c2154d08abc5e70b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aa451423a0e45b6e329ba266501b280b343be4f3a37dccda80c56b949755bac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01776c10d8a488f67e5e20a9454b77bd38a10fc79e6bebf54aecb1360a8056c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `826c45b7a25df686070d6896ae565479cf42b2d70e8e8b4828515086802b3e69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72607028daddcd563d92ebc0783522087f85ae29e96df9dfe07159ad5b6f9669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa572899f5086dcd0fd2f55e3ad0e798a641641bab14a1adaf4d9b8c604f8097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51cc06f38724b588c7fc5605b11dac2fa3aeb4931d200337f2b9a1395507925a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fa416f74107f3276df1cc2135eb3231e54fbd880f3a5901fe3c367da68c7aa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c5353c0dcf67bda40fc5e3865609049b6cd92e365c6babdcb355be23c2a97db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c76a42c8a233621d5cdb95ac5492e0ace3120b15a972d97edf15d2cbf036f19f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fdb9b8154df3fb505018308aa5e35a101bc4549a07c1b4620535c1a284a4470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `940b8cce7bf39e5318cd90f267e1080e1ce7eb0118b07c15083fb105c6621c3f`.
