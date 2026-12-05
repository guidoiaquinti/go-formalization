# Independent review of `time.parse`

**Verdict: FAITHFUL**

Without an explicit zone, the private helper uses the default location even when its explicit-zone matching location differs. Matching TST or a numeric offset reuses the matching location. Substituting the matching location for the default changes six results.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 1,164 fixed and 60,000 generated cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for the three registered theorem pairs. The reviewer control passed eighteen independently derived literal observations against pinned native and Lean with exact stored time words, location class and offset. Invalid cases returned zero and the native error was a ParseError. A temporary faulty dispatch build failed as described above and the restored driver passed again.

The six registered layouts are DateOnly, TimeOnly, DateTime, padded 12-hour time with meridiem, and DateTime with named or canonical numeric zone. Literal cases include century leap days, leap second rejection, comma fraction truncation, midnight/noon handling, UTC/TST/ABC identity, matching and unmatched negative offsets, negative zero offset and trailing-input rejection. Scope is limited to the stated spacing, fields and fixed zone fixtures. Error text, arbitrary layouts, RFC3339 dispatch and full location databases are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/civil-parse/review
```
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/CivilParse.lean) · [Comparison](../../../difftest/time/civil-parse/check.go)

Evidence SHA-256: `4a3926b3f9dfd17d840f07567014d7515f07f877b2909f68dd502eb7f9624068`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63c7a8a433abe108bfa5aab184760c4c124cdb3889248a7fe1e3bf043416ae2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b5ae373919dfc98573bfdf4b55f799aa5af6ff22b5d21c40ca886b94b5bd01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed91c045a32d8d32dedb99668f4aa929c2e33ee1668e0d3e5a8ec2a66e4e9197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e572f73ac103d948f3e2d0823687d355a082bda2e73f92db3dba81fb639a3da0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16b5c55403033e36bef74d7ad703b2628d2e97a1290299c9f29f145cc638a92b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d3d535895317ec0cd7a70269ab04c6c8bf0aaf85025a59f0d427634261f3a3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d61e4370d64316f7abc36eaa496504cf51007b745c07e2c27a32e37a2b0510c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bf897acd5c915883b8ee46d0285e961371e02b0135c1bcc6c8d24415332481b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b71af878026237e6d50b0e133183ca23d19f010dbc612874cf81f94669252f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84e16423eba32cb292df98207948800383757b4254887f1f8464e7cf52178a61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57c9f16829ca7854f2c8016023fe5a39f553bf2668f407d3e707437671e357c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c5645559812b6f468780652887e8161efb2ffc179bb0911d4b5316b524d4c22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8988f5e11de3cd9de9657b8a306332356b620fef0d99a82cb2e599c0811bb38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `187260c1a809612dadda836fd13ec0926f450a78d7b12a8eea5c339b325f8f10`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. For the registered layout families, the parser interprets absent zones using the supplied default and resolves explicit names and numeric offsets separately. A temporary wrapper replacing the explicit default with UTC failed the two valid date-only fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,164 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `117859c5c8cc292c3ef6ff131b9106c670e48118c6b3fa79ecdb5d74578ab6b0`.
