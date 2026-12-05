# Independent review of `go/constant.intVal.Kind`

**Verdict: FAITHFUL**

The method returns Int independent of the magnitude. Native controls construct the internal representation directly, including a shifted negative minimum and zero.

The scope covers initialized numeric values and finite acyclic complex structures. Big-number magnitude and numeric construction details are abstracted. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 147 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native signed-zero and panic-order fixture passed. Replacing signed OR with a maximum gives +1 for a negative and a positive component and fails the mixed-sign controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/numeric-sign/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericSign.lean) · [Comparison](../../../../difftest/go/constant/numeric-sign/check.go)

Evidence SHA-256: `0f3972256a776ba75558b27d14806d0d579bea1731aa1f277212368c38c0b650`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `d6bd4b2b7dfe7ed5e8828e748ea3cc5ebc5b450dc9b1b501ced58656ad9d7e05`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `f352165cefe6220d363a930060d863725470d5bb7757cdc80341c91a1890b224`.

The arbitrary-precision integer carrier returns the Int kind without reading the backing integer. The overlay calls the concrete method on initialized arbitrarily wide payloads.

The current replay passed 147 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 6 fixed reviewer fixtures passed against Go and Lean. Returning Float failed the zero fixture.

Previous fingerprint `1e143039e71724da329f3b251ccc8d1b76f278f79f7d589bc3d074f33da1d7d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d00d1b19b4c387b3be2332631dfb73bd543d33645b695cf9669eb0a2da96bff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43aed2bf9bf42c3cd05ede713285c1400b7d9b8c5c1c227e1b8ac354b2063ae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1071d1436231521fa862f518bd696d2dfa31b44d6896fd2ff0e877af3bf48d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaedee53c4c02bd778692508e3ffb1bb86902413d8ea2ed9b67ab7390f2ac3af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a349635598b23692f7f81ebe7587ee7b6473f8700faf89b6b21e2d471a0447b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab60baec304c47de4aa321b12881eca940ad992c5b330931681d99d862aed38c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c663ea91537dadf4df3aab666be358f2d2aed2879f7c4e9668e4991efca60854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1fe3aff8087ad7a541ad23b731d7fbd643ea91c3f07fa7a81dbb19046040d8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a25d1b8eb21b5f42c12b458b2db09f9393c2f879c5d884fd26044c9d931a900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ce139d10c9d70df16d3640e56d8507f1e399b7334e99b46b2f4e6d04426523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12f8504b2c49f08a02dc37721692fb01e5a56d786ed635f49299c85ebeff1070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a309e62b6ccb87d5b5568796ea59ebdbf244bab97e00268bcd027dc16e82a6f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c300c6a0d8d5f2ae3809467ab6e68a5009b03a504e72e8a11b7fde7137b02e71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `331824bf6fedf27df56fc462cb40aee4e06b82fd95ca1f21a01a134c4c025670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `075ba4d3486589ad89e12aff885f14b8bd9b317bda4fae2ab90c89d410b8ced6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00c45ecf051e4e368c70ddce5e98691859e7bd04b19668f3d535725628dcb072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c93db9ea420cae6af7eabb9fc4126746259478ba3943a14b1c5fa522dd3023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e198d5b3c970973b7f7b069a8eb3b62f5a0317d75f0bc9195ee30ef03656f94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ba7aa25871407909c405770d384d47169cfd12f9856bba0bf8171e38ea68269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fc9a36fa05435561923fe627da431ce770a15bd2279ae49eb95aebdb0950fac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6592b64595abf79d93eb4a07a4bf4f7ea72d90b597eb031060ac04b0855d4dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0592c49b85126d259ee83726f66f6bfa6fe91511a6df60a7ff0eebd0202bedef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9463979c6aa5bf74b9a750abc7cc580e0fbd54f04dba92b196d973cdcc9e1835`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a0116d88adb51ec023807169cfe1467a263ceb0fe790e036100a41e70a0163a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b598334ed9ff3750f62161e7b59f668c89b6ec6e4f4575a811961f92f64b7a00`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
