# Independent review of `cmd/compile/internal/ir.Class.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `16fba07c6af4057383fa33ac8c733e6df26b19fa6d2a24f11d4e1d9a40d58ac9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `49937590dc956c348cf2641ccca5adf94ee83c1f5e09e66cf12b9232c7b70272`.

I independently replayed 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `91725c908dfb0e85e94b3cfe78135f7399d4b0d0b8ccef6bdc75994038baabdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72bde00ae301a99f6e29b81c9fc30af5102051e2442f3fc4e4d8fa815fa603c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e91ec0e09171a05c499f4aa1b97fa825f1b9047ec5b663458886d0352d82204c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d4d780e6539ede872e0c987fd5b2ad1d5ff1fc9ff3405a01db668a742c9ebb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a06ed9808187c1d1b064c2a0bd5e9cc25f5239f6794176ee9928b8a651642ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab8c16fe8f500c8f0bce32d82566530af710cd79a62d2c7c38ff314a0213306c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15e5e5248dd7378797ae08c2f26da05790fc48c59b0cf63e2f99c06972deddf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3fc9b9aa4a2516ee7389b151eee00e3ea5b212e0c565866d2342a5a708a5d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c86431a3b237665bbec8b3b465bc7dca781eca56787a20551fe1481ef3682a1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd3a5272af1607e98ae5cbe0b2c9c36d090dbcd1416fa1113f8cf378cf22ddb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30d33971b6df5329648cf7eb14159d7c7a6407faa5b551fd86ea25ca0050d010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f56f031f5cd85472592fa189c77ea0310ce542d7055835bd5e1500f4e052f61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c7e61c5e30c05213cc31cbfe8de9639a2f8ff624054c399871e79301766bdd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b14667508e08193dbf8944be887ea3c496b0f5226ddf620f76da1629b052d5c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `471dc6c44a0967b3edeba6674f7977a89b208d52a766cc58657fa4aaceb869d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `628c2b3c5cb04d6c1769468d1d00540cb3e2e63ea9b48e72afe5ce54ca6e8c5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14758b61cb33598d876ec4f1c50a7749c26e7d1e1138bad8eb3a2c6f2e848b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e9fb36908ed900fced4d8c544afd8da50f084399e7fe4cf8e8576311ac8af37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57545346894e9151ced6571047191f1458905aabb5d523278900eb3ecdc2c450`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94df0f024245bff0673f562af59c575523e4e241f7202f0d33575d6b8a7a082d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2b9f4117471d448f5eb45031299fef89f9b176a6977d9e8118f6fafae3a343d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab4920a2113f184f65618ef0c01165e8e1df2a1c28b2aa8d82cc361131061bf4`.

Named classes retain their pinned spelling. Bytes eight and 255 use the decimal fallback.

I inspected Go 1.27.0's pinned compiler enum tables and functions and replayed `go run ./difftest/cmd/compile/ir-enums` on darwin/arm64. Pinned Go and Lean agreed on all 4,096 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/ir-enums/review` checks 11 fixed cases and rejects seven output mutants across the batch. The scope is ordinary operation and class metadata, valid Unicode scalar verbs, and valid slicing-operation codes for IsSlice3.
