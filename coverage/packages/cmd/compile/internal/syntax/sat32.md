# Independent review of `cmd/compile/internal/syntax.sat32`

**Verdict: FAITHFUL**

Evidence SHA-256: `dbc272662113012c2aba79ec809840ea34abbcadaae5f92d1800ed86e7d2c05e`

## Independent review, 2026-11-28

The source compares the unsigned input with PosMax before narrowing. The comparison crosses that boundary, and the identity-return mutant fails one literal case.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `03f21aa290f8454c48b0d6a4c6cab1e8ee47ff9799ab3a8b30d739267792275d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de27d0843581899658fad012502babe2f62f43b65599a90adf71580cd2aa8fc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e102fbbbf73e3ca9e32ec009ad77300854635f7f7a2ec970fc2cfc7e849f501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b21b416e8af137294f916b32275416aea3a0c80b9eca1b960f6a2004f13aa11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77c9754d00d83565e83101f1e4746f0931128b80889c4a7ed75a7edf78db429e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0b50f94cc4b6ac4f27d674ea08cf90a546c7220c9b016028b87a103bac4d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7def9892271729421afd703717e8e42583307ba39bec8fafab3a2f03ea31792d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc38e994fb4db42bbdbd251acf830f5ebffbad6881dbdd3d7a89d20222a123bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d4d0b0225bcd534b25265a76f0b9f6ab20e5ecc45413c0923c333621c4c6c0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `226234c3b152cd9440b1c9f38380df20d2d0dee98ba0e7e668ffa66f4a33bcc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b30acc348bd4f23124a490a936f3a0ba7da03b513c6123c367f8f5af6548f4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `842f76204283c06bfa6ed938e5fb73c3d78bcf578e80db5a134de58fdc6cbd84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cabc3c14409124623f8376c4581381374b82532ad3315fd0ae6d254a0887fe48`.

Saturates the input unsigned coordinate at PosMax. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `f1973878a50b4925cfa43c490026fe4b3c38571198858633f8d1aeebfaa9c2a2``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
