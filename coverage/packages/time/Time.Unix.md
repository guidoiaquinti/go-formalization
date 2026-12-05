# Independent review of `time.Time.Unix`

**Verdict: FAITHFUL**

This method delegates to unixSec and never reads the location. The delegation theorem and fixed controls cover the Unix epoch and int64 wraparound in the pinned implementation for synthetic raw words.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `ee19a3a6b6bccbac5ea2ca627ef47f20a8eae01f087dadda741791d5bcf3ff03`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8c4515e29c53358f8bafd033bc360a0bfcf9992ba7a71344ee4ef525d29444a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5c4cc7ae6cf82420292909b4d8b6564e2c8c965cf9e5f93abffd3e68dfefe3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0fb8af4d217f5c496a6873c4ddf14d1ac9a4010abd5935004dfa9977cc0ef42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aff15d4e90467aa829dabd937453e31cd78240a6fd0a1831a2532880b065dec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da394feb4555c8824b0a5fe602fa329c11d9d7c8a25357adb6eb400a8e35038c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3739900070a28096205719d1113904963c5ee993b00179403be398038c4bc2d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6818716ab0ec3a301936ab525b14c32444e2291b7d8e032a38358dd899cbc85e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47bf3dd64a9aa82619e327a28e6b9c9419443975c7eae87218bed1b79f46c273`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a99d4676e577f5ff0514c5d7df23b0d32ad9842e35186beb40188c5f9a0c1468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbfd605407a1ae8b5398736ffd6bf7d39176c75672b6891b39a3014787b2f65c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92b47ea4532924fe9ea4ac33e73a1cb5e378d3ed34a7141cbe157bf1e148953e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f6cd0d766c4e2a341c125c7e1fcd5f33ac271662a40be10b40927208ae1dd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a728c0323154cfbc56b6bb4b49a9c5d1a063c8b1781ec0a0bbb613638f0083e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deba98b145bc3250e283d93c3b68cb4606ab468b245880f0493026fca768f9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cd114be1bf572de2837ead59efa97849a7d2c25c5729e78e44d220daee7e297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd071844e04ee9eaff86010715a952e517dc56eafcb591c50b622217a01c012`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e341ee0f976d2d2ff83f54a7be807b72a3adaebd3483c5a63f5e5e0274296f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a70ad1f54960de7813b24155ba32cf90702b55fcfb879629592d7eab38776c81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aedc3cf05eb94581eb68b297d9506a6af6802c285a736f537f959a4e8c56d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80f31b47080a15438d1b50c67d9f5c5380a22c6ebe16b2c22aa3437d73ed94de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc0d0ac7d2c89a5233fd29cde013ab60ee9cc3cd124478b03541a8045b793b84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60e59c53dab9a74ca0c69329994168d08bf3a00dcc41c3543abd343fb97e1ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ae42241ce9e96a1187c60669f2802f450f8e59419974af9e91fc310e3f000ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbc17be25640932681904d8b3d4cf915853d7a6d0fd4b612c4c294b6ef4b8d7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5101c6b6db6c75f84ca4f62bf88d9d8d17ff6dc8aaf03c2d84b76c2e0d768e10`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method forwards the wrapped decoded Unix seconds. The pinned field fixture observes the result across different location identities. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8fe4d90618147bb4d5555a3bc8077c24c6941b931984b40b55d72bec3dc0b94d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
