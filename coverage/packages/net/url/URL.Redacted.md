# Independent review of `net/url.URL.Redacted`

**Verdict: FAITHFUL**

Reviewed author commit `e3f3dbc` against Go 1.27.0 `src/net/url/url.go`. Replaces only a set password with xxxxx, preserves username and all other rendered portions and leaves the receiver unchanged. A nil receiver returns empty. A control detects exposing the original password.

Pinned Go and Lean matched 603 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal cases passed in both implementations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/serialize/review` after building `godiff-net-url-serialize`.

Scope covers direct URL values and valid slice geometry. Lean abstracts allocator-selected capacity and zero-capacity backing identity. Native checks nil receiver outcomes.

Evidence SHA-256: `2ab557dd2883a9f695dfe9fa7ee2b5123e215f0c6836b9c32cb8941ad37f1f5e`

Go makes a temporary copy and changes a set password to xxxxx before calling String. The model keeps the nil-empty branch and otherwise changes only that credential field.

The current replay passed 603 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Returning the unredacted URL changed one fixed result.

Previous fingerprint `cd9cb123eea4e87f8d7667f774784df5aeed1b85dc6995b11dce0e033443dcd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8043a0cb3914d281667ab947b25e33d88b9c89a83d214fe5ae7a0c9a3ea0cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d56e8c7e4faca1359bc71e88fa2cb8099e9d1cb29b2fa13a8c3a5ef07fb1083c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c277b0c4551010ab90916ffee9d81d8126eec12e45f5b4a0be2bd71bc3f2dc74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c42f794ae44ff9e3ebd59d244c3121c33adb4945e0b1c102ddbf2fe0e132224e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c7ef158134d1ccffc1266d0a3042fa22dd953336c7c6a55b0668a67e31bcea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26c195e73c7d43e317174ee2b9600a98b2f32a6de6105905e11c665c586bf590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5680af8b122d5eaa2d10ca3ad223311b06c7329e3c6e67d4b1c31ba6f7c25190`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e1194b3f99db666eda50f219d23bf073ffc30ac70bc86b4dce393eb90c2013a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a48800de58b8c3a68f8e5bd95d0753958dfacdb3ce17c26e2bf4faf06afa9d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a30fe11a17cd54f9707422dc9457121353ff9aa97b80ba15c74761d9cb9b0fe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `008b553a793e93c2eca0a27c06df9c8ab7870335574d65117637d0484569548d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f35f9f8334f3caf9ddb54069ea767df4aa157f61c6eae37e5fb6024068051b57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ff982a76ce1ffcc3edf058e37eb6f28a5004ceab2d4f4329f029398d6633f1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d5a53b2657892ac4e27379d1e4efe02afd632a01d72194bd13f2082dbb7193f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4efbe338c42618f3c55fcf002c5995f10e691879a5d3e3d6096cbe44dcf287ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `924184842dcb8bf573f5083f193f4a415f7b54ec5b173d3de52c267fb8974242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c230e60b9b24335e97e3140b79641df64af0f4435b5bee438d82e3407981ccfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19f335a21ba44c5c3839e51a015a38fb8692f001bd98bccb4c0b27139e95d924`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e58105cedea80a82531819180038b0b568c4b9291681705f72155f13d64a6fae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19db660c45fc7215ea822923cf85d2e6076bbeea21302a5184b2870535904ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d69d5a4d0da376cccc84a2707ef451edc4a40ff6897b13cd33eda55e4e72a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef43a595a7efd2177b1e9b3bd2a0aa387faf40377fd934c4043d8f08a2d2fe4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c33ffdb3f6ca6c0f2d2e694055977d8f03858955a4e3b8466667dfb3b5303a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee42553fe19048ed0c29e33ae33228dda14ac2e72716a468115e951ba3d785e6`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
