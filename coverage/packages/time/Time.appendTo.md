# Independent review of `time.Time.appendTo`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RFC3339Encode.lean) · [Comparison](../../../difftest/time/rfc3339-encode/check.go)

Evidence SHA-256: `2304d98cce13d761f8dad3e04d575b0613b8a604c3953f9c38e0eb2bbe6a3eac`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd1217e804b996e7f5ab6922ed7ba2391a0a0bbc537298b0caa42af9aa1e1881`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18db6917826a88f1238269269ed9ac72c74093ba7dac03eba4ec95c4d7e20dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74832d5db9798b647f2f7e5740f5458a2b52f1bc2937e0a1154473e113be588b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bc2bee1d60d231f12f2b30ecc2c5f25c031c2b9bc303230ff7308117fa1a8f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bafd31c305d66009630b34579c76ff6577769df5c96021752935519a6f902f49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd7fbfeede931340c9852ea49d78b577e94481dbcdf705873f264003c9ae0b8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7853779177f44ea3465cfe8a57f61da36b7f61ce57a7734b8d1374eb62973d51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83ce9bf8c9d439657a815fec5bda3f2c1437c7fae4b46b7ae20bfaa4ed845091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc02bdd1adf3c5cd109a482f74da581e5ec3ea22507f2e271dfbf88f2f942d98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5121a471f30582a6982701b70da049b17d1e09e2059d452c4b99271a1e280157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd91116fc54cffe5c8e4a243a96eb70a367ee6dbf70baffd29b993946b725023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0646a21a24be98b297a8faf0014bf5aa4af767d08c103204a9f3df6304b3580d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b27c736cabecce0e2604bf2ed8db88120d082a808391c07c67ea08413c67d378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c48c53d776cced43ef13e1ecd64204ad69ec2a7f489426d8ba4b864efb4f75e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d33eef15169d7e8ae980d0c6fc7c3dfbea725463f10e328f845dd05edb2477a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `674aba1daaaed56cbb547c435967a96405c9432cadd40cf68cab47a21590fc09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `268d231d20e3e34656d64da1fcbc5428851da037ddc7d49c084a7d00c62e0f81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a18567d5b89c7bad537167ad695a31f9f510f7fe64a23a86be0837cbedec87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d81f43c5ad2f1ce27009982f4a1e7e83aea24c3e585601e1fdfa05bc40f536`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2f6a59855df98e517ea9b476d8d4c0973348d0f36d96128b9b706f65708a5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `005b6ae3adeeee1c3c885eae59fc19615e0346ce4e6cad6eb80bb061fc91961c`.

The custom prefix is preserved in its error. On failure the returned slice is nil, while the original backing retains the bytes appended before the buffer grew.

I inspected Go 1.27.0's pinned `src/time/format_rfc3339.go` and `src/time/time.go` and replayed `go run ./difftest/time/rfc3339-encode` on darwin/arm64. Go and Lean agreed on 4,410 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/rfc3339-encode/review` checks six literal cases against pinned Go and compiled Lean and rejects one output mutant per declaration. The evidence covers valid stored nanoseconds and UTC or fixed-offset input, including offsets that trigger strict validation. Environment-driven zone lookup and replacement allocation capacity are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wrapper adds the caller error prefix and returns nil on error even after writing into underlying storage. An altered prefix or erasing the original backing changes the control outcome. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,410 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e6066ece6ef11a6517e8a5e963de19a3edf88d30fd9ae905df9c20fce9861ee4`.
