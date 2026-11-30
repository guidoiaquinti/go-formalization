# Independent review of `net/netip.Addr.AppendBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `ca09fc6600a9ab0ad10477645f7ff8c26e4624cda350e952274a5b7a3ff1fd1e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474f825e3a963022fee364321045162dc8f48ce797b0b1becd0042965b2192ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a444190201752fb79e6df7d23ebfa725514e516f4e5543609a123b235ec4a2af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f19d4e34babbd54d54ea205e27e870a28a245945290d3cdb3853481a4cf9f896`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c076e5de9eb46fb83c0a640165e99b5f26f49881c50d22cf3af80eefb3c2401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `927e4ccbb75bcf7c424522a6e54666321a071824e9f378797047ffe81d66155a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `533f97d01d4cbf2dea7008bf28ea422ff4096403f94e46ca885180f76c71f77b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f637674fde49dfaed1aab7e0bf4693d577cf9f8c69d71d6f4519f0a6bc83d491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72805e5b4a76b2a8374371fb626284a97e18ee0be977b3fc7ea94eeae8704152`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `151af9f912fb09d19968bb6db19bcab042dca7d96c1d1c205e38e2ca5edb2417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ff0378ea269a54d1e4cdefdd62288cc6ca93c0c2f215658d44888b3ea0b59dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953b0c54dff1efe2941adde8241ee650ac37371340ae27621c006aeb4ee9fc8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `476600886d37f0c9dcf2ee9cb6e9247be06442a220455145d08c32f87f14664f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec90db474145a1d05edffe68937160bad87a7eca790e5817d0b90e955c0c600d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba2814d9646e5d91ae8b6b702c66be5c556dd277857133198ad3cf518f322836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65b2497145b80674efda7dae3ccd476ae5edd7769b66f452884e6fa528aa13ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b48cc2265d1acb99c5195208e4b8f7d04e605e0aa36cd8af67631d49ccf00bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a72651b1d32be2bc0035f44bac6aac601136f425175ffdf23689b474fdce2077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25664f5736d01cc7455f189fdfb5bd99074a8282e9c9cf113555c1223501ee03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56b78e27a321d123f65ffae7d0236459d6bc958fe92ee42cc38ba1ab39f4efdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb5cc3a8588ece5e2bf65934f4c3f0c9d92ac577759171d97aa95f96a69fceb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f631ed0c6ad801a67fa0b9e1d46e5c0921a2808aecbea20de2116a1773084d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13cfa1ce3ff5b66577e0b48894d2ad417d822cef6e5d1cb0fbea2ec0bca39a2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2eb9af8c1b45b0de5a253bd549375a2d86c7056d8d868c53cf6cd88e1ed5d5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afe251ad9f7c648e7c9876c6ec26d21ace39b8f7b7e0ff1b6cbf5ae084901f5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf8f3e15262b92d77e825db05c0cac94d751abd959c2771350bfb94010b95fa5`.

I checked evidence commit `b9ade71` against Go 1.27.0 `net/netip/netip.go`. Each source append is a separate write stage. A prefix plus eight spare bytes receives the IPv6 high word before the low-word append detaches. A four-byte IPv4 append can fill old capacity before the port or prefix tail detaches. The literal old-backing observations reject preallocating all output before the first source write.

I ran `go run ./difftest/net/netip/binary-codec` on darwin/arm64 and reproduced 2,502 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go, the native oracle, and compiled Lean. Three independent literal rows also passed each declaration with `go run ./difftest/net/netip/binary-codec/review`. They distinguish staged append writes, size and exact wire bytes, little-endian tails, zone ownership, invalid prefix widths, and atomic decode failures. The scope covers reachable address states, nonnil decode receivers, valid append geometry, and disjoint source and destination. Exact growth capacity and resource-dependent allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/binary-codec/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source appends high word, low word and raw zone in separate stages. Preallocating before all stages lost the first word written to the old backing in the control. The differential replay agreed on 2,502 fixed cases and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `750393c37c38db83f8102cc2f1b548b67c2350b1df4642ce55462cb01d660aa2`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
