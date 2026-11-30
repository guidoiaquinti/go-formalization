# Independent review of `net/url.URL.MarshalBinary`

**Verdict: FAITHFUL**

Reviewed author commit `e3f3dbc` against Go 1.27.0 `src/net/url/url.go`. Delegates to append with a nil slice and returns the same serialized URL as String. Native checks that empty success retains a nil slice. The control rejects using RequestURI bytes on four rows.

Pinned Go and Lean matched 603 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal cases passed in both implementations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/serialize/review` after building `godiff-net-url-serialize`.

Scope covers direct URL values and valid slice geometry. Lean abstracts allocator-selected capacity and zero-capacity backing identity. Native checks nil receiver outcomes.

Evidence SHA-256: `88f04346a0f5ce7fdd3dc84c880bd6fd6428108a0f5dfd4c41d2d79f3d2237ad`

Go delegates to AppendBinary with a nil initial slice. The model and Go comparison both check complete serialization and the nil result for an empty payload.

The current replay passed 603 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Using the request-target text instead changed four control observations.

Previous fingerprint `9fa4f80eda46de3b0c0b046a0e9ebb8eb6befcb98e664e373b0c481e73b4dff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b609d92241f86531d5ba9b242fd4c30d9bbeb95d5d6b63ed58eaa26624a9e1f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f1a0430c2a0c73b486319993ae4184a5f3688a76a10a1135fcf3a367a26ba24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29b6e8fe12759776e5024e499942bc0144de9087f16be421ee2f5e41accb829f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b73a0410649c2f0eeb2e7f89ec9f5f4dc8c4b09dbb7e7b1cf5e6b1eb31d529b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c509680f9c2b209fcdffabaad05b991105f0b22ae76c4a1d75a5e2e38049185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62bb4462965543fc2d8ebb0e0bf6f77c8a9dd544beef4ebca250d6f6716d3586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9260b602850cbe7812c784209d7ddc13712bf21ac7baf4d7ccbe064c9325d64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b65b64e319b18ffe467546dd12a696dd4223fb3b94467ab77ef18c078805f3df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ec795e12e83e13253c218885533eaf2cb8b815d932d25eb870bad0dde3c953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `738108fcad1d4444fc0964d796e91b8cc6c8e79526558953b9b6aa484a0a1fb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6f0425fdae5b65cc0a17b8bfaf1fa268be0b5820982f7466c08027f65a0b703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b04a5bcee61dee98c0ddd810c547e9119b52544272629b34aab8f7c0614f8f95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20f86d62fe46011fa0c6f9c01a8339ceb57810e30e8eba5bdad745512160983f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12b966ef6d6fafc11743ecec7d137cb30a8666b8a03c926f043a7b5bf1265a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdf1f5358db622b71f6e65f4821339a0252ed9246e13dbc7626f33d1364b8292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `017ed1855b51d7e2c752cfc551a014085820e99137b2dcccc527f7f8339d3f26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aae47f783c1fb339e2abc802d8357f79a9c309db8f169c04c96d20dcc59ae46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0f3ac88c92c70e7e8976fb93dae718ebc8afe1fc3e6ab7deae3776c1b7bbce0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cab8fbd08422932a068859d4a2243ba19ff4be47013a26ad220ede1574634f38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `219c41e25e25bc6e13887d4e4a2a6ece4443113b9a1a7daf59da63eb31827c2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8244ccfbe0b135cc63818e10beb50153d226861adb41950d142569085ee2033d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `343f82d2de6ffc8375005a6a4e1126e0fd81ba1452fafcc98367dd7110b067fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1c77dcda761a4e1a60d4d93286ae8c7c1a80df645b07113b99e7a86bc1daa85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc8762d97fb6f37a08ec960f339731fda2cadf9806c7a104cf514b192faa7d7e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
