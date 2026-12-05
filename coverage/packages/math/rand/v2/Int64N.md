# Independent review of `math/rand/v2.Int64N`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-bounded/check.go)

Evidence SHA-256: `7377d0c09cf2a09b8fe990b7fece84693806c065221580b74afb8e2996da8e89`

## Independent review, 2026-11-28

The Go package wrapper directly delegates to the int64 receiver method, with the same nonpositive-bound panic. Lean proves delegation and the native overlay runs the actual wrapper with a serial injected source, capturing exact results, panic and draw count. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish taking the first rejected draw, retrying an exact threshold, miscounting a source panic and drawing on a zero bound.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `6e2655f6a790c8efb8ce1d50ef00d7b2abc7f91b94bd2fa57a7157f6620db403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d23a9a9d8f3de80ba6b53f79211fd48fd983f5c9607e35276ab706d24b9cfd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c8c2fb782725fa8ddc4848d2ce79fb5d47b2c34387cbd951e1ab1db8b56916c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d10bfeb7233a2cb5d4500acc4e9bb609c687fe517e5e893603d3dd224c25d06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a14db2755489979304c18599bf12635a2e2b580b861be42ca386daff38f7402b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f35e1b66448bcee1f448a859937a215f4203bdeda78ec9aeaa7a7320b5656910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84d3c2c09821bd54ef1363f99c3d6d9a774a69ada0d7cdbd286696d2da6d8513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5416c062e81ebc77014a4ebec6f089037df78f7bb6f343fe015dfb3a2c3d4d59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42e0c329bb1b156a4cfe8792818ae0d2b49dccc7a614c450f221e119241f71cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c90b9bd4b5da875c3a7e5ef77c6abac7a1cbae8e9c8ac4d3a8b43b3b2b68a07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69839f9ec3edf1615eeac31baa6e2426357d07224a1ad6827b502ecd22a16099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8efbb1b2592ca1f848c29aeea9d6ba578207dd2f33d0302c94576814b1d36191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d511e3760ae41555d06cb2c02d19bcc79d2cfcb2fccbaa081f71fead32beee1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b311267418c0f36ca09c610dbf2028bba6ff99a35499d6a7db371cc397febc4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `245f3619a8feb7387711787e7f031266dedb5c665ea7fe510b23e1cf52d05d79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6d88415164923220c6a7f2e18320692e00f2fdb73dc528e73d35707e0bd2806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c362a3243a0e215e6880afb6c8394be8ed707409e5f4437ca5ae426f9f0c689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d4643c7357a6e7beafa347a3e010bf7fb52e411561264111cfcf13b98af585b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5792cbbeb5e770f8a927778409d4f1a43dafe5b018653b3f73e6c2717a0c5ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63cc007f4636c87b0623986c262beb0ee7cbf6db9250b3d11711b2eb9162a511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf79b268dc78f7d6e26f46698b966b2a290104472257ec7d7a33fe92a86ad487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75ac4117c13a730ad8544e11b7a14a7835ef78e4d08ee3c034758b37109afcca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53cbe2e1aa7dc1a01edaf9aa5539b089acfd9ac9d8b25e8a3cff162bb40bf118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8bd715193d839fb1a644554ee4f7fcd73a58f37c545dd77a51563d5275e6bac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eaab09a7ec20d20b283e2de38ca5400b33738da698114e9161f5e791eb710c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b72a1e0e0c89f160af680bfecc6116e5a515843bb8c2eea42fe81c3c5243279b`.

Rejects signed zero and negative bounds before drawing. The exact package-level Go entry ran against a temporary serial test source. All 61,536 author cases and eight independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../difftest/math/rand/v2/global-bounded/check.go)

The fixed controls reject skipping source rejection, rejecting a word exactly at threshold, failing to count the exhausting draw, and allowing invalid zero to reach the source. The test overlay restores the original source on exit. This review covers the delegated behavior on native 64-bit Go with deterministic callbacks. Runtime generator output is outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
