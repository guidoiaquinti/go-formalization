# Independent review of `cmd/compile/internal/types.Type.Elem`

**Verdict: FAITHFUL**

The accessor returns the exact stored pointer for a pointer, array, channel, map or slice. The fixture compares two distinct int type pointers and rejects returning the map key.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `2a42e7ba722d7d55823a29cd73f7856ca85ebf757a7676ffa1d1167dc0b5f347`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `9713423f019b80ec097737754a38a1e1df3f5d7993450a78e8636f2cc6d7c504`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7cec3025fc4913f26794b9c6f6a37521388ef87d952a79cae861e2417fd664e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c8d02d5fb4294c12c0160c8ea02049d2ee6ee6f5130301e8eb4a1ad62af135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3bdd75c2f696fc8401b7b804149a4b7819b360288bccb25946500f0f5717948`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc788e59aeea000fe3ff9dd05860d0fec133867cbd2819e12cbc290d377f43eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3cc77d3926672cf9643ca5d21bcc12d89f80ff1ece721e9d17ad3c1b07fef6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f36bff58ffcc52c8f474ddee178533b880f6239b6425c6217254ff1cb52dbd8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24a672eb6ac9eac8dcab542d1a92214930eca26f42b32100e2b4eaef3b7d7dd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `785946ed3b6b3c91286ee7810e1d5bf3dfe12476009ea2398823e7d771155214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04fc52790fb5e3d7095a8dbf857a5308027556cd86ae84525aa0adbd8c66f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ad4a83e01b53c2ad53c8198bbd9311b1bdda5039211ea3a2ffdda6e93bc3b0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bb869d51ffff345f6457af1379ea867c8a2a4ab77b7aa1b142b874506dd8bee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ef3cf53fe5eb55752cfd40319fa53285ebba2ccabcff26e4c4893e65d14c898`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fea981863557ac0c76519cf0d736ed0402ab45b5e7d03016d0752fae99a47035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4915d671550042d47e6dafccbd94b724310ae988828e57a6cb89eb268238dea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09e81a587df3663567afc81bdcc68ea3d6bae067026bad9fc0079fee9c101d4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `add1974487aa17a379b56a09d24100eee6c6d7425ec331ef626e2a52ef012e30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03cbb975fdab2829b4092d0841402edba5870b407b4ecf58edad2e3b0ca8e3fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `887c472972053ae653f2085a6cedddb0c472f8205432d23f1c7e5ecebe5c6a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8966af1e0c0840261869154063c291a3f013ad28ac8b80ecac70cd4ebef634bf`.
