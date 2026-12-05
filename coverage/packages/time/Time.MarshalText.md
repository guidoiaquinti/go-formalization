# Independent review of `time.Time.MarshalText`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RFC3339Encode.lean) · [Comparison](../../../difftest/time/rfc3339-encode/check.go)

Evidence SHA-256: `ef7405a5815c55d8d2acf875a4a632a6bbebd15b980e879e52ee9902dafcebbe`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b13ad9facb8df824da8bef632ce0d8e47296c46f91f49d9c0c0a86d8ab672d3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7443c3bbd628cf6efac7596540869c51ab8f0695f6dcaf87bd9821ecce0dd818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2a96f71e0345037c19d49d78a89dd705b071fcb5f486192821384931b06398c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65d61df41e674b37f484473b31b7361c8de3b2cc471edf677bb372dfe137a980`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `169b1a3de4146c721f55e50954f923b1973cb01b9ba57f2fe4444ece2be95d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7af011afd1560d22eb029b0c0dde7c4b3b94b376b74e939ad21ea8a1c02a7ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8bf82b8883336e9ff3feb434e87ec83d7dfad367370ac2fcddd60e73ab3a04a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ba46fd57d51b893fa0b845acc392553f70bab1520c9581233c55bd7e2ceeb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba46d4ba02789b4f06314bc5cf43927519d7acc42bb9b46008ecff21f285e3f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3225b68b678177eecddf40ad46493160d969e1cdc26d05d415b9f414841f5433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00bc81328b78c04bf5d216a5e2a5ec63e9c235ba72ecf702a71b3ec3f9bb26ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3b8b981719b83791625f3930468e15cebd40cbf7d5653c6e48998b1d2c2018b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f8d9c906ef2363643d6ad0ff8725b3e155694affefe6d4ae318fb4423e99631`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbf10ce092bfe69024e9b52557e0d4cbc4735c0722a1a49614b54e62df6f8046`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25308f1e44901356e38a1af5666f45c09a24be182c00f4df58cff37b88d3f431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5295ab986420708fce444a92d1334ba0951922a6139d267c2d0a214117fd0f69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f84fff963a78429d287b14c18a74f16bb53094f01207f742fcf5eef3fe46de5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d05be95377ad6250188185a1eea03071202a5708fec63264c1db73b02b12bb18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08d6b1bd013934593de84c7da62f3d899497e5c0387db46bceea3a2fc8988857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d484b209335ae53f9692cbf236d3c9b5f8c267e1642e9c4618cedd5acc7aed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88a1161cf677f58e6870d317fc5882cc886ea3176d434e482ee37d01e25f0501`.

The text wrapper returns exact bytes on success or nil plus the prefixed strict error. A five-digit year takes priority over the independently invalid offset.

I inspected Go 1.27.0's pinned `src/time/format_rfc3339.go` and `src/time/time.go` and replayed `go run ./difftest/time/rfc3339-encode` on darwin/arm64. Go and Lean agreed on 4,410 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/rfc3339-encode/review` checks six literal cases against pinned Go and compiled Lean and rejects one output mutant per declaration. The evidence covers valid stored nanoseconds and UTC or fixed-offset input, including offsets that trigger strict validation. Environment-driven zone lookup and replacement allocation capacity are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wrapper uses a fresh buffer and its own error prefix. Independent cases distinguish the invalid-year error text and exact success bytes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,410 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `49b647ad56e807c1ff1f73ef27eff85e42d434681ab74efbcf9b1adc553b8f95`.
