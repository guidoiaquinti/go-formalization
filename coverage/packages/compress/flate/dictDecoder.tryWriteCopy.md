# Independent review of `compress/flate.dictDecoder.tryWriteCopy`

**Verdict: FAITHFUL**

The fast method checks for source wrap and insufficient visible output space before copying. Both rejection theorems establish exact state preservation. A nonwrapping request that fits the visible window uses forward overlapping copies and advances by the full request. The controls check the exact fit and a too-long request with spare backing.

The scope is nonnil decoder state with legal ordered cursors and positive distances within available history. Counts are nonnegative and feasible without native int overflow. The pinned Go overlay and Lean observe counts, cursors, full flags, and complete backing including bytes beyond the visible window. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 7,644 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal controls passed. Reading only the initial backing during overlap disagrees on 3 cases. Letting a wrapped request perform the ordinary copy in the fast method disagrees on 3, and letting a nonfitting request truncate in the fast method disagrees on 1.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/dictionary-copy/review
```

Evidence SHA-256: `74ba69f8ea37828c7545f2e8b0cdcac834b5c090ee1ddf43e97152423d6d49b9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `65ba1c1f08965d9fbd4928a36581274767de40e1422e932380d06f86eb500e14`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `241489b0530d723d83e6083e96dba41cccba9d1daf973ca0433cd04d1218c785`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `23bc4ac090df1d3f26832f8f86aeb34eccc7a592b2f6d16a7d1871f9cc4e503b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `03c4543282f917818efe4f3cd874b7fe20f9c339eef1a6bd96748a4c67707a65`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0da35a077edcc60adae3ac0e7df39f23e1b324d6f6d83a351f7a1726c766dc43`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `23314af84a53bdad37e84ca3581641bacc168c9f43b36161e2cdac5f54fcb5e4`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4057473641966eade12b2c93414cf27443073d016d49d2029c9b5b0bbef7be57`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `00c87f5dc1860f642d837868092228ae12f8e58c5920554af3aed06beecde604`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `978aaa0db11b7dc26bdd8bf08385445650fca3378883ff46bdc36d0a9b56f710`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90fd22c085bd5269322fa1116acd1c6762b947872a47d1defc54f6961ce4b27b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be879ae55a14ce714e0877a7c68ec166c615d7567ebf89f063f0ab60aacb9df3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68c93787706c733a50fb8d539ed0d20e700c6fecf822254994ea1d2cad5302a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa5c15e3622e3507911379da20f28277486c59bfc45b6ff4b7fad710adc088a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8641717769c2fd6889f737fd3812a12d6047d100a6d05e18ac98b25de46c4c91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec4b93834d04552a315b82bb4a9208e68651fae1bf7ecbf9251e546043d7d2f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4854b51b0e52c8cd9fbc6723b66525df26e97165eea9cd36710fb5974dadfd8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `850bbdc1a4e11f2ca8e4c19b12215e59c9cc77afb7f47ae8c31e3c061a1cf1ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe1f1edb7488a2ddb89b19ce7357a47a54d5989970bfabfdfc93aa906f1ec188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7a30edc58143b886e57f25129d50e717c0560391e7280b3733c5541de523505`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34cd8b88c945ddd61aeec702f896f6c2c98014c8901b51705650e60bd23537de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdaa4d4f5eea5a8b5201432a9dbe966f20789238882158d4fdd2025dc22ca795`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2a2c3511b17cb46982a24d97eea9eb7cfbf8d88d85fcbeaaa1d57912ac4b1b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cbbdccf93fcffa63c70b4872b823dc63904da74e8df303e62662b36a9e30a83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f5f891e426d82348e4a3463d05627f963be00aaff93964efce902b6af8ef25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc0170b11fc707791840b86437ffd81679788dc2d11124a85bdaf96b86e9fc1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `164ce79b3f46bc8ab7425ab48ce6443e46d11e50706f4b6b1c67fd3e77b4c036`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43deaa6a8692de64e9d9cb7c3fa1b2a8e1bc1c24c7ab5de363fb082d02f4cb27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a2f6012f38b676aaa2e7499e091390678d2a4e2cc931e1fedee28fa1fd3ae1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `434fa7247061931bfc81094e3d781464e1cb314b97391e48259f89c7ea8ff30c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f30c1ab12823dc33d0a612326b165b31dee7e61762d594509fbf5ac8c180a1c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5166467f24a1d3739189dfddd22c595c7747fda7c662c24e3be77b1c65d4bb6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d6a5f82ccfb72a1f70dd12aece0da199ba604cb1ae296dd2537e11de6087a62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4e6ad0c493cf044cbe6c6112382fb4372e533a57e686d8656cb9cc40488708b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39e86afb8f14b8013b706e7ef66be4571eeb9b17257af1e2f7c72bde044101b9`.
