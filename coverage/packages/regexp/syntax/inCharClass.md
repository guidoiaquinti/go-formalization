# Independent review of `regexp/syntax.inCharClass`

**Verdict: FAITHFUL**

Reviewed author commit `765c316` against pinned Go 1.27.0. The inclusive upper endpoint 4 remains a member of the class containing 3 through 4.

Pinned Go and Lean replayed 5,040 fixed and 60,000 sampled inputs, using seeds 17, 2718, and 65537. Of these, 55,695 rows exercised valid indices for Less and Swap. Four independent literal fixtures exercised the registered properties and rejected eight deliberately wrong outcomes. The scope uses pair-aligned storage and separated, disjoint source ranges for operations that consume a clean class. Growth capacity and zero-capacity backing identity are outside scope.

Run the [reviewer control](../../../../difftest/regexp/syntax/range-class/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/regexp/syntax/range-class/review`.

Evidence SHA-256: `ef069c1e83bfa829abb8da3656e49bb4515bd7d4456d66f80da0fa73d12edef5`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cf92130a3d79b9d21097af58a8f693e5989eae70654c0b53ec9f1b094af2f74b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e431357646ece7dbeaf65ccffb9147597f190edf59ed412147006fa294226776`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7c2fee4ca9a838a88644a7d40702c4beedc8a2716f471d95281b83a11ba0f2d4`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f0e5f556326aceacdb5ab10e9e21752d7698be75ed5955e7cdd1ff5122142e8b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9a9014994150b8cbd7b5463b6a6bbc31771173fd346bc89264f3329fe8775119`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3997d472c38c898d95f88ff14ee67b479566235b4c1e49d9ecd205b0e992af11`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9992b2b6dbf016c1938c5b690d4c9f248b4ee0902aafb7cfd8485fb48bfb8c62`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `68f7455c20b55df4e1375929160d2d9312717096cc23fd1be3941dbaed2ff7c2`.

I independently replayed the registered comparison of 65,040 range rows on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed and reproduced the distinguishing cases recorded below. The scoped evidence matches the integrated files. Previous digest `d27ff692530c12cb7920c608174dd5be0465ee32ec5eaeb0f1d7476c619c9603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a90534588ecaf6230f7bc53c5fe59544a9798dbb5cfb8ed468e3b84d2d21b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f920d143f11921cf1a11aee3855243166bd9c352657f57f6d00e492944190e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54f5b4a9cf560ac64e5841c52f954affc14a085804b1ab97052b4413448768f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e56c10576ee66765e0937f8cc859b0581d1e5eb66e6c6ccd2258a3c611947fe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0013ee03a620b04a36fbd07517ca541407620d14e34d9641ec20457e9ed08c46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2c5e4e4d49641d11025f99935802c9d8c1b66f4102fb19381c56dde74d24029`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3205f35b7c682bbda5579b7c909d7a3603f7366d9371dd1c403b1e7b6a2fa9e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecac970de33833b1511d98b5d2065767f6fa7232919d07dc8b348d89dcb37606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5aa986e3c0f4952cab9d358e13a3c1c441d03a22b7197b058aababbac463c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b196eb907eadd3cbb139e808295497a7e808c5c6086a5623c4f3f660d68484a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2761ae79a40ed16259b8f16429ae47e6a2e5e3b626b7d75778c5e974cacc8015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a333bc05873b96245d42b3c8ada853859e1d559d7450c6ab52ff7afe3829d9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2de52dbd56bf7a05c07480dbe13ae1c06128644a63664e7aae64a4a15500d923`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c79aca41a0fbb6823203d4e1a2e7058a8a62bcd643dd6b448c66fb17bba0d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97d31018b3949dedf9ce60b2e3464d26b1d784656113bbd72c4d5449f81d5b9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `039164bc2cd0cd05a65bc8ee2171092954fe8b30ceedc42523caebc48239cc82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7f7a71e7f1c7cb407f5ce078ecf45593125bd7d0fc716e251e75f93e44654a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6510e3afcbc566e148a30942a20fcd529a4c0d7b86459a8f920b6ba2f60589e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `293299f41ecd83568f788d9b7178beac12842d71d91159882fe70a9779c61e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f86f58339cde550e113f618df6888d4d91a41c3b64a2f293617fba0269a5d560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67e200651c395faff3134bf1ba37acc80eb38b5b3ac5c4d98781ca9553086f2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a5247cd355adbff99774148b21c6f9536f375f52adc842434ff4894aa10ee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37d6d5b4ba1ad2ad4d772767dfaf352d4e6c8bcde1541fcb0aef5abf1c6d8530`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a9b65616de22ef582a497d6d5dd6448acf7fad7f4deef78fd434831b5507bbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c91d7cd03591a3b312d969cfc5ce6ecbaff4add8456993184ee59c432996159`.
