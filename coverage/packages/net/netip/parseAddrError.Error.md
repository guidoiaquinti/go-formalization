# Independent review of `net/netip.parseAddrError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `f6fda398349e05cf386053e14dd8117a9124f4ef2dede7c720788c20538f01ce`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e69d42346e3686532542ded81eca53cf15df1553c02d004b3f193f69500c0327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e522430db813724439c23a4d8e86427f5427913872e0f3a57d3730397b5faf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a59b89543159fa33964448c8f098f411a15f9cae00597ae32aa79ae2f68335b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eba427058c7e2cd9df3b32fab83181032b410fe592b8fbdfeb33cffe9c0527b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58312c71e98f1bd3738f5e02e5caafd362ecc15ae7340e6de8e3115a2b92b665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e43e0d9a71ff2241769ec806da44962bacb3a06b2d3c26eb50bd1967af0b716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb3980c028c86f0e4c45aa68b7ed27615cd93b24927c832f7e920e7ae655f9a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e02f8006f056925c1f6e43406b4a8c4dca85107d835a284207d4f25d9ce5ec6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33e8e58b34f6deb59807eafe569d2212f9261fcbfb962b2d8e7ed61df7843b29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e3637309220140911a3c35db52180f44eacd66c9fd0b576cb024ea96d70264f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7327bf132142229269ccbc513900a521292bc10d2780fb168af492e7a974cd46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c03b9a71bbd56389cd4563da17c5a2c9d77981b09c2eb514ad547142c7ffde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eed17da077c7b274be611c1447486e51c8a15af7c541754cc423d869a4a7e30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35d5d7c46f8a865f243420868850e5e84d9916305141270e18cc354d166d0f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49a9a532bdf2675965ea5006eab4a0e6f958ab1cf78eba67600f5a225c8032f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `279cb399da4822d390c9d95e1c5afb7ed769f94b3b354626bce6fcb3c0304838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e763a36b56894b9b4fb760ba2135b774dc7c3bb2f4727fd0d8e45052bba83bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f2e24b41f46c73dcfada6b610636c84cf138918629b26e5b1fbf56ccf6c1052`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80aa95473ef315ba139af95c75e8b7dd208edae4539e028bbfd2fe3e6f06a3c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40aa14a019f454a30993873041f6f81f133fb597200895d85ffc5de78d7e6198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c1d434b194175d582219bfb693a9cbf504f9b6ffa59021897a9d154e7418199`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f14412c8b484936d8d48e7807cb27b7a8ffb8143751b16d4704af44000daa2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8e005e3f986a7126b65e4772af9440111e7558a22de9b2e006ca3fa1f30e4b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b897202af355359db79a0a8622bf2691d46b4d110ab3fd4d319cfb92e3ecbf62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e42ec5d2cd926a32015d3223e04b4e7600d43d37e86ca4fb11f526f2d74e5cd7`.

I reviewed evidence commit `afede9a` against Go 1.27.0 `src/net/netip/netip.go` and the pinned Go quotation rules. Pinned source quotes the original input and appends the raw message. A nonempty suffix receives a separately quoted at clause. Fixed cases distinguish omitted empty suffix, quoted controls, malformed bytes and literal U+FFFD.

Pinned native Go and Lean agreed on 1,740 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 using `go run ./difftest/net/netip/render-errors`. Five independent cases passed with `go run ./difftest/net/netip/render-errors/review` and detected seven incorrect observations. The scoped kernel audit passed. The pinned generator compared strconv.IsPrint and unicode.IsPrint across the Unicode range, and all 741 emitted ranges regenerated byte for byte. Scope covers diagnostic rendering for arbitrary raw strings. Address and prefix parsing are outside scope. [Independent control](../../../../difftest/net/netip/render-errors/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source quotes the original input and includes a separately quoted suffix only when it is nonempty. The control rejected omitted suffix and escaping changes. The differential replay agreed on 1,740 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `8a0eb7329d23ef58f4b286a6ac80ef4df56ff29aef71e96277161f9cdf18268b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
