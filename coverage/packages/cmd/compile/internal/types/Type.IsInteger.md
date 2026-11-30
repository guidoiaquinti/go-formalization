# Independent review of `cmd/compile/internal/types.Type.IsInteger`

**Verdict: FAITHFUL**

Evidence SHA-256: `bd4b5436cc7bc76f56bd47cb9a7ee5a4bf77fad4a3b061219db180130b580700`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `f39d1d1e704af55f764e02293496f3a8c41de67c8304e039fff6bf415d6662e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c129d7ad3ed0c6a7d16d38b6a0984fec5ad6184d22eb1ae1abbfe405a144c086`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f3ca9c8185a48ee2d5f8249d5f9289d3dd2e626901c782497a28c39ccd9de10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649ca16cd6a38316a367b95027168275370084be5ebd1f161b9e19e166a304da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `660883263400bc861169ff531d92bea983290dbac42cc4adea3b8922ddebf5cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae25f8a108031e6cbf9876be612bb146dec8349ec53aca7cd0280d971d99ab09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d034679ce3c83281dbaabab0ea2a835d19e88d9f1ea73e8b7286f2ea88a1de5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `459bca55b3cfa61fc2b49437a670fc733181624700816f26c5dd54d590fcaf11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `553774dc089fb3bb3f7b6f85668d7d660c15a7e2fb1c6424f6d6ed5240497c3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2f090aee3465a658ec1e9e2a83342c587d23a9b1123f56a037583bfae50216a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b6b637868604d5dad2dc59926690018767d921fdc08bd6ad8b860671351b6ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5f37c4df4e2ccf08ea8f83994d5c8ff8acbaa1ab7807899614fb710649bab95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec092ffd850727bde324fee30abcd115a4a5e827feb94e909e299bc14f5ed79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8557f4796bee9d8b6ea3df0a74e595aaba2b098876416a26d4bd06155e40dcb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ba03ab89f6c976d12d9607136dda500116312100178be23a343c2f080c3998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1da6f578305100ee8984ce876c2b637a43a452a8f2171405e3db7dd241a0df86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `075a02a36c0fa7650df9f4598b1f04b45f3b0d558336c320bc45cfcfd0228c78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9dad557be0abba16a8c7d9b560771417836e15cefac1b2c8e0ba4c7ce362baf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `663e499358800244e1a4955f359f305b42ccd9919c538c8596a5beb63e9640f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0face9257ba4e486806a6c24442ee67f486795c79c4efaeaeebd964fa457be5d`.

Typed signed and unsigned integers qualify. Untyped rune qualifies by exact singleton identity while an ordinary TIDEAL representative does not.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
