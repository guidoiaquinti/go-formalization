# Independent review of `cmd/compile/internal/syntax.NewTrimmedFileBase`

**Verdict: FAITHFUL**

Evidence SHA-256: `8a8d9a947b07cd792d052339f4b831dbc6413943562de2829ee44dd44e40f158`

## Independent review, 2026-11-28

The constructor creates a self-rooted anchor at one-based line and column and preserves the filename and trim flag. The replacement that drops the self-root fails all four literal cases.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `ec69c0f582d52d6d2a6d3c5cbc965d397080f4e1c4e58e37d901e428b8b7d55a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b62e5a53127943640c84752da66009775a3e5f0e3b1cffdfdc745421ce55458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3266f65b4b47c4c6f81845602de23dd0304af927401c5c7d013193f379e5b28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e53ebbf123dac81acd3c966e3b30b8df85c6bdd31fb0698181993531e1741e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1913436c6dbc36fe03aef38956b52e9d0f94bb81559e2cb5139d88991f088f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a731a5f7624bb060293858bf7c83521e1f36a911e6ed1b945f6843878ea4ff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c140fd03cdfe1ac6834e0ff615bf8b358596e8666574cdfda7949ce89e8c93d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45997c851bc604250428b5882cf487def74c31f32437a07d3d3ece6c0f826c0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a846ea8dae7e4d16ccc81e80074bf7fd8988a3b2f31daca160c1f87c00f97095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5761a03f403f0eab3a6209a28fdab026242a41298647fcde8df911ac9f07de36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c33d584313f860667b0d3d4c83a6c476cd91791e5ad6b77f78ca70a6b53d2c3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dab7306d634867ab24805fbd2719294064cec2540f5ddfdfda43a4a02b9cd51e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95e622dc3cbdaf13f1b3fbdd8c2a6184e3e73c3310ecbf2d3482b38d1a1f82f0`.

Builds a self-rooted file base at 1:1 with its exact name and supplied trim flag. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `bd2c6872120d2e8d86af28aed2dfed63f71b8a13fd5114b44608f4310b5c7298``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
