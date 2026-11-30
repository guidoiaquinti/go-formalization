# Independent review of `net/netip.Addr.appendTo6`

**Verdict: FAITHFUL**

Evidence SHA-256: `80792c4062a279e33d15c9625c02cf7bd23d5b7fae2f7b5046eb953d3c1ed83a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82a73d9d1aab52662d2e555ea87c8697536446eb69acbd65d6d47d42cdad48cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74a89f0fab86df307441842eab836396b963b813174cdac58b7899cff2ce5d54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e38217603aca03cd59c94d5e1507c802102419c84b4fbf86a5daf44432188a57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `291c60c49573b1816b28d10fe58737262bcf5599d5c6fdd2e96af90102f963cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f29fdba357d384cc6da87890b5c67dead55e93f21507880ab1c701c1779d483`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4593792292eaee43bd72ac2651beec587d529f616d81274dd7d9824446a248d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72364ab5939cba11abe1d8364c6bfe4fcacc298111de0c76a4f10104fdc7e1fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `554c79ee07205b21e16e9fbf653a7f6a5ac77f700bf6e2d3c4926d560fd27efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eda11c10dca6cc2d45a18ea32ed6f6e611b1539a1e1c744452b6fccb87faeb02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcc149ce99d170e2071ddae940a6bf848c88ffdd924e36cda275a562bd269ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `792de70f3eec5ef5e41c2ae1518f5db8d60c81a592531043326710410a2bc64a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c1b09477af21ab48693bd7a66ba12f0891a2ed82458a30ea66f4ea8da7e3cb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0205306fa638e8628ecb763f14ac4b69883219431e116a61f8a785464136d8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bc44ee6df70bc510e3e9e73043f7a217b46c2461e12a2b11733f783f15464fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0069e0248136ba3d1e2ae1b5ffbd2954f8bc674a9582d8b404d698fc2f8477af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53aa3119e5b77850ba0cfaedfd09e41f3130fda61228428bade8a11b35a89e15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46155eafffc32dc1bc81cec64d753e7652f26113da243666a3bdce5037dbe7c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37699d113ec40d3d96e66fa43f5c45d8eb8ac2ad6b351599a688a4a4f85b8565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61be5dd13dc0dcce3b8566574dfa90e7fbf29af5437ba7f089985ec558664d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f06793d98a1227520beba81f29ceba630deaea3ed4fffd2cd4a301be1435439`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38061fda5cce9ad7e22a32c61e4bdf61baea49998694bca2524a913ef12062a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6215b3501b87f21b814ee51f735b7780d8952d9ece0458f91f128bd80940c495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b593f4abde750c6ad41cdc3b832f62c1fc0335d27de2206e94eb79ba48dde216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eb9a325cdb97a5a20e4eec9d8a98a18bbef3dcc43e7e4bd2e2a3c81ad7cb1a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa7f31693b50531bf4753fa07de3478df278e6e8b9e6adf12a9f6b80d709a2d1`.

I reviewed evidence commit `f91be9c` against pinned Go 1.27.0 `net/netip/netip.go`. The source compresses the earliest longest run of at least two zero words. The pinned private control distinguishes equal-length runs and checks that a two-byte double colon append preserves the old backing store when only one byte remains.

The direct comparison on darwin/arm64 checked 3,584 fixed and 60,000 sampled observations on the declared address family using seeds 17, 2718 and 65537. The independent control checks four literal rows against pinned Go and compiled Lean and rejects six deliberately incorrect observations. Scope covers reachable addresses and feasible append buffers. Exact growth capacity and allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/addr-text/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source chooses the first longest zero run of at least two words and appends its double colon in one stage. Splitting the two colons changed the control observation. The differential replay agreed on 3,584 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `5b5d25f5d32f9d3bccbcb2dfd0203bc171b319292c68fba342c6e43f0e90c16b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
