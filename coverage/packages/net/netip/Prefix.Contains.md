# Independent review of `net/netip.Prefix.Contains`

**Verdict: FAITHFUL**

Evidence SHA-256: `1a19e47ebc666c0becd5410659230495cdbd1afef6885af6a74302136cdbcae0`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b78c7b871a3c16d5a3e585b46d6999625962cf80409fd25c77dde7626d9fa642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9fe4ae99a05601829d46a50743bff61ff71f1e8986325f15be8cafd72587eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aba1ff13352c5a691ea89744b605feac5a8956c612a9141802308890e69cdfc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4acfc922138ba40c4144ad757e01597cc15b66fcec9823365b0b0f47eb06561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ce966c8b47ffecc2a54915452201d803c9b9fcd2a61d0795165f2294d4c1bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f24eecd26ec11f609e24c3f67de068e912247cdcac0b868f60462cee378879b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ee10da04ffb1fa75bb12df0c454dfdf261f49e82eeab692f53e30bf89bc5d57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cac55ab9d4b115d0b9a1cf32e03f62bfada2432ccf953a8872097e9121135131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5f1e57c9621b7cf625903296563bc2248c00f296c3a79402d84628b26b6f0a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98bf3a4d02f8c39554b3dd091eeff28748d4ad01848d14d69d2aaf3c6d9e35e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e1c4bef9a49db290c8646628ce57692b060c96b391b2d12226f0b08b3e036e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52373645bce3bc0c20746bbd8e0716e5be31c0888db5d4680ef04dcdd7a60396`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38050636b8950e0a13a006b6320658cfeef47f4e91cde32915e842b298bcfff5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f90953cb9b2f40e9bc56f68b71e34f22f60707522a51d1196171c02b39d0d82c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76b693b2e70747507b81f9df3fa1345acb66aef3b0c0d8c13039bd7290346e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec22170ead06fabfb96f2c8071bd88050076156c17834267cd53f8dc99a3901`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdac631c579f947b2a1477c07cbe51be57cc086941d525138d6d7c6fe114ea29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7125f4384c279ec2a9304be783184cab36e65bcf410cae756d521441d968a44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aead7fd7e12b680bcf065e92a54b304236436352fd25b5335b117603050598c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fab12b4fffbfdeb3c3b3fbae6038ba6710de889bea02f39d1502b6d1951cfa1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17318fb8645946c51de99055c297a274de09ffb41eb00f3f7f0b46ca2fc0f47e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7183cb3ab3ec2a3987f59f56e40f4f5f1c68ad734005318b453ea5ed5cb45318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2863ea9f0f309a41a8383e5c8ffa735ab533e803d5c02d4089c0a4527434a16e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b80b07608b1eb64b02574d04122ed38da5231189a7798aa5f5077be6a4a9600c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed07024bcdb90f2bbc76ced1af89668db52c39b03e68ba2fed7051036320dbcc`.

I traced the pinned Go 1.27.0 method, Lean model and private overlay. Membership compares only the prefix bits and requires the same family and an unzoned candidate. IPv4-mapped IPv6 stays in the IPv6 family.

I ran `go run ./difftest/net/netip/prefix-ops/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. Four mutation witnesses distinguish omitting the unmasked comparison tiebreak, conflating mapped IPv6 with IPv4, equating invalid with the zero Prefix, and accepting zoned candidates. The author replay matched 6,480 boundaries and 60,000 samples at seeds 17, 2718 and 65537, with a per-bit native oracle. [Reviewer control](../../../../difftest/net/netip/prefix-ops/review/main.go)

The modeled states are reachable address and Prefix values and sequential calls.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source tests validity, zone absence, family and masked bit equality. Accepting mapped IPv6 as native IPv4 or ignoring a zone failed the controls. The differential replay agreed on 6,480 fixed geometry and boundary rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `26d6563878acc1aa5adc102bab21ffa92c0c6b3f026cad23e85c5c49259244f7`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
