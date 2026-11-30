# Independent review of `cmd/compile/internal/abi.ABIParamAssignment.Offset`

**Verdict: FAITHFUL**

Reviewed author commit `e048ff1` against pinned Go 1.27.0. The native control retains both int32 endpoints for a stack assignment.

Pinned Go and Lean agreed on 60,600 cases using seeds 17, 2718 and 65537. Four independent fixtures rejected seven incorrect observations. The native comparison preserves the stored slice's capacity, nilness and backing identity, and uses valid indices and stack-assigned offsets. Compiler frame construction, fatal paths and bounds panics are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/abi/assignment-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/abi/assignment-metadata/review`.

Evidence SHA-256: `faed669f80e227af3d05dea9122fd50523539c556c89f90a07333295d59ca3c5`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `35468032395956db309f1c478421a9bf8974544097a46c338e2223699af35fe1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d4b2dccb6d58adf57d3a72698580eae79ee335405b6d64fdd2ecd2eef061819a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5006feca3035a883111d4eee34336d289dc4c8c54609928a4fd1cbb839feaa84`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0e28216f776373a788699a2e4d534b623fa43ee4cd8c33d9815348994abf5470`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5ac6b0e16e21b968f6f75bbbfc00af96ef101758244c98168d053f7d6b6bdbda`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c66d49a19c942445ff8602e0bd20b50a653e1daf8eedf1eb6f231b53d31a8d07`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8abeddcb330bcb4c02be46a0dbceade9b8f31a62e0056a733fc9a0d022fa2c91`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `487755bb8715b1e39a76dfe7a14bc6333a345bf78e7e8980232cf01423d06d51`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `0f79471f8618b48665636e3def26abe7254f90e07d749da01a59e917ffb6f5f6`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `7a1f30d191f87d427c0935f0d70315053285e38bb9d3f89eec921e826733099d`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `3fdcd6a89585fb056633906cf15abefe386db9eab383bba511638fff4853a9e1`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `deea411ea55322fdedc146fdcf3eb04448b947ed6860f2fd30614debe26e81c3`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `516ebb88a6dc7758d93060ac7d633c9b26296a910fa3db0d0266fa1d45e8eb07`.

A stack assignment returns its stored signed offset. Register assignments take a fatal path outside the claim.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 600 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 4 fixed inputs and rejected 7 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cb33a69597451515a7c3fb579d1ec24389a04a665ec60ec3bfb71f3261f9ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67a7c57fe24c2331e9d340541f855799b85582d3d6d062663903540b7bd828a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fa602d8e7eecb5fcd6c1756f626f5d2ec27bf878880a3b899112611e696054e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cf5f23fbef4ab313443fef5955a30f94ad62b524dd88d6a5ac8a1cb44542f9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7128dc74226b2ce796660fe772bef70752d17a3a904d88aa901079fba3489e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e38fec7d8339d2c1e8243acb6eba59c1c0dede0a9d977b0965e66cd7d535d6d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa5067f0a5d6597b92864fd18948e272ebb3cbcc012b8dc70c0ea5bbcd7c5734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66abcf042ea43d9d00e0af7dcaee14c49f61f91496379eee45336d1f9ae78e28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54bcf471ea44e6131ea902e1d6b4e152c42ce642ac456facc3eafe5be524f363`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `910d2309b02808c42e798fe36efcbab1544f9766a57a1faf162156287a6ce624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0009bb43e34df7640d759dd7a11781a0bae8cb0947db8b5aa72dc5d75060de2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3decf59441ae179462469cba5d4337f34159afdc6ee02d3ba1b3162e2dcf5b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b8ce7d1e1fbd2f16f389d914d1948716717d5d3c24db38a4c97adf6d5743775`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb353167fc2af1cb8bf446c9e3704a7741cf86d6df6be9a8591ba69d47d81a8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdd3f5b15f75ea5333674ea8865d03c9caf4c8ce48179912401b55700c0dd8ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33169c2ce6fbb4b5e728e6d14b1f817a1b0ad5ad0564f76b0365fc0fca12a1a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1138b3856d2afe64bbfa3ad510d7e8ed2e65c680275ee6a55e8d53c745c6e2ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd17d56ad3e3d36555ca0b34ba415b4cf64ba446cc227a020e7c778c79ead683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b9944023028c39131821cd683a21b826ac3f989d2b42800a88ded3473ddfb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e16add25515f284e649e88c251652186ab8dcd672fee9bdbb7055267627681ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee207f74a6fd3d967c605ac46442cc5a3b788200a03d484470254151c64ca6d9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
