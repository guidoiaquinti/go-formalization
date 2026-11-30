# Independent review of `math/big.Float.Text`

**Verdict: FAITHFUL**

Reviewed author commit `55ff1e5` against Go 1.27.0. The output includes the public sign and infinity handling without the input prefix. The ten independent literal fixtures exercise normalized fractions, shortest and fixed hexadecimal width, halfway rounding in four modes, exponent carry, signed zero, signed infinity, and prefix bytes 0xff, NUL and a vertical bar. They reject thirteen incorrect output observations. The corresponding kernel theorem passed the scoped audit.

The full author replay passed 5,400 fixed and 60,000 generated cases with seeds 17, 2718 and 65537 on darwin/arm64. The reviewed finite inputs are exact dyadics with up to 64 significand bits and 96 bits of stored precision. Native wide significant inputs, exponent extremes, other native platforms and allocation behavior remain open. The public record covers only b, p and x.

Run the [reviewer control](../../../../difftest/math/big/float-binary-format/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-binary-format/review`.
Evidence SHA-256: `72c8e6b1c2f8abf223a302df381f2fcc48d90941be78009fc3daffd412e55d88`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `af025f1dc6923a18fd73b14343391b4aa48a657e5fc9a6def0a1a73f8fc1d3f7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ccb0fe9d8ab42f391a42c64c70c2063e57f27b95e2651f6911ee3c473a1a3911`.

I independently replayed 5,400 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `308041ff9a4b7dd84c3ac769dd457e2508958a8883da9aff2c3eb341f6da22c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e165934b94b7e40ed2dc976460c87355806e8c240069729c3bdbd44e98dcb431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ce5754ad5cdab049c6741cb301aae4eb6d4902421702611c8b363c44c49393e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `656b409760505bc8365420a5615816a0fc37f36597b22f2b5ed0ccdc983f81c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e446f5399097e9f1284ce195a662cbf1e6757a269385c2168d46deb57e62cd5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd1c5fab8e5bcc024af865e119f2b40d15f67a1b49fd7f6908785e77d661f593`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c56270705d1355f6fbe44cf54703dcae1a19a5770f065beb90c677748455fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fad7eff3e1180fc7edf5afe9cf9f89fc0262d331c8d6f6da9878e54283a16f71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d206d815cd348e921218fe30585d7555a74f82a989f1545b99f34f361dff20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b937f0e9cf4fd705c35595cebb77dd16c2c70ddee975b7f6a1719579a7f24a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `296f702a67f773f226ac6a49b7dc49b1e74f4c9c8057ebf847e51d12cccb41e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6812477e96da0c5b4d4674abf769fbe72af60d762fd7663bfe17dffc9b221ead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d557272144ac4078b62f6e3dc0e99c8aaf5080336b9f10ccd3de082e8224129c`.
