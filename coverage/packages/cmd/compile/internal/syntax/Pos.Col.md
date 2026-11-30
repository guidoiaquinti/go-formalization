# Independent review of `cmd/compile/internal/syntax.Pos.Col`

**Verdict: FAITHFUL**

Absolute column is read independently of line and relative mapping; returning line changes six observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `25cd437c50679ef6cfd1117eda39b7ffa11231fc9cb262d358c03538543913b6`

## Independent review, 2026-11-28

The method returns the stored saturated absolute column. Substituting the relative column failed three controls. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `05642cba819a5d9fffec0723e36094d3a59f8be2d1a20d98f95836c3a4e56d57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `306d2210c7d681b215fa5ac74a4acf1b0223bea9c87e1b1683380506df8b1174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d193372c1d9008adff8eddee51307a684d3df229fdd589126c9a8aeaf21e0017`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32a735f0e9514265f9d562acf42a6649fa85c1dbc7412e12a34477d3ec5c789c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d8b904c8d8cced9ee9aa613921e1233972801bc7d055cc08804b68f9e66c742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9321a942dd0c9b3726dc075643315cecfdcc9a046db8421b20c09d3518c6ef75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b743fc54c102714576a1a7ae246a364f467de1539eb0703b3aca51354de50a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72a03e9a2bae3c8239a92c8ff8031a0570121a01d416b438ebf88121a80a39f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7978ec2b44fd5254cd11e0f9c73b4b0b76c820ce6a723e1f3ee5224e502eefd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24079f438b60aa3c4042b0aa5dcc9870577e5ef6b9fbbf8ff8948e6dd2e6e89c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c90116942e80e70158a70e9db9189fec1b3d87e4cee7e7c41a2507a2603bf175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53c20a1c9a2d79ffdf069a876230988827c766484e3c4cd8da131a769cc318b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7329fad3703d76135e376b54e3ee60d264a041faf3af7b980ac92bc32a462a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14f3fe01d9ca7125586831b44b3317f705006af4919a6fb2139fee22ff085930`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37b27bc79773feec36811bd4e16ff1902b07e837ab0754529fc862595038f687`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
