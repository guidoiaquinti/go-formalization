# Independent review of `go/types.Chan.Underlying`

**Verdict: FAITHFUL**

Evidence SHA-256: `c11551485c2a56a4b02cf703b23331b5c3c781c7a5e15a4ff024321f677297fb`

The current Go 1.27.0 darwin/arm64 replay passed 61,008 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected twelve altered outcomes. The differential checks exact field and identity projections for nil, zero and constructed receivers.

Previous fingerprint `984cc978688fbaffd4b439fa47713940a58149dbda12e487228ea011532e3faa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `270b1e5318b122a435d7d5cf8810dc72f695b98447c910c17ccd61c020a4ff00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76145b2fcd09ea5982056db887813a9cdfaff0af7f1986c01d818905dd2248bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409eea77bbdaec815a5b7b3f2e741ab8fcd20bcc80f72d45abe32eb16d19157e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1926b66278cfcfe492da69e3268b2267e11461558d66132176a087116a55f595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36ba3a9fa45d1999926a0540a40e55dc004187032ce623b3b637d5e1509b5600`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed1d61a7a37c596c9c6b8f7ccf062c5c3b0cd97603d267f0f195a8419906e177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d34ff5d12e7cc405cccdf95e66c98cf7db18549e4d33403a1f96248705fa8b4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `539468ac2f2a1531a5325b4e7cfaf3144f74562c5cb84025ed4769079da2eced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf4e4d6d7509bc9213f50b86b696ba8a5f30bdcfe7f9379da9461e71a53966ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47803f45458981dda3b764d1d23ca369b8a0d14ca2bafa6b550f1dcca8514280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c18c533a535800da978b855a44527a5a03fe795379fa6d5c821dad251727970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd8303121ac594d3e89d3646eba43678e46161cf0cc54b030792725b20b99032`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8df93627e849a66240181e8dc49aed00c5314e804402540a0f8fefeec374e5e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d158c73a24aa7040643203b50c8dffc7dbe4c69b64d366d979d372c4307859`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `304673f1b218f06705d8c8d240a82448607d7ce267083d6b2b16cbfc8b1d5d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ec32130e20361d7c3071188c2e819a41f701406cbddd5469781688c008a2588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24dcdc3215684abf2436dd23d08a2ba0e416ff97ba40f52c030386b24a10af19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a5544f84d51edbcab2a704f37f73cbb2995e2434532e9669142e4fbc7f7c1ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4891107966031f2ad8238f34b3bf24d76f28eb9e2047cc47e7d08a309b9e2e6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `784a7ea68b51ac584ca8cc0450fcfa1bd5f0680fec104ac901cfaa1743c20b30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c85d57ada113095c223eec1c7c60f3ef3d9eeb311da701c48ee5eff893f6ee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `153f26f79b63c0b1255a0f95e0639a168f242267f2e4a05cb97d60f6da10d967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7abdb06f3db29349a900411d14ef5bd954afbbc23408e70b939accbb77dd30e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f54d8178b696d471c47904074f5e29c30f720f1245b93c834f7e48f2dd1e224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7db00eb86297d08544bd4882de9ad603601135a7c80e1c8ff8cc2f15364540d`.

Returns the same channel pointer through a Type interface, including the typed nil channel on a nil receiver. Pinned Go and Lean agreed on 61,008 observations, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Go/Types/ArrayChan.lean) · [Comparison](../../../difftest/go/types/array-chan/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/array-chan/review` passed five native and Lean fixtures and rejected 12 altered results across the group. The native fixtures check object identity. Lean represents identities by symbols and models the signed native width. The host replay used darwin/arm64. [Reviewer control](../../../difftest/go/types/array-chan/review/main.go)
