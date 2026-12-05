# Independent review of `internal/strconv.ParseBool`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/Bool.lean) · [Comparison](../../../../difftest/internal/strconv/bool/check.go)

Evidence SHA-256: `058f7dcef42d52b1767e75fa1b4222af9b2e2ca1f9c85eaf08ba16d78875aa55`

Independent revalidation confirmed the general theorem against the pinned source. All 64,416 profiles and the registered reviewer control passed. Lean rejected a corresponding mutation of each model.

## Independent review, 2026-11-28

The parse control distinguishes admissible spellings from arbitrary mixed case and preserves the original bytes in error outcomes. The known tokens and rejected inputs use the exact public or internal sentinel appropriate to the entry point. The differential compared 4,416 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or the two formatting spellings. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `e0cd1e8409759b4456636f73923282a9931513cf6ba8c1ae97ebb506053f6b19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `040bfe795ae333a796085f81cbd9b4bad781cb1e98911d4032afb60ed3045076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a8cb4e93481e495662df60b28dcf43f720b41d6bd74ce972d0c48487f030923`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3da704de3c8675dbf19033d6463e31088669304ca6cc8c19a9a8d5168b93ebb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bcab803f12f278324e0835c77040672e71616b852d37a08b7a0b34af78ab40f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f7ac8b8b296970a5b929195ccf0348845fd6d040ee71c5433b5864dd63ce389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1b61bf31eaf991beb625a21c6ccd7f916147e73866881f1b15c100e3888cf85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3107762bd26ec1e2da0f78da9ad19f7c57e20014354cc9833330727dd3dacb48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7803b5919e614bd1c27beba5b725259df537ab75210c2bcb66e5be2a3f936a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0b08ff48b2ea526ef8ddb01ee7a1c9a84baf96db4ee0919aca4f07aa10df0c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e783e679d456c4b04ba75ac7603cdabd5b8e0f6e4d11773d7194e1f467e09ee1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85de4353492e758c5a36a99da25dbb8b808dbfd69fa75720558d7de432b8ea2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4978966528df62f74312a531b43f221d1c8b1477791245a30003c8fcda868ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba244e68d9943a818e5d2b74863900a02f355336558190298db5b1760d87d7e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c95e98fa0f172af74b6e845e5af25f0db8252425a9a6de57deb5c0deecabb4c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be1380748d118558377a62fd6c42ca6b9788b52049002b8fc3e4f7288e84423f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d4ebfab1c40bdeb9566f308c38553e9aa8428781e8dc93ebc6581597d57eff2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bfc1cdec5147610c66ba506d22870fe761f518e09444248d0d7a5a4a62d8889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d0f31a0fb24334e1975ef32b6aa80dfd33348468cdb5254ad4da7802a5794f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59f8c38f3d10d2655d8e59b3b7805f651903e7b7e60cd65a6919b1074835fe97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f21a5a3d95a9f6d7bca7fd15b381be781bfc4ec8efb75c34f819fd21846fa89c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38251f052ae2d2aa3a65956bb026c191e63555e5ead5848778f2fdeb545eb972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fffecc07d396ec14884f92b480fb10f533033b6dd04fec8450d66101e4c9fadd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6238f5fd7ba30a5d7a64d35fd4e89e703cfb1b9e336d5ae3f8f90dcc5e7ba368`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `648260fc80f59ee871fa4047f5a8163fed7aa0b6e0dda75784d8d912f8901cc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d74f0c957949054b7b2c8a28dbc162c0e52b704a49127830e4332104daeb76d0`.

I checked evidence commit `cf525f3` against Go 1.27.0 `src/internal/strconv/atob.go` and `src/internal/strconv/atoi.go`. Pinned Go accepts exactly six spellings of true and six of false. The native overlay checks bare ErrSyntax identity for unrecognized bytes. The fixed controls distinguish an accepted False, an unaccepted mixed case, whitespace and malformed UTF-8. Lean carries error presence.

Pinned Go and Lean agreed on 4,416 fixed cases and 20,000 samples per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/internal/strconv/bool`. Five independent literal fixtures passed with `go run ./difftest/internal/strconv/bool/review` and detected ten wrong observations across the group. The scoped kernel audit passed. Scope covers arbitrary raw parse strings, both Boolean values, legal destination geometry and signed native error tags. Allocator-selected capacity after growth is outside scope. [Independent control](../../../../difftest/internal/strconv/bool/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
