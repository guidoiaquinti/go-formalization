# Independent review of `time.Time.appendFormat`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LayoutRender.lean) · [Comparison](../../../difftest/time/layout-render/check.go)

Evidence SHA-256: `292e50925539e86e1c3b299137dd5cf4b2dddc273cfd04c70eededcb4fb321d6`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec1f4d43ebc77efe4cc8ee35ced0dba5d619e86fa445d50a44784e907aeac422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `872422e09d3b68d2f35493ca26684fa7ceb1ef2dd33e4afc5f182bb0299c2f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3fcc36b501a4049d6c7416f2f3fdd093f734e3678c5a91f51da7c60987fd550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9db10c4b163322711463b7add3e41e27b6bb483716b78c1d3a99a70f98e53dce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9eb67adc822763fe2b3fd05fea8941378eda4372aa57dc986ad8072763f8950`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `929587244671b7e5efa80f4c8c7ef63ff75ce6d1786b540e8351863cba030f93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b0b127a533ae38f45c02e1369174bd5546653abdeffea7d8ad4a67a85da2564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20477fc3154504f150708901da5724d98938811ae4ea85653bc33c595139a6eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d042fc899bc187dc0279cdf0c4ef47cab1f552ed2fd9e839c4c1a127f01b444b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfa367157c6e4caaf91fc61d704a434e5840bf60f1da149deaa2ba5004b78afd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6004bd19616a7ed41358df7d11e927521f31e05af396c78bf3ff389fadf6d7a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b491fd5f826af38a5f518b59a3ea3a1005024ca24d568ff1861ed8458cac6bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af722d1b5d40df4f29f7bbeaf550fcc0d229d60de3603f137f0ea167225060b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7501a6d6e48eae2e7b7bb9233c8265ed0b739d432ec3f6f8867278420cb433f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cffd312ca3d7a04ba24c84d63dfd3cd453b80d5fe25a4322c0a8ec24fac956c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82990bddce04f89730cb0fd0a6c8053e0277066acfb26ef26002c4b5c206ca55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d232d3f4cc0dba7a5dc29630dc5cc878785ecfac0b2c94e4583c9386dff96cf2`.

The modeled scanner preserves raw literal bytes and uses the pinned token field choices. The fixture distinguishes the underscore retained before a negative year, day and year-day padding, and the signed sub-minute zone-seconds path.

I inspected Go 1.27.0's pinned `src/time/format.go` and replayed `go run ./difftest/time/layout-render` on darwin/arm64. Pinned Go and Lean agreed on 5,160 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/layout-render/review` checks ten independently specified observations and rejects six mutants across the batch. The sampled layouts use individual token templates and concatenations of at most seven templates, with independent controls for a long digit run, raw literals, and exact RFC layouts. The control checks native fixed offsets at both endpoints -86401 and 86401 and a negative sub-minute offset. Allocation and arbitrary zone lookup are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The renderer repeatedly scans layout chunks, copies literal bytes and formats the selected fields from local clock data. The control distinguishes literal preservation, fraction trimming and zone spellings. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,160 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `7613440c9b03bdd346c6c0607c72934e4bc7da2544b132ef292eaec6edf6746e`.
