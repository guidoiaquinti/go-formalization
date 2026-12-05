# Independent review of `time.skip`

**Verdict: FAITHFUL**

The source consumes literal bytes and collapses ASCII space runs only. It reports the current suffix after any prior matched prefix and preserves native errBad identity. Controls distinguish tab from space, differing run lengths, and empty input with a space-only pattern.

The author scope covers raw byte strings and native signed calendar-name values. Lookup table sizes zero through three are tested. Bounds panic and failure identity are observed where applicable. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 65,536 ordered byte pairs, 1,287 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal controls passed. Longest-prefix selection, folding non-ASCII bytes and treating tabs as spaces each disagree with a corresponding control.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/format-text/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FormatText.lean) · [Comparison](../../../difftest/time/format-text/check.go)

Evidence SHA-256: `0b8e81b879a5aee53d2bbbdde974450cd8f7b472cc7b0dacd7b2846193c5ab0e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c14b28341b27acdeb32af0cab9b8b1e2fe50da7ded75390b7432a1e6adfbcb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c8ddd44f812e7aa01662649f892ef3153b883a581fbed311ee06f0e673ae1fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea0fc944a5691192278c8c791b8a6099952b86678edbcfbdccd885bab46bbed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d33723c91d1aa9feceaa7db3ed4eaf17ab0aae131338991602087a946b9aae7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9e265e84943099f4663a6a6fc2ec756894c1a2003b46185615e874d9390ade6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f87c0bcbf7bcc4ff15461cfa6ed156c66342d0c3632494ff64e374ce6a767606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeb1789ed367fff850e51080341c79dc1316c187399fef789ead0cb25e669e91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af44aef2f6034423e7e22b98460817cab60a977994b69a191aed4c7e93f2dbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0ed2c8f1d73d94ae36dc3f8726f0e864997e8319487cf8bef3b86c40d0176ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e416d477a60dd95f6fdb472841730b074cb978c1dea9a16e50016366d87346e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc12aaf96bbc19f813d8b2ba5f0033e6a661c6a31ae9f12bce8085ee341d84cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4bb1b94d526b677271cac37bba23c7bb30ee5c74ab2ada503d17b391909dc1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8c1f53110b890e835b46479650a3286112f1d85f7eb9e18e5303457d320515f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daf729d51f33e99e90b8c7b95e85477c7bd86784143dcd95f0c7ddbc2627799c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35717a4a51477f291f80e06aeadd39d2f6f9174251815cdf064c54c93b964338`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b4fd622b0325d7c34f7de86ce6588073f4841193363c345750f9bf01c01f689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48407fd1d01c69ea4b66f467c815beffd5209532deb93beb3ab09a7bdad6f95e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47a541a25e2e68d14b4900c70c57678e350ab0d0f209d3da74ac818e4e9f4672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3250dcb7ee9bfb6606937f5ade0c5f889af5052a93e2f51bf130109260e541da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aecd48e0f7a235252616bab7a4caa4d6647f6c236413f1979ecf26825e19b117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7627d7eec7eb5c82b916933862e1fa7f5ddc726d3ee7ba29a664b1bfcb445bd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58f8487daed6f4e7aeb8694b1114273c9414d67ffec95368650a4dc6761dc3c9`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper consumes runs of ASCII spaces and reports the then-current suffix on mismatch. A wrapper treating tabs as layout spaces failed the literal tab witness. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 66,823 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `02ce89d753e0ec9f6c4ee88557a02cec8a9e21e99298bea01710c38b71d8b3f1`.
