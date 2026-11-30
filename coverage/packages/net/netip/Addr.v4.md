# Independent review of `net/netip.Addr.v4`

**Verdict: FAITHFUL**

Evidence SHA-256: `6e5f839a8858671d52bc7ec466aa56f3ed15e0a93fd69649793ea7b3f1fdae93`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4ec11de70d7b1098c7e49d7371f58a69042974f2515b8147ca1c212582bfacb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `073757bf37546cfb94699c40caa901cca73f6c431a17875216fae4aca79012e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e42b591065a77bd65e62cd64d74f026f3f4ef00ba831a77593bab5482ee4a986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31efca054211c795c9d4b28072c2d869d5e2d6b7f5021f6d2d0843c701081a6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ea5f784a3e28eb3ec9b1e075d6aed8c1de9610e4ff8ceb38564fab7514f59fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab36ba6a3f4ab6b4a29fc4308dc29b5a43e9c7b6080ff9d6aa814858290ec768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cc00277eb802d41333a0d8139e786abab40fb8d5ce5bd98565fafcfbc9886f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c6c1f3e86fa9a3f8f8a77fca70866352ed86c9f41e0a90231767a89fd3b587f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c424d3c271cea10df42eb4eb8c8561bcf746282ff009e15c5e7570f0b232d9ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ee75cf615c67a0c0a4070dbf44ac5539c506f58cf1780cb320fd8017481c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53d1444b2c5b9f606525be4386951c84480069215a1f87ef4c5e041cd184dc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ea7e74d48fa5f0ef45bac371ebbf5575f3750085ac5a4dcbb49447b0800bc38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a725127d7a61e620341029a20adace71d81e354f225924f5531a8b48c1cc06ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30747e78c11ebba632b5003dafed983f326cf15754c8c727e0c5c6f919a54471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdd787e53070b09f4fd4ed2f0eea7254c21e3267a9f5e6222435f309d2eb8243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d932aa7ec967d36fc0fa899117c65d71c3655ec4aedac566cf7918a5e029bc89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6875ab7dd95680baf22c1ba29cb7a13baf2279d484d6fc52b722939552c52509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3914f29ae91774b89761124aa40e451268af09016293094b3aeebc36347c3e2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11534b58578544642c4eb3f85fb417bad66c0b6330c7c98387e5c9a728c8b41d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d9e512d491202e3424c6f40b95c042a683094b4e12d3b18aa724b6f9c8ba714`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a58d524d81795bf2a721b7dcf9339901886f75add626b598c61ac2a9ba92e71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1869297e349e3d891d6dadd80be0b56a644b4ee27564d541d2dc15759be6bed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `963d54847ac867e50fb81a28aee0c448635eeab42200d6d8b16e210ebe05f756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e5c7b3586464d7712ee49ce5905ab56aa1bf98551ac95d8152ab07c94dbc2b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76dca2ed828720879ab2dc2029a0fa0259994aac184bec64b4aa1047c6889e23`.

I compared the Lean model and native overlay with the pinned Go 1.27.0 declaration. The pinned uint8 shift arithmetic wraps before the shift. Index 32 therefore selects the first byte of the low IPv4 word, which distinguishes ordinary unbounded out-of-range masking.

I ran `go run ./difftest/net/netip/addr-fields/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. The checks distinguish premature index rejection, unmapping a sixteen-byte address, retaining an IPv6 zone, and treating a valid all-zero IPv6 address as invalid. The author comparison passed 2,308 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/netip/addr-fields/review/main.go)

The domain contains reachable address states and sequential calls. The tests use raw byte zones and check the value returned by each operation.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source computes a wrapped uint8 shift from the low limb. Returning zero at index 32 failed the wrapped-index control. The differential replay agreed on 2,308 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `cc3fe009bab634eb8fee306bafe17d13e764839ac93a1c30465e0033ed8d5bc9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
