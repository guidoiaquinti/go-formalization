# Independent review of `net/netip.Addr.marshalBinarySize`

**Verdict: FAITHFUL**

Evidence SHA-256: `b8daec1db605331a83fc4e5af2d812d083331d75466a51e8a6c28244b54c2f3f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ee2a10b714a747a8df75e0e6afea2f2582ed64041b54f750641e6be6926e0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fd78931ea17c0957a3b75b85e4c8b8b224e9472713ac68160cb67f37e2b0ebc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc635ed4f26c8a350af628c78e923300dd74e06784a8eec292f3be6b927be4f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94b6cd7b75d045fd3e29daeae2e9d82c4de5c424d5663b140eb78fc1ce1f4727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad1881308cb5415563e9e4993e7baa3efbc9568bc84d14e4fbb7656d5106c501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `924ed3beb188fa7f0d02ac0d78e5bac31d45d47c6a4fb6f781c0108ac3cce584`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e398bef0b05ebedd9b3ad51e7b4b6e71e9cb2ca23c1558b717f8f02f766fbf7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a1b243e3b66820b4d2d925002d8ad24e638b0b0af3ecbd868beabb4b4b8a874`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5cb61d9851f582e730bd57bdcbaae57cd1fa91c46e3a4c059af0defda209897`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36284a9e00fd0c92fabce374b31f9acb2083b7edca2df04f2f196ec0f182c19b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `135babf4acdf81f224b0fed9bd2fa4524b72e5d6b3f014d7796f407f9f3b1792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db3ce676678444db3a0bef7be7a067d97036ff5e6c703bc2bc1c0bc2b47fe269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af42244856def8288e2f92e73e68be116ed2a43905c7aff64ce61408585caf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7136f38192a76a28aecce91ea4ec4bbc22bb29d0013d9a10e488baa947f6ddfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d30f8303a825829c1726faba858de1b759b1505455bf4fe5de2e40846bd5f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4b84bae750a999b27238fbdf46a9b501a24e224baf63185df1cac1686d81b4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b9e180601e2f566241562d7bcaf81033808e3f62bb1b7b23304b346599f9ff8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab1a38efb1b8f899f2c95cb32a6edc21e372a4bed7e020b587d55309463bfef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52d400f386264ad6b53cf8dd9af280d1b837c6dd2fa6217be3aecb450e1f6141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1738df9a2eaa40b2b6a34cf14479fc69c0786a555edf30ef3b5a952244a2f45f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aaf75ba1ad3ea06d75e2a43ef0988326f44834d35e653d17df5a36424a6d182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a3b8fa28f863ba3f4d10c413d7ea180d58e52451a0b1d5f6dbad39f33d7871f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6be3fe8dd2e5c26cee4c42748c8f1c45e385b014a6a36e2981f252956abea5ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `684e5d23045a1676b8e0fca33c55a8560916ea0539fd8cca5b3d0cd64ce2dfe6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f50c1d210ccdf4d46245a7fc568b4a68e0db99b35d697230a150eb5b9a63a857`.

I checked evidence commit `b9ade71` against Go 1.27.0 `net/netip/netip.go`. The size is zero for an invalid Addr, four for IPv4, and sixteen plus the raw IPv6 zone length. The fixed two-byte zone rejects returning a constant sixteen for IPv6.

I ran `go run ./difftest/net/netip/binary-codec` on darwin/arm64 and reproduced 2,502 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go, the native oracle, and compiled Lean. Three independent literal rows also passed each declaration with `go run ./difftest/net/netip/binary-codec/review`. They distinguish staged append writes, size and exact wire bytes, little-endian tails, zone ownership, invalid prefix widths, and atomic decode failures. The scope covers reachable address states, nonnil decode receivers, valid append geometry, and disjoint source and destination. Exact growth capacity and resource-dependent allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/binary-codec/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source yields zero, four or sixteen plus zone length. Omitting the two raw zone bytes from the length failed the literal control. The differential replay agreed on 2,502 fixed cases and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `479cb4a0995f4eee18f8f6b4c7b72fdc13a59c421fe84ffcc1e7f9d1ee3fea2a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
