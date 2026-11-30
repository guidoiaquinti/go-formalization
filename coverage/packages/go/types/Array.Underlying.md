# Independent review of `go/types.Array.Underlying`

**Verdict: FAITHFUL**

Evidence SHA-256: `e8f54661d7c81c0a1a924ffc9e8531e37682f800fc7e3aa2fe15288952cd34ca`

The current Go 1.27.0 darwin/arm64 replay passed 61,008 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected twelve altered outcomes. The differential checks exact field and identity projections for nil, zero and constructed receivers.

Previous fingerprint `e5427bc09deb19e1d8856cafb8db961f742106cd93cedc579779dca95061371e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `960777bdbd551f477fc3ed5efbd94610b1787ae9ba3f52609b445f6e8dfbbf14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45a349987be427b08c10b1fa6ebf44fab770489beaa5826a90af3bd95067d05b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63fd010f7e512b77f73ad8b92f8535e0aa78715f0e0fa63a87e4ce6a59326419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7fe44b0b30b7c2500c1dfdcfc0d1d8ffc5a8d60d1fb6f79f27792bbb801c85e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef5f67b5026ac1ef72b421371e3c9eeede172e568d65c74b717f379347b69fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97b4e662ca97b0ebebf2f2ab9f7ca4826495e10cd56b2c2bb5e2861196bd80ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fdd105d1413efe1aa689a0cb331b96f4d6d5ae87e3af9db00d2b385f20aafe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f61922e65e08ca86e245231c21689386cf86d5b8d9d9d5e0337465464556a9b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a8c344ca19854bdf800781b68ce3554c08bb1a372512afb5d828e8c709ed04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc6f824677af430e7dbc229d479b24e31fa92a230f28c17bd5eb1efaab75a4aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54ae2bfd87c26301903a75af510a020d7157e7c992ffb38f9a36567ce03a3d1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ad8c0fff27d91223ed359d43574bdd592e113e1612c850493b1c044bf9d010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e55769b765fbfe09308e1dc12d83bcdf98f0bc5f6666112c3d61a49a2c65faa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `646474ddc35ea8a85e9839a44565645e966f2dd098939f36acaa904f01ea4128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65b74489622bc57da47c206290a70c04f73a33d311490c55577f34bfcfb07d0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b194401e602589f922275c946c46cb9cd22349073dea0baa062c0d1b107484b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e41e3f4c298473df4eea171f25d8a8a2fba0453e6e5e8b9ee52035efe8ebf8a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `688b94bce916fd5735676bb5ac8056319737a13459fe53ddc6587db447fbe8c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ec9ec3b81db6c67755cc394c8b6ce9837600fb5a7f1c836371480b39a7349ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8b52af01aed0f0b9357d57b703b5915b79748252ffd5b93da57dcefebdf5f79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a126f41b5ce1206b8ae3068986b5ae8df2011bb6be56c5c2b82d1a5f4728d56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b420187cb0f9506bba5ed3abcbab9b8901336bcc3af8e6e92fbfa9016688810b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a6c0fe98ab80c4a3eccadee01e9e3a477ee2e34ff72f71ce67b9f09c312d8ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `794975ab3f0856bba1616388c6828fc9ab33a2140aa397a17a672b947b1038c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `044685c4f02228368a790f74107818df05a21b9bf75682cf7cfe8b954c2ed7c3`.

Returns the same array pointer through a Type interface. A nil receiver is boxed as a typed nil array. Pinned Go and Lean agreed on 61,008 observations, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Go/Types/ArrayChan.lean) · [Comparison](../../../difftest/go/types/array-chan/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/array-chan/review` passed five native and Lean fixtures and rejected 12 altered results across the group. The native fixtures check object identity. Lean represents identities by symbols and models the signed native width. The host replay used darwin/arm64. [Reviewer control](../../../difftest/go/types/array-chan/review/main.go)
