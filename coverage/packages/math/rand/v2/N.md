# Independent review of `math/rand/v2.N`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-bounded/check.go)

Evidence SHA-256: `182190fc5870b9b5d5f1ef97eabb5b6ce861b295599340d74c7600ad1e5a358d`

## Independent review, 2026-11-28

The Go package wrapper directly delegates to the generic receiver method, preserving integer width and signedness (defined int8 and uint16 exercised). Lean proves delegation and the native overlay runs the actual wrapper with a serial injected source, capturing exact results, panic and draw count. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish taking the first rejected draw, retrying an exact threshold, miscounting a source panic and drawing on a zero bound.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `343b20eea93cd010ec77479a0e20790c3e590afd5e93889fecf02096239eda06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3304e010bcb921023538b5c1e24071e9fdcdd1e5fef661a350fbd799eb3d846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5639704862b60d358dfa74830ff23533816c47701f05f5f09bd33a46b114b95b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30619c7478284e260ea28954c449729b2315ed2a2db93fc4cef9b393c90b23b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `600fe4169a041cc3c660336390cbab7566e80019f32876641db7bab8d3d51d5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `762628985de4ff7aad322826b496160f4cf5e2f7d2541fb10c05ea2f8bd7d9e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9e00f9eb24c006283ab2d2853f28ce9c01c0ceb96c9fbfd0973e9c21a0c1a9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31d624a3f462169bc8994d9d6879f046b8a7a16fc73cd99695f6790ccb794e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c9abe32c81b88e3c18843fe28ec7fdbf0c20b46acab18b20b2b406b4434162d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `941b836e0f8f0e4e26a7c4a261c27da76dfe4badf3de63c4956835d56a62033e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43143dc6ae28129377a0019f9c9656e30b571ef213ed24268a99b1c6c0532327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3bcd9ad03aef9b182942256b5236b6c6191f0421bf4cfd3e5a33cb28f0c58b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b0c4b3867545ee6af45a92efaacbe828970f787c4c23c5f1356535922a76088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9db157b683fb9fb26b8eb9fc666834f41e26dc8365198371a73be34e0219252`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f6db9cc1a92882d9da89d2b32e8307921101194ee24025852237d3b6b9c8dc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9640a430e064b4afa167ce850df6247a3f40ec0625515fcbb2753da456efc3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8138c8294683c3255a9ba512ebad7e9a5a37239d2d6d20be208353bcd3dbef76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65edcbbbd44501b2a08ba277ef3932bc9495d8cf73a8949adde42c7e41a516c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a91a7a8c53cc0b168fcafcd2a3cce1b49d0bbd5d7fa1ef5e998729b8bf817d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd29bd54b028e8d1c6bb8851cbd7918c676a8711a3f247463ca281e75eac9188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d6eaefe7eeba80db7e56e6d2caf73a1e7de9cdd53c9cb3401228c4ba149c4ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6acb4e192922439e7df4dc4bb705806a434c6f7835c9ec7ba31797cd6a2cdcb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08e82cbee9ceae8dcd4d2ed9775a47cb5c021b82c28df9643864414ed404dcf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bd98024fe5b4342aaf9462297ec77697fd965c89c795bb0025d37060564d1af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e150b1b80687cd313a343c9eee9a0833e8412c4f2bcfbab9d105748978ab91d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aead970607ea854640d8710f2a88a701f7144cca0fa9de02112b10a0b677e4ce`.

The native control verifies a defined signed int8 type and uint16 instantiation, including signed conversion and truncation to zero. The exact package-level Go entry ran against a temporary serial test source. All 61,536 author cases and eight independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../difftest/math/rand/v2/global-bounded/check.go)

The fixed controls reject skipping source rejection, rejecting a word exactly at threshold, failing to count the exhausting draw, and allowing invalid zero to reach the source. The test overlay restores the original source on exit. This review covers the delegated behavior on native 64-bit Go with deterministic callbacks. Runtime generator output is outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
