# Independent review of `net/netip.Addr.AppendText`

**Verdict: FAITHFUL**

Evidence SHA-256: `843581cc12153764ed70d696867b6e631aeff9cfee51623bec992d4d14bb0468`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21d40f6e3a028b274452eff5b69ffc9c8117b927569a76cee8dd95bbdbccd423`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28c5d5274a3987aff89874db767d1d47e4aa9f7ee72a6223f53503547560ccc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a84dc1991878906c37de45fcfa897a21f22be4b345841b5632e31dd7ed34f28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9856827627557f0911eadfbc99f122729c10a72a94dd84caaa76af3dc9e87ef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc8582a5371f430682cfa28af9522966595fe5fa97810fc7f662ad7753958bb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a55f14e2ce80a62944de2de5e1f9d667f285b0b2213dd3bc8c086570948e217f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2b4f6b0898109a5b009e32c6e570017124bc67d46810255dfc490edcf3bce9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7ccaec56af10acfa124f76189cd09ca2874c73fd9a6cec3a59cc17c48530bbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e63b91b3bfc0e5e010135afe76e95a7776ee6a7688da4f6b22b0f4cca345e97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `030e6792de2952f17ad5b9616fc1e8105032a3e4b03f737a491a430db6ef113f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5cafadaed9e65181be7dcac7bd0661a608ab2f04b5acdafd1523f435bc68a6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a5f7029f3efcd17f851e6798ac8c1b684ddf35e9f55f2a35d1cbde355e90ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e05cc92d59f48c66b6423cf2e798db23d227638a2990a03c155bb469b01d5e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `153f26b8fed7a84549d0f234b9c92dfbf17541aaf6a6db628529dc175ffedae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c05d616a21084defe886d9a0c76a5515dea8bc114b67338fdfe867f3e3d2c8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8486f2e23d9f969fb543841c7f35d3ff1a5f620eeb18b3ace191aed9f5ba03af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0b89cd3f608f13f6a65ba4325d967ae92b144b01f7ca7a1640eccb7d9c3ba02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c86c3f9ea875aa4e30085ce7049e16c03f4b451785c591e6741ce8e888bdf64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8053e6166f371d8d1e20f43491108be87d8cd81d53405854103e662b552eef3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64b72ffbc2f65c75232c113fa692166414134c9954fcfdf3dd1be58190eac58a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e074323d2f699d5de648e94f716fc44d4f62b1829c96d8727c332c1e3efd993d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c5acc1114c44e13800d4cf90a625cf90d602a0783589eaa3867bf5288e853ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44a67f10aab8263eece3071370abdbbeb52a54c92e2759c58ef5bfa8453f15e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25db4ba62b42e221a5a0105f73e0b90758a2ce7bfb09143744e3e816d2475c61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409179b2bd3deda57e31e66cda30342aa72bc37b4a0e39d6e066c79f319e580b`.

I reviewed evidence commit `f91be9c` against pinned Go 1.27.0 `net/netip/netip.go`. The source returns the AppendTo result with a nil error. The controls check exact append bytes, preserved invalid-input destination and alias effects.

The direct comparison on darwin/arm64 checked 14,336 fixed and 195,000 sampled observations across the four address profiles using seeds 17, 2718 and 65537. The independent control checks four literal rows against pinned Go and compiled Lean and rejects six deliberately incorrect observations. Scope covers reachable addresses and feasible append buffers. Exact growth capacity and allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/addr-text/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The Go wrapper returns the existing AppendTo result with nil error. The direct control observes the same staged writes, nil buffer and exact output as the modeled delegation. The differential replay agreed on 14,336 fixed observations and 195,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `939208adf02e4ffb160b09bf18f11a1555b59496ca941130a37519716d502c85`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
