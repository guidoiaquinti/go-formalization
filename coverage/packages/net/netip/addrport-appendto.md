# Independent review of `net/netip.AddrPort.AppendTo`

**Verdict: FAITHFUL**

Reviewed author commit `33799c2` against pinned Go 1.27.0 `src/net/netip/netip.go`. Addresses keep raw zones and bracket the IPv6 form. Ports use unpadded unsigned decimal. Native checks record destination alias, nilness, and the original bytes written before a later stage grows the allocation.

Seven literal fixtures passed against native Go and compiled Lean. Treating the append as a single atomic chunk changed 4 fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/netip/port-prefix-text/review` from the repository root. The program checks the exact rejection count for each declaration.

Author evidence passed 6,296 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Scope covers reachable public values and feasible append buffers. Exact capacity after growth remains outside scope.
Evidence SHA-256: `84606da2c1efb02a6283eae88f78b4cca036685d3eff9be4a643303518331ea9`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3d44cf3d938830f024954dfaccc746982295dc7f096504e56eb60c196d5bc11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861526d85e68cfb542fe73e7930536d9d4a4a074644c62099ff29da77ac74fb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e94d4bb305352a00246afa455b5aaa0dc9471eb0010afee47c9060404762e7aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6cedc0e8188ed6117ad30e41cb2027eab72f67d9d60b87716dec295cc16701c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01ba0eff3b6320ac82e36ec1f214bffd63c5321246b979d22f95d100a62f8108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1b2d8bfae36b236a95bae020cd223e0a1d849ff8663707e98da1bfb60a80809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49f4f0a7377bb3d83a0bc3c312b070ae33e2c5924eab7475eb547a92609def2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf8069236cf529e298e5231aa88f8a052a979d10ca0f30f1d6c621256fef7369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fe52c860a7c793f251cebba424efd360bf55f698eae2b352ba997a3dba04650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74bc321d20c9aae7619badcd42813ec112cec193571ceb736f03f7f4a8a8b30d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89ebc413d14470bd71e8cd91ed7e892ea220de06f734eefbcf5e2762f3881699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0342395045e66ab5e678f34989ded84439d29c0b0dc4dcf60e1c1b54ca276417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `180501f8deba3d5b7967de898a8db96a3f1e933dc83224689a9f76a9a2589ff2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6d522bc411833eb30ad0552bce82c35aae5ce2930b792a042d765c0616ce232`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ec052a72c4a1aaa9e5d5bb9d00951662c970100df671a9e71bac1d839959e02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cee51049d5aa078005a9208d2aceebe710332d04bf3b9c1c87d17a8d4ab9950e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b204bc46c03c43fda58cd6461dab8ad2121ba10223354c21eb3e2f12556ecfd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1dc796f1b3d3f41009a51cfa5a4a5e76aa2b416b45224ffeab01f1692a39317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a659fadc6299131aaf6ed882b70b1180034f44695f08529b05af223aa278ef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d3567225e6da00c0720fccc1cfab89669d30ce6ec7714e77e1f9af420954af9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `418710545dc8c1139798dcca6ea8cea068f42d4cdbee5e1421c97dafd944f22b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d9fc96c746662866c229bf560996d46f058e63b2d41762a7945ad89ad9c2b8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7621a0e6337022de9a88b29585d66e39e1955ad6dbe412bedbb6d0bbb03af1ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be77dfaef97100edeefa1a9ed46c8c4fb7db1cac9398fb531be1ab7051ec3737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba60fc91bad32a537b4d28aae71f33ce721bfa90b7dce1ed00ec9609321dba25`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source performs sequential address, separator and port writes. Treating those appends as atomic failed four backing-storage controls. The differential replay agreed on 6,296 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `15a49a63920bac09bba48c81109251d0702121b9bdae9fc3a950ca4a223d3e60`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
