# Independent review of `archive/zip.fileListEntry.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `4ab53350e3f50849af34f050cb4fe053e9c8074a7ac952251899b6ab8e4e3bc5`

The directory formatter preserves the raw element bytes, including malformed UTF-8 and NUL. The control rejects replacing a malformed byte with the Unicode replacement rune.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,888 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `f82ca609de2715808f9de74381cefc559eac0ab6894c16033b32e64a099023fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `099eb6f949dde91e3d34f89177c26010a79a0a1fd16647a0a7fcf1d96d09af2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e65bb7d7bac3d3acaf1278d1edaab1df5d030875b225381efeca0f174fcc55bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7fc23d324faa1c8d3cea49f656dd759da8bf47a0fec45ca777313fd8f0ee7f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d78798e2ffb5d5ea49ef8987905406e7b4d50208a477066b62e050f46a41df88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `204fb063c2c7c829eb47fff84ce02963e0e745836f1a78a6892d49b8fa1f7702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c478bfa1f732dd814e3a462179c17b94ce7b46f6be4f8dbdc723be6b7ef28077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fe9e5051eb0903463a6777b9d00d94a920b0414b268d0e723e4c95e276fedf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19b2300c88d6427bebee163e750241ccabaab0fd7c4232739b927fa3bcba04dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be78e89e2016ae6736d68d79b05e67304dc75fc3fedc5f53b448ef13be4f8bd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d9d2575b590cf4c083b7b4b421e1cad893da0c3ec89e21d1512a3f37c9465ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f325a7457cbaf4f7ae202ec213df984f8abd04141b1215ee59fdef0723715126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d03d29310d0599fb533f30696e268b328206cbd4cc13c3d04a4bf7a159367748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c6a480448292b3f93b8ff4f04197514b7643fb62f252ffa3db9292f178ba3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afcf0e7f8616bbe758f160c1ae0dc6587b6eae892baad648b1bbbb4ba88e0dc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f5f66dc269d5be988d499bc24f7539bfcfae9af27e22f839ece2d8c6b16a7ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9409db065b855bfb12cb405a0427e8bd17c82593098c484263fbbddc8b5a8846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bff68ceaf78d7664b0d3219d95f90c817abe030d728a3e03bb95224f5eb241dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `767ae5a0502fc5fa39a1b35a7e9b2805ba8e3361dd7b5c71a3e8984b8957103f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7290d8dcfdde6a38e63844d9d376e14681354099217a4d5e8efbeb01f7e9b17b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38f9c937357b53064d84bd8e8a1b022d2895f34f6eabcce300f9db265ccc20bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d99cae62ea9d4d0d54b7d5f1dcb482ba5cd0ce2deca50363d2b10e528aef79da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `534dcf96dddd9952f8a6039fbd9c2c9460d8df0b5499386ae4f956eb559f83ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f666eb5d7b2cfbc2d8a7f8848fd4cf448d7c6b0a6d66d2eee89333c7ac61c0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ddd1c9bb2b783dad52fc7add7107ed98b471c4a5c84f2dc698de802f6e06815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58dfa88bd8863fa9f457f56cdfb600d7e52649c26dfbf4b6b099655fc73e9190`.

I checked evidence commit `b3bf2c6` against Go 1.27.0 `src/archive/zip/reader.go`. Pinned source delegates to fs.FormatDirEntry. For these directory entries the formatting concatenates d and a space, the raw name and a slash. The controls include an empty name and preserve malformed bytes and a NUL.

Pinned same-package Go and Lean agreed on 2,888 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/archive/zip/file-list-entry`. Five independent rows passed with `go run ./difftest/archive/zip/file-list-entry/review` and rejected fourteen incorrect outcomes across the group. The scoped kernel audit passed. Scope covers byte-level names and nonnil entry metadata. ZIP parsing and monotonic clock state are outside scope. [Independent control](../../../../difftest/archive/zip/file-list-entry/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
