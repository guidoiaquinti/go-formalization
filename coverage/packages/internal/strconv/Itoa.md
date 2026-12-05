# Independent review of `internal/strconv.Itoa`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Strconv/IntegerFormat.lean) · [Comparison](../../../../difftest/strconv/integer-format/check.go)

Evidence SHA-256: `9fd57b7f3b841450395707b30a8c7278a0e1e4ce260b501ee94dad5b02665053`

Independent revalidation checked the general internal theorem against the pinned source. All 64,382 direct native observations and the registered reviewer control passed on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.

## Independent review, 2026-11-28

The direct native call exercised a 64-bit int on this host. The fixture with decimal 35 rejects a hexadecimal rendering. The differential compared 4,382 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or forwarding relation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `04a56b5bf00dcd312f3a23e9339b3f48fa8536197b0e54505e88670f898d9406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f47486d1cbde1f56a3703b117450f0ff5679afdcb08849ce1a699fba7ab8e06e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2dabbf0a3e9a9490899f65bbc2c56fa47280ce0cbd8b8cb9429216ea64a5860`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa34cdb20450f324a14f7e0521f95989bb640e10839d47a0be899f2ddcccdd9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8bfa17b740aa17d431905ae2e26cb46e7d3823a7bc13d11007f7c2d926b17ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25a2fc53fea1e8405259eeb080505c64bfd0e0cc3d958f6ef5bdae8349695d8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dc4fa5ecec09773fb0559db0b906d8fa947c77ee39bc4355738da87308b25e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60272fa90ead28e7f96766fe963e8dc122096514b216b87d0d0460f18008cdec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c84ff8a3b6d9f1f03c58463a9c2de48812a91ab09384a5856735f6a7dcf91a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c7f38bde87651653d3fe8e702d47409f0d3c27cc699d115d27d4e445e472992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a10aab59392eb3b7be7354d2fe33c8125fad3db8df900e6449a07c68beb3ae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c483b49c2aec6605c100f0b194a716f464657ed3a67ad5a9b3e7daafd6d5902`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a48cccc89986b3940893ccc68cef452e04c8308553c7936f48443628f27676c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `862bd03e7e12f080545914921f36f260f7ee91981c9a67a1658e1724a5b8e4f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e922edd7d1dd4adab6095f9e7b9a2b0cec75be4148503384fa16e5e5463457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c644711ede5a009dae0ba5eff48c521372bc8ff87a414ea915e8e83c59568e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b93aa93f206855bfd2489771505c7f7005389a8f766eea3a44ee9a63290e7404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b106d5c3c58d1feabc76e79c67eb317b6c811b35c74309f2ec1b8ed56732a654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `876420046884b38fb6f9147e24363e03ac4d83feb6a1ac916b90259e15ab65cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce3e9684541848692fa19bbc7df775a7caa97ab3e275195969b1e160c2bc89c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a5d917008aad2edf5d623d7336b427d03f54138abc4715eba4602d5beae0ed6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92a1e71d20664b8f3441d0894b5145bf3dd7512b3de75e2d1c1600cff916e9ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2a8cfe9ce9bf1d301c38c0fe9a451f7b3d18c3625aa7ed900489d446922e651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96814fd30de44f5c372b936cc4c39fc57e7bff282209ea492339192bf900b1ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e86c30a7f136dd10b93b564773af8930066d661b0cc513abc53c79ced59e1123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9235b7fc729c8b509f290b412b7a668325210cb388eee8ad3d0301171f49e381`.

I reviewed evidence commit `148f1ba` against Go 1.27.0 `src/internal/strconv/itoa.go`. The conversion extends a signed native-width integer to int64 and formats it in decimal. The review uses 0xffffffff to distinguish the 32- and 64-bit interpretations when replayed at those widths. Native replay here was at 64 bits.

Pinned native Go, Lean and the independent radix and buffer oracles agreed on 4,382 fixed rows and 20,000 rows per seed for 17, 2718 and 65537 on darwin/arm64. I replayed `go run ./difftest/strconv/integer-format` and five independent rows with `go run ./difftest/strconv/integer-format/review`. The group rejects twelve deliberately wrong observations across the two packages. Scope covers ordinary slice geometry and observable backing writes. Allocator-selected growth capacity and native 32-bit replay are outside this review. [Independent control](../../../../difftest/strconv/integer-format/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
