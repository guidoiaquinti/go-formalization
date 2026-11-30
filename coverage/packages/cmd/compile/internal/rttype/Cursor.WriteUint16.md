# Independent review of `cmd/compile/internal/rttype.Cursor.WriteUint16`

**Verdict: FAITHFUL**

Evidence SHA-256: `c60bd295d63e85678fb2e0d81dd11553dcbbe4bf81c098793754c4b5ef2fb31c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7349cd06133aba00c627a1b19ca6fcc0f28a7cbe527b96a840e735cbc6606cb3`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d4e38e5b3391d0849031de7e3211b0ecda6d0d71db228b7ce454accfb9403f3`.

I independently replayed 2,016 fixed cases and 420,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `71b5acac6cd10e3eef4f71c155b4343a5cbbe72556ba40f09c51278cde030365`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1c32319d870308563874c1eafba80bbd7437a1631a549eb7badccdc479ed04d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdaca4e1d0bdf14844cfee38d7ad5427d4ea426c1feaf3ca5aed9d03a906c80d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `210e044fa5d365f67a5048b50014fd6ca5c59452a52df90ea74ac5dbf710d11a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7db672373ef1551b63b9268d2e4a0a55c288248497838204635fd22d3858802`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3592e4a39f974987084b4f44b4e4691831b0d0d47160de875c9d7aea693587a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae0fc2ebf3bda971db04f5a66cd9b883ef179b945227f11bf6e100ba49ac93e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5741a20878f1487a8917168dfa7c17976518732bfba2178482a3bf47dd11bfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f4e1976892c138bcaa5de08d0a675cb3214a99bab998fdd8b8852e0fc28c0f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3329a3fdd212e832214c28d3ebde41729abb6b9b5b3a64b19333d124de320ee2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e00c165e7e64d85ba56e6a1af9a48902f72919a2a995a3f651b631b88aaf3f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a834adeeb4448f45a9e7345254d1e5c5c6fed247e70123813c015a751298994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e6eb8958059af00775753800e6add1668b36e01a55b5511be0c33ae568c96bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4063fa22cbd70b21df1b386497ecd3196a24f71331ffa38cc611e311028c517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b5c2a86940f7d31cbeba9436c4a21220f1cd3ed195a9dc7bdbd321014df8a3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eb31c01bc83c4f6d2e001b641a2f173dd763cd2e472ab56205df159d6b5d972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4203390df0e926e3531b66614aa13be51154570124efd392f80db4fbb7ac1d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae0bcc2a6d316bb13f3f3f4de29b1399be668efb171d7244ce45a787c33896dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dfea430ff09b10b5e4325c59b13bcccf33358aeee016b372d7effa605f4b015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45e26e252305243273612be76e3dd476c493ae37de80e897b51f29313663054e`.

The aligned big-endian write preserves the original byte and fills the one-byte gap with zero before appending two bytes.

I inspected Go 1.27.0's pinned cursor, scalar writer and symbol-data paths in `rttype.go`, `objw.go` and `data.go`. I replayed `go run ./difftest/cmd/compile/runtime-cursor-scalar` on darwin/arm64. Native Go, the binary encoding oracle and Lean agreed on 288 fixed and 60,000 sampled rows per declaration, using seeds 17, 2718 and 65537 and both configured byte orders and pointer widths. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor-scalar/review` checks ten independent literal observations and rejects eight output mutants across the batch. The evidence covers aligned kind-matched fixed-width data writes, original bytes and logical size. Relocations, machine code, symbol flags and allocation capacity are outside scope.
