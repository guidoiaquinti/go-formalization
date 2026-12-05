# Independent review of `path/filepath.evalSymlinks`

**Verdict: FAITHFUL**

## Current revalidation

The model distinguishes the plain Unix delegate, Windows normalization only on success and the Plan 9 lookup branch. Native fixtures exercise a temporary Unix symlink tree. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `61bc58b18ca578fda6b7ccc7066ea95a6d1c6d250390b730782775e29feae96c`

Previous evidence digest `a09cca850ffa5c93343290d7f37fe8f67193f8c7bdf07b74379f66a1f20396d7`.

## Independent review, 2026-11-28

The private overlay calls the platform delegate directly. Lean models exact Unix delegation, Windows normalization only after success, and Plan 9 checking and cleanup, including its case-sensitive error substitution. The differential matched 268 native boundaries and 60,000 samples and nine fixed profile outcomes. The control passed nine model and the native Unix delegation fixtures. Normalizing a failed walk, skipping normalization and folding Plan 9 error text fail one, two and one model cases.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `9ecf49c57182e68615d081f32c6143b87717985ec73889fe23e1320f070ddc5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `327b6f057d8ded12f6b7091ba7de6888cb2c0db0bd9b7ff44d54ab64ad09de8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ccdb271ca47c9934ba58184d3ac876b41708b56c43ab0bbde7b9d4cfd8cb8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0ff7ca7fe8c4618ed15b85d7c1aca4710e1891003ba4a8ad60d4529b9119c4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `662f0dc9b2611596d246358131e1779b4ec6de1e69927b6a8b1a58c3ed660d98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `248c38db949f6acf24f1fb9e45425564397fee0d8889782613954492ea8d887b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85bf8ad90b9034a54b0872115c55015f2c5ec50386dd104d989c9d750f10805b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d192a228435fe277a51685fe57ce7c3315347c0dac6d786423282b82dcd193bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33a7631acc73cdcbba072861e98cdb16aeafc8b4ad394e3a91239df26a206f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72931839605472fa40d5c853e4b61271124fb6efea16c3fd39c0597dd3605d6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `606ae276ff84a2fd0b65c94320cc71cefa0c5eac4df4f1543fe2bed137f318a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e5d3732032615a3e9e9bfe77f428068804f9058e121be8223bf976044698ef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4f6c1f6c070feb071a0969045a1d77e0aade73fdfd6323d40c1b628ac0fd6b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5619d2d9b4cd1e9c9f06b2f6d091866cee7f07b260efcfc1da76d48dc533c2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d69a545fa2801d72c80e9e00017995e6465842aa4435f70dbfc384aefbeec5a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `675f6233b7aedbe367077876bb61fc0ea7c1f1cd8d8c3bd4bf098b0b93ee5fc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `635798e9203fd8d981d48760c0afb4ea0c1c19c2c71360ed45d33bf167ee94a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d8b653c36e7dbbfbdbc7a3dcb7786917379749554db54f33e159cc63150cb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f24e6835e8dfa8f6cfd497a8ca7ffc6d8934528f42773d4090a7c9ec1a58149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d209936f10d57a3ccb887232895dba750dce3f5741bf197d1ac0fcba56b18fb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e24b26b8ae12c2eea14345b29daf4f6a85761342311c9d686d1616426a1a5e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75ae7a8715a05402db35b4e4ffe9b5f9430858c9d8100cbe679603b68f3e7854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9f07ea86c6265fa1fd00daf9fb84f28b9e6fed202f48a063a95c16ac05b689d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a00ea919f7f55d4df37e2696171271d3c1436bf3389c5cec52701445bdc980c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3beffe93026a97419c4c384f7dc98580fea4b586390f356d017fe84aa8bb89bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a13385d70d9a2f54abe7ae6ae399b45dd7dbf3d0277f90c504d2590ea3bc7a4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cc0f73e42330b80032bfc4d7e308c7b3528bbe0c73052df47c61dcf79cc8567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `565a613903f7a5343277f2425109ffd22df407c0d8ca409cc660dbe00c3c79ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `992f10d1c129af26331b8314afac96a71a41c57b1cc9e830b6d8c2397ed42977`.

I checked the three pinned Go 1.27.0 platform wrappers. Unix directly returns the walker result. Windows propagates a failed walk and passes a successful walk's exact path to normalization, returning the normalization result. Plan 9 skips Lstat on the empty input and otherwise cleans a successful path or propagates the observed error. It substitutes the ENOTDIR marker only when the exact lowercase byte substring appears in the error text. The model's observed error carries opaque identity and message bytes.

The author checked 268 boundary paths and 60,000 seeded paths using seeds 17, 2718 and 65537 against native walker delegation, plus nine fixed Lean wrapper results. Independent control passed six additional inputs through the pinned darwin/arm64 private wrapper and direct walker and nine literal modeled cases across the three profiles. The cases cover conflicting delegate outcomes, byte-exact error propagation, Windows normalization after success, Plan 9 skipping an error on empty input, and matching the error substring through surrounding NUL or malformed bytes. Scratch Lean mutations that skipped normalization, called Lstat on empty input, or substituted every Plan 9 failure failed two, one, and one controls.

The review covers delegation and supplied outcomes. Actual symbolic-link traversal, normalization, Lstat implementation, and native Windows and Plan 9 execution remain outside the scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
