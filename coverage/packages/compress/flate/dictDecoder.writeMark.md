# Independent review of `compress/flate.dictDecoder.writeMark`

**Verdict: FAITHFUL**

The operation advances only the writer by an in-range count. The theorem checks the resulting writer directly. Fixed controls preserve the read cursor, full flag and entire backing when advancing to or stopping before the end.

The scoped Lean axiom audit passed and the pinned Go 1.27.0 and Lean comparison replayed 991 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The author scope covers nonnil decoder state with ordered cursors, legal buffer geometry, and in-range mark counts. The model represents slice origin and geometry, with backing identity checked in native Go. Panic text and concurrent mutation are outside scope.

Seven literal controls check both pinned native Go and Lean, including nil versus nonnil empty views. Clipping write capacity to the visible suffix disagrees on 3 rows. Wrapping the flush at capacity or allowing a write into spare capacity each disagrees on 2. A separate same-package overlay checks bidirectional aliasing and failed-write atomicity on one stateful trace.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/dictionary-state/review
```

Evidence SHA-256: `fc4fd3b6a8abc5cf85db03690f5f60a8f7d7a30e55fe942daaffe7f1238c4055`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `656c971242b2c45969b14156f3e7f51baeb1adf7541dffc895ef17c370dccf39`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d3e3b49fc7b6fde06ab05a4a969ffae96d64bde2f143fa69f8f61f8f664c7c9a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9e997b04890c72b65d9e34ab122d8e9859f8bcc38656540bee32a57b630c3b28`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4c896f5481f19f9b0d85c262f458231c2bd9da348fed747a0495b302a46855a5`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1ba4f8efddb4e5ba85049d29102dc52960629e0592488502ee4ff09b4c72b15f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `601b479b1567e0430657c2b8dfb52c18775e26a4b109641941a3398c475f52c8`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1490fee597bd1627c694f46f306cbf7e4fe08691b3ad952256ace33b9867477b`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `c55f5040d53d440e892b853ea9da2b40fb12d7b27dc03ebbd82dc295acfff40d`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `cdd0255d0b45dcafbb584d4ce32308c95422391bdcfe13e9030c484fb533820e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e01a6d89871fa1e454dc4f42a42b0ea7fcbb930dd7a669d958b1539ea18cf45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cf8fa479db3004e00620627e902aa63e3170400c2762c14cc59a7f26d02fbd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cfed113cae5d66c563b86e7791aa5a66fbf4ce79db36704a2957528cf4b5f29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a677289b410210056e11defd5793e5e413f57ae5a1e7ea3c8d1b373c842a155`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a58730154d90938de12d96bd8e4764f18edf6259309c70ab18d2439d37478e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c90d51eedb8c1bcb4a1a04233ed013930d05f2c5fb671485fec8bcf42cc4824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a37d778557a457fc9308e4af885034c46f77bbdc11c94668670e85f16b030fed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b3ed628798a9b390ccd4001ccd1495eb977fbcfbb4ffc2e5ac2fbbc98b3190e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ba00637d2cb84bc71b5fd055f65038b7250eb8f286ec71d112fb6171b5a0bc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5c2378a2be94953dea0a1202ad358363f0cc9d52f776e4012830e53eb0b27ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69e51de541522726802c4efb7efed7a911208364642abc33f4a780f8910fa318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ac6411b50af7c7df8b9ac2cd79e4998bf3c183737cb9bf78e24f9cac65ee850`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3fd5115be5b4198589d2e03f17606eb91f80f82ccf6632b1168030fff41c87d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65e65c598bf1bfaadda9a015286f0c8f1382b76363dda5b6665b8384cefe13e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a22b5e5dbd9eb5b59b2e47f22e8989acbf82a36cd909d80717e00a6ab4406a0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96eb3cfce2c7c3aeedb80a7da6439ae334ac661c8d72a91b0e5cee0729608407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `480267e7a480a669d3247563fba534f8f09d92ff5834fa05ea96b3a371b5addf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8541f6ac15508405431f836be1938da2f094fa1ac3b2866ad485f15ee5abecd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2c0aba4cf08f4ab3cb756f41a356a42560e02e76d3710a444e5c5646fe9c71d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68e24fc9ea0f56938e937edb570b5dc693210f98cb37b68784880585dd88f6f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6612fd12ad13062fe619ae8814ca6c03a62151bb405ee6fb6bfbccd820720505`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b91717ac349e5ea633a8863db2352fdb124576a65d6663e912385334ec3f10e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e960f0db6e7ec3f16934cfc19eddff5c124cb91ad4e5660625ba5c7e6abca05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1340c97990412aa3d3b29c772ce515bd2d5333c9b396cff5373696b78a73acaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4749f5c71efe122e56b8800e25e52e788ab5f9580e6829a82cd7e992c35ac9eb`.
