# Independent review of `go/types.Package.MarkComplete`

**Verdict: FAITHFUL**

Reviewed author commit `d2dee3a` against Go 1.27.0 `src/go/types/package.go`. Sets the completion flag to true and preserves the other modeled fields. Repeating on a complete package preserves its state. Nil receiver panics.

Pinned Go and Lean matched 150 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures agreed in both implementations. The control detected skipping the assignment or accepting a nil receiver in 2 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/package-fields/review` after building `godiff-go-types-package-fields`.

Lean uses scope identity tokens. Native compares actual scope identity and observes the constructor's scope and imports. Covered receivers include nil and live packages, including a synthetic live package with no stored scope.

Evidence SHA-256: `f7df8edc137d3b64830675d6d2c978996dead07317d8b6755a87b6cb496c90b6`

The current Go 1.27.0 darwin/arm64 replay passed 60,150 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 3, 3, 4, 3, 3, 4, 2]. The comparison checks raw package fields, absent state and the Universe parent and fallback identity.

Previous fingerprint `749a5b0fcdd4df917048a54f70192a813f1a1b707a7c2d06b8ded61eb57b8217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `860fe3f50697aff6168866591bd079014e65c6259dc5ca58b411835a7108947a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff8c3e6727167594ae72c23e7c0671487a84ee2718b2121f27e22947ae8a2450`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d42865ff3bbd41d544a46b514edf0da9d7efea9208731acc84f0d9f147d2bde8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13e2b9fd9b590cd2b5adcd92571ec57fc7da4d3590ab91fd2fa61aa59f627edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a1e50e69d46ac30655019a633357a707c1616dea4b1633ca92ff8389824cf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14059c6c9382bc418b54b123493219c599a860c780728614050ebae0ee6ea1f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8d4cc194b5c36b1c4d8a10e9ccdf392c919afca037bc610873e871c3b56f791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `819471ccb04affa2ca09c20f66ffbf7e8f4e096520b41aaad5f4e0efbb3cd0cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd7c83ed0edb28ff581f3c55bf0f61e4ff0994f16e68a4cde4587e990acf6445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `160c21ff2d97172fe89f85535caafb1da366f5aee06861fa03cd5282a6ea1469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `034079f1bccd1f820744a9e3d422b96d96a9f94554c8bd87f3afbeca38975393`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e15ffcc295beb6601f6de60e10b096ac7a79f1a13d3c46c95edf54e216f5136`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f95b1df23cdd594ff63c3d1ec8e123217a429ddb81aa48e0ad83bc37ae374539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ab0fb8193d3b4ee26484208610285d987d019c411a0da900e6147021370f235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9f930b4fedc22f4fc66e11c1371c9780c8dc24c6a86479b63accec00743fba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b741a7449daec733892613edd57b31a557c566286fcedb2d71cfa70c688d55c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1a2ed7c879dccb13819f8a1bc43604ec29222bd53cb9b8ecabe887c7a6624aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fec970df2a220994b98bad886017b55ced5633bbe479c73693da4fdc8493a8f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d4b26de9cc9b5d35cc1a7320c12f50d906918dd0eb03adb8a18c764b4c2c035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56822d6a1a87910008c6087e04a79fdca0f22f7f0c832d414c381f3558d56f2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d80d3198e250d9115b040252a880c8b0ef972aaeb7d0aa5f7f5234652ea60576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5daa16938a0aa5bf06afcc52dbfb4c3a5fa9c7bf2e9d1e595350a8a2c1fcc95e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05d70e962f86c88c674f2f5f6cf0f06aee9ec2df27f1e7cb323232a3a4068da3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a21f6485394a72b260ae68283db134434c7079a242ca293e95af4b87c575f2ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbe243fe55cb2c48f557a6b132ef800bf2e34f361bca6e410b7ab6cdd1791377`.
