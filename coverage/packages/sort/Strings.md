# Independent review of `sort.Strings`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/TypedSorts.lean) · [Comparison](../../../difftest/sort/typed-sorts/check.go)

Evidence SHA-256: `9279cdac5cac33f2c9880c92a4db9099c1cb1fb5d404c28621f22bc0a2abbe57`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `77365575d0b043cd62fba2bfd2e5b1eb70e957b00225851ead6aba9adb574400`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a5f6f8e8bf01fa1d83e16251505e14b7dbd957d7eeb121946813576a6b4a0a4d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b7329d50a5bd576d1172c8f812f140d20ddf395eabd7b52f35c7d07cfc85578`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c45e56022baa350cee4af25027ca016840ac05246a133fa93137cc96248f2553`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5076e10f73408ee1f26bc0e7faf0d51b049deb1e7f338fd8d7f1497808fd521a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c01e0151225fda00cf40676e15524df2b50e4b9c5b73f0e12c2e0bccee001268`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e6a92454fae24ea593ac04e4632cc0e374060095fd3b3def155d39082cbcfe36`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9965674a13bf5a0cc5fed48bd6cf9408873596d51df91d189f4c84dd97ba1cb7`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `0fbc2bd814a692e22ec7cecd84ae2a71950518036918cbb99be5e48775f7a1f9`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `7e196fdfe8ce67f69596cc799cc53d42270282271da4ed19b889cfc9d99d51a0`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d36b686a0d11f04e3f2684c9b4ec177ada49a9c07acf59a40e6f7874a2c8e65c`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c882bcbe4ae795cdfe287e7b775af83677aca1e67c5a8c37ac1daf1e56cf3654`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `4c07f68919e6d9e0e1f110e9a4a4acfe81a3d42989ba7bc87d7c9ec7cc65bc1c`.

The wrapper delegates to slices.Sort with lexicographic byte order. The model preserves malformed UTF-8 as bytes, and the control rejects normalizing keys through rune decoding.

Pinned Go 1.27.0 and Lean agreed on 102 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed nine fixed cases across these declarations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09548815fe7a55095f3951c711ced3f171d286be7f392c220efebdb3de0dd43c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dea0aa109226d5bfbecf6d8c0360da6c771ee52050220322f4ae1948c910a48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d92942c2871b34e78b9a60bb0fd63ae3a77c708a770d5f87b0607a9358a8d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05f9bf85bf1cefe2b057aaca429173d36a6156c454a90288b3bfdc123c934d88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce969ba2148066368ad539a1c10bebef464a5b70cac75ef3bdd46379eb8c560b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70df1b0a8ba5c8bc7b308a3d1861e75627abfb96988c152c3e929b28d969c892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d00bf895e49e5310e0f1e1d7543f892abf7b4dfd6ece898edb69485ac0d932a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d56f059d8098d17a5f74e8af7043e08b47ab946e861512969d7935f54e8ea98c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efc08d6640cb565a1829f8070255767cb71563e6422b36464a1c66f48fd2e014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `493f4e8ee7edca287d9c7208b121df70ca06875812f8fbf075902681890810ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eda3326a4708b76e9c2e919580c8d225fe5fcd52f78f5b82ebe7406d2ff5369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd2d17d87b7fae10e3bbde1ceb1e0baef3ca4fa46018b80ebac3b679171f9115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4deea9203223e3f34a2e9aebdcb5d27d9f485f4141d9edec0ad86c0304029a47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73753f42a4a142386e638159ee9c6fd10232d8bef34e4e9e161c559493d70341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d481ab0d6f372976e7f4704984181b3556876e6700ee2cb8426e94d046b390b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b69e0df7ff376d8ed85f6f29976d93139c31659e9c5f992f0dfdc796a3e1c96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b271815bd4d410212e729e319f68225ece28c0042a3853dbf414b3b5198b83df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afacc0d2b18fe72ad3a0d74ea23af45d2ef983f6cff966c8c19f35a329963b05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1c7cc2fbbc4dbf00d3ef32e9074700225039022bf9aa8e0e97c91592d74b394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae537fb24d9f98ad40f8e5ef7a21489248a0584876c3995d20202c1a28d2b13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8795a26bfdf9bea549db0501761e29d2ac1befe001c98a753b89e02b4b0fc60f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ba1b3a5b85c59b454bf1d437fc460e12313cd29929aff7a2e0b4f590b7f8a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf730889b51c9ec734723640f888a20b7c1858d48a33e5a030d075b08924be0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b887028b6477b959e6577f1609d41c381c3deafecb4ad8ba43b03fb03766e7c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a155fb108351b02bd14ba66d02063dfa587a733bbc87aec02810785e5d4e9817`.

I checked evidence commit `a6a654e` against Go 1.27.0. Raw Go string comparison orders bytes lexicographically, using length when one value is a prefix. Ranking strings by the number of lesser inputs preserves order and ties. The independent fixture detects a UTF-8 rune-key mutation using invalid high bytes, the encoded replacement rune, NUL bytes and proper prefixes.

I ran `go run ./difftest/sort/typed-sorts` and replayed 102 boundaries and 20,000 cases each at seeds 17, 2718, and 65537 against pinned native Go and compiled Lean on darwin/arm64. Nine additional literal cases passed both implementations with `go run ./difftest/sort/typed-sorts/review` across the six declarations. Exact float output observations preserve payload bits and reflect the pinned permutation. They make no stability guarantee for other inputs or versions. [Independent control](../../../difftest/sort/typed-sorts/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
