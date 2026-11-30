# Independent review of `cmd/compile/internal/bitvec.BitVec.Next`

**Verdict: FAITHFUL**

Reviewed author commit `e3e7767` against pinned Go 1.27.0. The fixtures distinguish skipping an empty subsection and a whole zero word, including the starting bit, and returning -1 at the logical end. The registry enables an intrinsics-disabled replay for the trailing-zero operation. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal fixtures reject eleven incorrect observations across the six declarations. The registered scope covers valid packed vectors and nonnegative search indices.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/bitvec/logical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/bitvec/logical/review`.
Evidence SHA-256: `a1e14ce4d36cf5ce0bce005a95d75daa3963370cc3f4744470d9bcfcafe5655f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `46c42881f4942a50fb03922a4d142e07658ad0ffb70120b3d6d2f9f3db6fc422`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `de100b9f2abf5e1ce3dc27b8df13c705d4fde387487a84554c6236b051e42ba8`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e6752fdca2b51b0c46d4d21175b21377f63c461c8fb585541c1869aaf43487ba`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2e109846a3cafd537d67b645753df9727337d73ea72e0ca346a97a1838f7bd24`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5edde53ec8a5755f128e26c1a1d006a60e9ed7bddd5fb2be85583329730ad779`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8231bc9286c88c1dbeb84c3986f4f2add12a83f0d1209d8f76c6b44a31f45b11`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3070229e3db536395c0a640ef074c539c70e84da255707003767b62a0db9397d`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4402bf3afe298277421bd5b380b21af78dd5679e7608216c10458debc1c38cfb`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `32ca4b33461885c03cf496b7d847a9dc4034592dad035765895c3735af25326d`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `34cae39f076ffe7214428e22dd399517d001fc1f4df2eeeae309e23c072a4a6e`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `2e5b3886fe59fbc7b0fdb7bb9b5a5f141352b318aa1bca20136a26550a163c3e`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `df47ec3e746f86c8e415b5e763107c36828d63c522ec8362d04a6c56ad789160`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `560d05bad5f047a37c20f52d1967c8f0d20ae1753aaf236e1f77acb979fd337b`.

Go skips the masked prefix and zero words, then uses a trailing-zero count. The Lean search matches that result for the specified zero-padded, nonnegative-index domain. The control covers cross-word advancement and the no-hit sentinel.

Go 1.27.0 darwin/arm64 and compiled Lean agreed with the independent oracle on 4,096 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537. The shared control passed 5 fixed inputs and rejected 11 incorrect observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25ec3538bf0c5ddf76688ad1c2870f54e11be5552707c180d201198f7931db32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f11826ef5b17ae94f478e222339b93838c5281908fba55ac9852743181a8a430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4a645f6ddf5319ab320dfaa43ee7b6508e5b9202181b59a960cccb03afb26e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cb105662036a39c4605f15aba6b68b7161e905d3473f30be6e53a7c6934e263`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b97e255a754d04dafdd87220223336cea69309b2782cf3d9c0ad365cbeb352b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cfc2cdaa9306157d8df54d079153d1669d7368844c843f91c4aa57f56cd78ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `587e5885d0799b68841634c1f9fab00263dda99d6cc6420369ede112aa27774a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c69d72cb0c935f0b0c40144ac9af9caa574a28db03b469a65c4dfa57cf8326da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c51a05512fa6a965e83fef51bb43fadb78210bc8e0c13cbb3d2d7e23349830b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbf981e1c317671598ef271c94852d3d48943439cc515d0959f4e78f485dd653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ab7ad114d07fe31934b270cd1728d850d227cf965e6dca2ead1f1cd2e444f98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79b3901cb229b2af60e14adf044fe8e851abc445753a7e7cd29a6d3848637e34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38e09dc45d8bc80abf4dbb9268f6902cfc831345f98eefb9ae58f50eaa16b3f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd848a0bd8b9dd9de6e6c2f4d42a15fd832a0a6aee5de425f07d626b18fa048a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eebf2f8cbeefe6786c7c3b42dbff2d8d9274e1886db70e67bbdc1a1f99312510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3bc260c672b3bc70210be910267c6ab6b17ad383199a2d898d25a8b72561075`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e68ecadf887d37aa6a6878534b5d05c8e6d914778e10b762a640ef9b5aaec87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9982a165da3fe72881268e70e795af5e897993fb071934fbba69053e2f82cb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7982ea81da115a2dde0a44115c5285fcd1e2f18b19a0a63c841359e27735150b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2854239c5d38769bb93914aff54437ef750c319dbb6cee3c199efff00c4113a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c80b76633c9ac5e21eb812ba930df21fad6a740a2f4a2a0aef9f6c26b9edc95`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
