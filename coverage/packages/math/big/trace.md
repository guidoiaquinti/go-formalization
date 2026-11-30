# Independent review of `math/big.trace`

**Verdict: FAITHFUL**

The pinned helper prints the literal name, equals sign, formatted integer and one line feed to stderr. Go captures the exact sequential stream in a child process. The Lean line protocol removes the trailing line feed before comparison, and the model appends it explicitly. The literal cases exercise an empty name, leading and trailing spaces, and punctuation in a name.

Pinned Go 1.27.0 and compiled Lean passed 60,390 rows on darwin/arm64, including 390 fixed cases and 20,000 per seed for 17, 2718 and 65537. The independent control passed five literal fixtures and rejected five altered expectations. The scoped kernel audit passed the registered properties. Scope covers normal signed magnitudes through 513 bits and printable ASCII names in sequential calls. [Independent control](../../../../difftest/math/big/nat-debug/review/main.go)

Run the control with `go run ./difftest/math/big/nat-debug/review`.

Evidence SHA-256: `274c9e18de1b54a5eb3e022569d2eaa0ecf484c9d55ac5491cdc6196e4b4a641`

I independently replayed 390 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `5e1ef870e0c6494db8b58bd96159a5740680ada68fff51e4ed03f0b9cbb951b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f458c2799ed2f1a9674940776b6c4e9715f3c3d35292067a9c2b89073180ef05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59b5f7b800151c07e2d1031adb1e3befd8af02442e5e02861d40421ab7f89fd0`.
