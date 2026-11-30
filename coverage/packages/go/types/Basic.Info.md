# Independent review of `go/types.Basic.Info`

**Verdict: FAITHFUL**

Reviewed author commit `e0067b2` against Go 1.27.0 `src/go/types/basic.go` and the Basic arm of `typestring.go`. Reads the stored signed BasicInfo word and faults on a nil receiver. Private synthetic values exercise arbitrary bits.

Pinned native and Lean matched 576 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Five independent literal fixtures matched both. The control detected returning zero unconditionally in 3 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/basic-fields/review` after building `godiff-go-types-basic-fields`.

Lean abstracts the Basic pointer as an identity token. Native comparison tests the concrete pointer in the initialized unsafe scope and signed native-width fields.

Evidence SHA-256: `da03d812a2a63683698687ee7fd56821bda35ac16e2c2cbfff57ae8931b3247a`

The current Go 1.27.0 darwin/arm64 replay passed 60,576 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed with rejection counts [4, 3, 4, 1, 1]. The overlay initializes the private fields directly and distinguishes a nil dereference from an interface containing a typed nil pointer.

Previous fingerprint `06e65e9b3a389cf411a228e0faf0ed4a3c4ee7dec020d139142222971d1a88ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2bf2282d49100e68f372d40d1b2399fd43c5ca6ab7346934391df28e4828d54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8c740a82b084ed7d669e7ad704e2fb39f4d66f7dc845d41b4e2a2143b86aa18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `765eb9dc14360836d77c9452d5d67bd3e320e8fc09dac031a3d872ab37f63658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea63fe688f3946081b624467370478fb2220bbf0d48c43e4d77b475b15fbd13a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f46f154d38c45e83ef039389a59f7ac73f2496f08a05037371a3e3dd8b543924`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cac7727dd1bb9bf59e2e4956a6d6c859fdbeb9c1f6ead272fcc715aa19ec4bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfc520c0459e614d3e8d1489c175d027caf4adda3b5e410753c2e65761832c35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f96d724493d9fc54cee101507b90b689ac67c33ea3f5b7dec7599cffd1d10fe6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a784b3340c7ec9147b0639fc28d024223dee21476cfb8a797b7dea3fdbfbf818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37e5ee1a23ad2a29dd7f0c321253e5b75ddc15b8989c16a63d1696483d939549`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fe05797cc064608b22b8eec1ccc0a30567ab3a4168476800ee588540ecca2c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce0d67e3c707dd9af8fcc7dc0673e64808e0cc4d4a28aecc5ea37ff3f0901970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a43a5ad52cf8e179a80442c74d6d19830915393ca2a527b7cac970f93b890419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd7f67a201601dfb622c2fade52ae037043f1727f78be623370ca3c360f7898e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `462575ea8d42fc016769b7d1f9ca16d42441bfe4c1a8648b441114c09cccd8ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac576600bfec53a250246fad6b13e86ab6e44fd4ce504e012e9ee60aabcbe2de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8e3000f2f9f7f121b634be2c4da690cff06c8c083a9a85cf73d70fec681c600`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44cc3dfa409564984f5ba8391157751d4df07f523030e4f003ef732dbd09a564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8baddb26f2a54ce0e060a7e2c5c4c2ca09cecbb9ddc79a23678e06f1494320e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08dff5e3660ab78362477e80855c22b512522dc0111dd0b64130cac3e8c204e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d9094a38780821134fba3ae184acd9d3fd77e65d680c276e402d0e319c42ea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0790d1c845a746cb514bc1c0ac5368c9436d5e47dfc138c8cdad75fffb24cd7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2fd8ef2fc6f5762785aff6553e14fc16b678ef88ef7e230dcf3564d183b2d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2a7783715ae9ec09798ea9883b76344d64b7d3be22a84a7cdcecdfa558582b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a2adb96d1368288d6be299e58a631765a2e88b35f7d5585475ed55995346d6c`.
