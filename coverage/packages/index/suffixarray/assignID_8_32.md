# Independent review of `index/suffixarray.assignID_8_32`

**Verdict: FAITHFUL**

For the alternating eight-byte text, the tail starts 5, 3, 1 retain their order, the terminal substring receives ID 1, and the two equal nonterminal substrings share ID 2. Distinct equal-length substrings retain different IDs, including an explicit comparison beyond the compact byte representation. Only the half-index slots change; the unused cells, tail starts and two spare backing entries are retained.

Pinned Go 1.27.0 on darwin/arm64, the uncompressed grouping oracle and compiled Lean agreed on 9,841 fixed ternary texts through length eight and 60,000 generated cases using seeds 17, 2718 and 65537. All four registered theorem pairs passed the scoped kernel audit. Seven independently derived literal fixtures passed against pinned Go and compiled Lean. Always giving a new ID changed two fixtures. Grouping on length or encoding alone changed 1 fixture. The restored executable passed again.

Scope is valid prepared LMS state for ordinary texts up to 44 bytes and corresponding monotone integer encodings. Fixtures compare full work and spare slots in all four representations. Other construction stages and malformed intermediate layouts are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/assign-id/review
```
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/AssignID.lean) · [Comparison](../../../../difftest/index/suffixarray/assign-id/check.go)

Evidence SHA-256: `c3aa22ee4a3771ae08059608553acb2127b61d9ebe34d33fec99ea13963c2221`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26220d162731f21c526a713e23e78a6c8c034f9132082d362cabbc02608d9301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0aac1b1efb4cd327fc9925a82df63e4655b34489ec56ffe3f82ffa5ed5f7a57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c72f83e8c4dab5a5491dd65e6f506396dbc70647b96302b716827b4211279d12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd947bf51859a5c0ceda574121a99f55953925384ef822f5d5bd9cf1d76c7222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `685babe19576ecbcbbb3d63c4ece760faf1c7ca0affd07be70e0f5872c3bc67a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28d74698ac66fd25b0bb916a7d9a70b81cb9e81e697f9c5fd929b831e724a060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9a93e1ad168f3f4d684921b8cf15514f32fd6fbec201426b14da7ddf03bf3da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2140e654c7a1d504ae44076d23eb9b32ad142971998bee215050a4c05ac52016`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f366f6730753ecc683c215e64836e6b7a3d24e5f3e737b64dce4ce21665d26e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ba59478fa4295e50dda1388b0304b39042bb5dd88171b2e5a1fde27296b501d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14f422739442d60cd79b56dd8d79a5a2af3cbc83d139dfed7dc799e3f9332d67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a72e8762249adaaa6078a13fc941c543fe3a0f2a6d6276f7fec1adbc1ee88539`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model walks the sorted LMS starts, reusing a one-based ID when length and content agree, and updates only the corresponding 32-bit half-index slots. A temporary wrapper assigning a fresh ID at every start failed two of seven independent cases. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `0ddabedf54950d91ad61d509b75010b4358a2d47079cf9cb5aaa94cc66ee61c4`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
