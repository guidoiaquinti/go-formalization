# Independent review of `regexp/syntax.ranges.Len`

**Verdict: FAITHFUL**

Reviewed author commit `765c316` against pinned Go 1.27.0. The control compares two pairs in a four-rune visible slice with a spare pair in the backing storage.

Pinned Go and Lean replayed 5,040 fixed and 60,000 sampled inputs, using seeds 17, 2718, and 65537. Of these, 55,695 rows exercised valid indices for Less and Swap. Four independent literal fixtures exercised the registered properties and rejected eight deliberately wrong outcomes. The scope uses pair-aligned storage and separated, disjoint source ranges for operations that consume a clean class. Growth capacity and zero-capacity backing identity are outside scope.

Run the [reviewer control](../../../../difftest/regexp/syntax/range-class/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/regexp/syntax/range-class/review`.

Evidence SHA-256: `db35717c5588762cd4f2d388bdaafa6c5ea75aa4d48c1a7c19d2f82aedaecbba`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d88b0ece734cc58cb43d6df5e719222a5effa3f67bd2dac5c9e2d9eeb1962eb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `727714b0f2535fd0cabff20e37461d8e0e854970716b61566199feb518f96a8b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `927b3eef6e333fc8d3dc839c19081eb5e853eb096b5603bc0abcb4596cb4e254`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `032e55a4b9e839ca1b040bc902d7151369f6d7565e4f0ec121613f2f62890049`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2fe85a8c7dc0917dcdc8650e7ebbf86e33159a82b21a76d622a47f99b0b444b4`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e244492ee8d17c79dc0cb1cc58ca1b7683005786ee1d9c16128b203c69edc563`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7fca666e574b421fd4f56eb801a84012401e70e81f70665177ddc681552dd500`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7fbb826b3adec79544d8711f32ea60adb3e92e6a9d4bc0e51ddff108f7b905ec`.

I independently replayed the registered comparison of 65,040 range rows on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed and reproduced the distinguishing cases recorded below. The scoped evidence matches the integrated files. Previous digest `0709887a4402c69809c4ffd1e182b25298300f501c6a676b5c5c2061234c3278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cf159cdca398ca707dfe5101bcdf88366d14f04e22b021f704e5a2d108b635b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f95200bcf5cb1997f300432d61de9a006811f4b3fe86a18e63f979dc030b2284`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8df4c10d84d6f866f3d652a5bf1c8f203bf6abf40a688be39b17d2e0d34b3ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `028a1d37befbfc2d03d4dc1cfffa468f897d1e641e3493ef6f44dfd07b2f0bfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44d2516d264903ece35b134edbe3fb15de48d7d060d60e1057f3d40f7b6c2f84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44b3a18d8cd745ce91cfcd505a1be48c8f08d00d74e5693ded3fa8cee47e9063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f92df6d8901b2d8ffa46af2d6bb729889370b617052fdbe2f262c52dcac7a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73979f05c53ec4c5f8a21cc87ff3a072b3a58f5acd9e1086593553f84cca7b1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a4db3c7e8f271f2bade508055b9f65a565d93a411e99e4cbc856a1a3b814bbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba63f33c8cb315675224a7866d0da4b416b2dc1993dc52e81cbecbbfb2457395`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6d7619b8a95993cf29b2fc8462b158e1632fe758873599c70c55ed091da456c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a4fdd4282348a01324ce27d619b5325e4957ae3e9baefb6ccec4b48361219f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37b1fef575fb954eacc3fdf4d012aa39e37f35994e6d5d6fc5b0095d9f0cd337`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a93fed329b03c1c591e5219942250e207739a434da0735854187b824d9264ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d0dadacb8c4695cbb58dd1e0fb39f0950859639590f71ef291f9e7dbb0b2ca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1056bc4cfd45a624ca7798cbb66a607a8be84522adb3e2b6a186ed85697015f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30cf5109c793e2a29013f14246f7e9802b857e62ad86e842965096d55ef7af58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e74c8869df4444157d46104655cb2f3dbbea169579e82217d69577d1c21cf523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e69b647367ab4b7550ffce87c7e9820ae0e781ac0f330d0d26acc69ae1901f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c80638a82fe108a50d9859befa32d5584e0d5ba92199b99f79a32c431b0018eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caeac9ddab0863b6c8153380b597466eda6a0d05689858e319ae240a12409869`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bdbe4c1207c2a6ee61026f1b8cb6ae496d9de24ecb91e43f4a8e0a31457f880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dcb0ca0d674c1e3f57620317c80bb2961088e7a3948b61dfd51a0fdbfe8e55c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3846b93f3b2498cb930ae611fc91cde6727d48960295d28e225ef3ad0c3d9a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aea00e1db83ab2f9b9bb71b62a12b0d16968be38fa2296f5d02690c2c1810efb`.
