# Independent review of `math/big.nat.isPow2`

**Verdict: FAITHFUL**

The source requires the first nonzero word to be the top word and that word to have exactly one set bit. The control checks the true exponent across a word boundary and rejects a nonzero magnitude with occupied low and high words.

Pinned Go 1.27.0 and compiled Lean passed 63,068 shared fixtures on darwin/arm64, including 3,068 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed seven literal rows and rejected nine altered observations. The native bridge checks that storage is unchanged. The claim covers functional results for canonical magnitudes through four words. The native comparison calls isPow2 only for nonzero magnitudes. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/nat-bit-observers/review/main.go)

Run the control with `go run ./difftest/math/big/nat-bit-observers/review`.

Evidence SHA-256: `34b9a08a60355f4d3654e60504d621c66481266e5d74a6d2cdcffc32d7b21520`

I independently replayed 3,068 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `5a277df127e86fcb1bd7a92d83ef312f440c2cfbd185e871d0d3a6bc5b1abaf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff3df6ddd692cd40785349c9178483d7e6d5df17584417e3198641ec47a8d6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `187d19d68701ecdf9ccfe93c35d89660962d5b858234f259489d873ddf30c0de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `976c62c58ada8dc4e1f064d2ceda438c45e3b785f94251a39f1a49a46618b286`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db63201e7e197258609665b46034f36cb8c6ece389e11a67447182d5e342a141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76171ac7d300ec3533f9c0466fbca116948eaa31db765cedc435f3075377e0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71daa9cff198c1a12052de84e8bb0515e0a347fb8de9f4be36a81475dc5a8267`.
