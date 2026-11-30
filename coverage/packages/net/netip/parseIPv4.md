# Independent review of `net/netip.parseIPv4`

**Verdict: FAITHFUL**

Evidence SHA-256: `7ec7f93b7f11db1281188b7ee3a3efe7321279ccf20358befd62e69e4b44c491`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `897d585f506169c215b6f1728dc5efd634ea897918d29ff2434d70e286a302de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68fbfd9289c0488b4bdc3848b17daa3a04fda76694ad5077490bea84e38cbd3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f397486da27f78c52bcf3ea3b460003ac4cd23e8fa9d863b213b8d1a4b0293ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `935ce3d7b630109e93a83acf23e1190f0be6dcca99d5916eae83d1be5cd5a1bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3ee186f479383bb574f143f392d16e0201855f10dfbc259f329aad1329778cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49d79edfa46ab3abc45d7fe588ea7d342c718fd3e27dfcb55850247daab9151c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `959f3af14f25aeeb578fb30d8ea7e7b4a779252bdbeb9006efd8498eabe6fb7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07e1f7d2ab4e4a54c2be6aa444a4b7abafea32d759cb0fc63972f6fd0fe22172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55b25a6efabcda7229954dd8263f93cadda4ef0c48f6e3151bf3c28dd741c331`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eeb9962e96f06ca025d239afd5a78754da802f123c8ef3e064ddcd180548715`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dcad6d2e87a4a0235664ca96f1a7c5515bab4d0b2ed60c8743322fcb4edbb70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc757edf92c032f578afca687d93a93104954b070b030a0f5e957164fc3b8009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ac779a12961d61be2558407ced3c6559a5c66d5776242c684aee320f82741f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ca1fe43105c01561fa46e7f0f9bced79bd892e019c34eb70286bd23af7474a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2549603a95255367cf96376cc680d4ba02c364b33ceb769a0370b3a4c622e0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `100da2fdf83340f63b88432276443be82ecd39af34325302b6043cbd0ce83406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a9a18378ce45dc18c0f548d431284c122b3db79543d7220239a0759bc91394e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01700cd3eba16f30700a7afa0a4557ad7eebe21891c9be9a98da0bf08b094254`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cebecb97e67e4101e72e13258035785fb42c850c04d8a2c0ffc3966d20334e2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `370b752178356661342328187a859a399e2f16b97b4abf49f5f5c8ebdd301985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `401dd51cfe27cd0a408c5b84f615a02fd73dd7d45043c23107eda64d7c2fb8f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a4dc9affe9ee142671ba625ba07ebbf327ccc4c7b401e5ead38a89fb59a1ed7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f040984c8e30b2dfc08c1adf8a584fa9138c52fe0f9aa648a649830c980499b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6de8bb35aadb0a87a2219d249dfd2421b050e75a5967c826dbd8bf1378c91426`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b492abe8d244854e1d2432605002db2204e44fda7f7528cc74f73f1c7a0b0dc`.

I reviewed evidence commit `7f43d9f` against Go 1.27.0 `src/net/netip/netip.go`. Pinned Go supplies a zero-initialized four-byte destination and wraps successful fields in a zone-free IPv4 value. On failure the native check verifies a zero Addr and the original diagnostic. The control covers a documentation-range IPv4 address and a decimal octet above 255.

Pinned native Go and Lean agreed on 1,227 fixed rows and 20,000 sampled rows each for seeds 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/net/netip/parse-fields`. Eight independent rows passed with `go run ./difftest/net/netip/parse-fields/review` and detected seven wrong outcomes across the group. The scoped kernel audit passed. Field parsing uses valid subrange indices and four-byte destinations. The split model covers structure. Later address and port validation and rendered IPv4 diagnostics are outside scope. [Independent control](../../../../difftest/net/netip/parse-fields/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source decodes four octets and returns an invalid address with structured fields on failure. Accepting an out-of-range octet as success failed the control. The differential replay agreed on 1,227 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `f5af6ad982fb9f510c2e586cd34f31e13ab2d5d5e646100fa4fad7191b0a729e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
