# Independent review of `math/rand/v2.ChaCha8.AppendBinary`

**Verdict: FAITHFUL**

Reviewed author commit `56f4df4` against pinned Go 1.27.0 `src/math/rand/v2/chacha8.go:102–109`. Appends the same payload as MarshalBinary and preserves the original prefix. Each Go append stage can change the caller backing before a later stage grows the buffer. The control probes spare capacities 0, 7, 8, 9, 12, 13, 60, and 61 with four pending bytes.

Eighteen pinned Go and Lean fixtures passed. The control checks both Uint64 and Read against the SHA-256 transcript published in Go's pinned `math/rand/v2/chacha8_test.go`, then exercises mixed calls and refill boundaries. Making growth atomic changed five fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/math/rand/v2/chacha-stream/review` from the repository root.

Author evidence passed 1,800 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Nonnil receivers initialized by NewChaCha8 or Seed and reached by sequential Read and Uint64 calls. A zero-value receiver before explicit initialization, states restored by UnmarshalBinary, allocation capacities after growth, and concurrency are outside scope.
## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/ChaChaStream.lean) · [Comparison](../../../../../difftest/math/rand/v2/chacha-stream/check.go)

Evidence SHA-256: `030d329d313a48f7c3a25dbe1ded2b63ea1f09abfc5b4c918c8830f9bd892412`

## Independent review, 2026-11-28

Go appends the optional read-buffer fields in order and then appends the marshaled state. Lean proves the prefix and output payload and models writes made to the old backing before growth. Losing those writes fails five controls. The comparison covers 1,800 stream boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `59c93c35c78027f14293afa18266315cc768e70cde1020415e55ea4978c0acee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eef6971e4a4a76207fbb839e93f895f5cb8e24d111960cdc324d81edec889a9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94619db0a4ac8d6a28085b08b55045ff45053a529600c28c9b11e2a3e4413d00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeb0471fa12e221482458485b9268e4d26a9869d30c0996274a58440a37ef75c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8317958159202897a0efebe833aed117fe8c856d0cc66939816dd7bcec069c81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2d51b01b4204644967560892d29d708bdcb00cc77135cdb4f0efcf6d1248b49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ed566bd840ccd699e4afbb106e2ea523d7c6b6113dadb40ba4455526101af7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d99c7c6a2079818997a9510be38b0f6d3f912f2f2c3c4b2dacf1a94939e5e96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cedaceb61f36b51a88343c9f03cd926b9886860c5512042babcac29f5aebc1b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d4cfa47a66cf3f1cdab7baba22e7c4aec2032e0c7d64d9ad82105d8ceb14e6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `486b765b581e28d949ac6235df9f8213dcb78425a3ad7119e65d39c636893bf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c88b561a0322ff8191a371c7375e6b572d9a61304cea2cd1440d46d3548d1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1733390a67cf26e7dd160e821e6f28e07480f1e5d159a67071bd63da7a8c0497`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c6eccbb74e6656fade0efda6433386dd0edb1c56f9775b946c5e82f4e8b296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7cb7405184144f9cd84e9f805c9fdd6e2526afe663fa3173271a5cd2d03eea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5806608ea465468dc19e44f2da94fef23873ec1013cf4701f7cc296e202eecdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e0483d9c019926c37ccc4759c61fa02a81927a2f1bd8866e91ff7708a6c982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfd51ac3773a574c52bb31ddda215402be242ecebc8a7c69088e494710c57c49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de6c7ec85f600d2be6d1fd0fa9d295701fc6d54ce7cb68dfe382f6e69195e069`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57f24b2a69d910a3ca8c1e0cf4fc54b6d2c93e9dc42e3db02842cf8ab37a6983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `607bed0da42c62f458746cb15259d0881a1743dcbcb757023ad577575fabbe1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b8698b21a0e48c79f878e9dd9d8f09ab3c970aa9bdcf31f3a4ff12c2a82a5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1cc40c24cecb5542068d4f6eb7738a9b60c56efa3be42da5a28fdcff8bb31d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6653ecc8c6c89ce51711ae84b52fddfc6a727db2363498d3c185ee3500ace9da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0772d6847a3a88f2c6b45b8795e75919749e9d09ef9a8189f7be00c1ff249892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66745fe2049632bcae8063b4cad1f74cd349578d757d6d6eb2af57a494e1381c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
