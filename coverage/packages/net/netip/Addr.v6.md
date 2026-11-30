# Independent review of `net/netip.Addr.v6`

**Verdict: FAITHFUL**

Evidence SHA-256: `42262811c6e2081938c7a97300870f2bd9640ae0455288af3e84120513eeefbb`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac45d216be6fbe270dcfc61b90c94d88f6ea1c2248aaae112d8f13a3c464438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c64e79e9756d81e353dfdc9ca3a9506619fa3dd21f3617ce97452f3cd355b81d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3743855024299df164074dc8e6660fa9d46534ca3bb508d097a0f8823b9b246`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80731fe00d4392b5c051fa8e1a4ead9380cc10cdafaf8abe5e9be0732da8ec7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a2f3a4dca02281de3143a5398b6b36f12be7571a3a7da8a9c7431e1b65e517d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3b6afe1328ac1e96afddddccb72d22dc7d79f29c75ac82a449056a293df59e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7b7c8a74ecdf22bd15590646e2795da5f5cceb2b5560b6b750661add248c73e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b6054b5f66b141b628d58607fa4c1e03aeae4aa4106d43191eae144b6586d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `459574fe2a36b954af5a5a545b2a88e0bc52b52be65c9d49b8eef51002fe5229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3de222d0953ef8a4321f7ba992951338003f9427b0319a6d61f5ba52e175f99f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba65ccc537a0cae7435476040d0694226ede132f6c2810d642fb6520310986d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df91794a541070d1d39b83d128192e4124661c33b0238da1843117fc86c22dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b854fab2b26780d51b88ff15c526c485b5c979756b3c639dfe95f3ffb33079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c4fcb85ccdc6c7243aabcebf27870c3331fa9b9143acd9496d965f99893e1d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c03b1e4261316a20626e7b49715a571364f04f7794e1b5397e5a7f644478903e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78cac0160d12695c182493b64b6f1c4100ef4d0256dbcab35ca32d33e83cf01e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fb09dd221809117c911d53a9a64ba95c2fabe62362a82148cc686fe4898e6a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d53d8c8a4f1df5dd317c9e7778957a6f4d6b9fe364b9740a9741c84d6346aba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `155b0dccfa0f6f92a4e485f10b964cbf7864db52db4dab8791a1bd9c4ee94e9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58f96ae0dcf102d9106ad4b7c17ff310fe49f238cd8bb817760f404dcf551f7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `988d6b0f926b87eec55292c1964e8b2a80f84726c3ce2ccb6d46411bcc09ec7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `384977dc119b81839cdd7a7fa12f5076453f9a85b62ec106157fa7b4dd86494c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0027c8ebfcdb403e5299350653864bed74f41da9d20e02c40e1064e574e3c6cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e052629feb1c9a252ff882af400519ac2bd2951f20633d2a9acb004b551ceab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c49eca4e9336cb8efe93d680783ee3b16ef7b5d53cf00ac3feae47156b76db`.

I compared the Lean model and native overlay with the pinned Go 1.27.0 declaration. The byte selector alternates the 64-bit limb every eight indices and selects the byte in network order.

I ran `go run ./difftest/net/netip/addr-fields/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. The checks distinguish premature index rejection, unmapping a sixteen-byte address, retaining an IPv6 zone, and treating a valid all-zero IPv6 address as invalid. The author comparison passed 2,308 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/netip/addr-fields/review/main.go)

The domain contains reachable address states and sequential calls. The tests use raw byte zones and check the value returned by each operation.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source selects the limb with the index divided by eight modulo two, then reads a network-order byte. The distinct-word control checks both limb selection and byte order. The differential replay agreed on 2,308 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `33f2b01681ffa7a850f8c75b913e085c8145346f6a370ceb0ed09be73d135aa4`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
