# Independent review of `cmd/compile/internal/logopt.NewLoggedOpt`

**Verdict: FAITHFUL**

Reviewed author commit `802f1d9` against pinned Go 1.27.0. The literal pass contains spaces, a tab, and a malformed byte. Spaces become underscores, including both adjacent spaces, and the other bytes stay intact. The native observer also checks separate result pointers and shared argument backing. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject ten incorrect observations. The native source positions use two known files with no inlining.

Run the [reviewer control](../../../../../../difftest/cmd/compile/logopt-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/logopt-metadata/review`.
Evidence SHA-256: `bfb5271fe06029232eb431a8e1e745e0e74619536ccd3cad143470229b113723`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `95700e0be3e7457b572c8de23498621955a052c2cbf07e5dce827a7fa85abfa8`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9a5ef04f6b013e2e8b57b67bddba63df268203d633631e77e922a743e53934ea`.

I independently replayed 4,096 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `86349deac12d7a6870c205e1c9b17f361a08b2669aaddf607844aea381f92ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e7e8a6529173a9a8d604b949b4707838c5a089c8e64b8e344a0cf05b9ab6e57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0688d11411369099b2e38b2a645003aca2530882412a7aa3bb691d26f7ed8a86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69160aef408a991910b97933687d8cd07fb48ae73bc36e2b03937240f6a0c466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc354afe51577e04f851ce8bdd44f99b1a1c425f6e0c29a95426a1c785eadcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14e07907b3d38fa0d15c2d3bf0def2351764aa3cc2388789a3ff15c6a22bba17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91916f908a535a8138bb03f4e8d9aac8570b9e93edfe875ca7819706ea5c13ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b425269680e3e702ed6154148b9588937b66812c53fd0766b62aa59939ebc96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1674e4c51d81bfa99ddf9f50e01540894fb2500c5bd5b04e364c78fd95225e64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a88332d6566c6622e7680368d68be6ff0afcf635beccf66ff5c00de0073562d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b925ba2242715bc27ba0c7c9d0b89ef9bfba942abd606558e45865ac5d56d17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c603b715095b4fe1139c03e05776e63be50ef40072758143cb0a0617c482d4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd2747d8b7d77d89fc47daab44c9e41bfbd01e010b3bf8e8cbb0219adeb578c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbb87b99f94fcc6dc58610a39e0baccb57758f143ccbf5ca3981b134a8504d04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b2d112e7b75deaaaacfe34cb86c5ab36aa831bfc776cef7a6c6c032e18be078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `262695c0a06fc9a44b329acf40a3e63bac3a1ab27f9f4f275f7bfc2695dd470b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07a9914db4914c25e06933b705d28f5d791f6e04ecd9bb80c3ddb8fa8cbaf7eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0bff8695a8935245728d702df0746dadc920c5921b97032a3abe0c5b7a3e877`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1960d5bba2eedc15072684887d336023ccce44613c5c39c7eb536f96e4c70360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a976a140aaac87fef683ab3ce84d1cd9cefb64b9f10ec56f949fb2cecc856f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd25e8c3510c34d4f16cf47d87e640601e7b5f62e946c962e48e5a0d22bbdc2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf6bc8040d8baddbc87a5d83519119b03bde54d6dd20d132736662024c78e8c`.
