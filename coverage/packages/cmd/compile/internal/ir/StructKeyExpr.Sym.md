# Independent review of `cmd/compile/internal/ir.StructKeyExpr.Sym`

**Verdict: FAITHFUL**

Reviewed author commit `9a54fb9` against pinned Go 1.27.0. Updating the field symbol to nil changes the key expression result while preserving the selector symbol. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the projection oracle agree on 65,536 exhaustive assignments of four symbol identities. Three independent literal fixtures reject ten incorrect observations across the batch. The separate native control exercises live shared metadata and exact pointer identities. Scope is ordinary initialized node metadata.

Run the [reviewer control](../../../../../../difftest/cmd/compile/ir-symbols/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/ir-symbols/review`.
Evidence SHA-256: `f2f8abad1cf8ca91961e14c81b74410e6552d77eab4a413c81d405740675ffab`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `76bbbb2ec7dedcbefe26cd770d5fde8349ac2353d91770a832967bc9cfa28943`.

I independently replayed all 65,536 symbol assignments in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `7f4bae94cb73a9f302b3eea591d94957c38b00f26e38cbb9db791800b40a87de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9394e81ed1eea521d4ca412de6867840686dbf5d61646049d8bfd7fb2397c7ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd65ce740827578936ed8687717dcba32996aaac54a6193c8e10ccfa02b51789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `486bb0659cd02d08e9a0226255cb6dd6fbed29fee7674909954c6e81f60bb698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `153eaa197018bd095373565dad39b444ff3d1a85aabae3350771e70582b1d064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6baa9727d857532246125894a56fff2052c86c32ce7c57de5cb23a1385b7df05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44c645115d9cce454c00ae1a5611e52a6ed3bed18aac82a476dd6f8d52eb4863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `935a9e8a39f499a33dcf90a406181bb17fa6320a71714e36cda533d17189c5d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f7cb5dbd037c8abf447bfd223dd23dd40e8886dd1aa8afe7f60e61872e7b2e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7395d447a0e896d702c6f93da404f512cf1f738a53c7dbffc75847e127eb77e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6194b9c67629de5bcd5930000dfbaec7114120a4f71e8e1ca06331ea49936d8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a49cbc0d697ffefc479e313b271a7988b99a8e4fee1d5a8df4b4c2178add5e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27e1b9b80b0495813872f5843f01d502009ed63ba134dc6a96d7f68aedba45da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d358cdd34d67bdddfad88e5e5ffc43690d3f8cfd6f5a9737bad7d1c4a2842d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bd3696ef112150fb9cfce8ea3ca8ccb328da674f6ba5bcb0b354a18aa9064b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7708c3b51b87cdbeca3f42bf589ed514e43d6469f9adbb47b98198a0867e60fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e83b90074412ba5529f6b1ada887b52bda2f34bace0477690d0b4b1808012628`.
