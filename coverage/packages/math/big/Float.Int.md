# Independent review of `math/big.Float.Int`

**Verdict: FAITHFUL**

Reviewed author commit `ecce848` against pinned Go 1.27.0. The fixtures distinguish truncation toward zero from rounding negative fractions down. Values wider than uint64 retain the full integer. Destination reuse and nonmutation on infinity are native observations. The scoped Lean theorem passed the axiom audit.

The pinned Go and Lean driver agrees with the oracle on 504 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent literal fixtures reject eleven incorrect observations. The scope covers signed zeros, infinities, and the registered finite dyadic bounds.

Run the [reviewer control](../../../../difftest/math/big/float-conversions/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-conversions/review`.
Evidence SHA-256: `7573c31710867a567fb582bb854561216edb92d1abc96fcdaa12468137128c34`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `45438b9c5c3d4708b7415b387b6aa535f4a9f148273dd6d4f6d965b899be37eb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `060d7bed53669eb9da313f8d195ba0a6013591a912358496ad990f896b8320ea`.

I independently replayed 504 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `f4f92b3441c4958498d541b9d40141c74cd3e95b391d92528bc6479eef729075`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e91a15ed923af0b39130e3e6864333ae1b00cdd70d86ffd574ddb80306cd9f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eea456b766ad37a23ea7bcca846f4628ba35a473a2f83dd6794cd445042136d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd1fe6eb6cb09846f7b77a34025ae812b457b5681439466e705c0f23d7b8acdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9874b7df2ff46685f126617eb40d41e16fbef0b1cf67b014d8f3fa841ae7cc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b26f19d391c1c987b6d42108606232c05e3c2cfb3a0e5882984cd3311287586e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30da5f6a90cc90f6b3a58219a6456b029de7e491f1be0806c920186d6fda6b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c0539b7c0d7d17703ff83eae9d4e64b132744b9b619e036575efa7e648a8f80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `609636f26db98849e9f825b7f99b1510d641c04e5101021379e25addeaaf7910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c09089ea4073353726ab69df30fc449f8f8d79894cc645ca1d065c17ef18b7f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `418a1f4faa9a0af2851bc4c5e3bdbc335ed029b875496ab331d66c583169300e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed0ea3d2652b63e94e2f15914ad7eb448e01719367ab2118a18368115984264e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8806d8fb9276372b9592d5baa1ea0e1c4fbe052fe997fd18aa416e5d7d36643c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5544802c47ab102036079ae2aaedd4fa06960e0dca0d1cfae121405c98dcd35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3424574176b62837dbc637a1b2f3b40a17defaaa136c5d476096a14b5e3e029`.
