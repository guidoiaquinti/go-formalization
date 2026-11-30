# Independent review of `cmd/compile/internal/types.Type.IsStruct`

**Verdict: FAITHFUL**

The pinned predicate returns exact stored kind equality, as checked with positives and independent negative cases.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `24bc05412d6649a5914b795c12c0f321342d6b3c1bb52287bbf197afc5799c1e`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `20dc330e453a64549ec5023bd6a301379f1b021a9a40949df06b8f6934ff370b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bdb2e7ab2d8f567edbce40feb68fda10b80a837209f3a9cf2b9c4420580f5f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3fd97399cbadbee7b7123792bdd3fbf5fc8a17c87404862371746bf5e5e4f86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `124c5d787782eebfa033b8a927706e4c221d2dfb95f9c50c01a6c81e4fd59d8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e68adbb23a4dfdc779862092b906a746ba2913c21557b74cd880b1b82be21e17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df5d926046272a473d7a7c0675d8a69be90c60e00771545250dbc9c4b924b3a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47638a1022488e128f94b77438912f6f416f334b4f1b110014495f72d54f44da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `014315b76a52f36751d2e852805b71544a988bddaf79d765c79844a7b2c1a105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b7352e8f60049caab4899fe0d844b8dc254d89a0f53d635bc063540e7e8124d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d39a5b5b86508285e6890a4df5d4b6fc512e61d78c4757cdb4f7c67766066c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `417f4825751d9692dbc468ddd27a797a1b82c4cd63b364cce7f83620f875f50a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bd51253e577d258201bd77b5e52c0fd665d81752ac22a4e052cb9a628cb9fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `905c5bebfc3b245517ab9b86bb6b6f790be498855cfd14e07565f4abecc21c75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef88c7dee82a15c1b2b82fcc5f8ab3600a2a781db1043ffe3967825dc652494`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `925dc9d5fb6a14420b5211ebaa3de6d832e164bb6e0a6f68ea4f2c320c599a53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec16893db5f7e99486327e68d60d958dc0eb28f02b5beb01d2da7d99e94b0396`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `632187a49b729703581f705731740103e822a848bc3e484e418167b8b737810a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b020f77aff29497ac6cb5da8119d2b647011f24c5a9e7fc0dd9f70e6a61ba86d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6196996514975645b11595cab863a69b125b01cdc3063c816fb9ed09874287c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a33a13e83e81bbee2d2713d1e264f32a49973b7a720d2d079bc8fc8d30192a21`.
