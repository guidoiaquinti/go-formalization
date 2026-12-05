# Independent review of `time.appendInt`

**Verdict: FAITHFUL**

Reviewed author commit `27cc721` against Go 1.27.0 `src/time/format.go`. The sign is written before either decimal branch. Two- and four-digit widths use an atomic digit append when the magnitude fits. Other widths pad one zero at a time and reserve the remaining digits together. The independent controls distinguish atomic digits from partial writes and retain a sign written before detachment.

Pinned Go and Lean matched 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal rows passed and the controls rejected four altered outcomes. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/format-append/review` after building `godiff-time-format-append`.

Backings use valid append slice geometry; native checks original bytes through capacity. Allocator-selected capacity and pointer identity for zero-capacity slices remain outside scope. Nanosecond values range through 999,999,999.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FormatAppend.lean) · [Comparison](../../../difftest/time/format-append/check.go)

Evidence SHA-256: `41e685e3144f71fd57503e1f7f48cd02610326f15d20eb686a0732618213db17`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30dc3d6a836ae36df4ca11ff1101cbeb3c2b8615bb64c3baa14ff02d41ae023c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1ae0b6987d57d781ee6039fd5d450874e8693aaadc7a04b0c7459ffb3dd946c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01786fada4dd3bf6f0f21ec1ec11b3f310bda42fe421334ae4445a081298e0bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd49d3af1dd506057e5cf6b47dbac45998aa2ec98e5c8ebccd3d0131712c7d97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ebf4f11012fea1ef54c978a8221513d732837ddf867901a1b64f5fecb9b621a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d4ceb37fb7fa4fd30363c8933152ae02b54da28a98a4b980a56c3f4a8adbd64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67a4152cc44dfd550331902f838a07afc1204e37e100913bcfe7e4d870270438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a40a337542fd70090e36a24729bb0a97eedb7d3c2d1f5ef8281f18473924555`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a58373b2cc9960275caca8a7986ce72fd0d6aab17cc59b0fbeeb2a80c3b48add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18261c540a464414937141e3ff14d4f7dcc916c9078c8107b34f0b6a40972b8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f58fc4bcb69dda06a0ba4f668410f3ca904aa96b146944cc48a2d3618d9605f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b444715904e1532ecc14792b9a0a6f4da1669fb8d312e661e2c98b9f4b65fc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fbe28fd18e268e3406d97ccaa17c3e2e9e91368c51a100587cffb1e3ff68340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b89a774386dd009d6fc7c401fafb072fcb12f01d9ecb99a34e11616fb2195e0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60d741ee909ba1e09b62fd107462b0faedb93d4669d5cc0bdd4336f632aa34f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee4a6e3119f4bd3fcc85a6b340bcb0aa01c2cd2751a6ddb6f2152924a0979297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `764a0f7de3fe86f858844ba25cbbfb44f5f880605091638486de159221f75432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92245c401964051fd68f01f293c307ca1b6c34d1408ac1225d73dc5e8c7f6654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d20364160d6e1069ebbddf10c7f6d9f265faa2a835ee6305d0ed3914ff6c0c2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22506c9bce574867dfc599da3a6bf9042c0687c2f87d6e35b144633ac327075c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d75021d4401ea05b615635100f412d1f696fe1a047fda3f6e9d94fbb37eb3046`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc754c6dfb22c968917daf8566cbc1adec7f997a11031961a20c3cdc210660a2`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model preserves sign placement, zero padding, and which stage crosses the backing capacity. The control distinguishes changes to the original backing when an early append fits but a later append grows. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `5e7b75876eb5be945abb8990c23903f858bfc8da85e462454bf6680def38fa5b`.
