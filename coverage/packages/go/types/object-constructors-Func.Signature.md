# Independent review of `go/types.Func.Signature`

**Verdict: FAITHFUL**

Evidence SHA-256: `c92f1922e4a70327181c43da67bc2e5a721dc62268e113337491a0f9a1d81405`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `92607cae7954f048c40bdb058433d0ea02840e5965804eae800eb92c5c939e4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `295dc4e86d262838c855932df5939471429652bc893165da4992c61b7150606e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb1eec11ac3cd019bc9de2f367be57bd3b30062d03e86db581060a9a2f5d0433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b36b75bc9bf48e8dc986cb2577dee483e5f3815d15a8e835cbd301a5727d686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c9a82a277925ff5513ef957a80bba33cf75d295d54bde41cad6b944567feb98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d00eb73259319cbcb8a87d4cbf06b2b758e8b7265dd3b00e8dd2d67084caa833`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `590f2ed1629d93b0fd5afc3d0f2073670d828e259fbc8079d7a72b7d2355f054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbc1e0a8a1815134aefc61aebd29a071d8ae4a96d5e2ef2a72e63fd4fac464c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9af15da2808f5cca4d90d4e389abc77e4b197e9fa610b1c6c362aa7c76deea6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e0b2c1d89d75292d6100e02f2baa36aa3168d4d1f875e5c60fd0fd66baf54c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4a0c91a4fcba18982ffc98bfa4ae8701482a2c5f67e786f5a7ca038975c6759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e24a9f6279e648af3a2b10bd56613bb96af2b793b85e7c992eae3619043332f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c41eff6266b606b772f4ec3aeff4f7f1177d1575232ddda15a0cd797b7cc2d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a24e890eb44c77a1b52b809f6d60966cb3331810b6b0d833123ce76f45df650d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32a7f82da10a46b0003a4afeb4b015060d47753bca40fcf838519c2860e1cf32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `521e42fbf2092594826cbcd76fec1367b0a07996c8c7e82be42c83ad81de8725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8879d9c30295af934534b83e0e4b6f6147f6c37c8adbe42ae8cf9cfbeeb1247`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77ca2f25880bdc0e113fba7718e2cc8d968e4c8690e89f5f975e983249f849d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9941c0810bf86153ca24e3040c6158848d54574b4b36c834332a61dbd8270f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `757d62a20dafb6bd4bebf3299c9fc5a536562c29d6270fb6f5b4af477bd08870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7660bacf316a8e2065e20ae9aadb9c1b837cace0ce4f00be3e0366414452b32b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a263314d4a145d12d17ea136ebf3a32df3a4310db894bc903c240eedf06d5ead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd63a793f6a0ff64ca78bb63a3848b9f99a8176f0676d97327f1025b1243f182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcceaa6127d9993de1d842e6fcfe0a562998bc653e41be8c4e10fb9e9db156ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f15159c583d66ccf35d68c5cc1782f00e4386dc561ba2d8ab7853a15be1d6205`.

An absent type gives a fresh zero signature on each call; typed nil gives nil, wrong type and nil receiver panic, and a live signature keeps its pointer identity.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 5 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.
