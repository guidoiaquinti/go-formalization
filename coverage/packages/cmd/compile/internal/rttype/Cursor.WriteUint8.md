# Independent review of `cmd/compile/internal/rttype.Cursor.WriteUint8`

**Verdict: FAITHFUL**

Evidence SHA-256: `69a133b8ed75bdbb0895df09e296cc9caba2a0d6469f46712b23adeddd509995`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8ae28e2844461aae720cf25d48dff18c6db525e9ed7d4884c0a02cbb34ab8155`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `325f875749a0f34f1194d0b820774a255f28018807606e9d30b78895137946bb`.

I independently replayed 2,016 fixed cases and 420,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `c1039051d2440a413f77d6a621608b5bd9fdb3f246e2fd803087f029762f7cc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `512c31605d1d8f0e982aeda07de3d69f6b7fb77d877f6df8651a854cf6fcd97d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15bbb2df4ee16caed8aa603a6d0ee6a6adeae1a01da8f8c1d26d5ea0bc8220b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7878e65d78a69ae43991041f8b12a749e2aaf46bd953378630938461fb4a37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98302e3d8a786c27dcf0f143fb469e2c510aad3701e10266452c0ae343a6044b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a122f2bc745668abc8f232bc9fc5cbce86cfd39c838bed21b8e24e7854b45f53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86423bba89ae76d87edb16ff69fe8eec47620f6df7915106221ff193e94ed8c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d825ee9c3b7157c2c17b146923dd7b8d268b00d9986e825628d78aaaba0dbb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56970637a80499d17de1c8ed257676edf2a3239dbf34bc46b108d76723440672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18c4b2d18c64c57e9551251da8123b2e8661fbbb786f9f790df205934a023e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12dff3624cf6a683b6fd434566a416c2ad795cdb663ecdee38a123601ed64ed7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcabe729a6e745eb1509e98a2b03678fa3445e99f170bb945e5c5fc030992753`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d31ae9e8facc9c08ccb22e2a978029d8f8375dac8545b8bb5a208d8530a8a54c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ec697a199baf92903c4198b4428ff65e9e1977a215985dd37b57d49f9c106e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9dbdb17fc6fce7cd8cf9c051eb89d018842454d29e3fdf24a335f68f72fdef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3feb9ab1d0c9aa333baa9bd85b6663088cc5d0c429373bc8dc395138501bf00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faf9188307a991c5f2be9d7ae125f08303564a759869b8cdcb6234ccf7770d57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da9c50a038cb212c952b813422fd520589fa6df0d1af9b132f9673f303ad8716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6379e94345a9c5e4e2e2c6bf62d01f3b85769d48eeb8bf6288cbbb5dc1113e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f806f2e9e688e26688325d90a7182522fe216cf24fc922abf1c636c5381d934`.

An interior write replaces exactly one byte and preserves the adjacent bytes.

I inspected Go 1.27.0's pinned cursor, scalar writer and symbol-data paths in `rttype.go`, `objw.go` and `data.go`. I replayed `go run ./difftest/cmd/compile/runtime-cursor-scalar` on darwin/arm64. Native Go, the binary encoding oracle and Lean agreed on 288 fixed and 60,000 sampled rows per declaration, using seeds 17, 2718 and 65537 and both configured byte orders and pointer widths. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor-scalar/review` checks ten independent literal observations and rejects eight output mutants across the batch. The evidence covers aligned kind-matched fixed-width data writes, original bytes and logical size. Relocations, machine code, symbol flags and allocation capacity are outside scope.
