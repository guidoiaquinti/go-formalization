# Independent review of `time.Time.Round`

**Verdict: FAITHFUL**

The source strips monotonic state and chooses the later boundary on ties. This includes a negative midpoint between a negative instant and the zero instant. The theorem checks stripping at zero duration, and fixed controls distinguish tie-to-even and round-away-from-zero results.

The scope follows the pinned packed clock words and preserves opaque location identity. The private division helper is exercised only for positive durations. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 2,916 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent literal controls passed on both implementations, covering strict-half comparisons, positive and negative ties, parity and remainder, and monotonic stripping.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-round/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockRound.lean) · [Comparison](../../../difftest/time/clock-round/check.go)

Evidence SHA-256: `bc07495ce2205180be335f4c979bd1fe97baa1452eb3413bfe2c452581707246`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a16d5f3abd8dd3000c6ad001a67a341c9a423ce0df1b14244bf066c7b58c57d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dff795a04efa5c8889e64a494842c7ad6f33c804bf9b77322a20c9ea08e3cc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2912f88c4891e8a7ee29443ca0e20b36160c3a14d29d73eff66940664e48de7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd0619faca7502ab561ad9d8b14d51c52bcf27c109854ab9f3a3806c5f1dd41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00df89b949cda5383a64afd7dc21f27e7d6e57c684d13d7f221e41fe29aa5d7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9c4526517056d05faa53f1b57a582d4af4756d862aa9baa942edc49898b10fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb1641c6c7e255db0fbe80fb22600ea1c1a442bd8cc21e6b4de50d58d29f0667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87a698bb2861d668720ef11286dc07ee6932aca59e38080133fff391f3d74898`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `599232b4ea5ba28f0703e6b31aef4e687c39d80a0501c323cdda3592b00c7c6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43b163bb0b96d25c99fc582b04645499b0cc328f27f1ffd3078fe416e9f11572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c99823e5e19faa74bdbb53470b169c45418993ae2b6379cfc31383057243825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa345eaa5735f65a69143a5f53323b2fa62524171e7096688bf45792e7ab887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a616dafc3f8d33cef56e6503a8eb6c5d4c08ecdcdea5ee2ee862ef6f260dce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc54bb7ae2daaa99d69b5f7708ead7ec56da1ae57869e448bf9774da1d761560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7043a6326607862c0191b2c0dbbfea2e542057f939c0e8690e88156ff63245db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92c342299eca0637c4845bb4a668d76e1754ee3a8eb6f434f00921bb393e0c57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9fdf4a4e47510635f49583079ca279606a8f919f6c0734b37c077139e3b1a64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `253da24ede84a22cf719504a0da5711d5a2640211543ad439ec1d0b9163bbc9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b152d210c3df91e04394bf0e2b6157012ba4c0512a27c1b152c3452faea8a749`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ac0abccdde50f7952b679d9b868460987b93238166d8eb5d1cc03015d7f4b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e21c8eddf94da908cf92565ed7f4de81a7b83160292daf87375c9a0fa6ce4f9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eff566496d4e51e5a5eb762d97ec19221d5dba1c2a3bda3f91ae96ea09a6ff8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `094d826820273573f44e365933233f95e8ebc461db71e166538759545cce8fed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3035f3ee601b12246f782fea5e5bc79b2bb71da96342b993fe1f5ceb737413cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65c53c216bd589b9cf37211b2ceb419231b3730bd80c901b8b5b3092542d4443`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model strips monotonic state, rounds upward on exact ties and uses Add for the result. The controls distinguish the earlier and later boundaries for an exact tie and check nonpositive steps. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,916 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `5e4d2a6460f1a31b89c47c9e1ed7c94c6221d30c787d20b7c1aea6b63ad3bdb6`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
