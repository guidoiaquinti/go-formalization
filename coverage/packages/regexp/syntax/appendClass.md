# Independent review of `regexp/syntax.appendClass`

**Verdict: FAITHFUL**

Reviewed author commit `765c316` against pinned Go 1.27.0. The independent fixtures check both the empty class identity and a merge through the next-to-last destination pair.

Pinned Go and Lean replayed 5,040 fixed and 60,000 sampled inputs, using seeds 17, 2718, and 65537. Of these, 55,695 rows exercised valid indices for Less and Swap. Four independent literal fixtures exercised the registered properties and rejected eight deliberately wrong outcomes. The scope uses pair-aligned storage and separated, disjoint source ranges for operations that consume a clean class. Growth capacity and zero-capacity backing identity are outside scope.

Run the [reviewer control](../../../../difftest/regexp/syntax/range-class/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/regexp/syntax/range-class/review`.

Evidence SHA-256: `e1f5ac8caafd56589d74e11fa7cbf5310e34f09c639e4c91ea4c67d1645f2062`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `477c4120394fb0b837b63ef2bdcda8edaf8bc6fadf8d42b04f28d85480021575`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8e1e1d37263e7ac38b42e4170e4e57a0e48d3e4bc17425011319dc593815985d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `efdc510cdf4761308ecabab794364fd56b37486ab1363a13b2432e459095141b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `20abfa8bbf78f002c8eb55bdd2aef5d30e62fbc209c799c4dd86a6d1dfd64e96`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8ce9553c629f70ba2c090b8bbcd6bbaadf4d6805bc8542c115c7dc30460a8c33`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `535c4d6f32a2511dfcd8d90b4218d87232f36eedb612e845060e6ff29fc4bfa9`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `dbfea4349b40b10c2ff1bc0a7320da3d5392bfbb8750caaccbc8ba5218b3df50`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7e7fce1446ee44e0ed1b0b6cbd927be5626621fc4b7d8cc32e8624ba54a189cf`.

I independently replayed the registered comparison of 65,040 range rows on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed and reproduced the distinguishing cases recorded below. The scoped evidence matches the integrated files. Previous digest `8e7eb585c647b6e300ae2792c2602447e834a1d7a4f8624b19e131ced4efe226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d59a63a187b8502a96031c19a8c8dc730ddf933dee32cf28f66118a5c429431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e46f00da0946747d094435b7064aec3a85bad1e1a92b274ae785d09c385f13f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `376aba9008524e5068f4fd709a07367fdb1d46f7b73be4fb55ecefc70e287ad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22d717a42c5d932cdb0930c817395213527a7f620984b5b94fc64f109948250d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceb16ac5b5835f33e52b83545ca135e3fdd122f0d7e57076f635e9a841e97721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d791a839db3cd36b1fa54aa826fae8841f2f3aed407fae1d7b6830f8c8639f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9920b1daf29536515887a3f99bd9234d9c081507cd3574aa5eeddf1925a1175e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a92af5a2870d589f4ac4b5eb2dcab767285a434fe206eaef76e3e43a6a1642f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cf3370e79adb9f31518ca1e4ae681aebb720fbe97fcb36e66c54c0610148382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc25d0949213b93f928bc583b245a6313f60795c459bc20c4508001aebe2b963`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a0f4e8fce110c3e9bf9d7a1bdfc8a14288710505754dd502f90cda044c71f6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `666d9751fe272ea5875a30e624059a4e4ca1983e605101c387f940846c332ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03ac6689c70296add94bdfcd247786f0c213abec79c663e0b12ff6833f56f95d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e8073e411cd30882898c672766ebe58d7702066be486c7d70d0622171f5b909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06e138063a78f23e4d425a28813314f6ea4adda9f53d60ba7b17725d6ab0a0e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ad03b9dc22acb9e33f9f0f489eb350053681ba47070b090d9ff8bedf2a85c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9793207b496450546f47d7e4b661fea43339899ce0ad56cda2012a5e6439696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2779883a72af1867a4626fae4f660883ed9751cbf93b9e18fdf366cca1eb932`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `921796aca3013a9d625346595187ac805d050b5dbf20e7748b2d704fb11441a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b16135c76cbfd895c37c79807bbf6b032dab50df8e6be00018b4bc1a54692328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71aef1c9454cb2d8f8c8400f0c955be35311c2e98a624f5faa39a4ae0c8a27bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1d2c03dec2eb9bcf05e22fccbd3452723d2870676352b67d42876caf978ce9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e94556085dacd86985c17c1a2e367c673a6a4ae25923586be8b01750e8593eac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b19c0118b2004062393c37f819b287868a1be91abedf688222c103e30a37bd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6153b51f090f970359710930d64addbea8385e21eb55e78a926f7e0a9888067e`.
