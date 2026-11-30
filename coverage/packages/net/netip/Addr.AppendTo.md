# Independent review of `net/netip.Addr.AppendTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `d123380aaf6005d9b8b7956da8a3f35e6f371150b109bcdbd52d8e7b3ba23ff7`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ce77b54f6ad32ad634592ac87191e0795950809eb283a5d3bb8c2b39df0b824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4791b141881dae15321a3e3b8b602ca1196677af73613b39b74c261218b3cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b2e0b142a2174596e5fdb9b85c2a0eefa9d608d215bb17b27e074b50d0815dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `475ebb2e22b040169b6bdf0d5551c631fe503c315793756e8040ace19f40846b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4c8f48f92de3ccae41fb989e52b9c2506aad6d69dbd9030ae0377d98bffab8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c36fbfb4ad99da99bfe66e66a02c53be61c678612a2e3812a997a31e89c0f6b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f3aa8d3946bf27816bc73361931cf746b02f8f100c1da6274cdaec2dc999ac9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d32e4278e753b57afbb9613076df33a8ec895266bbcf2059cfff3a5d90eddb89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2387cefbe641f66d9504558b67e917552c17c130b8daf2554a0666822237c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ca81628ce8016d6d1cbdea345bbd012296c4e76f899604e0e618467e67e8c8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc6e561932d55040b4b8fd970e0341a2e981c531f84e466fe3afd8419cfcca41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `643e692b5ac0c14f829438cf7707520686e19f311a25cbef9e7441b183b15424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7f5d041d6c5ba29d25d525cc24abf8594c5bec763a1daaaadf34bb634064093`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00fe217a4a98e70f1c6c356353c41791ce93129f42b69a0c3381f235ea1005c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f634aec2ce7e68f1805b5efa97b6ed6d0619759ae1488cb547530837b252dbc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5ad27bba75eb606b58f92c4e6021b798e00c156b2314de7b40d7bce957eaa4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b4e8538b68264cb34582f5426dde4b78d3830e8753e72b461470709f7105d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bdf46f0d03a253658c38742d353fd29d0cb9be5dc87663c3ebf0571b3e7ca0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5afb50eb9c82ca3529dfdb10faba0a8bf349520169a13e9b7d29ec580c0f57be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9944c05eda4600c8294c567ed20d993ef0b7cff3ffb079f4031860a06badf506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d5f094c0f4e93992d900983fbff97392d5f85e71574857b00ba6f723947466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fee45a97a72bb84f4c3a00b9bc1b027fb177fa7db0e8dcd901fd03710d285b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99b238f2d094716076106ff865afb38f63f564a14bd6e64e4f34bf2296e35da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ccb6eb081b9c55de99261fd1707b1bc3c533f20645e8fe69c7f96ed379ade2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dbf34ea7f9c38b9f7d73112c8304a0e19d2b5d2cedb0a35db83ae43e0b0c859`.

I reviewed evidence commit `f91be9c` against pinned Go 1.27.0 `net/netip/netip.go`. The source dispatches to the formatter for the correct address family and returns the original destination for invalid addresses. The controls distinguish old backing writes for individual decimal digits and all-or-nothing fixed chunks.

The direct comparison on darwin/arm64 checked 14,336 fixed and 195,000 sampled observations across the four address profiles using seeds 17, 2718 and 65537. The independent control checks four literal rows against pinned Go and compiled Lean and rejects six deliberately incorrect observations. Scope covers reachable addresses and feasible append buffers. Exact growth capacity and allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/addr-text/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The invalid branch returns the original slice and valid branches write the selected family encoding. Combining the IPv4 digits into one write lost a visible staged write in the control. The differential replay agreed on 14,336 fixed observations and 195,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `e78ec7be3836263c622066ffef4a1ca10a88cb55d0e418561450753c50e70731`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
