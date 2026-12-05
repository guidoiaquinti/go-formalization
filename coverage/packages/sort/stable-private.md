# Independent review of `sort.stable`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Stable.lean) · [Comparison](../../../difftest/sort/stable/check.go)

Evidence SHA-256: `5fa737c5a51d1732b7ffbb32038408bfa02c2f70af6681262811874becd85569`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `026c6e38f9ade6b7652bfb7f1b5e00f2e85236935d8487f5ae2b30cb7c692d30`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1b2a71143dc9e5326b76e1f29fc94a535e898eec365949755b24e8d1d898ffc4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3adf42efb20eea03500ffbfe0cb7287ed40fe1cb3a4ec6c6f0c66c610075ea74`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ee41d82545fc42bd9a7078dd413d95158534de0c16d64285221a2376fe3d9852`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `48593352d3d085d9b700c07c0a18bad57c07cfbad05ee6f0776b4c5c5d40ca3e`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ce31d68ecf483bffb0c121b4a6d4c47c86ac133356a36b81685dc101aab06707`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `5c822486b89cd1d890698dbecbbf63c601c2942f9f8decde07be4c689f2564d4`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `02ca8e840b19a1854fb990017479e85511bedf855318f2d0318ba4a738045b2f`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `fc0c0950ca7b15fe2e8dff8d53311f99a1f0763db55690464a9a3e99152a9234`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `94a18920975e0d2c44d6dbd3233fbe27046b6fe3a11d971921c84ce90e0c9f37`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e614937004b86214bd7f49d44ee71a0b20d741a13cc77c657721e7931a1c58f5`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `b5bf2620758805ddc6f8f7901671edb914d0c371bb9c8c47e5360f524d984708`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `e804c1cfa3f291c025a6d5322ad119a8f17a9d9b893874ea1141d169e281e191`.

The source insertion-sorts blocks of 20 and then merges adjacent blocks while doubling the block width. The Lean model follows that control flow over record identities, and the native replay compares exact Less and Swap traces.

Pinned Go 1.27.0 and Lean matched on 201 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Ten reviewer observations passed and rejected four mutation variants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `977e821d0cc5f5ec139b385a4376c1cbac09dd585b5bcd19fe982324158393f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d9d6ece000e69a05d55bf0f7efc8c8361d57a8e34349b8169530061e2464238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb3193154851d601e46fa2456efe445b57cc7ca0b54d6809ec506a6db3ab3028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92128e46edabfb76124acf19e958dff61250d87ec0331bcb81744b966e80fcd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e47d0d6d096cace79b1b33b8366e760b77ff01a0370d1e420e1c1f0e2e2e4602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35eb66ab6919d357e1e49903483b2b02af0e1e0be1790534cdba9a1323ac9472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fab7083e6efaca0772655af2b8fe403dd3c3aaf19d8b881dc519e8afb645ae1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `089bdb36fda2d98521b4a46c721dc46d49a05c0f00bc0385af38845993ec5b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a260256b137763f8728d7ce12c2fa2ae1433838bf6b90161fc38a85bd96b7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7594d00cb1485a91f6ac3dbd75a469b4774dc8917c30c6af37b5882189cd5628`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `255f687c0ed8c82855c43c8b4fc1dc7b212fd700e1fe93e4ed2d3e30680ac9f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac05a6d009d18a420d498991ef09e11f5ce71841c75ca173e6e0073d5dc2afc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edd46902b4f7f9a4d4ed0a13986ba86a05de9d9c68ab05d4c6f22b4d0456157c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06f9eeaa068879554e83611fdcfebee478b9159b87832ab7bc35cba0c8be4ddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eed0a6e77c55dc956a713530e4623d3ba682727b1695ef55e3968f2a40cf310b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d3be2c1fd87076dc92c2de2d85a6d39288b31bd2b669a997eb7121f5bdb9971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca048f09865269e687b0e142bc9cf69e048cd871c2e28af1adb7a258847e98d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0267170256fc2341c710273cc66208e97d9551522eacc12cd07d3f9ac011406c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f05369aa5ca8e3ec4ade030c4bf1abe4d9d1a1bcd3969d01acf3e5c7ef8d4ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b08966728b39aa6063afe7fd183fae8c52b376eb599d7391291ad44e8fd6cc9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a71fbb83ab110bd1134c1a67e4348a45224b9d11fa9f312413885d6986d372b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9241d45a37b2019a937cee7d97dce91de9056979995ea2d8c7e11d5f8de8a6ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5bff4546839e1b43634adc0f0fc784490d2c137328677e6668ecbe1f534f0ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcd7d0c8850b2a1a0cbf14edc1bf60109d5db2b89871499ce8ebc8a129ab5604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84e9dd8441763fa1fdef4d1b1c2d5699ce48f374bad370401e1c0c2c5d310a87`.

I traced the pinned Go 1.27.0 declaration, Lean model and native comparison. The pinned private entry sorts blocks of twenty, then doubles the merge width until the requested prefix is merged. The 21-element fixture distinguishes block merge from whole-prefix insertion.

I ran `go run ./difftest/sort/stable/review` on darwin/arm64. Ten independent observations matched compiled Lean and pinned Go. The checks distinguish reordered equal records, repeated Len, eager nil Less access and insertion across the whole 21-element range. The author replay covered 201 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 for this declaration. An independent oracle checks final records by key and original identity. [Reviewer control](../../../difftest/sort/stable/review/main.go)

The input scope covers representable indices, signed integer keys, and indexed callbacks on the tested record arrays. General callback mutation and arbitrary reflected element types are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
