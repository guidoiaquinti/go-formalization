# Independent review of `index/suffixarray.writeSlice`

**Verdict: FAITHFUL**

The pinned loop reserves ten header bytes and admits an entry only with ten visible bytes remaining. A nineteen-byte view with capacity twenty and one entry leaves the count zero and offers the ten-byte header with retained padding. Admitting the entry based on its actual one-byte width changes the count, frame, and backing array.

The pinned private-entry overlay and Lean comparison passed 5,944 boundaries and 60,000 cases across seeds 17, 2718, and 65537 on darwin/arm64. The three independently specified fixtures passed on pinned Go and Lean and distinguished three altered outcomes. Scope follows the registry, including finite bounded reads, fixed writer replies, legal slice geometry, and no callback mutation.

Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/index/suffixarray/integer-io/review`.

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/IntegerIO.lean) · [Comparison](../../../../difftest/index/suffixarray/integer-io/check.go)

Evidence SHA-256: `777d7affd5216cb35b0a56bfba8a110fbc9ad952258dfd7f29adef57f17494db`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af112feab96fc8ab10f44edc98ba3bc6bbaab36d69fe44616c5796e2f9e066bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91540a5b8308b80711ccb77013c3320c476ada65a08929ad28bf90c27cbeab42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7567c5fbae14aacb15a6f87412807d739de19982709eba3b8e1ff11a6cf00d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bd65edc016f810b867ac0f419ead53b94402cb9ea15ce8b39ba9519c13b7151`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c060c7f6f3f6daa6649dcfd90682ca22faf5d077558dcf9c3878a75b5e827885`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7a9e288ce7ae6a92d3c2638929bd635c645f2854a0bb56b233d6060a7f60227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `501339c31aad660b07e89af13ba5464ae8c3969b208af0be0e8cfcdfe258276b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ef45be7bc1bff451efa48f548bd6d7c8d243d3965d8fcf0d284fafb43e0bbaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3116b6b24fe6d52243816fc2ff14132a7492bede8c0c8fd2af81f894f15a93c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e545617d285640b6b0495fe168be0468a8f9a77b4a28ee3c35acf3e87e27f92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff818321f09d504b04326533055f8f5efd8b88df4b3afa07630faa35d7d59b0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27f73446fd66922a06f7b3d97b03727aa66c92a727fd4c14a728338d27784782`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09a795ec364020491d726a9912ec5146b29cc18b66bd863c8a627e73b6abfd97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37696c37c09962920ca55ab0ba17cc8db1c50bee1a511c26d7d27d39e7921629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f2b371d4245bbe0eea5c1a3cd3b903a23fa2e683699b8caa3ed2680daf922b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f1e5f32f1c5a96ba9eebf9a0edef55de05d4db2916d3ebd95252897888e3fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da7d5ff947ecdf36ed63365165501601ea5ac5b9ddcdb6df244f36b038bf31cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e66c3d425aeb72fedc8bba9896c434878e014e7e1a179dd6836ceaf67238583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9c98f4d17df42a6aba90759d39fb519c2487f9d018e7e98120df1731d2904e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f525c28a599ba3493a707e4fde97f6a92233ffb0b037cdc0b98016faefa74985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b60ff6ea40b51013aca7054c7cbc2bb9238317b2664a61a5ebd5d726bbf40ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a9b3e067fde0f767320bc00425fcf2f980a07fe2b54e66a412eb07ea0b2b8f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0caaf8fa9f9edb773b5d94b77fa54574afae632950645336c183a3378fc1d3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0067e0cf7f4febf169351325598e082d11fe7d31a8b8b1847061839105b9c62d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7be134bea1aff2c396e82942237560a8dc32fa86cf4ef1e751f9d81a8cc96840`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model reserves full unsigned-varint room before each entry, writes the actual packed size into the signed header, then forwards the writer error and count. The short-tail fixture rejected fitting only the current small value when fewer than ten bytes remained. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,944 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `a2641ab54f320049a84f6aa2e7a8bb5a815f95ccd3f8af96835b117beaff002f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
