# Independent review of `go/types.NewPackage`

**Verdict: FAITHFUL**

Reviewed author commit `d2dee3a` against Go 1.27.0 `src/go/types/package.go`. New package and child scope identities are fresh in native checks. The scope starts empty with Universe as parent, no range and a comment based on the quoted path. Path and name are retained. Completion is false, imports are nil and Go version is empty.

Pinned Go and Lean matched 150 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures agreed in both implementations. The control detected starting complete in 4 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/package-fields/review` after building `godiff-go-types-package-fields`.

Lean uses scope identity tokens. Native compares actual scope identity and observes the constructor's scope and imports. Covered receivers include nil and live packages, including a synthetic live package with no stored scope.

Evidence SHA-256: `b18cac8f86273a680fd252b519243cb01ec6e824f5580dea3b9d48699b656c8a`

The current Go 1.27.0 darwin/arm64 replay passed 60,150 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 3, 3, 4, 3, 3, 4, 2]. The comparison checks raw package fields, absent state and the Universe parent and fallback identity.

Previous fingerprint `5acd811d1f4c470dc6ef7c549eb416745e637ee8c7d04ee549c7424766b67ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cc484ff6e31d512c0662b9fd696e81df7fd7aa150aa91e7379d8fa18b2bbf2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6599858cbb83ffd2cf1d111536f8b14b274a3a4b038d2f0155b51dd874a7486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1ede7ccbb055cd0fb2060091bf0107d82d725b98b84025feaa2a1ff1c4fc83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd269905f8c135cf6771167c18d673da7d72cb48e8acac26a0774074253a249a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1e6f6f7572d3b23bcbef5b1e7d93e1c79304171cf381a22305e7a3d5686cae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3204a9091fc6271e6309a7de0e4b0877679d422af03016c6e018cc93e3779d82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2745e101c9fe22c3c89d896f537490511efb0a47111783504fb232148b68aaac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d510069e53e262d66776feea8c8c50d0cee0cbcf3eecbf3c1c2ce63e675bf057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62a70ffda3eac2e72e326e565ae268d5200fcc5ca392a1c0dc010d8475148aa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62917cb3235654dc0a31a8480e724a38acbbca5c0a3885f3ca233ee422ce1b9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbbeb038277687d0a0543c713084b22929fe7e9214c6a00016aea4c6704acffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d6a93c75ef2a3b59de354204c644c9bd3b36899421a3ce4eca3fffe9c7049d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce2836724765a8fc67b4bf24ba8c86a4e4d09b01724db1474f8f82d607f0582b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `856ce34586506bd5b12d97e7ef2f5ab034f9e51173ecdafad0f1ccc69a5560d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4fb07d5c774c31ee9dd6895c53bb6eb1d77f304a5a57caf8d9eef7749ac55e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d93ceedae4391e04a89c68bedd41e8000b02095c417b6720ccb2c280b6ea408`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cef2db562d057bf1aea92aaf62e9700e0aedf565ba9675bb9e7075a2ff03a7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec491305b8a3293c420e83d89ab594d78f09105e91b721acd4274459b7cb397f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0df693a86017001664d9abc74713e191621a5a82ba5d9493518a3aad0e6ab36f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4081107e75149bebc26010b59e600bc9f970bc3c5512921de07a85969d25b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63b4f792bfe6432c57703f6c5e50a241d0b9f5a14cde3615fbf60faf29e13b62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38f1a2593d23837e5417b7a153eba51bb83b1d95412b9d3b5d92ece104e0598b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `affb68e41e94f4e031e0d19ed36bada85f9e1f81d340b52d8dfa3d982ff11f25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `817dad9596ea09eb5b1762cf09f8c15f07a6c5ae60d2721543ac96571b598e58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce653b9a20b698afb68f607f561ec7cefb806480fb3407289bc82bb329e8adc6`.
