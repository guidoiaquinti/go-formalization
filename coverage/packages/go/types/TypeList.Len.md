# Independent review of `go/types.TypeList.Len`

**Verdict: FAITHFUL**

Reviewed author commit `11c0a2c` against pinned Go 1.27.0. The three-element fixture includes a nil element and still reports length three.

Pinned Go and Lean agreed on 60,630 cases using seeds 17, 2718 and 65537. Five independent fixtures rejected nine incorrect results. The Lean model observes type identities, nil slices, bounds outcomes and the ordered prefix of yields. Native Go checks backing identity. Panic details, concurrent mutations and arbitrary callback effects are outside scope.

Run the [reviewer control](../../../../difftest/go/types/type-lists/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/type-lists/review`.

Evidence SHA-256: `ed62c53f84ace835e3ab8970553af5095ed0a85015ce374c415bf1b37d56645b`

The current Go 1.27.0 darwin/arm64 replay passed 60,630 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected nine altered outcomes. The check distinguishes preserved slice and element identities, nil and nonnil empty storage, bounds panics, and early termination on callback false.

Previous fingerprint `0ec7380f0957e7b3e18d245c9de19dd60b00b73af0051962e2f93f5cc9fa8f15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be0b33cd4a365a5a0936a19dd920703e1d7c6ff21d777d65b28e378293fb1aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0e9f2e5d1dba9f6ee9dc4b73201182388380ab4acb9bef72e22f8e90e34cf1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27b2284836fd0c298d0c3960dd7762712efe343edfe76abd61f7b680f098cd58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0f031c23e9e9473f0de4601124cec400ebd01ec7ab1505f9f64cbea159e9cd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd747393d6941fa334bf4cdfa8019c3ff0075cb863c5d22f40bad62ca1c57808`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be699b174a0b0c0d7ab71d7c78201920d6e1e6ff91e1b44e8e810d774ab431e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec34b0455ff140218f60f6182cc02d5f5267175c0101206b5f9d45925c46c08a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93fec98194e0ace3e85de9ef208adf1d86c402ec81170a18a2cffee96df3b4c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f52834e9a915fefd8a16cc40d0433a2976b4aaadc3745d19eb3ac9d245c8936f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `511a0cdfd175949826fd4f46dcb1c33743d9b942f4d98ae03be7e4d1aa02aefd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6079850728147fcc46fc4e27982ba5c9abd13d98a2eb567033d54538b73b3485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dffa891c02b13eba885b3ab7f660e7902534eba2fa9949caf38307f5138d3de1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7b8316ce74de6466205d2f150d1a1786d2271f5df7264af788b3a53371a8e01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da4c9d52699e68e6b005c9bd61097959be464b3aeb36e56f98dee306ceeea21d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34db5f0d1a50c44f102c7a35269922053b176f74e6cdf340a668ebd5971d5dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `092cb979a4f4fc79c6fbf2c90ff74b645cc3fe54935e657711854c0c37cbb033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c60acdf6f6c767bd2b0fb51236e801ff07bfd06f0ed4f5898b4c5aad081f223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37e0c0146434aaa8079c231a352652c04b65ead590396ab15ee706c586ea9b97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf0cc5f669912290b1117191620fe136ef54ed2f811d14383aff8e52f5b7eec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dc966a57426f9cdd7ad2f2bcfe39bf3c4639fe7168abc1c7c61df04a450a397`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a7399cbdf60a773da0968cf6da22ef4b7dc3af77840e3b063bf96dadcbfea13`.
