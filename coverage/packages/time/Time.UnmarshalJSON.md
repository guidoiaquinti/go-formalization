# Independent review of `time.Time.UnmarshalJSON`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RFC3339Unmarshal.lean) · [Comparison](../../../difftest/time/rfc3339-unmarshal/check.go)

Evidence SHA-256: `d1af84cb25a52344048d585f5386abab60515ff98031ca23a0da620ccfa52b28`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bec70926fdd2443860ea42e908c8d67d12f73fa3b83d09c3d81af8bd1a5c6c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `865355c0a09565ce0619f08935530c705cf6525c9c26938879e27a2c5e9721d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19ed85e766ee8cc9b9618ff8eb63f708eb4cdaba80eede37b5579da833b914f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06d7dd94277b1f6a0e38c5eac82fcc331aadac978cf6ada026e3342e5df31185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b744d545bfa35c0a96b694461320d3b47610b56746d15be3c9061c5da4386e74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fd95ce37b29528818200d93dc4d6ed4178f29383af6da015bb04e22a75fa646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `554547a226773579b9bcad64c60bee8b4265dad78e4f405a76eae5cbebf2fb7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05ccc9fb4a349aba849ff2cd7efd28ce27ac7eda9330f0fd391401609d7f0805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03f439762df8b182b51e3aff41751b8bdb722072cc4f2c441357d2b0ba979bae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87d73c1b7f3ca893f9f9a13b13de09d8981170a91ed61a7cc2480ac7fb6e1e4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd1fa0d527f235ddf24fdf5d079577f6ffc4c28608201468381f98d51e4ddc80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34fb6771fc134ca7c4b3694cba85e3ea741877fde8a29142e4d61f304927f71b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `710eacd1cf7b13baf2e9ff65ba27193add263ff53b6b96ae63afd3a5d0d5a2e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cff7aa04185a12fdb52ce32e3baedee255f876214e96d908cdeaea34fd1b4e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e56ed0d1491fe464ecfd3999ad252573892631447877e966807c591bfc81885`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d7dceb80c4d1af56d4dbd86ffc4ccf0fa2a84bc2093b042ac76de221a6345d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c17ffe054818b56ab55b35b22342992fadc6fa0d66b28e008ac08030ecf2cdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebc33021e795e219c0d6e747376d2156b0c9058dd393283cf7fca8cf431b8547`.

Literal null succeeds and retains the original receiver. The nonstring, absent and single-quote envelopes return the pinned envelope error and retain the receiver. Empty quoted content enters the same parser as text, replacing the receiver with zero and reporting ParseError.

I inspected Go 1.27.0's pinned `src/time/format_rfc3339.go` and `time.go`, then replayed `go run ./difftest/time/rfc3339-unmarshal` on darwin/arm64. Pinned Go and Lean agreed on 3,155 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/rfc3339-unmarshal/review` checks seven literal Go and Lean observations and rejects five mutants across the batch. The evidence covers canonical RFC 3339 text, the empty-input fallback failure, and the stated JSON envelopes. Error comparison observes the class and exact message. General layout parsing and accepted alternate spellings remain outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wrapper preserves the receiver for null or a nonstring rejection, then parses the raw bytes within a quoted envelope without unescaping. Independent controls distinguish null from overwriting and observe receivers on parser failure. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,155 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `90371b0ecf2fc3eb42bfdaa65a27172a2343aab08e09e26a80fe0f2dac88ddf3`.
