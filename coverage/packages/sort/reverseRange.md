# Independent review of `sort.reverseRange`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/RangeMoves.lean) · [Comparison](../../../difftest/sort/range-moves/check.go)

Evidence SHA-256: `c2797d123e1b2cff1aa89a9c88bba471dc761be96470fcf0fb095f044cf5d3ea`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c73db1fa812df33faf32c462e041c165590fe9ae2522d8db34c2fdba5111614d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7453535828b5afe5207ae38b9159b23f89a01e42899ab8f80de9249fb556d71c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `98caf386b4047bc5a4c17b1c10323b970e241bc64dbff623d770456d0150ffb0`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `05b812724965b1373f7d45867c9f1a21580c256f1abc701ad901d42c7957ae87`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3a841658aad1b37465059a982a3619bdae9bdd2a3964b76ae0715064a8b21a3b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ad29c5d70649ef237ed216b231c59958338384181a3cdeffc29e6f6e73c39b2d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `35f135254f235cec604f26fe8bbf82cdd44b20eefa20021fed0d41c7b53bfc2a`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `bb10447b237db3e629e74297ace107640f995fe50a92e131875498ffb4b1e889`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `4cfdc48aadd16ce7226547c5ab0ca561ca2fde49017ebbbaaeebd992d4561d84`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `de6e0aa801c1c259e2cb3766564f46cfcb2ea84c5eedd5d4d14c7efdf19af809`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `dc5fc595b8c78b94504e83555394adff7bf18e91878a70f7b64d9dc711045a20`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `eb71b29de439186a7f468e56a67b1991e016c45b7eb1b29305698ca08c798623`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `13ae5ff38b37aa4dc86a4eec681c6232f306389c91c505ec9a0b71b290dc63ae`.

The source walks the two ends inward over a half-open range. Lean emits the same ordered swap pairs and proves their count.

Pinned Go 1.27.0 and Lean matched on 455 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. Six mutations were rejected across 16 fixed trace observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f29cfebb17bb8a00037ff13821ba2b36914213894015228d9c585759d716ce21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f1448d89e7d8b6f63ea3620dd31446f4293fdec29f5549a74d0da87cab8e4c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0470bdb2a3b6f1212f9ab7fff319cb39a64f00635267b064054caa109efddc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9083d444cbe0b8b489eead62cbb9ffe0510e651e2c6c902b8b15ef6e2756feb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1546c3c6578e88f9655ae5ec54428f5d3d9462d9859bb228c13db70063fdc20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4adfe1ec9848bfca4c92407963e54942e69540e9e09f01d89d49267d1ddcd1f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59398408ba52a821b916d56236a8abcd1b62bc6e986c2122135c5bf9a89f8959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8daf7d57860b7732d0e9a1921ab5d2b0788f0a216b921b92950c456854aed5f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `791bb45162ad976a96811bdb90c87ba5fb865f420f97ea3b7c3e7afd9657851a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7b43a9c2288d36cb5fec7b6bbb2123976f7ede3a74a9d74ae1eb6edb4eff855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd25248d5a4638f3e32179817a4657698b713e84335df1ec620fa19fbeb6310c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a78e428a84945e6ed7eb838470a027fc9336fdef8219e39ab47af7af026fa3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c921984652af5b157aae5b53a71112f0b937ed85e2fd16c4d5eda83a1727d16a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `640464601dfd598d83f0f9dd968344febac8c2b053362cb8551d923a038d4d33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7fb13a82077f75659b3778b32d0919e4d91acaf950eae4a26044018bb8ffa81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `422ae6a487ead45f209a0608a7e23bef98dc2ed00fdc052f84002a893185fb4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc5452f475b9f518c1f5a7bf0a4f87b8dee9460057c1fb7f6b885156dcc47aca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25067f6315b3928b04a54e3a3f334a1aebf2d56ceba69c2d2ee57f9fedd9302c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca5f293a1326dc5c69fee82a3a05ec89994ef43b9466a932b9523e5ffa39fde6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb4dc58ded3a9dd975cb69081377603a208ee243132fcf9b1588e61a1e5a3c86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dfe69356db8cc68c3d7e23147f5fe613afc070756002a236dcd57db26fcf10a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612d8e0bfb375a11b485edc0494f594a2e4d8c91187211c8143f5b7ea4fa58eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d03ad357e62d0c4d9445985df3741be45db3bc5c000d0aa25d5359a45c77586b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8e42985e0abea0fbda9db6691eacf5b4f5313651e90e8dc8499f12f7ab25ea6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21b55055cf2a177339b8578ece3f57e5f0c2dede586244788ae593a01f19a32c`.

I checked the Go 1.27.0 private implementation against the Lean trace model and the independent permutation oracle. The helper swaps from the endpoints toward the center and performs no swap for a singleton. Reversing the order of those disjoint transpositions changes the observable callback trace. The native overlay calls the exact declaration, records every Swap, and panics if Len or Less is called.

The author replay passed 455 exhaustive geometries through width 12 and 60,000 seeded cases (17, 2718 and 65537) for this declaration. I ran `go run ./difftest/sort/range-moves/review` on darwin/arm64. Sixteen independent literal traces matched native Go and Lean. All six variant-specific mutants were rejected. [Reviewer control](../../../difftest/sort/range-moves/review/main.go)

Scope is valid index geometry with nonpanicking callbacks. Rotation requires two nonempty blocks or the all-empty case. Exactly one empty block is outside the pinned caller domain.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
