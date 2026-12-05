# Independent review of `path/filepath.globWithLimit`

**Verdict: FAITHFUL**

## Current revalidation

The model separates initial depth and syntax checks, literal lookup, and recursive directory expansion. The public depth-zero routing and fixed native directory observations retain their recorded scope. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `6c96df0f54c08194e7abf0979af50a42d97df81009d07a57ab75ad47bd0fe019`

Previous evidence digest `ecab25e9ee5629cd53f095121140f00a6da7dc9613ed3e81286b167243abec2b`.

## Independent review, 2026-11-28

The private helper validates the reached pattern, preserves literal matches, and expands directory patterns recursively before matching the final component. The model takes filesystem observations as parameters and advances the same checks. The differential matched 271 native boundaries and 60,000 samples. The control passed twelve native and model cases. Cleaning literal paths, skipping directory-pattern expansion and allocating an empty result fail two, two and three fixtures.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `88d576e82779b2b919a80f370c5b091e095681bf50802b39869068e3f0c7b0df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24da3fdbfec551f836c01aae479d4e7fc4f272e5b40b4a58568a89af15b24da5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ccb0129180d334c66b60ed2a7db2c362b3741d80bc2994d62ea8acc51a7063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9035a1c6978d96d4ead047695ae566a877c3171b360fa99d45fcf5fb4e62abfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c35501d21ce02e3d6f8fcc38fe2dffec667deb1d9365ab6c47c47040dbaca334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d75ecd18ffeef1fb7d767051c8347fa013f76f306ae119b89a69b991c68e67a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec910f7fc19cffe9c08e609e2e4fb0f971bbb3643a06b1d157d4488c1db2974`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56fc3b7408a5d9ad41cf21fc1f89cfcc1572722f67d167f591f74ed90623114b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e5e9cbcc4549cc6f901e6f029b72504bb8149e8bf05203b08acdf5f330dcbd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b21892c583d8803979b5b5959af101e260277a7191c0dec707b4e26514a301ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7e0b1b0ec77dd1c6c0dc193ebd074a1167a1bdd33977592df3b1d9a71361f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0cc4a8cbff229cb3ff49b3403e372659aa850148a9726068b0686a933f10357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b0f65a9acc8236876214bd1162b1b4cc73f906b8828bac215afce8ef48818bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a78daeb6cf98599b0c2e39acde511e52d59cf31bc3cc3d020127d7da23f18d5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9377289e33873ddec8f50f55803aef2ff859fa42ded698081cdb0a66f0e5360a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f3ac4eb09252b15fbcaad6682997da69dabfb55f1f769b6117c223747048f30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9804dd9e5f8005bcf91493c021281ba64840182665f15baeb079257f304d1381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `032c5168b7c2cbf2bc917657f4d18da0a62e29f11c59d17c8bd2377b5e9470af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185102b842e93c1a63c96cc88c43fe780480579582e1c27d2503b91f4644bd90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ce3c47a2cd4c51d327b6bcfddd8723804b6b1cbf7130f89d1e6c4731038ab38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6db50b38f1620361fda98da9cd69323f271c46f8c3407ee74823368d6e3f7b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ce40654ebf870d3537d76bbd1ff095f0cf42b41dae673e53259843c80a766fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70244172da928c68806b5116a73d10cbba42f57075f24941fb5a90f925bbc40c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7c76dbb6835a6869e57fe1c26a69f66420788c35066cc4ab688d32b677d054f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df66218b35df8dc456c7aa31b086165bcc9f5d356110d7acd96080c0b79ca8d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `984f07a296dabf2ea900300aa37106842ffcde16443f4482a4db66feb7b8567e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14f417004d9766ccee45a3909c1da364350a75e99e7ba5ae2d501ea513f4ca77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17483f84ea43b03d6d3216042b5b14e031a6e920458ca9ab8402ad44ee32f429`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `508d9697a63e01bc16b1661c449ad62afa0bf94407ba4f45e39295481bad67a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28b529bdccc89ebe9a7da878334dadcf5f7307f95f21a4e341fe7d0233906559`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aada9112704a61bae0f268183377f18d08b24edb86244789edd63ff9d788a88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d791879a8405c26d9e06bf6abf925400ef660f2c70bfc4a1a234ddb08ec8e741`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25bb9bbfe8ff62cdb9691c3d651bd465bf598d32236dc75ddef6a9f4b90ccf32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6445f2866916ddff37311217491b521d14ef3c1558c83439227d9713666d754d`.

I traced Go 1.27.0 `src/path/filepath/match.go`. The private function checks exact depth equality and performs its initial Match validation before examining path metacharacters. A literal path consults Lstat and is returned byte for byte when it exists. A pattern splits into a directory and final component, cleans the directory prefix, and scans directly unless the directory body has metacharacters. In that case it descends with incremented depth and accumulates directory matches in traversal order. The Lean recursion follows those same decisions. A recursive split removes a trailing separator, and the equal-directory guard prevents a stationary descent. The Windows drive-relative cleanup appends a dot only after its volume prefix, leaving no metacharacters in the remaining directory body.

The author checked 271 native boundary patterns and 60,000 samples using seeds 17, 2718 and 65537. Twelve independent literal fixtures passed both the pinned darwin/arm64 private overlay and the Lean executable. Cases distinguish entry depth 10000 from 10001, a direct leaf scan at 9999 from a recursive descent, recursive success from depth 9998, raw literal spelling, absent and nondirectory results, malformed patterns, and accumulation across two matched directories.

The model takes filesystem query outcomes as explicit inputs. The respective native filesystem and syscall behaviors, and native Windows and Plan 9 execution, remain outside the review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
