# Independent review of `go/types.Struct.markComplete`

**Verdict: FAITHFUL**

The source replaces nil field storage with a nonnil empty slice and otherwise retains existing fields and tags. The literal controls exercise absence and existing storage.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `c31cc230b180e29703f7cb8c14323fd5926d04f019a020dbfd21247e0a8e8577`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `d0aa507392d01dce73488ea05017eb01b8e68aff0b27efc3e239cc195642c820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9647cda162ad07cba510734319fd320c06b97cecd98541db9c6d8457bbe41c26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c50673d2adc478a762082b21d2c618eb0d20f6718bc4fa28e21b86b00ee81b4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5b5e9aaf8a857ced79d69025a0706f81206fe1478ec8cecefef9397ea1e6275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee8426873b38dcb18f658103d6246f5cb746eff5825ea42bd0734142bf256a58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d86c88bd20e9a92c6e9494d7ad1ab8240e6d4b39fa173d37dc8e775a8a94b563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08806c4f13419ffb912ff7919ce4ebce06f43f3dd336743734d4dda6c9017b40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ee3c54eb7b574208cbc99ffec8884dd2a4ce40437ebadc4c3fd79e57874730d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03439348ba77b4677979366f2d9bd374635d535a58106189249aaa9745400cf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f352cd520da53a56091ebb0349c695bede985e75da188e08c845d002eaeab83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f675b6d6982881c0594ccc1fb1cfbe538fc8fb6b7ca50dd56c015d9d684f5fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42cd0fb6acdb75740675dc720a2c5a25d97cd5ae88298852d1878dbd63c8f988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3f63b418a15ca80c645fb76093752b81d804f7a57f1c29fda8211d4f006c7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63d250c26f8ec677665964b080a227e4375f05e1d1a9389f49d2c36f979f90a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1d72212314512c269c78c32650fd657d0977b156c7f4fbd2f3f922672a035af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d51dab30b4515d1ee242a198c945547ddf994205509d443d534cbb9213e8b56d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41ab1c89397c36779629ad07aed10b84b4dbb0de0208b44e12290c37a2ec1bea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cae0e6a94afee617da5bdb1df2d780c6e71e85530bbbfdce00051392516d9dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59064f814c3d92246f07ce3bed7b0bf364d34374021b31f518ce16d8978721e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8ea37e6e0293460e24fdb97af6c2b3b2fbb6f9ea2bfd75dc0ee94a0725284df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75458b9e53ab07c4aa7ed1a6e48fcffe2f49d72d128fd6e85e37a0729f0aafd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8641028facc46e5a72d71171e6639d0f7d5e13b15c3d599d847c3e2a79332c68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a5b29a7d22cb888ff1afd8e1ae2be4d3f787fc45944a259e9afa62faff24204`.
