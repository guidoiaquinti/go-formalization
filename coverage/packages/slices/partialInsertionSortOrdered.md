# Independent review of `slices.partialInsertionSortOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/PartialInsertion.lean) · [Comparison](../../../difftest/slices/partial-insertion/check.go)

Evidence SHA-256: `9c8cae97e9fce4d3ce9ad6b42e55a2646dc66fbcc323a6565f18b1b1b40479c4`

## Independent review, 2026-11-28

The source skips repairs below length 50 and allows a sufficiently long left repair to shift below the starting index. The control distinguishes both boundary changes. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `a00bb1f4c9ec3da1556aaed979fcc07e671d00417a6da8d3fba666d5c152b454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ffca178e8cdf52b2d5ed36bf7e3a4c981329638cb8a7dec0605a584d29c562`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1c43ba532477d2c6253b164c12903fdd043d1ee38af90a2dd97992e96a78b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `639912b1ed024c43aed665bd53be4a08c15be82e7b8984232a05f45dd234c429`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `224ceafd747f206d603f0d5f9acde7d4dd3688947c2c3b836afb3016d8b2015f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `734e141099903a0b5d2ab719d1a403d356342ba680f48cdc8e558a800de78291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f5932e929d5beec825161414225f7150add5ae0eed6d650c215830f40a68864`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07f4026097abd2aa1fb9bf64a5c6d76e442ddf922e297072a91318ece016f62b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35f4c2ff4fecb1fe6bff9691c92bb66958ca34f31fd64df90efb9b9a2fb0b741`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8090f29c60a0aec460c42f638e4066413e22e54a5fa17636cf14b9e3b330301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1af5c1bbc23136fc2e17168b68b021db41afeff9bc85375d4f2f80712e6ec9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5fccd946ff88fc767ff1281872e77398cec8bbe2bd3c046427579257db067dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f004f02db5c87e63b6737f33a914ff09b2af01018da34da88415068763c9f1e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `374c817c8b09a5eb2d75b33e1f483bc5c15cd6ee7f29aa231ca29cc221eaba9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81558ffc0de066c7c9b8fd76b89cbd8c8f40068164c31894642cc3a4f75cf629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d6f856b11b458bbe1440efc060cc2755b24e9fead1731361c29dcb10c3e04e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `169f0355b5cc34089eee3cd16be0286b86d393df5469075a640848f0d3dddd11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b9207ac3fca62f211b4417e9b36c9dff24d8ff8e677d2aaae877187d04597ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f550e01d11c425d9fbc5a7e33322435b73624e5599e41ea60bd1aeb7dfe9f048`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2ca476500c27868987548ea0b57e0fda2ef338903289a40a1e190bb3ed75f31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dad1436bcadd7246bf6ef8fe43e8ece2d4127e38cae4636b5b58b729afc86ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8accc0bdf571fd27415440077bb38f564a07d0558157fa906ac72873a4bd70ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9237e18fb0fc326e69b6afffb09a47ef517fa91e8669087c6e8c7496d88d00c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `621d72941cd1202044851778b7309bf213f5b9f2bd48efeee13ff8c2f19e43fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d78eaf8c697b8c6cfe214302a1039b7124dbd0cecd02691622ebdcf503aae69e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d23f824ab3b59ce4d3127b79cc64e9a3c43fd82a173d8499fa2bd7dfa2a2557`.

I checked evidence commit `d3db135` against the private Go 1.27.0 helper. It searches from `a + 1` and returns true when that scan reaches `b`. An empty interval returns false and a singleton returns true without consulting the comparator. On finding an inversion, only lengths at least fifty can repair it. A repair swaps the pair and shifts left and right. The left loop runs through index one, so it can modify index zero even with a positive range start. Reaching the five-repair limit returns false. Comparator failure preserves the observed callback prefix and completed swaps.

My `go run ./difftest/slices/partial-insertion` replay passed 25,742 boundaries and 20,000 cases each from seeds 17, 2718 and 65537 against pinned native Go and compiled Lean. Six independent literal fixtures passed with `go run ./difftest/slices/partial-insertion/review`. They reject shifting a length-49 inversion, clamping the left shift at the range start, rolling back an exchange on panic, and allowing a sixth repair. The prefix fixture uses start index two and moves the smallest value all the way to index zero on success. The panic while shifting left leaves that value at index one and preserves the comparison leading to the panic. [Independent control](../../../difftest/slices/partial-insertion/review/main.go)

The scope covers valid int64 ranges and fixed, non-mutating callback scripts. The boolean is the helper's own return flag, including executions with unconstrained prefixes. Arbitrary callback mutation, invalid bounds and concurrency are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
