# Independent review of `cmd/compile/internal/syntax.PosBase.Line`

**Verdict: FAITHFUL**

Evidence SHA-256: `c26612f714bf8853f599a7b94a004c81cbc066e8f5ed88eff2f31fb921ced998`

## Independent review, 2026-11-28

The getter widens the stored uint32 line or produces zero for nil. Returning zero unconditionally fails three literal cases.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `21e5f5a7f9d7d59f4e3d4dabc5b0c040350fad06395e24a2407e6c0043a70978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02953a54dfeb707acd120db0310fafaf9573c2f3c587f8d130b48feb66b9bbd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `148a8e2cf4d376abdc4dbede7997dd02f8f426c67b6764c70c16a70d95e4410f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf56e8b3528e01c0948a5f5b743538753b991ff720b07133fd2d3c84ee1d33b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc69db952c4ce32b25e6bc326b858319e57bcdb35bfc18804b3de48425d5844e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ef61e057791358ce22326005070f85960a8404a96df70073b23d5a5ef97883c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d93ac79ae77ef1cafa5c256370bb28181a2d792efbd691896fc1c32ff4a76e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20fbec99e1e08a03aa2d9b966628fea95cf307b5ae60cd496119748cb8e9fa82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `868315254173b9b60481e7255eb75a2d525f8861c19b9fba56df865913e91fdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a09fd1ac35fcaff434b0a298d03f978d794135dd4c1cbd2970eb8215c2f7044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d40d6e70863726ea0c6e8cc98d0f5290cdcb1fac1f086d634e44f13afd61b759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb140c63e4f81d8e631d2780993855b376437bed61626928498e4462bf178277`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e506aed2abd51d2ba6e69530bfa604792ce336e767c4d30f1bed30e87509ac`.

Returns the stored line or zero for nil. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `01d9af22002d7e924a065419e29a63b49c44f836d90a926ec7b369f5973d9591``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
