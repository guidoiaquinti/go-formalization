# Independent review of `cmd/compile/internal/syntax.Pos.RelFilename`

**Verdict: FAITHFUL**

Nested and detached directives return their selected filenames. Returning the file-base filename instead changes three observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `e78558093cbc4bc5e6d1f0a73884aa768d8de3639725f97e9e6da6f91636a021`

## Independent review, 2026-11-28

The method uses the immediate base filename, including a line directive or the empty nil value. Substituting the file root name failed three controls. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `e1bed93c86fb952414036f738aac2749438845fbce5dbac8901ba789f53bcceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62d465121414f7b486ee11dc7dbce08067376c7037cdd30b55b8d28ed9fd01d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f039a0f0a67feb764bccba699019be4997e09c4c2e875a16d6aa5af4592e6ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9062ac9a879018d60a084e6618c044c01033b4110ac7ad26b0718e5bf10a6f0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc67a2edc284968347bd62ca94ace8360942bc56ad2ddb41eb4b0285c589d9c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19c27bbae2f16ffcf453c279ff254a6b5a51cb4d6422f25df763b7c9f0ccfa74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d572fb938c45f12eb37f457e59f3a486b5902f8a2869bf50781d6700ad1fb84a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd7b82cf378387578a58ca564ee9ba40cb31227f1067139e14ba73537e138abd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c15aecfb0a5e5305ecbc08e97a1f2fb6a0d2834eeb2738ca47aec00df7973462`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2c22c7c8ec53e3b697c83ec0070571f135674f0d09679529dc21214a87b8c2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da49636be2ee7d44de8f2ad8e489759fe36b701a451351c396a43083399e6d8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05e9f72bd4ac0f1827b4d7a1baf88161d4073fcd3f0823772ca43c19c324f811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d6d9bac90ad6460ad5533f04250a698c184334d47c1ecf93bc036cd067b0dfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40050f1d311b44691cbf967151b9c9b4c7ec431dce2be9ee084d5edd6e517dd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b28541639e702f8851e6e33e3f551a138fb8d112314a85bb007f912e5a65bcba`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
