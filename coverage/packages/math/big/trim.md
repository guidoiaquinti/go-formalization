# Independent review of `math/big.trim`

**Verdict: FAITHFUL**

The source shortens the slice while keeping its backing bytes and clears the exponent only if the remaining slice is empty.

Pinned Go 1.27.0 and compiled Lean passed 61,232 rows on darwin/arm64, including 1,232 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed four literal rows and rejected eight mutated field expectations. The scoped kernel audit passed the registered property. The replay stays within the registered decimal windows and output sizes. [Independent control](../../../../difftest/math/big/decimal-round/review/main.go)

Run the control with `go run ./difftest/math/big/decimal-round/review`.

Evidence SHA-256: `3a3e3042aff9421ed26d6775f5351d80278323d00006ce290086502bbc3c1d0a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `996f797394ff6ed7a8fdc81c19c734a97708ccb35901964fa0cbd13e9e377b90`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f2a5765aafb375006665105d58e1e32d06f7cbfdd0a3d967c5ec87fc65a8fdd0`.

I independently replayed 1,232 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `58c67f558107e27067ee77e52558fb31b33ddbec72ec604b4a747add64f43efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44c9a1deb98a405863b80e5f1126d4f2cc244462ad2bb3ab43ddeb9c7dcfed9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c9e5c5aa8147d4717cfe87c0b8acd5ea3bee02e61a078e9e6dcef7b81195f64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be1d6f48b2cc7ab0b31de09c4b196b10431494b35d4d8250b993a117c685f9ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf708f647b6abab42acb1f7520e00615712465dbd7c4bc7148b9b19bd736ae93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ac04b2add8c82cc3a551163a3f645760469a99f0cfa46ee5cb9dbff01b06906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa7a50333b9c5bbbd29813147f1d6f1e6fd832d884a0ea885f1442e8d47eb105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78fd2619206f9703cd1b77c1f8bc2a44d12f2d9402a6d660931fba8f20a36d03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f077c925dec393e68784c85be31e27e4780cb32fc80def9ec9f87753be2318de`.
