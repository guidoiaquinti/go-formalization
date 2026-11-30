# Independent review of `math/big.nat.setBytes`

**Verdict: FAITHFUL**

Leading zero bytes still determine the size of the temporary word window. Trimming them before the write leaves an old high limb in two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 2,058 fixed and 60,000 generated cases from seeds 17, 2718 and 65537. All three registered properties passed the scoped Lean kernel audit. Four independently derived literal fixtures matched pinned Go and Lean. The restored executable passed after the injected faults.

Scope is ordinary numeric bytes and prepared separate storage, including the documented nat.bytes short-buffer panic. Big-endian word inputs are at least a native word long. Timing and artificial overlap are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-bytes/review
```
Evidence SHA-256: `970919a070ba3b806c636f2af7795a457077fdcefa50ae4b11f94a2912e4fd2d`

I independently replayed 2,058 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `7178ae847c454d8212b425e9d9748d7742d6fd87372acdf2face3e0211fc3085`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b23cbbe76a943278a3ade514f65efc16108a6de3e02c42579414ac31b0f4c841`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc26dcf6a311038b59871d4a9127d878078f1fa153340fe65c48c44cbfa9e8d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8976343bd129d22f5963c906cf92c783e19364839f3604164ca2ba562e370c72`.
