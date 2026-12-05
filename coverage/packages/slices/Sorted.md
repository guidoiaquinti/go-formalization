# Independent review of `slices.Sorted`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/PublicSort.lean) · [Comparison](../../../difftest/slices/public-sort/check.go)

Evidence SHA-256: `d85f59126aa307fdd9500ecb55c77b38ee1d120acad0f53b5ddf30fdeb851791`

## Independent review, 2026-11-28

The source collects a new slice before sorting. The control distinguishes using and sorting the original backing and checks that writes to the returned slice are independent. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `5b8dc2d5693cb8aa35849f346ec6bc7c8984f1c58bb63a262d67dd62f2741022`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c768dc6294d4313f69c827a5a810c23afbb99853abd05946bfdc852a778cfd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fc0bfee340ef87b201fecd5dd47891ff5fc02ac0b854be13e5d5b9760e76134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ea095c5af49dec499b3b43f686178e21153b29c9fcf95c6fc0a80049f55700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f916b231e8cdd32226aa661848599c6f06221585e560c154f4ce8ff711a81a60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b379fab1a1a4dae6da27e0901d65f566f7babb887ddae6f2db79e4e106162317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb02ac94b11afd2bc7d9d40d37c9aafa2566671eb4dba5add122fe878d54ef18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `962934dc60f26972d313a7577aa921bc4c4448469e0fa308b000dd5e7cda28e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f92828cb1325a7895255964e845482ee0c5aa7830978b6e9693a9271145b160d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80330108e60f86367ac2175e9dfeb0b76570b09c66655921e3737547c181b220`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74e346016560e31fd8e2b55ea7f85d2e4d48583bfcbafe0f64f97c584063a5c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a80c5e68e520e62907c0de336811759e62dd2485a9a9232f7742fc763136d18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `161a67b8126293129a9472f2cb74d1479494ed748ed477af529f21744ab82c90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50ae9d1ab7a1bf2089981f18253aaf9f164e427c7dfcf6affe06c3fa09b392bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b841999a4d468c73b46486021847dd09cf81af118035a2e556ebded2daf9400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92b489c455987adc6eb05864591ba6629854423664c59b74ffa8f77a349ef57a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5be02715c8a6e72cd6e5319519318ebfb7197bcb712c93813eb02f1f7dbffb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edb8e5720bb019489b9b9b516ac5f1b6c78eb0b8dbb5558c51da8c1bb7c68b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d389e010c4e0a663c938bedd8eaff32c7fdf649e7f8ded64f8802449221cad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b69d44db7eb19972c50efae9f451015b392db7d36ed374f1758f1cd507cac25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1683fd93f0ceb18c8db5d2f543c692db53c0676678224dcfa4f7539f3453c576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc969522f4336e6cf92674e0645de488d955b5e9987962a613f9bec950f5f3ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eb548645bab60d8ee3e7cd54ffc8e4362f0caa9e99a70e61125bc453354d9c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `350473e4a9810844dc9dd623d8718480ff64d23aa8069ef8865442b981b7615f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8db3bf99c283bbccdc7383f99b8960f61bd56f155055ed4a779b07be82a1325`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b61ae777873461ca61aa262fa98887863d9c8cc2b15b169eafabb0aab767a76`.

The iterator completes before sorting, and a producer that emits nothing returns a nil slice. A direct successful call left its source unchanged and returned separate backing. Finite producer panics were exercised by the author replay and independent model rows. Pinned native Go and Lean agreed on 66,563 author cases for this declaration, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Slices/PublicSort.lean) · [Comparison](../../../difftest/slices/public-sort/check.go)

The reviewer replay adds four hand-computed Lean rows and separate direct pinned Go controls. The scope covers finite int64 and binary64 inputs, scripted comparisons and finite iterators. Arbitrary callback mutation, reentrancy and exact allocation capacity are outside scope. [Reviewer control](../../../difftest/slices/public-sort/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
