# Independent review of `math/rand/v2.Uint32N`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-bounded/check.go)

Evidence SHA-256: `5c808b2564eca913eeb1be830a6dd23cec27a2a5dfb78c5fa50eabcff8a885d4`

## Independent review, 2026-11-28

The Go package wrapper directly delegates to the uint32 receiver method, preserving zero validation. Lean proves delegation and the native overlay runs the actual wrapper with a serial injected source, capturing exact results, panic and draw count. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish taking the first rejected draw, retrying an exact threshold, miscounting a source panic and drawing on a zero bound.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `ddeb5c454fe7aba264963f03b4e44c9a9a6698bc7987e0a00358a57220c3bb38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9930b8cbc98f9bf783ff721f6a9e64073abb0df215303462a8950fece7448fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162681de57523617d9cb0bbd223835a174f311d7f75d91970d7e17205110ec6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aea1ef7b32dd1fdb3110f3304037a79dad0282c40680c49ba5e0ac0a32748fdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a10a231539d1b37bab88926d91cba9486a90dc36ca94acff0e15218c9d641a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d33224db505f9a4087f779fed8b93003e324bf99f82324d928d8394307d9436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65c18a5e4a3426b6966bf5efcd4fac347ef4b0ab6b8dcf0d81b6d8daa1a2f845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d8fbd6dbb47ce0b53bd09f859a0dcfc8268db908ac9c31cd654773dd0b69b88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac5e4d7d293ce412a6842f6573677c76c0c1580b2efb89ab8d25ed7184a051d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `988f6cf41f196feee1e78d57cb6adb1e94ed3b493d9eddaae3b9ae6c59ce0376`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7b50fefec82a5d73a0cfed87b5e5727e180e671cfc8ad82d896391a7453ff37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3bf7dfcf52e8152a9106c9552f520a2eca3a5d51d0e463eaaa9a51eab75ba32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f301efb2f4247671942795e5de8b584182d66225cb030e44e0b65e35db6694e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e0480bf522eae4c9dbc5e0f720df8a781b4e2d4a9d646b5d9f8dc7284428e58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99f2e2a192c3b5fb4cd9fa2c8787627acc98f3165b9972dca42a3b1dc331c563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa686a0f8751bab8ceaf495050f709ed797505f516de4eb2e8b5b1bb211ae2ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d0b994de33902b59839ccd535bc5178e1dec284e6171da1830152f68a87d326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa6edc07a393beb8ba1062478a070774e6ae4264620ad8bd2567b4d7ffc1a594`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b95645080092d827c94a283718db0173ab2a862782cd8a020303e2ff3127786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1d21b9b8f22bf57008753ed29eb03016a555ea011fc249b167b9a3c4b0c7f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f95e64de49ac5c9edf98eb6371668c0aa5b080c2ea29f98654c10af7b2be05e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcd9e51678e447fbce911340db06c8d4e17ff03ab7a59c9326a17e44862ed62c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77949147c8df29620fb1c45cc4b0627e56e3d0457a8a6e95402a2392bf49078c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8999c9eb8c491a9d24d29803b45ad6a13aabc60b57bcc785cb14bda478c8af57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee4e8b5b36a863700a9de2e7def488429275f616f97c8e1396c711da7385fb14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a711da86bd2e3edf6c3d4247513fcc81d6f6c0e9c702fb78fb9188c2d5f1aee8`.

Rejects zero before requesting a draw and uses the full source word for a non-power-of-two reduction. The exact package-level Go entry ran against a temporary serial test source. All 61,536 author cases and eight independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../difftest/math/rand/v2/global-bounded/check.go)

The fixed controls reject skipping source rejection, rejecting a word exactly at threshold, failing to count the exhausting draw, and allowing invalid zero to reach the source. The test overlay restores the original source on exit. This review covers the delegated behavior on native 64-bit Go with deterministic callbacks. Runtime generator output is outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
