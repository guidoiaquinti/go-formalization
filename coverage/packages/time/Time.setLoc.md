# Independent review of `time.Time.setLoc`

**Verdict: FAITHFUL**

The source canonicalizes the exact internal UTC pointer to nil, strips monotonic storage, and writes the resulting location. A nil argument is allowed here. The theorem checks the raw stored UTC tag. A native control uses a separately allocated location named UTC to distinguish pointer equality from name equality.

The author scope covers raw packed clock words, opaque location identity, nonnil private receivers and default UTC and Local globals. Zone lookup and concurrent mutation are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 1,000 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a separate native pointer-identity trace passed. The trace distinguishes canonicalization by name, retaining monotonic ext during stripping, and accepting nil in Time.In.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/Location.lean) · [Comparison](../../../difftest/time/location/check.go)

Evidence SHA-256: `69a3597d599ea558831e14a515b49ffd84981ec33d919e9bdce60242cd044352`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94062b1bcda685b8d7f6af2fadf8bfafa4f8a088bd35328792885ee6b29d9eac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ac991be570785711d358c517787de155c9e288f37690324f326797155788af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68a5125f7b7010f0bd954a31d42008b529b3d4354635aaf1f09054f94786df29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8181ac7a30eef2ad48048e23a4e80d408e24e03d506d36ba65603f2f5286c389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e5811bd92dbbc0aedf83da1eafd20b1592bf8f96daad713d736c1d17bf96e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76ff0b539a63560a11f9c8f27d802c4993b7e86f5f314fbe9fa47c24ffaf4fc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `399ac5bbe6e565f6cf376d8e7e9c1649836eb62b9b1248bdd3e7de566d28f2fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efb4c5f4cda24a99fa6b8af3c66ced215b86fdba8d62fa478a684da34f68e696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b5f1e7d31f7c58701eb1d044909c5b4a2fc16eb71fc28d49b1fad62a5219611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f56a862a2b4c111644d0c3c1490208964a023e8bc34da87a70e12173121d6743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76323def0824868434b0610ec05d8569a21d6e307b0f2d690ffdd77caada71d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d85f9876dbf8618067d6d6dd20229b1ba441d8bba4092606a76c424a4dfd4d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76c69b4fd7a497f9b9ee70fccc111f7ed809406bf6eb4fad5c40bc38cd801ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f47d8b94156584876b038a73d8e5d16ed81b07860945997748d306b1463e7824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66c0c57340cf7885d5a556aee43b616319b3d6f403b763a8e0ae0bde9b399fce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb49ad700e7eef22fc5223d7ccbfe39e9a2b7c91bd2cd4ab1573e18d210c1ef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac4c8bba031da3c826ecd90a44c39db8e4ce5b514a2dad432fc365056bf03c21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84606cb172f49888c3d39ba6daf91582a2f35ff21ad59c1426dcb2d4fc337c33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b0ae1077ff843bddbab6bf3f5c1402b37043bd0cdeae34ff43788d7b0a45a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39513683f70b7467874271da55581e5e952c047049c43b39cba2f964fc58a824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5181fe5d6ceca562b807c0e68511f80f493493ef2eca1682f9c366abb77b381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f02bd9638d86313eaa0b41f53be2de2f022929d1686d5f277b8f1520f9b3f381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a1e5d581c032165ecce237b853ad981838dcbe49ea5dfd1096324458c8a3200`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfb328a0aa3ed4be507305db84ff18af21f2d3a5751954785ca1156d4bf12ace`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c308c1015fdb0fd99dd9701ebc03d254ddee88b61bfe506cebaf93a0dffe34c`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model strips monotonic state and canonicalizes the actual UTC pointer to a nil field. Native identity controls distinguish same-named location objects from the canonical pointer. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,000 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `5de4a004886cf93ac9f1e52e4e94ccbe3673188d351fa1570bd5d666354b318f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
