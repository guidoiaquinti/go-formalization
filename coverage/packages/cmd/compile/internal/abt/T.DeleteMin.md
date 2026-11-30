# Independent review of `cmd/compile/internal/abt.T.DeleteMin`

**Verdict: FAITHFUL**

Pinned DeleteMin returns the sentinel and nil for empty trees. Its populated branch removes the least entry and updates size. The fixtures reject selecting the maximum on two rows.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the map oracle on 2,880 fixed and 60,000 generated rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures check empty trees, present and missing keys, replacement by a nil payload, reordered insertion, and repeated exhaustion. The model covers valid initialized trees through their normalized entries and opaque payload identities. Private AVL geometry and concurrent use are outside scope. The scoped kernel axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/abt/state/review
```

Evidence SHA-256: `7a6fb081b330eee8172289d46a63644f094b25f0a9017529dc33c1c847ca00b1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9367991f71a501bde4ec043702f4269bf9a53745c4a9df2a4398127bd80b4295`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5e3353629482b4064441fef3bff0680ccf1af75d63ef5a5cc77ed7b172885d24`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b7d756e752d40ae77ed9135b4c2f93650a00a2b5e1f878cefce657416551d943`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `723d5917ca60c6adc5b15038e4f34d123509db7bfda99c16ad1139d21793b56a`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9621078aade77841c1cfd1b3ce7f49ac6e862d8a05fd8e45e9d7bceabbe9d503`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7a9cf40dbd74b28c3f753602514b453b777392a991b94aa33cd9d48baebbf604`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cb6dff4df6d9aa25f30c4853fe74201120fdf238c9ae90146b7fcc8a53f2b8a1`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f5c3fe79ad798eb7fb2585d9651158f32615cfb86dc58e3343856a29361d231e`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `f4e494f97a2ecc4a6422a30c74841184c0de0286ad23d8f70478ba9d1b7c6e2c`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f844d80872aebb18ac1c8bab9913669812946cf07283ef866e42df570d5719ff`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `339075618fdb995255cef43606d95000beb5d3f3e418be610497b65a0578ee86`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `51575de92c1c2aec30d7a7e27dfe1220cf2aaf73da974c42297aeb9dd81a7e3f`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `2f3439a76a14ecfca08a220b33210259c0191eef927ddd52342b9466397061ff`.

The empty tree returns the sentinel and nil. For a nonempty tree Go removes the minimum and returns its exact payload, which is the first ordered entry in Lean.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 2,880 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed cases and rejected each of 8 mutants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdc9fcbdb00c9e00a1532f4b39868b462bd68e83818ba0e2a28d043ad2987224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c33b55085f56c8f2331c524f25436b0bd55a268409de6491475797cce57700b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `824627eaa0964284823541f7d2993eee089a04c5461a8a88651425d299b16210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df61ef7207cba952bdf0d16128a8152cbd7729298a8aed8e030edfc66ff146a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c614247a31e3e4bb990f98c7a1bf2940235ae5f2c1b165953b26ee9afc53132`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2d05b0175bb90a6ffd69b3f249ae5670e03d4205b21341f82da26e184248244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `011f856e0144bfd097e0ee5221630187748e42ccb99e62fbd8ce701aede7dce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28d52792044bd51239cd056e20aed5fcea3e30d2ff94abe59c5af9367f63aa6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dba7c8aa3b194432fdf225cbcaf3abfb57b6719cf1bff89a5a6a48daaaa649a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f78c43317c27f24a2afb76445e5297dad0350bd49742d686e425f07433357a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8312bd0f90fe300ff798db4f4feb587a1b2ffa7db0aebbc86a492d228cb7b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc523b2dd987d17ec6f27d23df92d9132c945746250872bce606bdfc8ebe738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90ce08ffdfd2c994a0951e158a4fbb43cb3b901098056925bb85c1038d4be8b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90d67ca5899a39ad1f4028e24a8463d50df4f246a160815f90bdfff97be97977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104a8355e8201640b01083840b1273d63f9d8c1133474a7c24770adb07b539af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bb6240bc60f89e64d951a88a5a44759a4723d20018c17e324abffd3636a043b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e29ee18383885028efde04377db8d6ee7bc1cad4d8d432c0434acbbf150f4c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98de72c9f0d7c5a89a13775cf3d7929c7a63792ad8a5861f4026ea023e5018a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85edd8481423ede224ada7f631b537749edf0e082a7df84b376d666d1cd2b78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46d101707f6ac7c0f8cf9c7168d640e283ec888ee7c083f5d725fbc79f4434c9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
