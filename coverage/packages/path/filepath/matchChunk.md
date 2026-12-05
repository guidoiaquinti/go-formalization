# Independent review of `path/filepath.matchChunk`

**Verdict: FAITHFUL**

## Current revalidation

The model distinguishes a one-byte literal and a rune-consuming wildcard or class. It checks syntax even after the name no longer matches. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `01e4ec81f94d129d5181db95eefdd1694ea8ffd708a9162cb3aad8214d1f2867`

Previous evidence digest `26c6b949e1fe24bcb014d5711e23a27aa8af37a33ad85f8f6d39ebb05af99f01`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `891841e61e907af44016d8d7927319fd8d595fc1f8210fc8b9313f910d8688b7`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f4100cd72595d054556993d28a6650611204058dd12b57d940f585d58654dc96`.

## Independent review, 2026-11-28

Go matches literal bytes directly and consumes a decoded rune for question marks and classes, with a platform-specific separator check. It continues syntax checking after a mismatch, so Lean's complete syntax parse preserves reachable errors inside the chunk. The check covers 524 boundaries and 60,000 cases. The control rejects skipping syntax after a mismatch, using an extra Windows separator and treating literals as decoded runes.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `625f5067cd3b3ea7c70f86b1a5a500d82723585c51225df5717fa8377f5f7a98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c9b4eb51fd54fcf0f73f6293d9fa5118b300e20ae16d3ce5cddb186a8749992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebf80e118ba50b4318a2e958e961be9b8a4e746cb2abd2b636aaede1dd7d9dd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27918e8b9cda5b4bf914f6f4415c9aeef13ed08a8e5ba36dd035201ac42eb2e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bce9aadaf4fb1a8c026dfb5cf6d7d8e84ae1d9629ee90425f290412a9d75f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c8c0956391f9f6d3a415eace1b97422e82274f33428b68cc10266462e14324`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b591cfe0114ad331400c37dcb50bbd4382bc7fb6d726b178bff037f72be940b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32d378d3e8e807d1e4aac3f7c9bef4f01228b7405de947939c792138ee56aa9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c90747a4aa973569c1ab891c13867fb95d1d5cd89a6860acf583c5b924c675c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e30227fa546bde621fe9849788a3ec2c0ca9f3647af5798db48b067f03f29e58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1468ce0fac3ca8fe453125c2ae3c3c694ed8e0d8c3dd4e73bb2b902862b8b1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be0678532438d980175d1c7bb60065849897cc6a3ba58a93e116f98d8667532e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0f2e069dc1dc980d65e359dbe6fad90dee65beec26cae8b4fd3f3f5b50e24b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b08caadd4517ff12c206b339434984a490d95c583c926694de3431a4651e45af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cccf45e89499aceaf18484c1434acc0a6aca64b6d24b4a30be9c31ecd8368f43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `305151e0e73c53f01a612fbd3c93d50955bf540da722e5a4d76516f4eea8574f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb0b6d7db51b6ecce0b213122fb886a2ea42cd0c07638511e7bf6ab8c27bb951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62e6131e89dfc3f8dd9ea057d0e516dd4dac391858a1814eb2d7d9aed5612900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84f9ffc4284ae3a09e7180ac356d54b4f8e068d927c4f038b985934bfc57d2c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c041a7c28fc84cac227336db219fffcd489ce42fe5f077b1537bbb11ab56bfa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19fbe969b541c7fc369bc525e6ee6c284d184475a48dacbf69e94e1038381234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e249a543ca66ae53f9bfe3455d02e3b287e9e5c80313253ecdb551e2aa650f46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e11668a23bc4422175e2621d3cae74e30df8c89b0af90a622123c77d7aff6591`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `972028985b623b88ef469acccddf1d0d7aee19955cbcc046e0228cdaace7f1c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9801280e4fa23b598718f7f25563c2af1cd25257bf94d33a0639680ce69b4d85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3132fb34a45ad20ca7d235a69633f3fd2c48585ff4d95002e96750258719c64a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d014227c9d0ad9b11452f9beef549f495f97cac9f20d083b23d988709290d47d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49e925921cbe8f83fa9912e486ecc8e7182931aac3124aba63921423163b20eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bfc84a492d40fb8a263a7dcedacf35885a96b21db480b38367bacaa42b07b75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7003f29185900cdca79a55958773e657dbe5b38edabdd7ddea98950e44787eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce5a9960d0d3d679201553547d67bc2de721fd2fa1548c5ec6d6d53f8e75336b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `292221f3731fc1b9657a8e8d5c6902eded5a2f060eb3f3a5de171833e3a47d57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c2ee8b75ec8a5afd3a75d5102fa2d06dea3d7b2756ea51695d7000dad419879`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0828e42448323ee0a1954a3cec92871d45922bcf0ae0b100f05022f93214a56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec5691d7b6e19014cea704ad6ecb5ab218f79cf689699bd016327029bb58599f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06d9855b15f181478caa31a67120bf9657f865060d78b03a8ecdbf26896939ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88451b23a45d1902ddc3e5a71143ea806982aadb27019fecbb8656bbcb0193fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27c93a2b8f7f847f04a95bcc563a96f36b79189674c7c7857f41dc01173211a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c09a99cf406799594340efdd31b62e94c34391fedf8372d78d48d11d85543e8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b9529ac51b0865c7c9c790a6a1553a6f73a1550f1d703d2dd223a1f868e69f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649b738eec9f3c8283bb2cbf54a8a59c0f054d89bad4e6092a0d24a668aff3b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b129281ecc78c0d9542ce83da219c035b9249a51f7bd9fd059a9cd6875d49b3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `985272eb2d049f20c9233cb83c66ede9a54d57e2182e12632d513728bed9c2c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c68b72f62a14e8a36419cc512ff6ed4f6452e133d6edf3a118728bb4a1f28fe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0149836e3011e7b3393e1f02cdba9ea883a0468c604e83eeca08205dc52b0dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f8f04d2959bdb8bc4e124753509abbb3369941d7bd5db2d929253a6bd251123`.

The private Go helper matches raw literal bytes and UTF-8 runes for question marks and ranges. It still validates the remaining pattern after a mismatch or input exhaustion. The Lean parse-then-match construction preserves that priority and returns the exact suffix on success. In the Windows model, question mark rejects the native backslash separator and can consume a forward slash. Non-Windows escapes preserve the next raw byte.

The pinned darwin/arm64 same-package comparison passed 524 boundaries and 60,000 samples from seeds 17, 2718 and 65537. The independent control passed 21 native fixtures and 42 platform model observations. It distinguishes malformed ranges after a mismatch, the exact ErrBadPattern identity, malformed input matching RuneError inside a class, and distinct malformed bytes in literal comparisons. Returning immediately after mismatch failed four fixtures. Treating forward slash as a Windows question-mark separator failed one. Comparing malformed literal bytes by their decoded rune failed one. Native Windows execution remains unverified.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/path/filepath/match-chunk/review
```

[Model](../../../../lean/GoLean/Path/Filepath/MatchChunk.lean) · [Comparison](../../../../difftest/path/filepath/match-chunk/check.go) · [Independent control](../../../../difftest/path/filepath/match-chunk/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
