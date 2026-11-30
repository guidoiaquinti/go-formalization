# Independent review of `cmd/compile/internal/abi.ABIParamAssignment.FrameOffset`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. The same assignment offset yields -8 on the stack and 32 in a register with the spill base included. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `2433f3444a55750dea82d53e19bfb8f4ee63a991a3cf9aca171debbd7cf46551`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5dd5e18f7f6b01672c8cacd0238d22486c9594a674ac6cafde17a8ee0dedc489`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9671b619331818f7de39a8adfcf31ccadcd4212f13a1345f2c89cf0af974661f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `67583ae0dbdbedd3af0ee3cc0279be396553f8675000ef8ab0a7e66a17fedd0f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c41f2b1d978a474539eac6bcbc13d8bad543d7bf439210f8f4b983fd604053aa`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7c943e493462d1a7974436a530dc12b873993eaef0ebf235ededc32d67573035`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cb1c36c61278fcaa705b49ceb5e6ce3a14cedc3e840d958ff25eb3c1952b61d4`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `355f3d8543d35843f12f47aa0dd5f3f6f6c402fc24e860eee3b4d159bdf26bfd`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `02c0cfb8e3ad90bab532941b423b5a3b5036d8a97149107b36f64d81f1134cc2`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `827d18e0363674209ce753c49cbdcb6cd4bfe0fbc27a02d0ec62d254eef60db8`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ef73e7146e4943abfb2b910a5dc8c22e6ffc5683a626aa5f4006b7037262dc23`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0948b20820d6febdd3427acee0bce17f87b0d96c8d1665cf77da83103922fbdc`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `333ab0fac01e4223bc27c9900fca0c1d4cea9e91697a57d4dda34e553347f485`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `14ca6abbbac3dabdb5cb245008ad7730ac4665e70262c72cdd9dd32b92038c55`.

Stack assignments subtract the local frame offset from the stored assignment offset. Register assignments also add the spill base. The claim excludes Go’s unassigned fatal path.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ba503bc5aabc92eb6bab7a588f7fc938641476729c3ab17c6ef39ec03d2d887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7ec717d300edcf8e61ba7efa71a8c6841626c1fc5b42da142a3a4428d1b0fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eae37b914635f85c7fa2dad94ce88fe59e581e0d5fcf43027690445862327452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6b9cac41b5c1b8af2386b15ba1895477fc191f7439d19eb53ec880fbb9af639`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42dab9e619479c5bd783d3a10eb85df9ae0c2c8f14adbbecc7a260e4c08deb20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea2ad84e3d4a2e7fd9af3de58a4eede7717806e70d8c1182aa5ee01412407d7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55d542a9374a2ce376b1e0f94398037c06e5eadf62f80d210f546ec4c0e37529`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ac3fe2df5a8421858e73c38d60f3c79bfc17e943e9d935ca1d67d36110571c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `053dd3c57a2687d1409751b7094f4bfceef2bdde195d27827fb118f27e73049e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b02930349d70f691b28b7e04ae2d949d6048e4f744155a3608f6c736d9c7c1d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e08800f82fb4687f205523438cd57da539996d7f51e5889d47ef6ae05686b240`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d13d95582045065bd1927228000bd133c835f3a26c03e43c470b2498e1780a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9c1ab951d3148d8fc75e2a73cb24d917eb6c99e9e4105a01aa04cd9dfee97ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c5acfa4b53493f812e2bb2e5309378996d81a9559040a80725a3bfedee4232`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9ad0b96efbc6e193171fba70b1830212cbf49a0002270f30de972a467b4f98a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `813b0aa2374b21fc3946991dd6ae2a2c1998351c3fd25a692bad48e3aab0d2a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6877c00f5a96a286b4c351a96b383847d2384ac6faa392d546e21707f2ee0eaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `992d0b6d9356a93da9f91d358b456961c99be0ec0d34e26d9e4e761d048fe316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `140b058d648bfe44616f31a13a3c3b5625289721743ad0e06b51a2feb20688b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be928259c3abe58e7dc15028c6ffe9d9133ef6378661cf4f4d8ff3edd7a29c39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d8115c09b961f7aad939ae1ffc7e9700b5d03684f4c561c46ad69649e486238`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
