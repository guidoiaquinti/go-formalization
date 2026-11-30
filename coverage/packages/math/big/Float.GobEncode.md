# Independent review of `math/big.Float.GobEncode`

**Verdict: FAITHFUL**

Reviewed author commit `2217c4c` against pinned Go 1.27.0. Literal fixtures distinguish nil, signed zero, signed infinity, and finite metadata. They exercise the exponent sign, precision, mode, accuracy and normalized mantissa padding, including a 65-bit significand. The Lean control also exercises the alternate word width. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 2,592 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject ten incorrect observations. The native run exercised darwin/arm64 and valid encoding states.

Run the [reviewer control](../../../../difftest/math/big/gob-encode/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/gob-encode/review`.
Evidence SHA-256: `c3c6b480a932caae76a259a357d211506691131a4f6fbddf05910403d95a3248`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `98e05d392357e62d7df09c9d41ea866d7771c33f272ef400c46e5270d8dc3a2d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `793e50a828ba9d6aa4759870a45ee56bc3f29b8d06fe1e28c3ab653604011361`.

I independently replayed 2,592 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `34c07e962cd7e56f413b8deb74c43789c9164ad0975901b53cb09793f076531f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab2f3d67b5687f62b5525e53537cbdd739d55a02f8e4d822b50bf9d163b394e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0616c5d0d7a178229539b32f22aed10c2ce9016854c9405b22172c2939500d02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb91599e015ec032258760568347ddbc7e55cfdacb1b848db2aa5a64c5dcfea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fd8af05081c9b7fcbe7ba5a53b6b65c295d5654e6286cfe9a4b252020890593`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d06c91fc1ba4af65f4428d49add8b2859620d606c25b7fe41a58542e7a8cbd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc072085b1ba99775955c8d5656347526ed1e7bb972d175929561689e37be7a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c3aabb11e759a3ba1206458d907c6d0a7435320b6208786ea37077b52a2baa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55d8ef93452779d8c86a100574dfc285e08e4f248d955afcf7bcf27befb9d543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cd2da0074ccd7cec96085f7f63f617bd271e83478779b878b7ca79d1c0603ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75c9230a2a3c6134da1be5af5b322e4ef13cfd120274bc6f535ec9e01aa3cce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f05d6f9f6b2041cd861c988c76fdb6e653d64be6d95dc25192da8104367fb2d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94b4178aa3e87cd5d53ee897bf0cb8bd584752e458149d8425e6c443dd01e9f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8c582547631242f5a6ed6c75357fed810cf13829e859d3d5afcc0ac0c212d46`.
