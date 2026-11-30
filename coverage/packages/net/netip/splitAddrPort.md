# Independent review of `net/netip.splitAddrPort`

**Verdict: FAITHFUL**

Evidence SHA-256: `249c9627cb8010a796d69b7f3b4c774166227a11f44dcd182720f0ae84460c5a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d99c81934eb5cdb6cb1ef035801c6bb6bd9d77efb30e79beba9507d036a0a551`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8f44c254a3e8c15f8fd312d28f507980536e6adfcea31ececf2568960b980ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac48564792d816e05e28844c8adb9d941496909f6013a2ddbcfd548c8a513d22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c46b1340737732d0f87f119af9f62cf9d0ea504c16054aaa6dff1c8698b8339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f68a811df8410e65bfbe50bdc9f8da3a5bb1ce1fa30e378b0892949b01e072da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e61ebb3c3daa5516c6ffd4f784419969ada6169e0781f1f03c7d8aa7f39b4397`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b3833dfb3b1c068796fbaabecb74b80267a7729e5526eff547c4175663ae7e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70ace5cf52101e3a78b21062dfb86d87a8378a89ae6a30b43dedd607b5e59b91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `804faf011f85456ef3b77412a283f877c18c757af3d3cbfced1104e65546f29f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f74737ba69cd790e975bf78a36f0f6c9f0ea223ac362378d3e6fb91c780ae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27a8f5ed520f05ca85d48d2906f726581132960c4c835cca48b874318853acbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07663d18e273423283a61dc91c5690cf3dbe953b8d1eaeecbf36941c4b8c22f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33b2c07d290a5f6ba5d7c5f45436f069b20b28236c7482d48d2aeee6c9cdec9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da83bde18e8d9f877c8f691e201ac51ad39dd0dedb3f906d8be39cf9e7e12cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4672ce2309f0b325cf6aa22f09b0fb7a33200a2da701b5d55b20a8993afa9128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e85794c0550b3e6c3115ed043c2c5628cb82f1e2a61a2130c8c71b8fd12bb19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b83f2a724d105e6943c36f4252cf48718305d9dab815aef916fe7779cd532143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c59783491713caa6f0b993b449607bc1a65eb25d541483dad42a3737dc4e72a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `946965cb168785e8dea3e1090c2ea85b852b3739ad8a9168ec4ee3342653edc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `876465b1caaf4f70e2ffcb28c9555b295dcf1729e8dfaf0775fc3a5000635628`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d53e6bb212a357cdc037e88c12b8ad9aab10c8ba1b64db0e515890116e5d0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f5e584c9d63cde771e842a01290409432155167acb903491ec5866d0e62307b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daecefd54b538e4160ad4fa10697ab471c1586345d1c57834e7942282f54efd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e04f17c11691e52c205514dce3bde2ccba23361fe7c0ff3d53fe4e486b30a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `261ae4d74d71a7c932ba6e417a7d0a585ca21e78b31a42a36ec807f2afdc6ee9`.

I reviewed evidence commit `7f43d9f` against Go 1.27.0 `src/net/netip/netip.go`. The source selects the final colon, checks raw host before port, then strips a complete bracket pair. The fixed control uses a documentation-prefix IPv6 address and verifies the rightmost split, bracket balance, host-before-port precedence and the shape-only empty bracket case.

Pinned native Go and Lean agreed on 1,227 fixed rows and 20,000 sampled rows each for seeds 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/net/netip/parse-fields`. Eight independent rows passed with `go run ./difftest/net/netip/parse-fields/review` and detected seven wrong outcomes across the group. The scoped kernel audit passed. Field parsing uses valid subrange indices and four-byte destinations. The split model covers structure. Later address and port validation and rendered IPv4 diagnostics are outside scope. [Independent control](../../../../difftest/net/netip/parse-fields/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source splits at the final colon and checks host, port and outer brackets without parsing their contents. Rejecting the syntactically bracketed empty host failed the control. The differential replay agreed on 1,227 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `e688ee5f2185e60936e94ed1da0af4b554c388ce3b165d5efd460535b9af25ec`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
