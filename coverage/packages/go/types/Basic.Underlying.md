# Independent review of `go/types.Basic.Underlying`

**Verdict: FAITHFUL**

Reviewed author commit `e0067b2` against Go 1.27.0 `src/go/types/basic.go` and the Basic arm of `typestring.go`. Returns the receiver pointer as a Type interface. A nil receiver yields a typed nil Basic pointer.

Pinned native and Lean matched 576 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Five independent literal fixtures matched both. The control detected returning a nil interface for a nil receiver in 1 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/basic-fields/review` after building `godiff-go-types-basic-fields`.

Lean abstracts the Basic pointer as an identity token. Native comparison tests the concrete pointer in the initialized unsafe scope and signed native-width fields.

Evidence SHA-256: `10b112b9f9f087ca119f2079df7bf448c6501b36bc5b8bad026d748740a1c25b`

The current Go 1.27.0 darwin/arm64 replay passed 60,576 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed with rejection counts [4, 3, 4, 1, 1]. The overlay initializes the private fields directly and distinguishes a nil dereference from an interface containing a typed nil pointer.

Previous fingerprint `e6f5eeb0c9fa2d5a1d1ecac32a8f857af7b637652273220ecbfd73a76e2a696b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b25c5924f92e64069d60a6d31d8859283fc6db1f86c0560c0dbc79b7326d2857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d78e810f9bfc2198b8fb9c880dfff98b9c4e9943355bed9d75b8e1462a2d3e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f9f4ad644aad8c8c5232f3107c630eea6dbedc2df0a311b523b95c60f03fe4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc9fbd8c338d7b23cd88f62c8cde1053bbc819a9458395bdbc30fd8fbcafdc27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cf42227b80576314f499f5087a02e7ddaf611f0f815327af7616f51f7448e71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3af0bfdadd42539f25fc557ff55049ed7c3ca0239858bd70219acda1ed1bdc03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e75db0cb7502b547283427d7fd880c208fd69d9919554305a00b7ee15aef2f52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d86f7333a241497ea9ca5f40aef72e3f743332f4ccf27f15490c6c7116a4d74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faa73853c987879b46b443958f3a5bd4664566eb3d4a650953b89b605ff97b9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52dccac1373edb603a87c3ecc8b4b2a06e761d8c9f03663ec310863e85ee3402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c160852fcb7547d980202cfd3bdbf524791aed63370ab08808ea5ec0f0814c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79567da5c90a03a5a688f5d507d5ef50add5cb8cd43b9cd5f632812c5860bd9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cd7dd5870598a9c4ec9de94ce2f804ee0ac7db3604222ded956a3c6a4bb8ea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94e660f28f05a338574a4994f22e5a37d755cb9442573de2af4e537957d58175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d1a5ddc830a2e600ea392bc3d678b9bd87193f9c9c7ef801bcd4d81b5d30a13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b6a840ffd1de210b6acac14ebb471f392be03d0cfce93f79f9503c15de822f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9861d6ac56d629b5505162972d979b962018ccc2f79614fc7b5cfcd3edb5a979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f56f8acc3ae58dd5b352a584b4ef8015deb5032aa7b35bf9fcb9b3087d10bc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b7ef8ee4f9a2a581c377bc178694f3b0983568fb13342b66740776a7bd23e47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d28c7d1bb4ecb1a6810c3cfe0b67859848356446e7f0f7c7fb423bc5c1afa036`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c7cee0751e389f3c569d601b89aca972a060e248bcccb370dba128c97f2ae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b8dd73e11d3bc247f486c3f84e886b6f0286acf885d536a973427724a56ff4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ace71164e3aaeda621b899af3315a75078654b1e7da08206e77184bd50cc5bdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30fd12415fe4a62d1a11bcfd2e5639ca21481723b2e89276455944592693a40a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0fbea5baf475ec5144e76a2ad33b6f788e8ded05a57aeb1e84f0789ae504448`.
