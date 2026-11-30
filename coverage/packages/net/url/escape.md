# Independent review of `net/url.escape`

**Verdict: FAITHFUL**

Evidence SHA-256: `defcf2715dfb5cb2efc98922b32fc0a68b744978226ad0ca656a844c0489261c`

The source counts escaped bytes, including the special query-space count, then chooses the no-change, space-only, or hex branches. The Lean model preserves those paths and uppercase digits for all modes.

The current replay passed 65,636 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Treating a combined encoding mask as the exact query mode failed a fixed fixture.

Previous fingerprint `828f9bf33bc64e2c34d53863e2543766a361f494bdc27122b11a4cef44103a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9222a2864bfb35fc3faade08c9c240bdf267428b83d722e639d3a7aeaee958a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9586b30da771b64471860b7e7a837811eb28f2e1858c3c7dce104bd24e4ba111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cf86291ab7b45279e9f6b8c053ea6895335ee76ecdc2b8ba5687d52412c8171`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39ce3be98c9ba1c48bc085e1a2516345b1b479550fb73bdef40fe6b8e5e46a4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2147570221bd48f672a829809b3b61f767ea04b2ae9cc7a411d5ad638a2ae3d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8e4cfd3f74c46f26fe3f55c7225e57141013c0360b54c6d2d050324d01d4506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2879f277b68c7396d2b4a9280e0846692ca2d7ac3f606dfe4abecf415a67087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a70112697eb6f97de08d7c994f280e33a6ed00e4d98753ccda944a61537ebe26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57d6c0d87bea3cd864020fadce90a2061c931f65d30f1576198db7561445fdb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9c8f7fa12679405c5aef46c1f4a27981aec4a5d59f23c3e3a72fb48fddb931b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9f715425a3bb66b0bd086fc693382629cc8bb732c9703e44b2f81a38fbedf36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad4197e5de65c76576b607b941a897d1932b63eac5c73d98d534f4ccbfabaade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f8af9a860c5d632cfae4a38e2595a582536abdd50cbd684cc64b72acbebe3d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `303faf02826097a5052e97ea3d6f5325c7d71f389123df864a13c3504ce93196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfe712dd2bf7c28a8b19fb943402a3f9b49425aaa4e35e211ca486ebb84866d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37428e91c37356c18bb3b647337cb75daa91223765d5aae7896b94674fa7ec18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0208832f2b09a389d1bc8ef9bcb20b7150a7fa8eacb0b018dee9b9783fd5e97c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74e755f83834e4e1e0dc5c905e573ee9e97faf3d947ed591b77fb1de466ea3a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f31690e89dc10e99b94964cc2f6467469294c114539718c8fff669070a19e92d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cd05a9f63d8efe00b3f4d64d5b885efbff8e94f35b94edfeca4ae5aeb5ad659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef0b9f8b9567074517039175e4c7e2d75a05d019a15b71b0e33bdad2a8068c47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `582c5c86c545ff79223207a2d07e515887372757f4626d055be7c7bef35d049a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55b6f3c1979488cd5953fe0fb78af597502bc18a5b3440b976ac6bdc21038dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `541a1a448d8a0ec8a77b9c3687276b9afccd6a8de278578cfe850d35a057b3b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03c94b6e6c00e42257ac3899f24d0a5d95aaf4c56ac49914fb5f4950e41cdd61`.

I checked the pinned Go 1.27.0 declaration and lookup table against the Lean model and exact native comparison. The helper converts spaces to plus only in the exact query component mode. A combined mask can instead percent-encode the space. Hex digits in the output are uppercase, even on malformed UTF-8 bytes.

I ran `go run ./difftest/net/url/escape/review` on darwin/arm64. Nine independent literal rows matched all six native declarations and compiled Lean. Four mutation witnesses distinguish overly broad hex classification, plus conversion for a combined mask, escaping the path-segment plus and lowercase hex output. The author comparison passed all 65,536 byte and mode combinations, 100 additional boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/url/escape/review/main.go)

The claim concerns bytes and observable output. Allocation failure and output storage identity are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
