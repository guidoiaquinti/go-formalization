# Independent review of `encoding/json.UnmarshalTypeError.Unwrap`

**Verdict: FAITHFUL**

Evidence SHA-256: `78f3170efc3c0c01837017fdcb2008ec329eaf89810044fa05c5e6d8c698447b`

The native control compares the exact stored error interface independently of the formatting method. Replacing it with nil fails.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 61,009 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected eleven altered outcomes.

Previous fingerprint `17d4ea180a6c313a4fa216ea6715c94d53d6659661caf009abdd454481b7d88f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c222ca9b7ee096d22bb6c14ca2d1c601296f1ff272ebdcd1749d01379df06d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bc785a8b00db45a8ca9ae576e857403c7287f5895085641e7dd5fa90cd3b8bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `045395c00da8a535bd9b92f47719a569a85ed7f111708f60679f8e9908d0da84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a0bdb2bd8ad9cd0b9cb4c2f53e9178221d67ff8e8faf89765be75436509a6aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58d6b3385876848690819069f25c15e0fa1a272c167045fe6ef54693f839a21e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edb87d42d68393b7d8fd272177cf07eb89d844de8278ece6ff9667f39798c112`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77fab8c26159ad42c8a3e5f04ee61a281dd34f6b939c8e4c90e10729a7fee308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fded73b5372379c136773c993049d8c53e9fb6cf5ed7946f80589708d767fc0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccf572cf5e5fa1c1ed4e5a4160077500ea5dbe4b5202d3c1c3e3756956a35624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16e2fc4070034157dcd3352cbbe950ff1fe99cd79f181686fa5421159de72e6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e87c0662a25dbd67a003176d0b43751e7e345f72a50cd4024f82af6e9f4920b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d924377352ac63c288cbba0f356104bf94e4170f2c69541f4f255a9cd84dcc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4cdb07040c864eebab49bbf4e7c440e352a0252d867b54403ceed94dc8d8349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e916c6508d2db53f45f86d0574cb37b1959a3cb421372b2ad3f2ed3de6ddf32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18771601ca32d9c1eeb7320853c439fae87ffb5afcf1b3a037d492ce2210472b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24cca42556f4a4902d71759a1284f6bb77314996555cce9ea2d2f983461d83b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62de966b25a74541d9b2532170483e2e76bb307d03c126e1c2ce6e084ab046d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71d5be29cf3faf959a2a6fc37c2c73d74fcf666939a8d3d9762a4e25c25fcb57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `729bb16ba429849690eee783a2f52c9c523b0dee2e401bce8568b535a212a8a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e224b29b9285afecae74b6ef76fcc5e445c60106b06f2bf0ca703d41c944be61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56608feb2088172bb006a1b7f6c10a25f084b8e4871f1a3f1fa766760b1e75a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea25f5e5fe45a35b01b69f9da02af5119edc8c508f3eb99e1174263afa9da9a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e413537fc1b6c4f15f7225bce3256193cfd604cd37370616792c122445ebae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d22ce7630106e546b9bb50f253dac77e1176a7a6f3f5ff2394f8fe0661a6e6a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6875c605e702f1053ca0f56cd529ee2b173669d9a6a00623a59aca436bb2bbd`.

I reviewed evidence commit `9c215c3` against the default Go 1.27.0 compatibility sources in `src/encoding/json/v2_scanner.go`, `v2_encode.go` and `v2_decode.go`. The method returns the exact immediate stored interface. The pinned native tests distinguish nil interface and typed nil without invoking the nested Error callback.

Pinned Go and Lean agreed on 1,009 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/encoding/json/compat-errors`. Six independent literal fixtures passed with `go run ./difftest/encoding/json/compat-errors/review` and detected eleven incorrect outcomes across the group. The scoped kernel audit passed. Scope covers direct error methods and their default compatibility implementation. Reflection formatting internals and callback bodies are supplied inputs. [Independent control](../../../../difftest/encoding/json/compat-errors/review/main.go)
