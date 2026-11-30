# Independent review of `net/netip.Addr.MarshalText`

**Verdict: FAITHFUL**

Evidence SHA-256: `4cf600fa6be4e9801f0e09e410eb2d044ffaad881b39a8edeb337ddb9dc28695`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d17a469d6ee4d8efe71054a5ffd03589807e1367f3abac7679fc81c4a8605337`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd9d3247a740b6cbfc1790c0ecf8386ca51d21b89210b2cf2ae43ef10a22027a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6e7e998a367694fcd538eeac88365b985a5a116627dbad42bf724ace758bd96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `674f46fcbc26d3eb67144137947266a669cbd18205baeae884926a1cb7b0c6bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d3f6850eb651740256261baf1d46019b0b79275bac10d67f7edbf9e03ede451`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7547386092ada61ff2ab9eb3e488abf4edee3adad7fed4c174f0c85bec5e1ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96bad71ca135445719ad32857c088fd4c0ee6c3a256c8004ac6edcecd99236f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3588b83e5193020c56fc3f6e92406fb1d99c573c6d9d7f9e3282b0bbc9c52bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0024b10f5740acb0a2fc9c6baf42e0d4ca06fb7ffd903e59152c172f656c5de8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c493e6ce23ea6a41cee94d0bf07174c7ec7d5913fb7f82f8f784106d6b990cf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82c0f9e255efb337ff1aeb42ddd40fb3aa42ce674f34639ac535f3dbb1ae5bb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96a912a666fce9a6452cdd142c3d209dd644693ea9b770e9c16135dfb2943160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `817e0c474c258cdf108186652ceef8990eaee55006c2c0c964908d7afa1f226c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb88a133a949a0efd405ed8fb371ce6df9c552446b4ae4051f22c5ab8a6f6d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62ed9179e1f77717fa904a1f289b833e353efc67b2321fff52aae70429408726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87d8ac38885564f93babcc02a78eaf5b1bc82b31e32b9888425d22c84caaf9a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93f7bba931bd7c7044ff15c4123cf4c9e344840590306fdbdac8c53b518dffbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db663818adce36b83cc7fa2c90e3f40b7347430ce8f4eed78b1a9faa00adf3c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b188eaa10652ea11e221af2e5c189951a80aa5804e452efae3c2441efba8b2fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2ec7b2b550238c01b7391ed5b4c39090a07dc69127cf13f8c9b6113fc0196f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60954051d02c4dfecad4bc8d8a8d8d7f678803ad1e1581dadab04b937704efc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7b4445c3262f2ade57ee28a0a9fbbac1935bf49e61ab20510b2d6ee46443766`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a15ee10e99f1ab7534773c333a62c001489481585bb4aa0887632f06db6365f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `664a6c571295e848746739b50bbdd90e4b5a3eef5fef37b200884045508e626b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `122fa70617208da6194df605783af35c00092bdd7caa92690db464ad2af26bd9`.

I reviewed evidence commit `f91be9c` against pinned Go 1.27.0 `net/netip/netip.go`. The source returns compact address text and a nil error. The pinned native control distinguishes the invalid address's nonnil empty result from its String text and a nil append destination.

The direct comparison on darwin/arm64 checked 14,336 fixed and 195,000 sampled observations across the four address profiles using seeds 17, 2718 and 65537. The independent control checks four literal rows against pinned Go and compiled Lean and rejects six deliberately incorrect observations. Scope covers reachable addresses and feasible append buffers. Exact growth capacity and allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/addr-text/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source emits empty text for an invalid receiver. Leaking the invalid IP display marker failed the control. The differential replay agreed on 14,336 fixed observations and 195,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `0e292a994372dc2e40d09ef6595c43fbe41aa30fc692410632e95f7a56650a36`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
