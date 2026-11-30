# Independent review of `math/big.nat.rsh`

**Verdict: FAITHFUL**

Reviewed author commit `29ed6ea` against pinned Go 1.27.0. The zero-shift copy and same-start cases preserve higher backing words outside the written window. A full-word drop reduces the requested write length, and dropping all input words leaves the backing unchanged. The corresponding theorem and scoped axiom audit passed.

Pinned Go and Lean agreed on 3,726 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Eight literal fixtures reject eleven incorrect state observations, including capacity decisions, exact backing, zero results, same-start views and panic. The native scope uses normalized sources up to four words and bounded shifts and bit indices. Shifted overlap, other native widths and resource-limit behavior remain outside scope.

Run the [reviewer control](../../../../difftest/math/big/nat-shift-grow/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-shift-grow/review`.
Evidence SHA-256: `86a64b6d921a8e3008427ee3c82359c2a5fa53d357fb117b2a89dcdade7dc499`

I independently replayed 3,726 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `a43d8f8b3c4fa26c84c2ae915ae6e12deea5fdea4a251526ddad7a56c93ce9c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `897bfd8a5462f9ebaee5abac55d404490a2ad7fc7545993dffd7a6b66913dd6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c65c8d9152beca34d880045a91e235f2322daacefec994d2b33091a74888448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbcea7697aee1879d30078ce47455dcf6d60582721c1ba486ac3387def1f9891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c095ec3691d91911fabbf6ec95f68712ecf77838df756144408534891a65326b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `495888bd34bbf0dc1081b668da6c260add993ed6d7354ca58316541ae226911d`.
