# Independent review of `time.Time.appendStrictRFC3339`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RFC3339Encode.lean) · [Comparison](../../../difftest/time/rfc3339-encode/check.go)

Evidence SHA-256: `dffd7081e0b9ddd11fd2e6dd0c3f758c09b380e3710a7c2699ab2926629a50bb`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e55eb13a2853a4fe70f1718fdee9064881423385f273b71c44ec8344f0b43d30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b89a33f2070ecf3db3a88128bf1f5fd572c86a35571a922e1a67720f57b0d929`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98433de2d42af98c35cc43d09a1d8b671ba0d987b2e6b30804da7713e8eae029`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6709ea38b1be6a705a152d814992b90d5612582716d539aa34a6ce1aa82d7a10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `781ce7adc1d8d4c938eeae1e751bd957a657dbfbe6db1d50bc1fe5b7c9eb42b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98c748ffcdba8515955b6b3ed63c2cc7ce3455d61e4b8ed920718b55a2e32734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92a0446c32928e87c8881f3abaa1b62121bab6e056caea30fae673ef9f604b47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64690c1c089330900d8eb9dc7eb93561b396f83f0763885ba386cfce8e927737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a41513e32d1ee369fc1a42fa6da3e21f6f6874b00a809f8f200ee5b7ea43ccc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `473fc4bde8765a748539bb1006956c14d44cab9fd00f5561bd05576965f3bcba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c993e33bbb4d0cb43783a1e488568e19d88624f91d9532c85c16304c4eb5b2b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bc7530cceced54b2742eb9b238fcbdf46429cda8dad19dea3d18a9b6ff2af83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4aba776687d46606892254967391e72177801039ba35c945439ebae7001a2f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d6a0f23b85c4552d92a2183103589748272a35fe7959ed919b5b0bdcfaab2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `759b9489bfbdd0894bd8c7533f974aed236b514f6fcbf6ffe778832a723da488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e92f2cd95b2b8fa6d15a279aac39ee5fda54164e488c32d609b5c2e9856e58ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bad438f2e8dbe533960e564504a23b461025420574662c4654f23ebabd35bb3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fe6acb91d192d78b5403a81985a960629a4ba4c9cae09b17944d73896122d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0007d12bd10df43a9beac9d87d4e80dbdafd060d890f44581b537394022d0fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19c151a9dbb624ddb6fc9fe033d0c086aeed560c921d4425319d0b607bdf4945`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb43a0c06408965954c50b16f41624683f5003994a7ec3f7b5585e8a8e99938b`.

The pinned formatter writes before validation. A timestamp with both a five-digit year and a 25-hour offset reports the year first. A 24-hour offset with an ordinary year reports the separate zone error. The year-zero control checks the inclusive lower end.

I inspected Go 1.27.0's pinned `src/time/format_rfc3339.go` and `src/time/time.go` and replayed `go run ./difftest/time/rfc3339-encode` on darwin/arm64. Go and Lean agreed on 4,410 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/rfc3339-encode/review` checks six literal cases against pinned Go and compiled Lean and rejects one output mutant per declaration. The evidence covers valid stored nanoseconds and UTC or fixed-offset input, including offsets that trigger strict validation. Environment-driven zone lookup and replacement allocation capacity are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The strict encoder validates the already appended year and zone and returns those bytes with the error. The control distinguishes year-before-zone validation and backing writes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,410 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `b5adf64ebf36cdf6f14339cfecd8622dd6a3e6940cea081c293bd3792861283b`.
