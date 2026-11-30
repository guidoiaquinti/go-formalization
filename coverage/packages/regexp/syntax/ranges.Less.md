# Independent review of `regexp/syntax.ranges.Less`

**Verdict: FAITHFUL**

Reviewed author commit `765c316` against pinned Go 1.27.0. Equal lower endpoints sort by descending upper endpoint. The control checks the pair with upper endpoint 11 before the pair ending in 9.

Pinned Go and Lean replayed 5,040 fixed and 60,000 sampled inputs, using seeds 17, 2718, and 65537. Of these, 55,695 rows exercised valid indices for Less and Swap. Four independent literal fixtures exercised the registered properties and rejected eight deliberately wrong outcomes. The scope uses pair-aligned storage and separated, disjoint source ranges for operations that consume a clean class. Growth capacity and zero-capacity backing identity are outside scope.

Run the [reviewer control](../../../../difftest/regexp/syntax/range-class/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/regexp/syntax/range-class/review`.

Evidence SHA-256: `367622bcaa6ed1240d9f91e657f30cbcec64fcbd15627edf582be8ac362e8d8c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `639cf8cca8568171bec28010f1fc0d250f6fb5fa77c011dc10f1f9e48cdaa3fb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `49cd062b9fb3ea82db9f92c6289e24bcadcfa87c7d71200dc3dc5f72488e06dc`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2aa5bf9fbac22f0b19f15d085b8b0c669dbe92c77d79d0b04c9c8688e63ef7bf`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `337ed1e2bf2133e1678efdeb4ebe0005d022d870fa9f1d39cfbd3c3c4813c28d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7bc8dc420cddc6cef34a47f508c7576026c61c39759876c2f8d8a893f9e7a2f2`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `72a990bf245cadbddb4494bb2e5f3e5d4b9ac7e6e276644ad8e852e47a9a9df1`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `576f425d5c93d6ee0f2ecd729a39ea6298dc659518db890ac438e8ff25d875c6`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d0c8a434869abfb478e2e3d7b62409748a9fdaf0befcb954b051c807603bd33c`.

I independently replayed the registered comparison of 65,040 range rows on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed and reproduced the distinguishing cases recorded below. The scoped evidence matches the integrated files. Previous digest `e8addf0b387434036569db8dd7c021d72e7f61e41d07d4541eedf317019dcfa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c114a8850521f4daa773ae9d139faa39fc99703b75dae2202ae9ec22c9e9e988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94cb7dd79e64cd7cccfc065cfe125e2293aea066ace5a7396d6385ab49edff96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2da54cec983745da3adf0e0cc15496bf999db4771084d477f88210588c588278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a19b9bfefea93fa4869b3190a15d7fc696e535f11bc0a2e4a3e120dd717c1f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `592541ccb2e4aa60bab28b7b1d4e55f29ae83102eceb17487efb91bf599cd1fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa60bab94ef120c1d363b2f59b7c12817606a2c4f53174beca1fcd8b15b6aa44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bff67ec17b863176e40309cc9c0038de6252b2d06dc15b1f963f3c73972c46b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56ae2b9e3a643b913bd8ac14500bf7dd0f808228ca502795ac923b1b545165fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42e72ca1f4014e522d8a370dd87d90213d7caa655fe011a93e5341fe97995c49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55a4bdf3b174e7b4b9abbc1142700ea6f3e5fd496dce376c90cfb47265f2976d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4114f7525fb217e2d349437eb858423db9f4334cec782022cf2615adcd999d5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `691bf05a6129ff39435e2f39b932e959879c0dedd9c37337cf8a85a7932ccc0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bfa699b713775eaebbf4cc46158eec0bfc67ea9b1d2afedd6df608ce6df9e0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649d4039fd9a7572083a56d2c2108c348df0122775f362eee919c8a2f861db04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7111e07d2b69c814fab6b91fa01920a6fe7301c819af7ffb27f66db35b77b796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10507cb694dcec62d5391a93b25e92b48b6f80da490d00b59937c4a5729968cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df0b199aba5c796b289461e5078ee0ac8417d92513e259081530eef1a46c94d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `843b6f5a695b3a3f7cde98cbc83cb6ff7209021f0f456c6d98077ccd3f423a00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `858c180d1b66e3ec6223352cc6d126e456e668b8c2c13bc9a4e8db9390a35fe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `658e6d5abf147d639c4ca7a045115b7b1066012605ed1450c7c8ad1366bb53af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b5513de3d64942f9c492b9891028edab87e5fb0f201579acd5f11aa888bc74f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88750bdb1b5da1959ff56d5299cccf46d3aa62338907166f90e6a0d7d9938294`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b31dba57f03996cd7646c66e84e16f774ac17dbd6360ff2c2cf309f4629cf8f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94cf83a3a25c895279f04696419a635f211eb85031d1cb1a62fca1a25c047e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aaae6e03188babd0e5259b0f18a19b31031429177b0a397de95c6aa3b9e4a2e`.
