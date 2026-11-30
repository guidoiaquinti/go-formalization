# Independent review of `math/big.Float.fmtP`

**Verdict: FAITHFUL**

Reviewed author commit `55ff1e5` against Go 1.27.0. The hexadecimal fraction has no redundant trailing zero and its exponent is relative to a fraction in [0.5, 1). The ten independent literal fixtures exercise normalized fractions, shortest and fixed hexadecimal width, halfway rounding in four modes, exponent carry, signed zero, signed infinity, and prefix bytes 0xff, NUL and a vertical bar. They reject thirteen incorrect output observations. The corresponding kernel theorem passed the scoped audit.

The full author replay passed 5,400 fixed and 60,000 generated cases with seeds 17, 2718 and 65537 on darwin/arm64. The reviewed finite inputs are exact dyadics with up to 64 significand bits and 96 bits of stored precision. Native wide significant inputs, exponent extremes, other native platforms and allocation behavior remain open. The public record covers only b, p and x.

Run the [reviewer control](../../../../difftest/math/big/float-binary-format/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-binary-format/review`.
Evidence SHA-256: `8800cf53808aa6756bfbafbb7b3b33ab071313ed87c18e61ac6b72e54a88b3d6`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `132fa92446fa0106842bac422890e5af7e08dbef762cb1b9b972b674edd01cf4`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b390e86290e6a740b9f3cf47f7895bf946d87a30da109a2694db7763047ac9a1`.

I independently replayed 5,400 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `e9154576a33c82361009320a553dc6e6d056d53deacd6e7b82f0ff38abef6ae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb31069a9daa9e4ad4767e412087ba9ee24696fdaf71a4c85ec1716124374022`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acf57807d3d48c42f23e64cee83f6939c509a393a914085d771c2ccebbad5c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60a813cc514d2a4ffef0dc3ee9c24b4f3d6103c7454733fb341d11d2837f8ac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8479c11d4304328a0f9ecb7748f4f4251f732627ba8dba94f67e63eee4bc738c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `919ebf91be048bc1e3bcb5e6076d77147d1217bf9d7eff3aa83cd60085fdadcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aff9cc37a4f6c7ef7bbf2e8bba167301ef70ffd6f4408f699a8ab9baa00d996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29b68edb308ff79065639f8698366c8d627d9eefd2a6ac3abf975fcf80a3f86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1102138bb6db78f3c024d661dc1fbad17514d12544169c103066f3ad6e91fa8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27f462a343c234daca53d07fa3cb75ef38c5070eab5c3be27dd33c4be371af0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91e2db5fb48794e6e7022b2a39888d73316600032a9fbd3395957b8dd4c0d6e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5414af546b78f891731fc240fbcb9228a7eabdbd08625109a1857e18423818e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea1710f501ca2a27be8516dff231e74b69dbefaeae97e8ac11dc1b49019fbb47`.
