# Independent review of `net/url.URL.Hostname`

**Verdict: FAITHFUL**

Evidence SHA-256: `5eccb0d5ed2eceade3702b20dacc6d02ee7571bc33a01435b7aadc18d8ad7f38`

The Go receiver delegates to the host-port split and returns only the host. The model observes the nil access and the enclosing bracket rule. The overlay calls the method directly.

The current replay passed 66,608 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Stripping brackets from a host with a bad port changed a fixed result.

Previous fingerprint `611e5307df4b1c08ae41b2d2c5bae000445c102b661b45fd245e3e7e7a677391`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab57543d34eb15aab66bc2e4a9841efd334400a6bfd2f4e3aa19ff01debdcf2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bf4882bb997271a6efadc8097bde6e1dc60e09c68dff5a4410008bfffbde64f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7d9f36c24b7317efc1c291ca89df3ed9ffe5ad501832964028c3dab5cf6cc30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2505d1c5e007599bf3d8029d27057933c791f7ba723d8e94bf123b08eaabd558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f17c17791e1e5981a23791d5c6fa1b07142e04d9b48a2910f12b8e8e8528a84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `846d05479cd131dccbb5e443d228c07cb762094ac4a2c4a282c59c9ca35ad66d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44fd002760e887708a100631862dbad8713e5092c80f7666d5bfe16ab630c516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08ac74e4995ed6046b1db5ae2ff0a3ed35920256470fe3d4e702fe35bdcc8979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b415c6d84cc2d9ef8279f46d41e64539d51e50a8ead01310c2ac55dad18b6318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bfbe769394f99394af8aeb5b4c9f07d1f53875e45e7dfba70617f787d4689bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f23d6880fc40490baf7f6a90783934bb50a21b4eaa72e27c3957f6f0aaa8393`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9555837f18c1190ac96978368c8ef70cbc351f1acf7c243a61714a8adda87a7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3599e3c667a653472b6012f96750121448e8ac685db06a422cc0e545720e4477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0e721f18a718565d3dc9acfefe165fa27b4040e168c10c44d4f3b909636a3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a3ceddb5aecf532ea49416c69d3f47f9a32135be59ba0aadec189032f1ba223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d4b0fdf8b9ef32a9bda0bf1fdd7d4b86b6f3b4238aaa2ee540e2fe8193d3b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6886aaed63e730424b9a4e3db2384f1ef65334e31364c52fad61f7baee770bda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31da33f8c51fd347c02edfcffc4e4c669b4f0dc734127b4e2977ac0d7a04f538`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a54b769767177f5bed4da3548753ee1bbfa2b9513d664fc809c48cb076d52e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab77c9a2dbe7d8482ed7f651bac9bf3432f595fe8270292f7fb3e61b4beeee05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5515fd749afc27c3504664e69ce9f935e4cc576cff6d61f06d4a374aedf76c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b37ab1064667dde679b548589e89c2b743bb49dde1bbf054f6f483139b27f3ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eb2f11dc8467eed18df5cd1089b173622c2e8749bdd5e58b9277f578eaf701e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6542af4b14cf2695a607307a3ae48bbd71e38ca0d007e1e219b01d5cef74187d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a68e74471e02827ed623378df9205d9f88e30ada1aa3ef1e4c78c9606e9cb8c8`.

Returns the resulting host and strips matching outer brackets only from that component. The native controls confirmed a bracketed literal with a bad port remains whole and a nil receiver panics. Pinned native Go 1.27.0 and Lean agreed on 126,608 author inputs, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Lexical.lean) · [Comparison](../../../difftest/net/url/lexical/check.go)

The independent replay, `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/lexical/review`, passed 11 native and Lean fixtures and rejected 12 altered outcomes across the group. The scope uses feasible raw byte strings and excludes allocation and concurrency. [Reviewer control](../../../difftest/net/url/lexical/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
