# Independent review of `cmd/compile/internal/types.Type.Pos`

**Verdict: FAITHFUL**

The nil object yields NoXPos without a callback. A present object receives exactly one position call even for NoXPos, and identical coordinates on different files remain distinguishable. Merging those positions changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 108 combinations of the fixture domains and five independent literal cases. All registered properties passed the scoped Lean kernel audit. The restored executable passed after the injected faults. Native resolves exact interface, pointer and position identities, and Lean uses opaque tokens.

Scope is a nonnil Type receiver with absent or deterministic nonnil object metadata. Typed nil, panicking callbacks and type resolution are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/object-links/review
```
Evidence SHA-256: `c7fe9ee7d6a81bd2054f13fbec4e4c1b71b4b6523206369dceea8dbb5e950974`

Returning a position without a backing object fails the fixed control. The five fixed Go and Lean fixtures rejected four altered outcomes. All 108 finite link combinations also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `d06d6cc13e91e44c2cfcdc745ce9d57fdd99ed5b634dcbb9a9a933379e557f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25a46d09367e025d19e1b6364185bde0dc4fb2ad7bba57a9b8a6c9e9e1003fc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa74931381efb876b6e5b74cd05b04ee912e5d09171477d1397a60a2b4e03306`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8867231fa200822234f65420208587a2ecade8fbe5939e255e372c7a38fb48e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f7de61763a5356d821edc24b641db5ea9811cca22fb2195a319c7933c3d2345`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3ef5cb2b0e9a024155cc4e02f09a47c6e1be1c7dc8707d8bdf5837c295bfde0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd1f6c3399961ef905c71a5df0007e835caab43ab213f043bac1b3dd0d28aa98`.
