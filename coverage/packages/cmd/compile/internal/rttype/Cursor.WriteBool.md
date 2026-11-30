# Independent review of `cmd/compile/internal/rttype.Cursor.WriteBool`

**Verdict: FAITHFUL**

Evidence SHA-256: `6e98f45380f4e28759cbbbd59cb72c030bd75564a56191354799453abb886959`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `51f7f29199a8e647bdb8ab5ca3ee7eec1a78884c8141d0914fcf0bfb208fe02d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2b815b6ecb00fe306dffd97d6f84c9484904f5759381e37f1773a51577d2ef1c`.

I independently replayed 2,016 fixed cases and 420,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `62f8927378a0e4b587bb9a07d85c81f6846eae174b051229e830268f4022be4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97053772c3a3d393235ece348303796ebf8df7288858276d756a02f7e562dd8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4afcd45652b791d17e0928731df41b169707d382979af190e3046ab45d40f2c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0902f572461b2ff72bd94a77dd480e9014c13f570b8578662780999d7ac05b41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bfb0f34088b0cb9c7662927fcbad9d650a5ffbdac41fa6baec6f38b25c46d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82a4afec217e06f6c42b792eca2e1acf00e648ba6bca01fa5dd221ccadf08b19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bacd6b6eb8a52009f74b60858de9613aed5f212d4352494021192b1cd1b405d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de1b4d745722ffd725deb855362314eed1dad219e9b8b8a104704a8c0a212ff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da551bcc2abf5c00ef2b54322aeaae3c5ec002626e6ee7431f690d0b769a4a9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8301039d3833ec5d2670a2c60a3c285278e629d60127f41da5d77d2687071507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a13fee63f17d79aa28b307962692518d00d5ee864a3b65854865b2842252bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d898fb30a184bfe867576b3db1fb5ec9ed29a4accc4e10dcfb06154ecddbfad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ae03b4594ce994fa0a928d6c304257e4814d327bea1f4c9125dc1f940c188f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaf6400296af81c73d357ea995c776c633bc0a92f9c886fcdde63793d16ca52f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06dacd1a9f792fcb4e517a052a403b8fb824abeda43a0849b70c9f5b529882dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed85d1fc213f7fdd612f5650e90338538fc63fe3ea6de51ac435a60834693324`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11bd19329036724bceeb80bcefcbe46a6c8f99509df1364b38bd3d45049d0948`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b33ddd54b72b78902fcec13a81d9bf60ff592916cec94e0d26dee2cce5281527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3901797f257e26171ccc64225d8ea041f4da60b28d987c4372331e64f7b9fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `191e657e28035a98f8d6bdb9134d5e14cc391d8a175e945a918c3a18fe554d19`.

True is a single byte with value one. False overwrites a byte with zero without reducing an existing larger logical size.

I inspected Go 1.27.0's pinned cursor, scalar writer and symbol-data paths in `rttype.go`, `objw.go` and `data.go`. I replayed `go run ./difftest/cmd/compile/runtime-cursor-scalar` on darwin/arm64. Native Go, the binary encoding oracle and Lean agreed on 288 fixed and 60,000 sampled rows per declaration, using seeds 17, 2718 and 65537 and both configured byte orders and pointer widths. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor-scalar/review` checks ten independent literal observations and rejects eight output mutants across the batch. The evidence covers aligned kind-matched fixed-width data writes, original bytes and logical size. Relocations, machine code, symbol flags and allocation capacity are outside scope.
