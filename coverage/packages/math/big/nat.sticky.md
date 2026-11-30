# Independent review of `math/big.nat.sticky`

**Verdict: FAITHFUL**

The scope is strictly below the queried bit. The control queries a lone set bit at its own index and at the next index, and checks the normalized nonzero result beyond the storage window.

Pinned Go 1.27.0 and compiled Lean passed 63,068 shared fixtures on darwin/arm64, including 3,068 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed seven literal rows and rejected nine altered observations. The native bridge checks that storage is unchanged. The claim covers functional results for canonical magnitudes through four words. The native comparison calls isPow2 only for nonzero magnitudes. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/nat-bit-observers/review/main.go)

Run the control with `go run ./difftest/math/big/nat-bit-observers/review`.

Evidence SHA-256: `d407c12357fea47a04411c50af6e7c5cb83709b772ef636e99519378eb215a64`

I independently replayed 3,068 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `0ef8c2708e733028613a5d7f3d12b5d6002ca7d9255e3a76270604bb80b1949b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16af662532dc8a6ceca2a9d2929462916ad7869b4e07d53bb0516d4019c0b8b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `565c5b435bacf51a6e7cc6003d66c7b318a19c35831ed130d45635bf42005279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47f0cb0343482953f166cd15c63d08af858bbdc8795155e0da7ec1e24a9f78e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dde764be01a8fc6a443f03c632d9b1d34eb782d984ae489dddd79d656516e2da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1667c04d19a6ab9f355e1e23b16f3d6100432988dcd8942a2bc929c3592c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b113bae263a0aab00ee3d09b9ed006ac918db9ecaefce451251d67b96a02560f`.
