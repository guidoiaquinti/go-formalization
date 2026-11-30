# Independent review of `math/big.addMulVVWW`

**Verdict: FAITHFUL**

Each limb adds the original addend and entering carry, and the next limb receives the exact high word. Dropping the initial carry changes all four fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the shift-and-add oracle on 3,430 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. All registered theorem pairs passed the scoped Lean kernel audit. Four independently derived literal cases checked the native and Lean entry points. The restored executable passed after the injected faults.

Scope is valid native words and equal-length word vectors in the recorded domain. Native checks exact alias modes, unchanged disjoint inputs and spare backing. Offset overlap and other native assembly profiles are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-multiply/review
```
Evidence SHA-256: `ed10387de21d426b3d09ff0b683f15bcf2560833c3c2a9bff200e81c8e435f24`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3743e480549b55e92e69a5b90f2b9b11623fee1bebf1a062677587dce56a727b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4896a596cb3cef7b58c79850b7c2032ad236aed427a3eaa497d165ca2da2fedf`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a4f475eaa50ca7e6b8c8e037d3732fe1e273ca4ff3ca0766ab67e9b1dad91878`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c93fccc5cccc4aa5186651bdf78983ebe47d1cb9178d2f39aaf413a7a3b12396`.

I independently replayed 3,430 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `e7bc71a6968ec5d75bed1019d16b6ee4592b93185a5cce2d7dfb7aa46eb3ebb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5af141174bdd7b008aba86f801b37a7806b4d491fd4639a189415549efd5a2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80446899cb52498606b59703987bec82c7a92434c547cf551b955d8a549b8588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b187062bd8d3a28fdf07c4da28df7069b5f3354b0172d77d17dbfd5376ff069`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e79ace3a17a3b4415a91e39573ea5c0d06abcad3fbb74df5246cb16122b912ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85fc3b53340457f97edb9f7fc8aea541114fb182d40ae15f6956d8a864034dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fdf862f8ca5cb3c8e034633b4c911e3356a6cc074cc13f4294f5690bd231bf4`.
