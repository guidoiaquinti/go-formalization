# Independent review of `go/types.Package.SetName`

**Verdict: FAITHFUL**

Reviewed author commit `d2dee3a` against Go 1.27.0 `src/go/types/package.go`. Updates the raw name while preserving the remaining modeled fields. Native nil receiver panics.

Pinned Go and Lean matched 150 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures agreed in both implementations. The control detected skipping the assignment or accepting a nil receiver in 4 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/package-fields/review` after building `godiff-go-types-package-fields`.

Lean uses scope identity tokens. Native compares actual scope identity and observes the constructor's scope and imports. Covered receivers include nil and live packages, including a synthetic live package with no stored scope.

Evidence SHA-256: `c677bbab3e31d98d6eecb749857a5052b8bdadd8e28b70781841303ca1397272`

The current Go 1.27.0 darwin/arm64 replay passed 60,150 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 3, 3, 4, 3, 3, 4, 2]. The comparison checks raw package fields, absent state and the Universe parent and fallback identity.

Previous fingerprint `bdad970f10e0cc926fcfedbc5f63b663943f3be03f17b92f7ea218e3c4015ced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d62c1e4b0b6007395fccb6064b5dd8776903606663ad5e297ca0691fa23485aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c609ce403a127932dbd5c2a7c1d389314e798a135429e2b58b77e53f082293b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6897593f5bc84de1edc54cdcef68a53b481b775e133288ce266debbcf9287d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa1e2cef00b84cc47d3260c4bfff0cbe473469985588b37411ab48154f37d725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c3dc3543979cb64b8fb276af97df89cf0c4cd5b94a71e80d8df3f156eeb0d69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36aaabae6f68a4271f7aaf263bcd87cb2cda6afd7a1dcce81f8baa38a2e2e140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a85acf02969d3bbd667ec25254197a7fc286d40ba6eb7aaf97ebcce93f091cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1ba5f87d90474c6639937b4f85f88d17dd3b885c4c1172650891f14ceea626f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07ea19894eb45dc48f8fa03859761841dd0c923140e64e55b48a2dfdaf4cc23f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12e9c39c5772ddcbb373d733f088f4cf120c0133cbf4b03e37109f6fd1a6183d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc2624f0604e1b4dd07786dee2ba6278fe7c4cf2e67d221b96164f726ced943e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70490a40619bed70cb449decfcfe865ea76a7df4bd43239ddbd669a6825aee38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d8106e1d71dce41eee5f24f13391fc9c5f9d1d77cde0dd8487de0c9d6b87273`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a326233eeff30d30debe1b07fdf8bbd16f7464aa69a1ded53721a975220cb7a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fa82d15f999029fd493d0732c0439e190a7801e248327a11fdefed612a950cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `149bd8fb2a877f7eda83562139b987283fa24e8ed32d5dd3bbade1fc2d1633f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba8da87546cb7c96f9e2c88ad5d0894d5893ef950c72346c08bf8c6a155527fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b18b4d2a384945433497b7c83a68baa2aab886bdf7b8ca26a0d7023c73f40406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d856bd4d229a03574c48462b1a7d0913c5baa539940c7baa5af4d4d0be105288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f512b5a15b197d8a352a3d301efbf4c6bf242b77ec0b2806ebfaf63785911d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94b4670a5f870b387b46d5bb9eb7fb8a7b9ba8cb9361bb28281b7b8e8588ded4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3b7f1c0b5509bb88f6d455e91ca288287f949f6c7665f810a9cc96410cd75be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `577f1bc99c0558e8841604f04a267eb9d67b4eb24b07b13b16feba70ae6aebf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af821b8627be16664cef09563a19321913da299a74169bef2c805ec59fb5d7c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beb6974a9c40c40eb8619fb40222cebaeda94993a9d769a9164233f023678409`.
