# Independent review of `net/url.parseQuery`

**Verdict: FAITHFUL**

Evidence SHA-256: `b830b0e726868f103cebedfc80329fdeb9a53cd3359255ea617c36dee2a6218e`

A field rejected for an unescaped semicolon does not discard earlier valid assignments. The fixed fixture rejects dropping those assignments.

The Go 1.27.0 darwin/arm64 and Lean comparison passed 62,463 cases, including 20,000 samples at each of seeds 17, 2718 and 65537. The family control passed 8 fixed Go and Lean fixtures and rejected 4 mutations.

Previous fingerprint `d0a9ccb84f9a6078c5ae7ac0a6a1e20b71f8e95662f260d4036dd8da00b1895a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e01d994d145f2b317948f3433e9cd3637a6a4f37596dfa24a451eae552600dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `031b04bad0ae87ef28aad7867e7988eca19afdb24d5e47e4f7b50805305c391e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8bd95b06b707a29242c4e029b138fdaa899d04d6ac68b446242b2bc981d808a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `256e8d6609e493999c0bb3fa722be007b52178844d7d78886601c1bdb89494f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31cf23fcf44cbf933325da7a6359e3a43a781be3c951fbea7b3de7854a518ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bac00add276f3661020c8aec1ce886203a63b28ab2f95f940b0c0d04e29a80d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9520c09d3ce4b2577a2e809036ddf18ec099108e4100a316e5c9d20eddd9560e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24ef37acae521f74c5c67bc5289630e6bdb299a1107a6242868ab99bbc7089df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6762bde835782fa06c04c1eee28331b2a156f3be720b415f4c5e40673daf4a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `262671e679661779a48824cb626fc730f0e83aa4d546c2ab4b268eced4161049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84763d44ca413a8af28159cb255784be3a011042b5c9b44bdf8ad1f0e9e21296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c480df811c75cddfd5c78a55a78a07f26b5a7141e7e41f6092c46f734bb5b85f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `011b81ca3fa223c44ca7876036c8bcf50ae10c08aaa5bf3612096d22d41a7b45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56bb9840c1dab52a8beefde69d957e54d207304165114425e5969ba0e38f3652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af690b23862288f9a0e4345d55de84499824f24c0e1404a726df28b254ba1773`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eaad25a6e28544792f912f2d03f1d8f9fbd4421ad3500a5c8f78bd70c6d7ea0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a89484d659d351f6ab5586a57c7c4d179c28594d5aff3e7c53a0a4c4cbb887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d1b2670f0474d156793843c06558277f4cb37bc3ccda26ea6df8703e08a2a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aaaeff35253e1a50fe7b7bb227ff07bd415c684dac1595b16440ebff78aa4f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `add65372890102a21d4f7c00b87392e24c4b2e57a5f2ecae5f0411c64a89a1fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66720243db0a214f4bb292e04b7fb514f1f61008d19870b9598b2bc91ce7b82a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d99e5078f91fbf03d06a9d4ee2927d07b95758bbac1ec9750a07dcaa3340c3ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81ae895145c6d3e2542efba414b8ee16bb048f2c03d2dd973a214927d24c21be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcc9c2c30473b8b85134eda8fdcd0d618d5a3d336919161374403086f4894d80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc671ec96cf92bab5f9d25b372e907270542a7b52ad03127d97c4e98b207775c`.

Reviewed author commit `de11364` against pinned Go 1.27.0 `src/net/url/url.go:979–1011`. The raw ampersand count plus one determines the limit before any mutation. Duplicate keys append to prior values in order. The first malformed escape is kept until a semicolon error overrides it. The fixtures check nil-map panic on a reached assignment.

Eight fixed fixtures passed against pinned native Go and compiled Lean. Counting only ampersands changed one fixture, and retaining an earlier escape over a semicolon changed one. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/url/query/review` from the repository root.

Author evidence passed 2,463 boundaries and 60,000 sampled cases at seeds 17, 2718, and 65537. The model takes the effective GODEBUG value and native signed width as inputs. Process setting races, external backing alias changes, and allocation failure remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
