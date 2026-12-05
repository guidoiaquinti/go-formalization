# Independent review of `go/constant.vtoc`

**Verdict: FAITHFUL**

Reviewed author commit `342afee` against Go 1.27.0 `src/go/constant/value.go:273–283`. Preserves the exact real value interface, including nil and typed nil. Native also checks the imaginary component is the compact int64Val zero.

Pinned Go and Lean matched 140 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal cases matched both. The control detected losing the real interface in 3 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/numeric-conversions/review` after building `godiff-go-constant-numeric-conversions`.

Lean represents exact values, float precision and opaque identity. Native checks actual fresh allocation, rounding mode, zero sign and interface identity. Integer-to-rational conversion uses a nonnil initialized source.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericConversions.lean) · [Comparison](../../../../difftest/go/constant/numeric-conversions/check.go)

Evidence SHA-256: `90ce3f75bb12751080dab0d4e5e77aa99611b03cfce39530fd99450737a24768`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `ff53663a892ef302281a450f9eff82c44d102f0472b9f2e3d34362cdd8ee1f70`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `01bba120828e764d41cc35538927ea73a1dd0a5ca9ab77639478c9634b1de5af`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `04e14ed7f7c5b0b92a25bb28bab819c074a4abf9a93cdf71987e0802d1cf635b`.

The constructor retains the supplied Value as the real component and uses a concrete int64 zero as the imaginary component. The model distinguishes nil and typed nil along with ordinary references.

The current replay passed 140 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Replacing the real component with nil failed three controls.

Previous fingerprint `4351ffcf9d7b2bd912507d356ea749081ba8fe8a142688538955d0bcfa70c969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0d80bde7610f69549f6e655094eb13cda27faae4f128d8fa87cf52fa7640b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `059bf859385d758027a7ab708d13c4215b663a7a6d6c4d9757dea12c04c9abd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5f3abe66bcc6abcb1369a96114158376802fb8f731dcc689d99ce112dfe9a70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1295ffbcba263689ca470d387b6c77b725b596275edfb3e4f9d47ad792f02805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `754aaf726e8c9db96dcc83b875834720105cd16107d27f90bd57e126667c49a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e1900176bb82cde466f07612f6b8a866e10455005ce220222170a58e48fcc2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baa1a55bf5a77c81acb103a99b14f9f59ce2e7d020d6e69dba44e8588d56f2f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e893c49a0741661b025d022831bd266d545ae5ef797060e5b5bebefa572aea6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb605aa950588eda6c659bebeddd8a51fe9fb24b6bbb4219656afb441ed91478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af3ecc0cc98f4b9753503ce0c2be4905c820f0da208ae623c5f9539968287fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0113b0a328375b6a3d6453d8e45916be3ec45e47ec6bf7acf0969f9bd76ff5df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b73e42c69ac2457c11f6efc5f8da0587c375ea84ee7b8310e219105d578656b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c616e4f8c7d9a64db0ea09a1c80c36f6e47d5a2c2d0edc41c60347e4444e2dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cbe20c9ae50bfd721a4e7b7bd45f21204a30720a4617e12d4598c4cdfa33ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44f580c6feb09bc9b7275064bbcc67f4e5f8028fa31ea9d0dd6f4a6c39949b3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb1576e8bc8c8ed5ddb1a5f04cfc396b011316addc966def602bc224f044f8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ffb3246a3b94a10ef91832e35b78c9c90451d9e47e3be4daca3943a46e834dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1579c5de5c58d84385e681f4c5f1555f84f9e9b2da5a4c0a11a214a7ef0705c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `484d77f3babcf586c1c64bd55cf6d5ab31947e12246611f1c93d0ab098d158e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ab2daaca53cb0632e8dd9498a6cdc5936c25c750d2c52d78fdf043ae1f7f9a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dae3655a5b2ef499bc462fb18ef1e82a4a9d82db9f5ff49d517d6f0d6d63428c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f299a7c95fa0b882bb5a14546a65f04dfef2f9c39775f69bbd5975ff42497a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b4b08b8b0046e879b0740193741c4ddd0616e61289788c13ca2e59a0c0b7cc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cf26c448f2a484cbc8cf615ee18add85f2f81cf18edbcaaecce8c6e9245dfeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de0ee6edc148e4861c1302e86e0e7ad2344ee6bde403a45a23351c38474b1b5e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
