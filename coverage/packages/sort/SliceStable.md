# Independent review of `sort.SliceStable`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Stable.lean) · [Comparison](../../../difftest/sort/stable/check.go)

Evidence SHA-256: `2f3d27c07dd6e4bd87c65d05a4bd243017725c40e6ea6ace3f70f69d990f5176`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `36a7f05e80de95b84cacc256414cb8eaa20617ed016bb5efb36e5f136d369d70`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `04de2518ef83b2e63eacad8af96c73dfd96416c3b2c390eedc80423cd9e470f4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d3050be61ada89ddf0b90f6515ccf2773f1d05b62add33ffa1594bba8ce86ddf`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7e4da0d6a407ea065f71f8309bc07a26846a4ead306f9c41e06a503a043bb2f9`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6fd94511804646497eabd1cede3a4f18f89d6ede01ce232ee4c4fc587017ab33`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ba37d749468992695d57560b617f13d07c324a632db0e138a044367cb5f6ff6b`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4be015c30ac309d0ff1bea6a8828595fcad725d0ddd8ca9b8207b683bdddcafc`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b3a02d70fffbb4271da1b2db436655ed2bc50b67d0dd6b09485791f72519b7f1`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `9e13b28870065f31fc6eb0fe58ac7ad3111f9c3555aacd9db19f70b0b4fc4b1a`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b7d863b5702361070a434cf559302c658d5888f6828ed74e8662114a6534aa91`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `fd721adc68d23ce91073485fff34ac9dc3424c5a88e745ee65c4af5f5b806b7d`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `42f2b31478dde6832f3699e187acc7752fe85f2fbdcd8b3a560ef0175562a35b`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `daade9d7e88f87f6697c74913ef8e1bf9cf1018a54c6e2c93bf5e1c91507c5eb`.

Go builds the reflected swapper and then stably sorts using the external comparison. The proof covers rejection and short nil-comparator cases; the native comparison checks each Less argument and final tie identities.

Pinned Go 1.27.0 and Lean matched on 501 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Ten reviewer observations passed and rejected four mutation variants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2bdf9f2f49283b893c3cf891035f672caf35ae71569acb2497999580a9f08d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aaf5e7eb731db20bf1b91a7d95b7eb9e7dbf9ec8365de64f79467b4967e3f56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4275b8a5be388e3c8099ed13742c92984531481ecbf788ab9662f1ab4da4123c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76d0b94ce44252a0cac2756bae6e5fc210b66cc746e2ef53a27612f26991ac78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fac82dabaec5ae9d7053106ac63026a53ab2c02c4a35d2cbdb6c0f43d750c49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `defc606774afb466109f206ee8df7cd3de23dd9bdc1414a8ae2a2397334f97ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b42b9cb0a75513315e6fde963fc0cb3e65639fdf220438bc0a5c70b36fb10b10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab5aeda235b752f449aae35076193475e09eb82bb22f8d8c28fa6b823877c254`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08104e977f1a0e83416241284d996d8899b50835c57e82b129939ef4a76a681a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eccba44700b42d7db6c7efce7b1449e103061b775bba948b66e2419e963f18d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4850813bea941975c21e682e99330f5b0a6240afb06d40aed9e6d2e4f276bb9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `629462614a7c5f6d66f0b72bcdd3725e94396771184f5c59c353dcf197c2742c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a1446b6d54285711eaa280906712541f145a0e2f3f2ed81bad9843ae30eba40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81674a3408201b0240290aa1ef210a9ac97d53e8ca158c55eac9db81474a835a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f7b41b46ee01588efa22f725e6aa55f5b3cd719a500572e8938b7c0ceef1bb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c706abede6d1b753e1b938c80e3635e7a34c90ba86628ed95291f61110b7c16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25c76ec0c7d15e2ea71a83b4c6bab83b230ee1ce1875cdc54ac31c3de92e83d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fadd629b7fd7ae680596b45cf3795bb30757eac3ee6022d712a463275260327c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9e3b0c1aac95a3dda4f114890f884a23c61fcb08cc216673bc1c7326e4ab6d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8a6118870fe9a85ecbdeaeba7896df03688270a05932fc9c0212239028a4f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3b9e8afdd2fc4ecac69078ecf2d339b0f4b70c8c77ba3342454ba743430d383`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64acbd14d6520bc60fe92f94cce6b730c22113e722ce9576927781c48a0a616e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c845e99e9f60ffc2c3d7232ae3bbedca992998d60d5b173415fe4dcf5cb593a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0a6250b38f12ec76c69fe7a50c8bb0c9e788607b37cc62cf13c4edbaa4a4b9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `687cf2ce3bd521aa133aee28f39dd0a0772417088b70fb46eba65a7b1328f680`.

I traced the pinned Go 1.27.0 declaration, Lean model and native comparison. The reflected entry creates a swapper before sorting. A nonslice fails during reflection. An unused nil Less succeeds on a singleton and fails when reached on a two-element input.

I ran `go run ./difftest/sort/stable/review` on darwin/arm64. Ten independent observations matched compiled Lean and pinned Go. The checks distinguish reordered equal records, repeated Len, eager nil Less access and insertion across the whole 21-element range. The author replay covered 501 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 for this declaration. An independent oracle checks final records by key and original identity. [Reviewer control](../../../difftest/sort/stable/review/main.go)

The input scope covers representable indices, signed integer keys, and indexed callbacks on the tested record arrays. General callback mutation and arbitrary reflected element types are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
