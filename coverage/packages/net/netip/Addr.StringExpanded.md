# Independent review of `net/netip.Addr.StringExpanded`

**Verdict: FAITHFUL**

Evidence SHA-256: `df6bb488749fe3859a9b584699eb8133836258c8926367b1b12b46fc9bff8b47`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6f86151612543b601a4efbfde4104342e1a20af0026aec03124c2d067ace98b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83d2d69e23360c301fe4d1a14959adb6fd2a8fb4d19b74ed5079ff46d962e00b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6da794605ed2da7de7ba1f8b967cd5555fd89423d1460dc5b0c4e5a556c3c070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e8dc0db05cc92e1fac7f4d5e19ef03b7d34b1ec3a072b9bb1a9a8aa63dac5a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb8cb513f3b527356e3cff3221de9c4978dc1f48310714823b190e794d0f17a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `648735ebf27bfa59d8a5bda5dbb6bbc0037fcd5f75fc23f5545af056426636b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f45c5946e045d96ba3ec424ca314a607665efe6429f4407ff5b98d33b9156b3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ecefb21be4d466bf493ff38ba1b346f0d39c89a59679b9bb56a0a0dded499c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af3dd869f3f16165755cbfcc7b6bd88552f2f289c9e32a23098a47f8fe08063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b8156d7359342a0e203622c74ad45e659340f4d4c9d4581c66d4d16d5258e0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d110b483341f772c6f4e0f83828a27e110396babc4f38d1e73dc5e8e7a0b519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0bb367e90ea58657f220e8ce52751406016bd98151411360cc6eb979e7ef47d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f0edcf59ccd66903e6d3ca1191d094ccf1d3cbf27f51511536c7cbafbaa9085`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7d82e36d66bfe1f3c8e3e1e4ab5da3f7d3322dce22250585ed25f89eec7c9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `755426da48bd1dd1379484db591e2afe43968fef8de49f129eff1649a49798ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b8b666b3ee94236f11ca191cc18454b497ade68e52af05c2b7a385f2115efd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef12e6146d064fa8dcc82368ea81163b9c6eaf90b881b7e2d9296ab25ffeeec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77603aaf6286ba4ff1bc486e2a107865d7fe966f6c704ef60767e239f94ec0f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f1a56f4951a9e0618f3f822ae0626040cabf3eb7907cd3db18f64990f2e908a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9247d218ead4484384ae4e852db49b5ea51b5890693b7c235ab0aa24d00373dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6ceb74689a6b6437e7fbefd8f2295e09dda6c5c1bfddaf174ccec4666bf42c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `045617cddc2d610c78cdef11ffb73497f1cbfda83feebd189be1e6f7853ddd58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `465636b7db444d6c713e182925a483c8000f6560ea75582cae54a2bb9e53605c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9141ab47398d09ef10e44d0c279fe67f5342b28ec170ca8b6c066f64aedc035e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe37901a47415cf1801e3e7792cfd0bc07179270b2077a2f098e708e4bce7eef`.

I reviewed evidence commit `f91be9c` against pinned Go 1.27.0 `net/netip/netip.go`. The source emits eight zero-padded hexadecimal words for IPv6 including mapped IPv6. The controls reject substituting compact notation and verify the raw mapped zone suffix.

The direct comparison on darwin/arm64 checked 14,336 fixed and 195,000 sampled observations across the four address profiles using seeds 17, 2718 and 65537. The independent control checks four literal rows against pinned Go and compiled Lean and rejects six deliberately incorrect observations. Scope covers reachable addresses and feasible append buffers. Exact growth capacity and allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/addr-text/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The IPv6 source writes all eight words with four digits each and appends any raw zone. Compact mapped IPv6 failed the expanded control. The differential replay agreed on 14,336 fixed observations and 195,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `c419f90e242e313fb8d112133212734dfa48e07445bc5cffafabebef41da7658`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
