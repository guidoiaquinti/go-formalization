# Independent review of `encoding/binary.decoder.uint64`

**Verdict: FAITHFUL**

Evidence SHA-256: `4fe358947218b3574231c5ec39356f9309a5b6d114827a2332d3ee0dddf8ec7c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5c1e4adcefc1a6498902eedb3d644335e1959eb5b3778048f9ec4bf558f51136`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2611f4691131c2bfa8820cc1755d8fc37833888c35d33c63ca7b7473c4a18b03`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cf0cb91050c7b8017cfe268b59a0a48353ab4c181a0c19450b32aef45867e03d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dea651b68ced9bd859be694fc15dd97f60d649b55025522b17a3f0ba2499845c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `07bbbb99777ca888f36e6c4a957d633784f8e6971f26d50d151b20a5cd8d3ad8`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `01c6b3b4e582704b8152c4ae52759bb35987bb145d191519c194d249eedf752f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `526d4d8fa27c2a2b3d07ba2c657bbd7de7e7fffac5ca203319b66b0a03163779`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8f2a85e03ac53f8d8145709ae9ad77b08d21fcf35e09571f7813d4c844bdf0c0`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `e1d30b2c0a79439e23b80e5447eaf9b1cb60268b97e3e3f0ab9447204f03ed90`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8f55eb0c267fed53ebdf979c525303d514298707c1e39dc566ff027b85ce4b8a`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `847c42a2d6d641d6269b4f4ae3757cefa77e9f381a3cfe0cd853cda9292ad5f2`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `fdabb659af93ec46390f152babe6449bfaaa614e0fc0822397791dc856ec1e00`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `ba7ce351cb8173dd14b3318339b0526b4a5f3da53cd4a3863e89ccb4a76a4f88`.

Pinned Go delegates to the configured byte order using a 8-byte two-index slice. The backing capacity beyond that slice remains visible to the callback. The offset changes only after the callback returns. The Lean model represents the same slice checks, byte order invocation and offset transition.

Pinned Go 1.27.0 and Lean matched the independent oracle on 1,995 fixed and 60,000 sampled cases per declaration on darwin/arm64, using seeds 17, 2718 and 65537. The shared control passed 15 fixed rows and rejected six mutation families with counts 12, 12, 12, 12, 3 and 12.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a693152f93e2e328d68852097672a5ef17807a86fbb91e84b89a7beb9634065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e6934a35d2bc8de7dc43ed4b8775646d1ebf2b5a0908fcd3ab51b63a33ac03f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5de4ec24f9dbc0ad7ed6d1b3c295e18bb27e7e3ee57d96e31fe46d83f5dd1bb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08b357bf68b2b29ce9886b704dc2364ab0b6e813b6fdca7b1055f57ebdd80d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1bcdc9cd3de1414f580849818cfeee93776fc51020184fd86e6d923a368e7b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2001564347743353fb8067ef823c3c6b273649d0ac06af987727c866055f4658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1031705cfa5e692c8eb99b00af2fe8eee2706dbeffcc56538f3f699aee86e266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33aa63376c3cf7ac16fbf963227dcc16cfef257ff5ec9c88d2955caa736ea64f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e8b0c426bbae97ced2da7473cf2960c4aa4867ede19f7b0ef737f2d75f27fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48b5868e9673a7eb660a0258695bc2f37546e8a60df2ca5759d9cb0ac8b08dee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `936f9871549e261ad794b4c9ed33f723b5efaa2dd9e2aeeeddc9288bec868d90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96e3aa2861e96ffbf2b840a9d7d5fdcaa1554037aeae010d36e017e261617f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4651d619007127f8b4cdfeba8d1779e7a6800a967262437e5975e069e79c2389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8081f69788ba2cfa8fea1e7c366b5852559760fdbe5258e9d8f8b756ffaff06e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db20ebbad6a7a1d17df1e0d58876f51747b3c6025befc5a2b500cd248b8326b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e08a6a2c4ec07e57d72198404a1f30c10b78eb55d7cf85ebacac34d3d82e099b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee08a7ea0e7c6a96293bdea20c855346f139976b37c95e2f19308f8062e79f86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60b03564b9272b03b1d21f38983a3f7e26c5bfb2dafdad14e1de6c29d7af7367`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25bd538be2647bacd902bc2579f7d300c023aee2aa6471e37c2e959c5d7847ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f8c2ae3f2febc437f2646c7e587241337168e77b32921abdc6132a8350264df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6008cdec4286751e9aefc7334cdd3849c58ea011993af657efbe4eb6aad352e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed4995aaec8f5695dd7a32fbc20cf1bbadcdb6fecf5a25bc014e17b5a45b7f78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `118e6052bf4654492f7bd5fea944fe13922a4de5583d389ba97ce262451561f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6052d99ea5d23f53f9fe31912f3a053959901cd6c577974bc8692f50c1a05d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a171ed57c282003a3aeaa542a7dc252e654ba4fec90276edae8cd1e5fcd29ba`.

Go 1.27.0 calls the selected ByteOrder method with a 8-byte, two-index view at the current offset. The view is allowed to extend beyond the logical slice length up to its capacity and aliases the original storage. Offset advancement follows a successful callback. A delegated panic preserves writes already made through the view and leaves the offset unchanged. A bounds failure takes precedence over invoking a nil ByteOrder. The unsigned decoder returns the delegated word without altering its bit pattern. The pinned Go, Lean, and oracle replay passed 61,995 inputs for this declaration, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../difftest/encoding/binary/coder-word/check.go)

Five independent rows for this declaration passed. The shared control rejected checking logical length instead of capacity, committing offset before delegation, rolling back delegate writes, looking up the nil-interface panic before constructing the slice, and capping the view at its width. The signed decoder controls also rejected zero extension. The scope uses nonnil constructed coder receivers, the built-in byte orders, a nil interface, and the registered deterministic delegates. Other delegate behavior is outside this model. [Reviewer control](../../../difftest/encoding/binary/coder-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
