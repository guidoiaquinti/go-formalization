# Independent review of `math.archExpm1`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/ArchStubs.lean) · [Comparison](../../../difftest/math/arch-stubs/check.go)

Evidence SHA-256: `b2cfd56dccd4c0a27a868037f4575484e5731c15b59c8ba6f7baba8df7ff2097`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `591ed145dc174e9b38ec40b79fbb2e958f72df8380aabfda1851a549281882d4`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `99b82d871b64272a6db3797f599faff36713e5e722249e86aed726f25a2cb9bb`.

I independently replayed 24 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `b4d55802678d4c8ade7eb652aa1cbd84ec4b0ccd13de0125836d8f4206dfc1f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb06dde55eaa414bd2a17bff9b48970513738e850bc1b2539a9b74d42416b12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `446c20c660d1079b44fd0eb7e211d5efba1ce47d69ecffc31ac426ba9ae5aa65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77d801e4db5f1fc560b5fd312aff25eb7b7bc1465326ec9441a09b65eb8f3f7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `695e751ab174fd8042bbfe3c4265a2bc96c5bd2bae1f83f5851efca2ec19fcef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c74bfbbefc8a59fa9edeb0fe82e9e218a3851019af16a8c985fcf12f5a725774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39fd366df420e501393f1fc8ec347f297b166b22ea2190a28fcef5004642528a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `897536564f2f7e41e95ddabadf59215583af500f5961a4696a34f93f3e0b07fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68e8e88d5a94d0274c08760ec2ade0799f870aa0ced4a9228ef5aa07e471d8be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51e4baef21fff907458f5c8407f9e04ed447731cb68d57a1cac974fceb15d317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd1e90d2bda10bf9ef780e055519db7399d19fc54c947ee3ba8c71d35cd1e41c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ef8550d0afca056029a7d55bb841aed3cd7186f1b6b0ea42ec115db44864cbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc19743d196d95ccabd17acb35ed0b576e95649f1a7595e3af54f25f667b7540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474985a7684ade73a05a30ef193c5e18e6fcb551f576d585228d0ba395718ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2d5d2e342ee1c383f1487db05abf124620c02107477160fb1b42176dbe9633f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2f56002dd6075bc63303fd34d74d1c1f8e41ee4b6c40ee3ec1651a84a42c5b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1933ede1f05bc3e4854df57dec11f036f0a515f33528561e92ab25a697eacfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbc6128d4be0cc7ee27d34410e6f35b4926b5fd1d9a4ab27f673cc8c8e645269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `576a1ba968c0370029f12c4bc8f354da036f3309442e7638be0425924df8e2f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a38bdcc73c477a9c504421be6e8c84d3389109fde18b6fcf8b9868d20af927a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a4d5b5ed615e345ec17fb78018d4e3656e961e5aebd20f968c3c361cb54848a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7813cb5806ad79f154a10a581da5c128f69fc34cf48d258b0c1c99e12c10152`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95865cc63dbbbda93cda337596cfcfb9956ba5aa6f2f7b99b8e6b09a1418ef81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0ffdfa4a42b1a114bf5d9fece5f91b0408b860df981fef54d01cb99215d6d42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f7a7eb3d282b84c73ddff6d85b5542ca9e32354df74a0b1607186c26d213c7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b59b2d8026c9ce74275e7d039e27e670adeac9f632b890cbd13ba5b9a207817d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb87fbbfe8947c10b7cb3d8cd54ed4786ca143073648cc208f79339f2c186ac7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fd16f76bbd91afe4624d02e50a4a2956f582119afce142adb58b9e5d403f4ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df1e8bb781cdf3209d26dd3293a2eb952a0857cbc3ef57e30dafec4893a887a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfc91cf8401dfa86334382300a9e49ac198ade511b85cd859141718186c3e45e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa71bf08f9d7c155f14eeb3015ac94d3a0ca45c5a69dda4be440ae7178d15b7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c236bfd996cd02b870c478e1baf5cbfa4bee6f314be382ee08281fd143edec6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162c75f787e1c3b9add85929afaf8ff5ba7cb05f7ee8c7e20eb85915090d7b7a`.

I checked the pinned Go 1.27.0 declaration, its availability constant and
the non-s390x build constraint. The function body unconditionally panics
with the Go string `not implemented`. The shared independent control
parses the actual pinned source and checks five operand rows plus the
excluded s390x profile for each of the 25 declarations.

The author invoked the exact private symbol with a same-package Go
bridge and checked the panic value and availability flag on darwin/arm64.
Each declaration received operand boundary cases and 60,000 seeded
cases using 17, 2718 and 65537. All 1,503,048 comparisons passed across
the batch. Native non-arm64 ports and the s390x implementations remain
outside the reviewed observations.
