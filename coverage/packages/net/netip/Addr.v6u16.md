# Independent review of `net/netip.Addr.v6u16`

**Verdict: FAITHFUL**

Evidence SHA-256: `dcf68bef9eb693f9e3cc285af7c083c3c7de80185650c69960e932039398f845`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f59f4841f646f438b26d68d2bcbf660fd8598a0db8d37dde0d84a68a81288302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6c85bab6b4f0dea816ad8e7f51c4a6735ffb15661e061b34ee80e7e29883dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `598a0cd32b5f187dede7be008bcb74fe7ecfb39f0d59160b2d47ff17a7153d12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f6726deb6d399e0e77bb8ddfca86e5314234fed3a39eb665e3f5f4583a290a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b847ee39d714ba88c9e452181c7b72f71dd28931ed3871d97745bf8a6a1d6244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46697ef6d0821567286a5135597a92c0f5c556435679e356aa61485bb6637268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10fba64d5b0637d05982f7d51a9bb6148825c4ea536841155fd584944fd32aa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be7093240bf5356ebe260ab39c803cf376fd74da8ec69721b60607f89ff0f47d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39fca69e08d7d0508235ef9306863416217721fb0e33b1325e16caa5abc3d660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffe94ca700a5e60d29367ca1d7a03e5c165559ead8d8420946b0af0508534516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `066f1395a5a9ab219979a8d233ed49f209ccdc512898edc9fc55f33aa6462c5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25cacf1c6a10824d0e8373e34aa474becbba37c38c515e4a8589a20dc67ea26b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88019fbdf73d4c73e889e816a0b0bb981eb9e86dda36c4af91183b7315591e98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0662456f90373ed802ce7f234018d9dda164226240f936ec906ca379a93fad74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d216b3d0c0983271c97465c333cbb75f70e9d095d9bd84e7cad0883c23c3e6b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29196b32bed2e7921f05360f6498bb1c885e81207f52e2147c871b81969a1348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22932d4c11026787ba2e574e976fe095a6586523d6ee7309667821445b0aa426`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b8956f6983ea2efafc369ca506887a47a8169083535bcfa5931e77ee6002857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1ea7d421eb9caae1c66b8be981f78f9bb157e42f65aef4c0cff960c36202885`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `585ed4e636771fa7f981dbd901b8ec791d1266105c1725b90e2425bf6bdc8952`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b07703928905ab097918ec076acc41dc9d5c0b313e38ca4da19f5a8946d7ce3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad9cbc77279e23b0d2bf34f3fb180ceb2fa70a3aaf977db9baf1d28f8231b5c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cac71e95bc518b282f438429a78f54d9aa835eb8c372bd9a737d9cda6b99e3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fbcf75a9689f4a6f4c8fcfefbc6724ecc56250175c222b9b73537c13bffbcda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19689542287db59de3a0c5595ce21b2d117a113a1e57f362307d435a3935dfe8`.

I compared the Lean model and native overlay with the pinned Go 1.27.0 declaration. The word selector alternates the 64-bit limb every four indices and selects the 16-bit network-order word.

I ran `go run ./difftest/net/netip/addr-fields/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. The checks distinguish premature index rejection, unmapping a sixteen-byte address, retaining an IPv6 zone, and treating a valid all-zero IPv6 address as invalid. The author comparison passed 2,308 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/netip/addr-fields/review/main.go)

The domain contains reachable address states and sequential calls. The tests use raw byte zones and check the value returned by each operation.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source selects the limb with the index divided by four modulo two, then reads a 16-bit word. The control independently observes distinct ordered words. The differential replay agreed on 2,308 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `37fe8fdbeca00aa0638802abd465daa29cabd2e150e641f186101239b3e51b75`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
