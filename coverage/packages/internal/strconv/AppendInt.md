# Independent review of `internal/strconv.AppendInt`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Strconv/IntegerFormat.lean) · [Comparison](../../../../difftest/strconv/integer-format/check.go)

Evidence SHA-256: `e3b6b0d7ee1ebbc617ccf1782727b8534546857230935025f45fae9819b9574c`

Independent revalidation checked the general internal theorem against the pinned source. All 64,382 direct native observations and the registered reviewer control passed on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.

## Independent review, 2026-11-28

An invalid radix on a negative input leaves a sign in the original backing when it fits. The control rejects validating first and coalescing both appends when the sign fits but the digits do not. The differential compared 4,382 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or forwarding relation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `baef4895f5a0b8e0fb5de0ec4add8f83ef7621bfababcef88821b41547184cf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43f2dfe56d19dca17117f09e22de13353d40901e3519a44a1b2c0f0cc8291b8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6e1d64fd3ca25f31f611eb5e81dc1b15e1457650b89170334aef0471125458d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b624e53e4e1545a4ca2734f690656fbb2abe5df59a96520f3bab958178fc2256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd4c4b0ae35e6cf18dffe25373993908a6b141493dd2d33aeadef5d6806e9e06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b5c873ac9029e47f036553db90dc98764ed1eb82dc3fed86b4e2d6cf07997de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04668af460e6fb181c9816b5a65b591f9f7a24106b0918558a901ba5b2e1a4ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43d8e742185846b99b9148d2debf26a3ac7a92bac0e62562c47738c51ae1a740`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e175ea1e22e5cb036b94daf9186457ee3bac03b62ed2a5580ccd30a2241b651b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c371144b3bf2f7e87eaf21264f8bd73ccd233ca10c1489b281a4a0b0233fe10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `127f76a1ac64cecc6a9cbb437e0452d056f872115a6a2068350666cf1f5a97ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65b93983a7397d8075149eff5d68bd2a2d7f1f6338855d44e386c1747b0b95b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9d969e30e4afe75df96e8cc29cddea58658f8ea833dc844fa21bcd2dd40473f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `177ff0ddfd7511ba339a51d2502c4688641e35e8a8ba3c0c30164bddb5162e6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f26ae24a92f48528d142a6f61298d5fa08bafd54b5902bb46eb94b0212bff8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a02e510b6c8cfcefcf48b02776cd7981bff1379129c07ac63bb97ec934dd812d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac9c36e002a84e05bdc4c82132a08ada858932e0933b94a88f2407935225d4b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906774e01335aa1ef92baa83fc1c209e1f8fbf59fc1cee29dc78bdf3ead3426b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8ac0462545138b53b777c61e1be8ababcf40615b99c7057aa681e3adb32d74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ea7e7d2cbf83d571ba95548f98363f1dbe0d26fb6e88f00226e8ae6a324f890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4742aac668163121d305cf1b04ac1b5f8e3c824b4d4e8fd5bd45bbed67e0f7c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6960c13c40b6f9aa8f48c7f589571bf44eb8c5c4a65e0715a63d5066b695c1e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b33d18192e764813f2ea9c30564c2a11d1c552a21c7dff611d8bc5853d5043aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd4da1f9163992ce68c005e18e1f91cd39b21d4f1f89055af6c53196d83521f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `074153d142242b2f444e717692705f2fb0ac97eaaa031aacd87b1495fc4ee755`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dd34a0b822b6c3bacd05f8c5c20a6c64f1998df82de4542fc7ee6930418cd00`.

I reviewed evidence commit `148f1ba` against Go 1.27.0 `src/internal/strconv/itoa.go`. The negative sign is appended before radix validation and before the digit append. A destination with one spare byte makes the sign observable through the old backing both when invalid radix panics and when the digits force growth.

Pinned native Go, Lean and the independent radix and buffer oracles agreed on 4,382 fixed rows and 20,000 rows per seed for 17, 2718 and 65537 on darwin/arm64. I replayed `go run ./difftest/strconv/integer-format` and five independent rows with `go run ./difftest/strconv/integer-format/review`. The group rejects twelve deliberately wrong observations across the two packages. Scope covers ordinary slice geometry and observable backing writes. Allocator-selected growth capacity and native 32-bit replay are outside this review. [Independent control](../../../../difftest/strconv/integer-format/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
