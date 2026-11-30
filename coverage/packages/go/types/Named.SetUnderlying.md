# Independent review of `go/types.Named.SetUnderlying`

**Verdict: FAITHFUL**

Reviewed author commit `fb53242` against pinned Go 1.27.0. Sets the prepared origin RHS and underlying identities to the supplied type, retaining parameter metadata. The native overlay compares pointer identity, while Lean represents it with tokens. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on all 222 rows in the registered finite domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations. They distinguish the nil initial type, the resolved RHS and underlying pointer, origin versus instance metadata, ordered type argument and parameter identities, and explicit method counts. Arbitrary type resolution and method expansion remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/named-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/named-meta/review`.
Evidence SHA-256: `0a641e831e5f04b735fe878d8b5ee8097ab6409ecb706c643a8d71a881596378`

## Independent review, 2026-11-28

The prepared origin starts with nil underlying and receives the same concrete type in both RHS and underlying slots. Each slot has its own wrong-unset control. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 222 registered rows on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 13 wrong observations.

The preceding digest was `a29eb79bd9eeba1cb57faacd1ea16fc751851dea1e94e6ff04a0f04c6c58c8be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5531d57256d7a208f3d1a90a8fdb8d06e46f5f22b49e0de1332725eabaf6220`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6f650d88ccb851e52c6b285d26609334e993488e69e6a550c60d1b515e24dbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8836a7e86d5b0c2db55beae729f65ebca6bc9050ed4857897d72c0f0ea4987da`.
