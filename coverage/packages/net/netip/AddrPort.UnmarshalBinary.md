# Independent review of `net/netip.AddrPort.UnmarshalBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `c48d895a761802b7893e664030b43cf820d648177867b061266a9ddf16bd34f1`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e43746ac743b0ea761b163a39f44b35c704509c196e826cd90142df65421b757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa6830ca243123097ab51a9243023b82ca0606305e4c5de6e9de72cc3ee2aa71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c8b911389b1e5d8ab9d25a8cd7345e919170d6583699425c2042de3f6dbaddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ebbe330290c697bb1c00df2c09215370d276f26c2ba5ce2d2e229124f17782c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a59ff39a10810eb66e3507959ae93d1f5ae688a9cd62b8412ea68e910d5afd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e18982997b1e9cdbbd81aae75d3abc5cabb24a4bc3d941a99d1d5263d2fc6ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b649d009d629842416102c4a7410d55830ec1dbd18dcb10fec244f84fd4a157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `702c99804c4277533ce2ce415a3feb57e8117ddccb1e878d2bc63f14231a93cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bbef78696683722ca1f04acc08ced4ee653454c43c6e4577039140612f9a346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60353c543199ec582a789c9aba3854632a21ffbd6fd702c8018765ca8810bb47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08b53e027c3d2e6d33cf582773419151a68820bc66b6613e3b2b708e99d76bcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6330ec9ae4923799b5c2d05deee356b31e3e9294b5fac689f7df52c42bb6d973`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e2ba169f549ef712f3e6a029665acdbfedeab6433a69e73e22935ccb5166070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1756aa8ae5ecff96d1c29b924fc72f3d44f357c1e1acd57f1ffaff695353c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `168f15162a93638d7735132cbff5675af9f0c9cfe3b868dddddedc5bd47a2250`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aefbd893a5695196bc65db43f9318af1381b9cceaa3c6c91365b5d6bbee628c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f045664cb241a9f85226ac3235f4a511f80132007538c3bd06a50be9d130e03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3027a3ab254f8aa1578ec171ba798fc6e26b0ee3ae4fb72bd60789ce7124f411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3000d922a2f9d1aa93042c669143e351ba63c2f8eceb43025bbfd435b7011b1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `733c316245b43e296c650d39127ec84e8b7eeadac0bb2eeb9558ad745cad31e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c795d55737ff3964f32cc729b453977f224b8a0b2ad089d0b9411ae3245a0f72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16e6faced3ece54bfe3a5b5d030188466bd38f2146baeee66fa1e2cf3e5efa97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6648307c69000e6d8a5bab22278519644298742184c4280091fed96e9140995c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77686ba6936515f20f4b306b676563612dfa9ec2c1b39cc99a53f5b1c4eee790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e68ec8efe9a49db72d1002a4c2f8798293cf6a7daf4602d4a5baea82311b1449`.

I checked evidence commit `b9ade71` against Go 1.27.0 `net/netip/netip.go`. The final two bytes form the little-endian port. The preceding address must decode successfully before the receiver is replaced. The malformed-length witness preserves the old address and port.

I ran `go run ./difftest/net/netip/binary-codec` on darwin/arm64 and reproduced 2,502 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go, the native oracle, and compiled Lean. Three independent literal rows also passed each declaration with `go run ./difftest/net/netip/binary-codec/review`. They distinguish staged append writes, size and exact wire bytes, little-endian tails, zone ownership, invalid prefix widths, and atomic decode failures. The scope covers reachable address states, nonnil decode receivers, valid append geometry, and disjoint source and destination. Exact growth capacity and resource-dependent allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/binary-codec/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The last two bytes decode the port, and assignment follows successful address decode. The malformed-address control retained the original receiver and the valid literal decoded port 4660. The differential replay agreed on 2,502 fixed cases and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `7803a0834dc4974d3a77a0e8e1d37122e66a30d5f38e4c71ae223c75a658249e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
