# Independent review of `math/big.addTo`

**Verdict: FAITHFUL**

Adding within a two-word window preserves its two-word length even when the high word is zero. Same-start aliasing doubles the visible input modulo the window width. Normalizing the resulting window changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 2,700 fixed and 60,000 seeded cases using 17, 2718 and 65537. The scoped Lean kernel audit passed for all three registered properties. Five independently derived literal cases checked pinned native and Lean observations. The restored executable passed after the injected faults.

Scope is canonical magnitudes, valid fixed-length addTo windows, and the recorded exact alias and separate storage cases. Native compares the logical length, nilness and observed backing. Partial overlaps and insufficient windows are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-add-sub/review
```
Evidence SHA-256: `bc0f06a5ca1425d6860c192b03909715b60c3ea9a9e62217df191c27e139271e`

I independently replayed 2,700 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `afdac758f089ebbd2f66e31d62197b6cd7623f08b3118755cec794c3f96aa07c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a98b8e29c145b4edbf343ae47217f98dfde699bbd9eb9eb8d33fe84d7149ae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7df79b48d14dad4ccbabc52da94e970b1d913dca3b511a9c27c1d5a74308f99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8e7247e8527c473a1622feb836d53dd251d1e869aa7e62fd84fd9020338bcb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b17bb4395eff381edcda6f1143c78e37b467d2e4cb54b254b3a1401a68365af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cfa8e918ebd1561c224e68ad4cc89fe75c8386d3d038f27a729378190414734`.
