# Independent review of `cmd/compile/internal/abt.T.Iterator`

**Verdict: FAITHFUL**

Pinned Iterator starts with the leftmost path and enumerates by ascending signed key. The model starts from the full normalized sequence. The fixtures reject a cursor created empty on two rows.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the map oracle on 2,880 fixed and 60,000 generated rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures check empty trees, present and missing keys, replacement by a nil payload, reordered insertion, and repeated exhaustion. The model covers valid initialized trees through their normalized entries and opaque payload identities. Private AVL geometry and concurrent use are outside scope. The scoped kernel axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/abt/state/review
```

Evidence SHA-256: `326bc830360b56f2bb5652a96cfbda6e60d7322a13b1e59ec7b7e3c8fa6800da`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `be7a8904d82199a5b7611199e776ce6debe918bf45741664bbbd6e1e6a5887c8`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `46bbe9fc3792434aa23068521ef51197f3ea199f7eac4f1ca1597807a1cc3da4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c7cfcfea3883756a613cee7821134938b493df9c41456f3bf8082a65ed869e99`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0ac0c0d2261c2ad39b03839ff4e53dc81416a5a5c5bbad6dc91d631f147c2d27`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d600b2f15fc24b27dadb633008f2c64c64f23f6cce411a5b3feb494b292dbdf2`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `59c7706dbaff397c0ef892c9859d5bf600bd8c1ef12bc46df01c6a833d026924`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `688afad97f6bbf6da9f10af664a35dfeaa97c0a419e4d4dbb60e94b20f935299`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4f4bbbb894f5a289ddedf4266a66e196aaae57324039f90dfd0c5d2b74b89a2d`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `fc02867eb0e2f369db49e1612d05807056bb95373bb32830fc54d9114bf62a66`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `027916e92d13917db910b8899644e1716637d0280d4a5c9f38777f9ee71290c1`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b75f363de89e77c946ec1d9807f460757ebc8721cf5e41b11a717dd93d839570`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `b0f6325a9ce0ad12adbb093ccb6379e72ba79da9afe058bc76102f89262c7219`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `5f4141a0504c06c69674f62bdba694c6272ba37c4aac34a6988c69e0e92fbf57`.

The Go iterator starts with the left spine of the root. The Lean model uses the corresponding remaining ascending entries. The native replay observes every emitted key and payload.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 2,880 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed cases and rejected each of 8 mutants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1388eaa833f9f2a24ef45160ecc83c0ada33b094ac4fc0ce631a9f9d34c0f0c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc6c8562306e0476575db4bbfd13979964e9cc08bcc83eac6002f51e5bfc2d8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4239c403db0c9afd073ec9a4c3f56ccd36f3f0e0e5ec2464525b3beef75e53db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebc45a33bc04d591cb4b4ab13f4247dd46debc3b5b5b1ebd294510c23b25fc29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11ee2fc1719ee7cdcf7dd131dbac119aeb260760d84c7cc19df7c319676147f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2f248643c5afb710e8c9f5aa012a88339c6da7b912307c70606f6d5a2f45b7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15d040151728a4d7000e3482b88d6fb67af6793a4bbbeaab8b3125edf8794d1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b03a1107640d4836947067887ba8211b5d593ba351be5c1a09dd15c190fe7844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a91edaf670c79b973290994ba3aae0e0f8e2b60a596655a4dc0088d34e20cf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c84c4b340807709de20b701a6a1d03c72430f4e184d9c942c3c28bd9609c5d92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b57def5c940cddfe87463c3bd8ae1ad50f2b2e326014c1efd55c9c5766260cc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8c300e0678a7499e860dd7e5bbeed6d53fc3a38eed70f2c5696c9f1707f54fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaa01f91e5df409bcacee02b13f4628cab2dbc558559ba04965592f7337fbb20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b664637fb25d779edd8ea1b4deb3d181942a845325934ddde1aedbebc3b1061e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2929622f51d2c69d2458caa23e3695dd30078c6e2e90cda3e81bd42ea551f47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ae4ac30c9aeb9751db89151decd57b5827e77fb639e04f2915b3094bf88cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b094f20393dde912a4eca2ebb4dcf053dad7ab82f16691bf0bf3899c9d19ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d88696d6c7572284e8f8e869788ead1a68719ef312143baea5be646830d2d7e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96fc08b42f73f2cee7e4a36a1c0ab2b43e82d6ea2703d9569702832f8b62fd09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8828faf3026732a13445e89bbb5ca93f89ff2604b42b02b9c55fcd7b0c1bcc11`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
