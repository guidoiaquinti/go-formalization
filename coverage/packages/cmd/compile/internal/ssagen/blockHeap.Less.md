# Independent review of `cmd/compile/internal/ssagen.blockHeap.Less`

**Verdict: FAITHFUL**

Depth ordering is decreasing and signed, with ties comparing false even for distinct pointers with the same block ID. Reversing the comparison changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 564 fixed and 60,000 sampled cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all five registered theorem pairs. Six independently derived literal fixtures passed against pinned Go and Lean. A temporary fault build failed as described above, and the restored driver passed again.

Scope is ordinary initialized in-memory block heaps with four signed depth entries and valid indices. Native checks exact pointer identity and retained backing; Lean tracks opaque identities and the reuse predicate. Capacity after growth and compiler graph construction are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ssagen/block-heap/review
```
Evidence SHA-256: `a423c40e5bd757911bdb1bb605e99ed0ea52659d16699157509addacdad0807c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cd34ab7f5186b149770c3aa14c4433d2c6b2c2b21f3e4d9b7969ed0dd872b585`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d1a32e069138f9c00424f5bfc604fffddd83ffae1560804a7329718b530d38d`.

I independently replayed 564 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `4003115b92f77ee58276dc035486852a9c5f49706640c7d5c27e9b681d95888d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9889bfdf1bdcac35f452f772612a950ff5e8b0b286c20061b67bed683a9b7721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88c4ff784ae2dafadec3781a1fac783e242db4388590353d0d628f97e7343323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c192678f4076fcff19c33391f773c2b4bea0927a5e5d088b9e21acc2c7479a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `784fb147b61fec41f06cf8976a9ec95257c554add2a9216b7fa5aaedd4c90f21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9a354904ce32095a8a344f50970feebb75626f3d4b5f6264317cee9ed5b2575`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `285251fed3c71d8ff6bde276aba231b7245984b5cfb5e16e0485325f1f5116ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `642e0fba7682d40a998d5d147b5ab716331d292ed9cee905defa4f7a11961658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4807a2d539d9bc9a425fdfb83f3a2184ef3b1d287aafb05bdb56e7cf6054185b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d978dfa2b4cf7653796e1640b362d16b7194db9596ccfc4199fb10182f2d9af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffc0bfbe533abacbd8c01ec516df2cae33d6cbb055571bef449f0a55012a3e29`.
