# Independent review of `net/url.ishex`

**Verdict: FAITHFUL**

Evidence SHA-256: `c9dec6ecad648d3b8b08511db2ecba64eb02ad98b49125cfd113bc9ef6f7687f`

The source tests the table’s hex flag; the model checks the ASCII digit and letter ranges. Every possible byte was tested.

The current replay passed 65,636 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. The literal control rejected accepting a non-digit, and a supplemental check rejected excluding lowercase f.

Previous fingerprint `f31a7af9c2045cb218ef761c1054c985fd334c4ae239ffbb1b751b0f6116d73e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `334a16ec5be707f4eb29e887db5da99e026280b09f310ce4c4095b96b665630f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2de22a59dde1e2afd8842bb7a77510f065de40a27ceee1d1647912b2c49b72a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3de88646bf28d4c08eccfe053099f06fa6667ff55ff8d185c5a7d87d4b5da34d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `266258d0b89c24e2c1b75e86b27267261e9fc4d7a4f6c997fe3ae1a2d4b96d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e3b1d4b518bf7450e599d675856cfdbf67115ae9e6d7654391811d78664302d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be12482079efa20b5f37bb27396e55ebc61fee9ab6bd27a395e7adde0ea1dfeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dfb63d8162d90c8face8d22c3b3a5851875bed8deaa7c4487d0e9fa0b6922b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b83fef25d4355fb1041932beb014bc12657b12da15eb66eb24294bd330abb7e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3c80c7deb9af102f4d72cb369bcc2f05972e7b067040d15d8bd61a08d92eb69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ee9575d073d46aae381d5e40fa07222344ba43b7e863b389061f1f8cf1f421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af4e2d26638069bc1d6702ab51bc451b0275b69549f1d8bb86b7a3ed203d4ac2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `248eada31cd31b0ba34bb818867e7aa72fe7c4eb1e5ed0f847f2ab4583e94b10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21abc0f93f65c8e7b28c407da387bbfcf7904404f1c35a276cd64a808a84568c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861e7c4dc6b2f540ca8ff3541850a1138dd07afe4ab0a57c981bce534ba34da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc2fe2fe3de142aca417b34795853f01e5a0a32a24afe3f0ff284a42608beddf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `198ea627efc55c20bb298b77830cc6a6e0cd95f4d90d0c1bbb9af6bbb2978536`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c3530f165c7ceecd399b228f842001db15c3f8bdad539e466cc1713478ed3e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `358e6945442315c473850dcd8779f260705ab1fcc36c6da580f0dca3c5e6b6a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696a1fc3464969df533b5c9e2528464f3d33f6f9f6c03b28361ed3afb2b48fd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c02f534310ab0cfaf0ee4da4f91ef0bd2a118883adb2d1adfb048831b4798c18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67656ff20b662b4c25d65a69e0c3b12342b0f0a93aa7f5b24fd9ffb3671a7b71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d6d1449af27a71a47d65ffce8345ff4dbbf6c05c4373463611c1185cfc772a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e099248da9c123a67e838dbcdb5fcd81cbefac8c98f150229365de653878fa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1faf8e13601eba32004ab6216d6c2fecc9cef31c6367ca3ab0f4e13bc2bbbe86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ed3eeb710daee6e0bc3579ca5d0fab85a9f8d95467d3c4b819b7afc9ee63c7`.

I checked the pinned Go 1.27.0 declaration and lookup table against the Lean model and exact native comparison. The hex flag classifies ASCII decimal digits and the first six upper- and lowercase letters. The fixture rejects treating g as hex.

I ran `go run ./difftest/net/url/escape/review` on darwin/arm64. Nine independent literal rows matched all six native declarations and compiled Lean. Four mutation witnesses distinguish overly broad hex classification, plus conversion for a combined mask, escaping the path-segment plus and lowercase hex output. The author comparison passed all 65,536 byte and mode combinations, 100 additional boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/url/escape/review/main.go)

The claim concerns bytes and observable output. Allocation failure and output storage identity are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
