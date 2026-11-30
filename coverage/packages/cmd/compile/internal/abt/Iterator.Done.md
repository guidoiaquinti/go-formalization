# Independent review of `cmd/compile/internal/abt.Iterator.Done`

**Verdict: FAITHFUL**

Pinned Done tests whether the traversal stack is empty. For the settled cursor this corresponds to the empty suffix in the model. The fixtures reject premature completion on two rows.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the map oracle on 2,880 fixed and 60,000 generated rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures check empty trees, present and missing keys, replacement by a nil payload, reordered insertion, and repeated exhaustion. The model covers valid initialized trees through their normalized entries and opaque payload identities. Private AVL geometry and concurrent use are outside scope. The scoped kernel axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/abt/state/review
```

Evidence SHA-256: `afd9320d8265676465fc9244bd66b331be0cafd2ee50af5f432bc63007695379`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `449cdea6ad9a656dd6087e301c921b4aa4b493f04af0a0ae4d1f43299ef8bbf7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a6dec44805cdd490ca91393bdac48c2dfea63c1f8c385c3ff5233818fc6d08ea`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e2f019dc7372ab7a1eb34e335b0e9062bc25d2f16f4f4c7fd33b2afdcbc49cfc`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f41900101d81839e7f9fbe36196d4a0290560db9edf83c9bacdd6c5ceddd838a`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5dafcd6ca07116a9d5c91ce1a072b9b34998cb4f03b143752edb8a0815b32588`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `42653696860b5b33a896a7b962a6dbd15496d77af3a9d6a0aa990ba1cd7e3beb`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b0d09dc0454bcf19371b540dd42d524bdcc74c44f25dfc1a922a161dcb26641e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ac54d7680f94375da4a18b5878f471e184c2bda97d6f0b29a60228d8959176bb`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `ec58d5651c4c30f36bbd0efe662b4012be7861ca5e5d1db7bb975527aecb0ff1`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `5247428eac4566880729e2905937bc3975c4be21f9dd6c45166bc7803eb3548b`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b004d01942e4642d7657606564053c69cc26a10e06e2d221b3801aefa9a0d1ac`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `3867f7a941aa51903c7b52b09dea0e75d2ebe9e65eeff984125bf061a899b0ae`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `10efecc8690ea0866ea60f5b5793302272bcdefb78c0368d2f7ae708d77beafe`.

Exhaustion in Go is an empty parent stack. On the scoped unchanged tree this agrees with the empty remaining-entry list.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 2,880 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed cases and rejected each of 8 mutants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69935a4210ced956ac340b3854742edd48d5eb7a4b04a516e722e0eb15b61f11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cf2bc8f3eaf2676fbb2b4b34c140cf06da81aba50e0952111c984385598de01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `588f481321791e112a3e383f92dc2827300c5408d0299399fa83740e26ae68cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f953a9ab05063fc06cfed0a250135ca4fdc9e02f46a67016af2d9a2f0f01f2b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `497a7228ba866a7a8d626ab848c2c41209f1899f1e698c8af38cbd58756b9abe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb9ff2528ebe6c577c1a0807ed49dcb0155d86a017ec4bf01e4bc2cc920d7b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6733806fd6f7c9455878bc1d9cd7b09284ed1a55aa58a79a10f25f8dbc31fa8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78f159199690b7527cfbfe9c7fd1c899451329a317f0ae25bd10ed626305f273`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `819ac02197f9a2c08eba8d6bbf73ed67d2ea11f6a7c161eecf38f3b57cecf29d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8abf6255592cd2ea1c6ee3510c106610a9a751fda3ca0183be651495f6d12848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b4fb624172a0908cd676d2320f615076aafc6c8f9e983a58edfb9639518216a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05875169581a6d5d4390691c9d22eccf24a001b1f5170683e20ca3501dae31a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9613747b96669611e238ea27d8f91bacd3334d76af8015bd0653a78474f7a2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232dbaa9db527e1be18629dd3c0defec7b6def84c31934461920e69136587304`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a25164c6c5e5c98dd57f3e193999cc0425c87897031032425e2d6f08ec4404f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55e729942882d169f9b733c6a0b02c08457a66ed63530fd703413ffe6de48b45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9756f6e87726561416d36880ed633afec17cb40275764e24358c4f77491cd9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4007124da53ba37a6a46e29effbc7c02ef8bccc8b162a3a0cb9349691fa92ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3937e3e5782da3e7ed6bc4aa9fa87a0b34a8e336d9c22378609f175eeab0c4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `775cdc5599df61bff749c76cbc2ebdc129e7426e91893f57533dbf6432c9d81b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
