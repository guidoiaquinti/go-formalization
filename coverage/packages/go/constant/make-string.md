# Independent review of `go/constant.MakeString`

**Verdict: FAITHFUL**

Reviewed author commit `cf7c39d` against Go 1.27.0 `src/go/constant/value.go`. Reuses the empty singleton and otherwise returns a new leaf holding the exact input bytes.

Pinned Go and Lean matched 500 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures agreed in both implementations. The control found 2 disagreement(s) when allocating without the empty singleton. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/string-values/review` after building `godiff-go-constant-string-values`.

The scope covers sequential acyclic trees and shared subtrees, with representable byte counts. Native snapshots check immutable descendants and exact root rewrites. The model abstracts synchronization and takes the formatted argument as an input for wrong-kind errors.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/StringValues.lean) · [Comparison](../../../../difftest/go/constant/string-values/check.go)

Evidence SHA-256: `22fe314c147941a6038138e706894cb9b4f5fa9c515db075a5e4a8b1c05622c7`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `1f45e01c76ae5e80e940e1ac339142139f19be892ab5130c366e58da6f30cfec`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `e89430e051a466301d6bd6013df77e6d4766942772f495daa978b7c4d9833918`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `fb14588180b8bd6042db6c125de8f4098a1b824569aa795ed986f990f9b447f1`.

The Go constructor selects the empty singleton only for length zero. The model records the same selection and the exact leaf bytes. The overlay observes the singleton identity and raw contents.

The current replay passed 500 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. Allocating a fresh empty leaf changed two controls.

Previous fingerprint `5f9f30354d255a835c68005c58e08ac8a83230d8b832412994f66116f1711468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68cab8f32c820eb71ce1feb23d6ff477b5d3b139f80b35b202950fb6240db97c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5086dabf08b82034a1f4f2f37aec80ce85e4badd08245d218635ed0be4298612`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e459ff79f643fa4a9c9794522d84f4854666519dac9871707aef6cf15d7dc9bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47b4acc3e43681c8d4f51c5d30c9d2aabef4598e2bd1efb90e4c390238afd8da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f930fc936ba2fc06a9f314d066251fb6e901419233d17d8a610699a9c67223d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1df0c9a847577fd2bd4d6938fb2dfe2c6b7cd02b7de24de2eb62c637125552d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c610df286b0885f236c17928af4fc03d675025658a764078177bc935c3e94f8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e55a2199c95fad3dca2f2cf2f7dff9cd7bf506ad30f42f06056fbefa1b1cd20f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81fc624cd2e5612b659d4def170487de9d947561ff96ef9f4d1116c5ce84f040`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1638a6f7a639955eaf983d8503ba0c26ecdaf6342e3f4467d27a83f1b6b3f6b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `748f8e209517896f1664264eced9ea2c940d299d1cac391600d6c5978d8d45a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80286d2af4722cf5f9aef5e3ae225d5bd909f3b6bad1ca8f83f3369f863f7926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f60d9f390634a3a4c1de2faaac375ba0c8b60bc1d9522085cdd9628ca9622785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0b246155fa5d5bd73ebe2b8c7e3365955d64703d2297da666fc8de0eedd7e70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `852396e0953af5e042de6bbd685babed4692161c27eaa519f184f28ada1cea1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f636a50091dea769bdafbfec4db170feb94d5480b28d9f15a9050dfa5394cec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4303e5605262c2bb7312e357923e769122e39390b384f316d90613489193e635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `056418f709df7b3e8b2864fc2056e35456e15fdd64511fa42019729fabf7e00c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baa5aa3c8623f4ff8ffdec54b3e6dacfa581d2e834d9179c54ab212eb50cdebc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa72e8446eb715dae0b318c464ac13491f16a3bd0e52c735bba42d1462f06719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `817dd4a5e9a5830558805d3c02b32fac7c36117e709b06bfc97b81a20bbd0ef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d25b96544854edc6c2cb5c8cc9ef11df6401ec578c66fd123db568bc1782e1e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acfa64e6cbb5d4350f42fc45951cdbe0ce76f6a5de14bd4ea4dc06b63d6cfa57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aef7609278fb1c3cf78ccdad80fda0d5b6c4458f70f62d1b97002145821991d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd0c509553f466e634d5705ca2fe913a3b9352e890fa8bd84f5ed71bce0f96f8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
