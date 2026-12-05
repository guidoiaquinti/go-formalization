# Independent review of `time.findZone`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneUtilities.lean) · [Comparison](../../../difftest/time/zone-utilities/check.go)

Evidence SHA-256: `6497f3dc8475a65b3c0bbac48ad6ce23a768649b8b0fe48dc005112f0ac9000c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fab4ce29586ecb4d8bc232a95b35fb6917c1a7236afedab8063326cac003bab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69c1a38abe7e6d302e1b9e1286a0d2439caaeee75ce099d0b4d495d8a6f78f39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4ba7bb7dd35f445d71be0b25fd86b2ff14e9499a4afd4f260389d24a571fcc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38c83e60a5d1307fadee16cd94d3bdcb1ab80637236516292bf9923962babda5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `948108b3a418d16f11eb9cbeae9c4993619a3dc55b573ecd884776c445ae07aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6c74a349da978000eba56e8a184e8e3a1738183c8387d3cf61f452e710dfd38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9538d77a8adf92c970c036079665b942287e2869867501f0c311d04de1faa89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d770f9c7f6617d95d6857d6662c8100b34678f97529871c3fd87a9f55300743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e32514bed0fc40b0e0e32966ce20c197ad2994e966c2239991fcf9bec6efd583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef9b2767dda0d3a58306b20e43aec8720eed5e0194fae2c1e18e34926564d676`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6e5720df260d92b161b5ceee451689cb5b8a8f8f4b5846d096a632b3aff3c24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75c5d5206e54d98633a87fc3fe54c1f6ae0a350a6ea886e99f136cb873319caa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dff9658d76a0db407cf9e205a04a4a4ee93c8a7c934b2601a9c5e04e0f55303`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e32655baa85c0cdb70509a91b5cc19469d0707e7eb5f7fb51a3ab1cb8bc626d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774a166814b88ba0adc7fcaef0950933cec81a73338028e84cebd54d8d691018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2dacade7f1639b1d55a6d6699fd1a6a763886c38974c096033eb28b153b0112`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdfea31bab6cf4e316a31180f792dcc145cd5dbfbeb78975f600698476df039d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c506411ec38e732fa034e0ac28dabb429f782e65fae84a542db4b10346a5a3e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `549467e27660d2c9452edf13dd57abe6e7d1e83f655755ef3b9b8a8c4018018c`.

The source scans from the first entry and requires exact equality of all three fields. The literal fixtures distinguish first duplicate, wrong daylight flag, different raw name bytes and opposite signed offset extrema.

I inspected Go 1.27.0's pinned `src/time/zoneinfo_read.go` and `format.go`, then replayed `go run ./difftest/time/zone-utilities` on darwin/arm64. Pinned Go and Lean agreed on 1,000 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/zone-utilities/review` checks four fixed Go/Lean observations and rejects six mutants across the batch. This evidence concerns in-memory zone fields, exact raw bytes, fresh ParseError identity and nonempty string backing.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model returns the first match on raw name bytes, signed offset and DST flag. Independent literal rows distinguish duplicate precedence and mismatching each field. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,000 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `bd2d432513ecf0ade147acaf9bc16e92f6ad9b99cdc66ca494de7c4ceffef61b`.
