# Independent review of `strconv.AppendUint`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/IntegerFormat.lean) · [Comparison](../../../difftest/strconv/integer-format/check.go)

Evidence SHA-256: `b5dfcd22755e15190b79f822cbfe36f6d7c828265afc4f2e406c8fed38941c4b`

Independent revalidation confirmed the general radix, sign, native-width and append theorems where applicable. All 64,382 Go and Lean profiles and the registered reviewer control passed.

## Independent review, 2026-11-28

The control rejects an altered base-36 append result and the driver observes the original backing on invalid radix. The differential compared 4,382 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or forwarding relation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `ad9c8d5be7e9df00b254f70e969557957e2c55bb1a9961bc4f4227945dd05e82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9b897ae25067acdd15f07a8defdb9315f9826eac7e06db841f9a339eff5f788`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6742b35cbd31dbf13274568670e663379e5fa75ddaca1af97134dba3798fdba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4fd0a8318cf0e6522e809eb6e341f6a1503464dbaa166b55e3c07a175ca0568`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04bf7b0d3a4258902a3f8af25211fe5bf9a01ebd0da10c177388e37dac6dd4dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd1cc5784f8eb0baa38f3ffe1eede32e3de18dbd20104ddb055a2cabb48ef59d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30dc82f71b7c96cc27d6ef03abab1d9f4fbf5acae36388865cd89d5c1951b8ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f20d229265353e339f84eb6cd74f0da90dd205e65a07753e37522ecbca57f22a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `379f44966b998c3136e7505de21c1f9ea4075506e74e0d104fa94a970db97b87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28b16a94cd3049abaa24cc496459587d6a42680f55ebac4b0c029f53aca8bd59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fcae99a1d692e62526cf7a2e3d4069f9a7b1f0cf5a94475eb62b53bed3750c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f2a5978920bdcebbf35eaff82f813c53b85ca685e1a975168bc8abd394c17a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7a96ed17801684ef38abdd3f662c39fd265545fd0fcce0183d82250e0dc53cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3cb4c67f4530005f6fdfd583aa8a93b95feb9e7cc85a65d06c31f8a0dfb1c74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6f6c5a6e4f93928f57e25aaebdaf9b396e9b13d0e6e7ca7207efe8f2c22a4fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d903c43de205448a259a4e4c49d36815c83afcdcb18e59f07e4d5004a2930e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58e51e7d073504b41af83044f11991cbc1122b598bb3c549c09332da2175b3e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c53debd2939830887c00b779aa2481da59d654c81898c0858ce81cb3905ad66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44e91866038430ac6efa976f2a2a1b1704770161f364eca3f46fcc581c6e54a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d785d3d40b22e4a2afc2b81b282a9243ddbdbc736467d9583aad5fedbfab1cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bab502a1e517bc6c44f2ecf0d758a7af506d55199346e6438687b57b25ec33f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92d7b62232e84c141371eb13a1441f7bf88531351c049962d6b607b8e43bcf38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63f13e61d7e40b42bd273f274eaacb89707deb7cd0732887015fc5e23d5cbbe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0594c8ce134d571ebd02d186f475e986e5199df3414280c1a846aa0872efca9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98974ad6e03a3c768fb9c45711e4c17e4be92509f518d462f6d627c5ed555455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2984899c3e829696319a18b61d7a90a37c3300387eca832ab2bbcb0cfd97db31`.

I reviewed evidence commit `148f1ba` against Go 1.27.0 `src/strconv/number.go` and its delegation to `internal/strconv`. The public wrapper forwards its arguments and observations directly to the internal implementation. The digits are appended in a single operation. With spare capacity, the control checks use of the original destination and preservation of trailing bytes beyond the appended text. On an invalid radix the destination remains unchanged.

Pinned native Go, Lean and the independent radix and buffer oracles agreed on 4,382 fixed rows and 20,000 rows per seed for 17, 2718 and 65537 on darwin/arm64. I replayed `go run ./difftest/strconv/integer-format` and five independent rows with `go run ./difftest/strconv/integer-format/review`. The group rejects twelve deliberately wrong observations across the two packages. Scope covers ordinary slice geometry and observable backing writes. Allocator-selected growth capacity and native 32-bit replay are outside this review. [Independent control](../../../difftest/strconv/integer-format/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
