# Independent review of `cmd/compile/internal/logopt.appendInlinedPos`

**Verdict: FAITHFUL**

Pinned appendInlinedPos skips index zero and appends each remaining aligned position pair with the inlineLoc message. The literal fixture checks that the prior diagnostic remains first and the two added records retain order, names and coordinates.

Pinned Go 1.27.0 and Lean 4.35.0 matched on 880 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537 on darwin/arm64. Four independently specified fixtures test exact diagnostic fields and reject the six observed mutations. The scoped kernel axiom audit passed. Native evidence covers host separators and ordinary resolved compiler diagnostic metadata. Filesystem operations and native Windows execution are outside the replay.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/logopt-paths/review
```

Evidence SHA-256: `814f0a3284b0c92b1373821f2ce8edf5709760a7313c356100988809370ea3b7`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0e1c911e7ccf70a4c2dc57f403025aa6b9738361cd9b561609ab4ebb2e6382c5`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `525e9079b6600c1e268b0917cf2cd946266feae444ffb3b961b120e465b150dc`.

I independently replayed 880 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `2ffd229fe3d7afe6494090eaa542b772c9bab0050d67157837d71261b0e93ec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c113e633274fdc8f9d29d7f282ab99a85842af27d7d4ba533ef8bd696178ab4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4414bac1a2d63c6d91d2682c97971480b8d80ed0a2c090363b4086f0dce0cfa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bc85b3dd8561e02e57f441c70808459f8ed665217dc785ecd823a6991a2ab39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `691485c26868351d05358e992f7cda1bc742df52a7247ffe7ed31f645905f120`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ae026bbc14b205686742c24415aa14af45c548d87dd051b814ce5aae8a014b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54e82728a4a173422c50ed2a8613149cfaaf3a9da8d2bd523e9dd32640d1b7f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `546c8af60039956ed0138689b9fbe4613799cf4aa1dfc329bbd418b7982e6dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05e4c89fb0676170de1abb67a2ca6c1e564faf6f37d53d22c1d31337413e0cf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89d3ede2881abdfe8cce44f47a8fb81acca1dd767a1f702468c6aaeeefff8a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e87256465a0338f0c61c0050a16662656ec88fe19ea57b483fc8e75e401fc25f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `983f330132aa716676310d8f2e98971f892fa87f9b72a7375a610056e6a0300d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca329b97f64b81b74ddf1fe642f49f497995ea7a682d59bb7ced24997b8a7d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d6b9820c1c6dd687a9b34c035055c5f23b1628066d59bbe25b62973dc56fb41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0000e0af0962f852b2965f9c8921c3c6e7a7fd18bc541ab7a09617eee701ccf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d74b934d701fbf661045828abfb51f38516ffb5deeecc9458311dac12cf5a758`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5205f8cf4d589588a188bf055d218f303523208b509b1ac8fd9e106d93f5ba67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3c81873efe6466eb8272f0aeef114498ed3942cc58f9d47784edaa42b464f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fe994afe1dfcfaae8d2c9499dfd5ac28b6d432a4694222fddf502069287b6b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e1dc455ace2ead7d14c257a1eeed19e6ea2d39c73afb56409b665219f4fd85f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebc8bf219662757ffb771a0c9d27265df511dad6158ec356fc88fdc4789bde8a`.
