# Independent review of `cmd/compile/internal/rttype.Cursor.WriteInt`

**Verdict: FAITHFUL**

Evidence SHA-256: `9bacf6f8fb5ba6e7c893d3b50ee66be1cb97e1a19a776e6b83a00298c7bee06f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9827ee29f6e77e812835486593b3d2ef32847d8643b97164d9e013f0023ef44f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b759be7b45ca1f8ca65026cfffdc48aaa65c92ff30bbd239dea94827b053a59`.

I independently replayed 2,016 fixed cases and 420,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `d91f6708b7a74156e07eb734446c4a0bea8964d6c850884f7497c4b9386dc7fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b38706197c26e75e8db4352152fd7beb08f0e67ea24abacdabb73b617f2a2172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c669eb76e94f5ef355b0a1f32ed7232f49bed0b9af68a1f03ec5cf636506c8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd6ef0e9b26f872be178379e2ea5093e0420e77aac59e7262326fbe0acec3be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92de4b0bae3ff1aec547bdf018e3b95139b1a27ca88b2f8eb2af264bbd1df0a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c26818fb72a1f3610084196cd72be9e7e86d4f52fe437365351d5c060640ad13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97fa4feda258fa4dc5fd642669af8a53de8c3885519c761868d1ef1d7c55c700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6996c798711a79b9bf3dbb050b1a665670d3a8d661013a39230bfd1026fb5308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b28a7e93654829363cf6d180e87dc6e4ed4d36e8b9edfa8224f5bfba951f0bb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `968b2e49bd7b211c47fcfb7496a90e06c21986bd212372a1390f0adbc3e003a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b447dddcefe14642231063b980038968272b80382c732344add7ecc8f77d45de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e84969bf127e1fdfabc83ad485796218640212ab4deabae84037c233cfa0e68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6411ed363125d7dfedb97eca78e7780dec123c5a042a91b58d8012199187f3ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a39c2db1c13c1ba6e2e410d88f8767ce8a269d72130ae126cb97ab0ba525b84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1c0c1bf4c124ea16f7e76e1d30cb7c1a144f8dcb1e4568d3a23c2b018f0496a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de1300cb0ae05828cb5aae7cface8062a29040d2655f394d97a96c39fcf1f1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd7061678283d0c254cd98d25e410219785504744281373a40c4daa4ec09a45b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a521ad8a926bf9f52c917789447194282197fc6b93f469187825d6a8995f18b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e5c4690fb67188d1631690f2123089d470d986c682e5dadb0416e87ee3c7ce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc838c7e8214bfb2ec3fa142566229ab0865573d07e48b421ea20b8a52939514`.

Four- and eight-byte profiles write the respective low-width two's-complement words and produce exact endpoint sizes.

I inspected Go 1.27.0's pinned cursor, scalar writer and symbol-data paths in `rttype.go`, `objw.go` and `data.go`. I replayed `go run ./difftest/cmd/compile/runtime-cursor-scalar` on darwin/arm64. Native Go, the binary encoding oracle and Lean agreed on 288 fixed and 60,000 sampled rows per declaration, using seeds 17, 2718 and 65537 and both configured byte orders and pointer widths. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor-scalar/review` checks ten independent literal observations and rejects eight output mutants across the batch. The evidence covers aligned kind-matched fixed-width data writes, original bytes and logical size. Relocations, machine code, symbol flags and allocation capacity are outside scope.
