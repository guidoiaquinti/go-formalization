# Independent review of `time.Time.sec`

**Verdict: FAITHFUL**

The monotonic branch strips the flag, extracts the 33-bit seconds field and adds the internal epoch offset for 1885. The other branch returns signed ext, as proved for every unmarked word. Controls include both packed seconds endpoints and the minimum signed ext.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `456dc1bfc5cf123511fe1e4ae4cd3e7555d33ff50a909fc6d6d01ec1c26b93fc`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `931f1d6108c7ba39a3e4121acec451ea513dd91af1c4221e48fef406a1690778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92af3e475115027209859466fc26f337d8c3c6a8bf2ada9759cad4ec02117167`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a88e30f89b4d17ba0157ac9281503baf0c187fb247ef5d469a86b9e0b41fe3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db63f856b5e59f94ef973dc36491cb6cbb9df999dfad2565d8fdef78107a8550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c72f16da4cad74c8cf7cbf12533bb5c41d0e6750a120775dce1aed5a026568`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a9ce77afa471beca540374c6664b84ed11c1f8b18c95cfdcd193b9f87aef0e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94a9798baf83b19f7e068a912e80be3ba74e8b60158d7a8df212dbecb937961c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d600305e7ae8b883c0fd1915f5cb0315b1c0516e2d378410aca9ba0107c1294e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eab9a9fe89e105793deaaea75b3b67d83ac4378b9927598344ea0f1e7c3f4efe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `068213f4e8daf7ea9c9f415c074ac87e5be17949cba342293e6713cf0d5cec05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6edf3c8983799d3f8ea3da71f352dc77d1dc5ec21fcaf5470e83e28802204a3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2714eb7e9354b68cc70b6350c717251370e45bf14c14bb385629d2195cfff1cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30607ad4073c36899d682e7cf0bbb48be202ee9ff53a4b6e2364740a4bb1fa10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc1dd492343f9eeeeab5637bde70a88ce95df81dbf14b687033947c3d4e2417c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e56cb2a2fa8d15450bd44ee310fd1338c16dfeff203eb139f1daffb3da532b37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `126f1d3213ac53d097ea6877dc6d6aca3f0548c21a0b532ca847d902679b5c43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `250e1d3f6cc167f91f04d80322d96aed9e2718414b8cb818b1d1b37a44e77f40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6139442db78f7b7c6f29db5105b07329f6245ef71ffd6b3e5b2816af3728e3bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e0f3018e6e424ca91daf9ad55d5a18154e9db61faa92b26c6a2e9cf2d61794c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `767032a834008cb68917f108d7539af5664d985811fd3698e8dffe05e649b85d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `625a49d116b0bea0ab2ef7d03591c0e80ebad9776dbc5be87dee20c3e9e612f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aacc6594b385aafd9eb52ae02d3749d48879923002764b665e7eaecded9c31a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3339379447ee6b0ff43f0aa8dfee4b10cd2118dedd49ac7a07e483783d200cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f41764c971bd2fbbb0bb922480572a96731f8771924c5d41386346037a48bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5416270087ffe53682328e907551039013b94e7bf66dc2827f78b90fa6214d6`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. An unmarked time uses signed ext, and a marked time selects the packed 33-bit seconds and adds the 1885 bias. Literal fixtures distinguish the two field selections and their extrema. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `fd14393ecf74a73887e8fa923719eb2aa25b2440ff1369f4876829591d501497`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
