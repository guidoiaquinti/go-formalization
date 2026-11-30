# Independent review of `go/types.Basic.String`

**Verdict: FAITHFUL**

Reviewed author commit `e0067b2` against Go 1.27.0 `src/go/types/basic.go` and the Basic arm of `typestring.go`. The Basic TypeString branch qualifies an exported name only when the pinned unsafe scope has a TypeName for it. Pointer is the sole applicable name. Sizeof is a builtin and remains unchanged. Other raw names are preserved, and a nil Basic receiver faults.

Pinned native and Lean matched 576 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Five independent literal fixtures matched both. The control detected omitting the unsafe.Pointer qualification in 1 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/basic-fields/review` after building `godiff-go-types-basic-fields`.

Lean abstracts the Basic pointer as an identity token. Native comparison tests the concrete pointer in the initialized unsafe scope and signed native-width fields.

Evidence SHA-256: `da11b7dcb7364d5c95a5c406b5527c256d80fc7072ed49387fe51b641187634e`

The current Go 1.27.0 darwin/arm64 replay passed 60,576 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed with rejection counts [4, 3, 4, 1, 1]. The overlay initializes the private fields directly and distinguishes a nil dereference from an interface containing a typed nil pointer.

Previous fingerprint `52b6c8dd88f9f6b65076b3810844d9ebdb900607aab7037775379d4f7ca60ab9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `089a4de97fbcb1b059e0063e59d82d577b1ef6dfb9489ca0b2f8f8a455a5a4de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e75b00a76f5ade9d11ad55fd495e3f641710c1faf0191d07b5c489a3ed391e0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `741f7156c908614c3315f12d9d60508f3abdeb12ba4506dbd24297739c0064b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e60deb6c5020c69b3e365df89858b3c1dfe8bf0d577671be4978504abb74c60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81b92ee229a2c5b3006aff09272e800259e6ccf165f818a2c2e99301e6347424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c891272ebaad08ccfa325d89f731cdbde824a96b3469d39951648267992c62f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4649f3bff9c498bb033adad68f8d235da2428a8d0bbb2d1fdc2e95fc6443e4e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6d6aa4250e1e613b20bc615c46e66bb7f088449e2d477218c813f9f389a50bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98a26e1f23578031d44a2d2ffc77aa8d6f65754272ef54c89dd920727f10bd59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74ff713eecd428a7d921c27f670676c28c4527d96b3157d1e5d925278fc1f26a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a373f796619ec3f05e1b5267abac5cc997ff75b98aad3c4cb0c5df664cac93c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bef80e24495fcffeffd92ca1a332145606f052ded6d3de167cb86b25ad3b0a40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cde439487fb38bb159489591ef1dde388e7a26db590c76a9241ae822fa0b515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a904965d63360744ee5253e800e38c9fa4ee8299c6cead12897b43eefc6bb314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e8b5b3b33ba3e280d88584b84d6310e601ef3e87ac29c927d3574be4cc7ece1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56ced3e4d80a1894b124b4c9865aa9715cf7254d3491b86547b8b246c07fee27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `113c9099f369779a6740e22e468b72fda6a02b1cd76ad4cd3fc57cab199cf3b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14784ac164532ea0186e54bb1d51b5f781a8d29462488299dbee45ca81ce0ef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b8369fe060df1d40a515b1d268623be3d96e5576d2e125478bfb60912391c2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c82e12bcea485e0f3ecf48fb6e8febbb42c95ed5ad22ff53fc4a597b2fd8d269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5128b0646e8ff89f69a9d1d737af439f24b350855128bae6193422671683251f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fbe4254d91aa5cb344db68854adcd25926fc2013c5e9c79e85ddce1500c1987`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bae681824db9110483992fe14cd3fb8e3ebab7dc2ddc1260e7cd00a297e720a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4be683082aac1cec6495804c0e655a1964ef375d3f9ce56ae3f284d9ead9bae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3e2360c7dc8dffcb2eb03875300987c2f929a9a27efb130f5625dc06fcdb695`.
