# Independent review of `go/types.TypeParamList.Len`

**Verdict: FAITHFUL**

Reviewed author commit `11c0a2c` against pinned Go 1.27.0. The repeated-identity fixture counts positions, including repeated type parameters.

Pinned Go and Lean agreed on 60,630 cases using seeds 17, 2718 and 65537. Five independent fixtures rejected nine incorrect results. The Lean model observes type identities, nil slices, bounds outcomes and the ordered prefix of yields. Native Go checks backing identity. Panic details, concurrent mutations and arbitrary callback effects are outside scope.

Run the [reviewer control](../../../../difftest/go/types/type-lists/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/type-lists/review`.

Evidence SHA-256: `859b440294b063d03000eb453ef491ed6890a0350c043b87826dbed891a6c619`

The current Go 1.27.0 darwin/arm64 replay passed 60,630 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected nine altered outcomes. The check distinguishes preserved slice and element identities, nil and nonnil empty storage, bounds panics, and early termination on callback false.

Previous fingerprint `a000184349bfaf42bb2ea5c62a937c7e32570bbea05d3fcb82bd7ed5538c320f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `726ac9d9b57fe50c2426da76bc733261824b649aa5fb40391bfe5788b72fd5ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9ac77355c7a1e218bf7cc77c959e61f7a774b08df32fb0979fc31bce321ec5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee8ce895e1cb7bf0610150f0fd5eac1c9b37cc60ea3d7840858813dc123d8de8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f97218c75f703c0c214635dab7401d61b9201bff88679d1ef958d9b8a39226c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e80f480456c133330c006b054ee820692754afd3a6c7e938ea850282adbc1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b18dbcf021a9b4f0a90e9359c01ff404c16fdca79e1dc601f6b3cd0b378dfc86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `412daea9ae07ed601bc98cb9f6feef619a9e4f32520b854e285cb300f8d95f67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `884335b30704ff63f1747e2abe15672d428edab0d894621376b4aec3b35f3a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e9ffd38ebd2ca62e099801b6f549d57881d68bfe02cb71bef56befed71e0d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74fbd873d59c74212fc8c5faca41d7a7e22d82e9ef62627fdf5694824d3ed9ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f05002ad95717d6cfd0d5939ed408114982b75bc541efdc2f3f048e3a31c6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `704a1f238acfe46a553b50d5dcf801edd5327de7e68cc4fce0e26648b5d37e90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `202efec013f425b818c3c467111164fc131ec9f26ab6a97edda4f9dff8bbf3f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98517a72f0c20581aafb06d87eaccc5aba638b6472407cad30e4f24dc9160e24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d726e8f2ab5c4fe5a22582d995a92043f1bd9c4db47f4cef8ea755b1717d048`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16c00925a8df3419939a00d2966bf3c209027b55b18a894b86fd05df883702eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba2bb18a28d44dab418ba0dd20656e44c9fd9c4986db76395a6ff6a847efb1d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cd459becb5a59f3e507a7d95e5f6eeb91fc9ddfbb8b70dc356cf98ea58c8e27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2910cdb3ef9632b6769bcf8eb8563fae73a936cdcf397ea3516537600bb0beb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1c331c97ab31fb8259595d48f1918879e4e617aa1dcb8e5c4c81449ffcbff23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96db6920951dd2b71c431148943a56a46f7b6250a53e0cf54017b1438792dd94`.
