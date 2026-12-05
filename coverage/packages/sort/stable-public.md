# Independent review of `sort.Stable`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Stable.lean) · [Comparison](../../../difftest/sort/stable/check.go)

Evidence SHA-256: `ff335bd74145fd34312b0fd1c700f41b210ec8f344b540b4f22a4dd4484dcacd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0609e11f9bb9a185b3cb1ee80067db5c83cdc504ece2c1819df03d7fc8a24784`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bcf81a28dc32f7f4becb528b5fc89afeffa51b9a3c9afe4226636ea2b149bdd1`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `43e96c1ae1a64210bc8762c3184c1938ce4711cdbbe9a922741087eb4de06336`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ac222b72b762bedb206aad87300c4147f9954ee3bf359327966ab08bba262631`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f940ba1d29dc4d0acc1a827d5d50d7617b60ecb65eaff0fbe38a07b778b8be6a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `08ad58ab09dc0096a299ef36df4900fecea0da3b0d7ae0ef3f44ee8a67f5e8ff`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f3c3ff2da189fe576a07d78c092b9fc366acaacd3e4de4312fdab7fcfc948e8d`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `44b2c964bf301298b7ae4c0ea042ad19c521c147a419e6c8bffb0393384c63ee`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `e2308c66c49c4ed59063f4c68298e088b9cd0fd6bf3916725a1e606c5d3b7622`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `5579ce647c57cfa925198c3bd158bc065fd1ab3189031a819e5b55c420242d50`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ae56cd737f7b30de83279309195015c2151cd1b3af90e669d9738032d510e6dd`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `82e5d581decda87bf967d7152f65ff6f3982de66864cef70dc4c994c017c364a`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `132a54a335144642043df3c341374614662004d358692adb55e7e2763247d8de`.

The wrapper obtains Len once and calls the stable body with that reported prefix. It faults on nil dispatch before a callback.

Pinned Go 1.27.0 and Lean matched on 301 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Ten reviewer observations passed and rejected four mutation variants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acd3d8d94938089f70141a6c69b9188558efe614eaafaa845fe06ca58427455d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25a50a62d4153264ddcbf2ca5134865b0bc0695383864b85ace6d1fbcb75e4c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `453d2fddbb0f734277f7227211c65aba334dd0250e43c20ded53baf6b187024a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53e6a87e3ba9073816af506316c65324d0aace1bf51957b355accbd29f0b54a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c7769bd81ad662834257e91a50ab894110b5675f8c6a6f03acb26fb8f3c751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e5fee2506f8d3abccba68fb3030b1e8703d07e6650b30be7e927012745a3e50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df99fa47a3383717f5a4664057b482c25a2d4699e0d06abecf2bbe2be1dc58a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe1bfa86006ee2e1bdf369c48174cdc38fae8a696bba65d314a1f995f336a89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65acf15c148a25e7a92de7fda0103a003a42b0552a43da1edbc7cb72f849f1b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89489c0d1ab3fda7506de496736b0e76523bf85069c79a578e394c0deced786e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `877aa0c7ba569251c1662a060ad1d0c08f4174d6b18a97f6057e0e4800650c01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8263034674abdfd92c11433bcb6907fd4649fde5c866d88f29308f72ad08618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcb6cd2ab6f7cd2b9f57626778168b14292cf1e767265356cf1785b89d1e8c5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27a3889f890010bb22e14a3ad2431049fe85ab28672d3f4ac2f50fdb00bc29f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd6628c7d72b40c569f65d0767be1161d6d222292eb162a9a5f5d23abe4d144d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75b47b5b7500421db868fe133aec489c7bd03c470a46d17ed532bdda73b49bfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0266ab44d2607bf2b32c0c60b10f74a8a2a29ff695f21bad0c5f3e87e2b4997d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd7c4ca525d46a269e752608084d608ec6406a7648c166e8f4a36a2dad503ac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36d7c7467d3ee4e7894bc1ff249f2bd31dd77ce52d0521a52343ed930f6c65d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b4a701320e19b72cc5f4fca7976eaa5cdccc69ab7cab9d65176f9602d70a80f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f55f1feda51edebc77243f33504f0738dc3413bb4206dff35563b022a0f08c48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84599e117d86d953114f6ce75d3aa834641adfcfaf9df1c27fec088991946761`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0c0765d3b73afb6917e8e4ed462d984952e472f0d43c60db31898e5df47c385`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a372a536dc8c7a0c17606a69594e76109f30cd6099497a9adec6ed0ce693b397`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad04fee9bf077cfa559d98ac23b04f30ac26c837d294cb84e3de1d2547d91a7f`.

I traced the pinned Go 1.27.0 declaration, Lean model and native comparison. The public interface calls Len once and retains stable record identities within that prefix. Nil interfaces panic before any comparison.

I ran `go run ./difftest/sort/stable/review` on darwin/arm64. Ten independent observations matched compiled Lean and pinned Go. The checks distinguish reordered equal records, repeated Len, eager nil Less access and insertion across the whole 21-element range. The author replay covered 301 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 for this declaration. An independent oracle checks final records by key and original identity. [Reviewer control](../../../difftest/sort/stable/review/main.go)

The input scope covers representable indices, signed integer keys, and indexed callbacks on the tested record arrays. General callback mutation and arbitrary reflected element types are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
