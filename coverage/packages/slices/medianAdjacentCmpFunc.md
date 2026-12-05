# Independent review of `slices.medianAdjacentCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Median.lean) · [Comparison](../../../difftest/slices/median/check.go)

Evidence SHA-256: `b19e6b3a8adb5c7d56c198477b70c43a822624fed6e8952bfc8c80ddc6602d98`

## Independent review, 2026-11-28

The native fixture distinguishes the first pair, current center then preceding value, from forward operands and checks the prior count and callback trace through panic. The shared differential checks 17,497 boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `5f00fe60d686ebc897b2fb221a5180af5ca29d9d11603a9c9ec784cb3dd07089`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09bdf0775cf8c076ed5e7c2cf8b6f2573ac5d8f61f4bab344ab58731a08be7b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `897bfdb976063b946cc97e47dbb2deed03f11d6e676d5a9991ba71f7073cfdf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eac333cd42aa15ef61fc680bc8458268f8931743ccdcb3d1ab4b8a7fd1150db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c22ed90f9f4bbef6ce0f8442c1c56c07c50d4289f3a3b3827cc3cb87b961099c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3e23b30f8420b08d9eee3195fcfced32f44595af1aad047a559412cb278b625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7d6ff9e2e60bd62df07b36466ef2b77277a331fd446b3fc936efc77e8ff394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9e4c26ff19c2c1c46377e0c246340359f7bd69380829454adcd0f46fa92a2dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e9b6bdae95b6e4482bb2cd5dcfdceaf270f7693acff7e1bce6162cac172a416`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `599c4cb83e94ebd204f8b4170f4016e8e4e5d2f9990b8e5ac6e542a30b8e5173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a175fe308f98223cc9964ef6ef32e82a6a3b5441d6482d1f2489e7fc44fc5b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5b98f94fa8d9703266245e86ffc9af48d80cc09fcfef3972c7460cf5d94050d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f968c911364c8c0274ae53bc09ac905849e5bcce46c2e92078e15158d5c895ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9168d3ada06f79499e159c625788c1ffd1574c2fa515f4309a73293d0b40a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b55b77238aa8674a9ce82d774bf24b4005afcff7f9ad2505243812c5e4df8a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e848857074d7db1f902d0dce38f62e25bbc414cfb090fbae3ccd181819938686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7486f08bbefd351d1c2224636145c81865161d0de05ab424e685f3f18f1c8c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e79eb0a393dad1de1a6ba9de607b3d9691c1cd27cf5ea71dfe6e585ef358066c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `775c57d0b2b06d5ba6aabe385d4acf70de4b2d5bfabdf48f1d9f7b0a606fe0bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `564f936bc91534de5d697cda88e0797705ca120842f069f40d293f2c1d70d517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c52d006327b2057b143a5fb28f62fb16a7997fcc363d76a42a1b5005f925cafe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f44a372c85af08f46bdb77785b37be98af50395a48f6a7281259f58f8c7f59ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b988d68b7b600ce22746569913a9380b565b423f48aa308b628c7d2edc8858d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae8a9c65a015124ed2a7fe90c3d60f9c9f63c7eb7800ec69d3b39c710e274b34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `795873a656a2b79ea254812d40fe5b5bb82bd64e3ff461f537f2d32de548d4db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67825483df4d0d8d933af22c42d5e8ef9daa8d19ef0c018ca3eddb8ba8a44710`.

I checked evidence commit `ad94719` against the Go 1.27.0 helper and its `order2` dependency. The returned indices from each pair feed the next pair, with the second index from the third pair returned. Each exchange updates the counter before the next call. A callback panic stops the sequence and preserves earlier increments. Each adjacent wrapper supplies the original center and its immediate neighbors. For legal indices the backing remains intact.

I ran `go run ./difftest/slices/median` on darwin/arm64 and reproduced 17,497 boundaries and 20,000 per seed 17, 2718, and 65537 against the pinned private Go overlay and compiled Lean. Five independent literal fixtures passed each declaration through `go run ./difftest/slices/median/review`. Two negative replies followed by a panic preserve counter 7 from initial 5. The callback trace `20,30;10,30;30,20` detects an omitted third comparison, and `20,30` at first dispatch detects forward operand order. The fixtures also distinguish general indices from the adjacent neighborhood and cover nil counters, ties and native counter wrap. [Independent control](../../../difftest/slices/median/review/main.go)

The native replay uses valid indices and neighborhoods on int64 slices with native 64-bit counters. Arbitrary comparator mutation, invalid indices, concurrency and native 32-bit execution are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
