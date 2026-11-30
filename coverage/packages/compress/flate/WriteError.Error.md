# Independent review of `compress/flate.WriteError.Error`

**Verdict: FAITHFUL**

The source evaluates the offset field before invoking the nested error and appends the returned bytes unchanged. The theorem specifies one invocation and the exact prefix and returned bytes for a successful callback. Native Go controls additionally check panic identity, which Lean abstracts to the outcome class.

The pinned Go 1.27.0 and Lean comparisons replayed 280 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. The scoped Lean axiom audit passed. The model is scoped to signed offsets, raw strings and the measured nil and nested callback outcomes.

Nine independent controls exercise all four methods with pinned native Go and Lean. Using unsigned decimal formatting disagrees on 4 rows. Replacing malformed UTF-8 disagrees on 3 rows. Formatting the nested error through fmt, which turns its panic into text, disagrees on 1 row.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/error-text/review
```

Evidence SHA-256: `feb37befbb54a4fe013ff235f909aa5dff7fd65577f4d695f0dc73b99a03849d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `98ad366d060f807eff0cee6ecd3afd312236b89195ab61f2e9587d44e2fac01b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c4da209f55003abe1c7223284f198a0f72453da95aacf05b28dca09d5cd201ff`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca2e24e372bad3090460d2575f043589c89095fd1d094d0e5cc1433346670d1b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `33070b578cbcbf21440617509ddba8a7dee1bd226995e27b94d64df252a650c9`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `df5a2d6443d97b1c06b996e47369857b3c9228597cafa93d6b04b71e7f465e77`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f7d10d1a25319d955cff34bfccaaea2e65a07b6a1a89256177dddd72d3a5e592`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `152ef37b5efaac251f6edd12994dfa6f20ebda82d9df451f5240c4e9572c57b5`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `acc17eddba873c650b218e6078d718de7a466f46562e76d9076748ba0e71dc78`.

I independently replayed 280 boundary rows and 60,000 sampled rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed its literal fixtures and mutation checks. The scoped model, differential and reviewer control match the integrated files. Previous digest `95f47194cb158f4dd150211fa703bab3979331f1d2ecb85461b37eb2fe92ce9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af661cdb8754490b9a46913f6ce14d671e2bdf517bf481a87851940e7a9f7223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b121d322d33777274237653694c7213ebb5696521ba0581e18ffe8dfaf0c29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e725b93bcb68c914f838ef2086e2da32ada99f895d9b556d84cce944a323a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75405e968efb9ade696217f4dbc6c84a190d0fe5148f9e9acbd94706ce5cd4b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb2d24a3b826800a2a7676bccb7fb4a60a461e2849edc28c5e6179d243c23eef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b99c4ee9264b4679d19d6da4c3e83796c6f3749e00908021b17495696cf8745c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0efe4d30edb41e466f1c70effd13ecd9d3cf22c802643201beec34f07b300749`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18a35e8b7b601ddd83955b5e0d71ae49388d75b447669dad99eb03bc4880fc08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b21144334e3ce9b169ddf2742e8ff8e8c4e21f1c68f81cb0a2dc0800c7eb573`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65409d729b0af0805fe237b526c4d84b7bf1af713e730d665326065d07c89ce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `347a01c128a50c3caf363769f4a87eedd88140a64980790e18888151b9c402f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87eff58d6c9120b525c19ec1c8981a8e9a24bbd85e27ba8b6fb1af0edafd7e77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cc0133cabefa42f7161490bc3a06c9d117a7c8e2fd93cf9f9b56022654146f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `542b4c7c6e4781c794c85d74d2e49196f6dfda2d479b924d4953cdacc900c12a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19d0cf51cbe286b57964ee45bb5c4971bc636ac5772d518fa3078652a49f489e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a05b5f65841cec3bfca0a134602adb97153c46a2890aa9d4784f0f8fe39d457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8392267f5775f202f6a03c8fa22ca4c94c251863a3515d68bc45cf279d43354c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1952df40ee1663ed9d2690307214243dbd87a51594c3fab7474e241448f40322`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79b7debe92336acb7a6e439cc35d5b7c78577cde634169e9dd3d5176c054fd26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `356d4fc995e918067e5e20015586c1e86701f753b2e7d1a06a354989abd0c780`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630e5f42e42d0354171dab3447e929754e457130b84f77a70f81b55abac0bb53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5ed47b859a9ecd6520d30f977f8b89e71acc2e95128b37056b4d7e571a795f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `372a68e45eb4de9956203952257a5682e335582cda3f3ecdd1094886328f135c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8292250d0e2b610499ae9a8e12095bd169c6a05330f15b9982cd8204d1323913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `054499d594cf4668afcc2b4fca442e63d9bc5005ba53359a3404a6668122e5b9`.
