# Independent review of `net/netip.Prefix.AppendBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `d54a0640e678c667a645ad756204c5545d0b5b6e712bcff69de8302259264b6c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d75cdbc54d35fcd3b9478e3e69daf512b81542b6c8c16a2e088ecb9e6cef13ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6994f86c650fa335934af0e66e38bfa8a1e42be1f279228d35c08e5abff3aa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `357372b46c06db59f15ec6d7e8d2e7ea76135e54d76e829f3af328892f7bc8a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0380d6a4ecfc113958af1165115a1f4a121c0e159c8bebeca39963dddfa818b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d8d39ca30baa4d89701e83d0c04dd69e6248036c29ced18ad12db84c9e6c595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eb7d9230d3c0be538b3db5489d6b2d31878cda8aa3770580ab6a5e63e65da39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `776df696d7fc1cb54e3c31938e474591682a4ad26a14ff7b9af89f5875610e7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c23263377cd2d2bd7d3058fa3ae901f04329f396a405583b9875ceddbf70b92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00b7da95fed40efccde1326bcd6a04782357080fb65f86b182dd6d7731fd52d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7289753029933d1e077c6e5fef1427e749e2644cae8ee9b676eca0aa3ff1dbfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8513bf6e52f7f3d3ed67ef4ab85c2fbf508f32de6e90f52171ba6615fdaeb449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fe72beec84bdb56ea7ba34b8ec9ad915f71089a755674fa8fb78f3c75797846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d4d924027a381875b8bd4a6eee7ac4a3afc135bf415855d568e17759d3138bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `144d5a88fc90e160102ce2478da37526c8cf3b5434f919807cda5139a3a59d3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b202fc96c05142d16a94c2b83b92dbd18b7036ce319612e8adea3d311fceb1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9df1076f204e588f3eb75d17ec3a35d941662ecf08d51fdf5e9dc3a680dc8a71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39a85c8c6e5ae2f49696150f5c95937ec44a57028b652a4a2315ef1f70fd795d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `497b33aaf091c66565d4bf1c4e9980e612d506247ccba076468bc91dd8782fa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ead976a344e4e864864c268552d896f60a6bf4eb5fa551aeef975303d8ffc7af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99d9e275ad1ac1d7fb7ba1186cfa93cde5fd9ad26b28e94356f01ba90f21478c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62d4fc73bbe1647242c41654535c4cc35ba3042c505d5fa4a7ecf0e693a9eff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d042fb20c86f1b8d0d500ed6f2c9899a0628d4ba8d3e87c4a6644d302ba6b262`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77540b00c9c2cf5feec48d67c5496c211ba034e6b9d6add44e1b6bc218ab1ce4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94d24fede992f828f4b00c83f7e13e99b2f198fbfbd2c5b5a0da0fa4ef6d07be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ea93e9ec26810dd442b5f2028d72ee0f3dfca5782da79cb40ffa46704c4fbe`.

I checked evidence commit `b9ade71` against Go 1.27.0 `net/netip/netip.go`. Each source append is a separate write stage. A prefix plus eight spare bytes receives the IPv6 high word before the low-word append detaches. A four-byte IPv4 append can fill old capacity before the port or prefix tail detaches. The literal old-backing observations reject preallocating all output before the first source write.

I ran `go run ./difftest/net/netip/binary-codec` on darwin/arm64 and reproduced 2,502 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go, the native oracle, and compiled Lean. Three independent literal rows also passed each declaration with `go run ./difftest/net/netip/binary-codec/review`. They distinguish staged append writes, size and exact wire bytes, little-endian tails, zone ownership, invalid prefix widths, and atomic decode failures. The scope covers reachable address states, nonnil decode receivers, valid append geometry, and disjoint source and destination. Exact growth capacity and resource-dependent allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/binary-codec/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source appends an unzoned address and one length byte in separate stages. The control checks both detach-time backing writes and omission of the zone from the output. The differential replay agreed on 2,502 fixed cases and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `6f0d79a6998a26610ef713f878413ee6effdb6cc185805fbcc29cdc9c43bee6e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
