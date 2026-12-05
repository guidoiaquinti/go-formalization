# Independent review of `time.Parse`

**Verdict: FAITHFUL**

Without an explicit zone, Parse uses UTC. A matching TST or numeric offset reuses Local while an explicit UTC uses UTC and an unknown ABC yields a fabricated zero-offset zone. Using the Local-default wrapper changes six results.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 1,164 fixed and 60,000 generated cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for the three registered theorem pairs. The reviewer control passed eighteen independently derived literal observations against pinned native and Lean with exact stored time words, location class and offset. Invalid cases returned zero and the native error was a ParseError. A temporary faulty dispatch build failed as described above and the restored driver passed again.

The six registered layouts are DateOnly, TimeOnly, DateTime, padded 12-hour time with meridiem, and DateTime with named or canonical numeric zone. Literal cases include century leap days, leap second rejection, comma fraction truncation, midnight/noon handling, UTC/TST/ABC identity, matching and unmatched negative offsets, negative zero offset and trailing-input rejection. Scope is limited to the stated spacing, fields and fixed zone fixtures. Error text, arbitrary layouts, RFC3339 dispatch and full location databases are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/civil-parse/review
```
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/CivilParse.lean) · [Comparison](../../../difftest/time/civil-parse/check.go)

Evidence SHA-256: `6ceea8a4ea0e9b2a609a8dca37a55bb806d56836369e844762b1ee88e98e9a68`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c931c5c409c902547bc8bcc74931189878563e01251e56b0d34f3bdd4d0d355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06f95a9eed51dc5ef42522e58560019d96dd7c9d3f9cd286f9fbaf2955c9db2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f35027673f4eabcb19dbea6b9f6047e02a5874a37890b4dc382fb88c3dd7377a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6851ff4533a840760d7b727bbe844a11ee2f5af0112fad76805e102f76c6e97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e46738c0c11278aa62691662ad17fd538caa8605039078e03ae02d02707adde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26c7529ab0c27fdf1d52b021cd170bf40c24649af4d9505891c7077bd9ac8167`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8f8c1090e7d25ba78e9114ccf13116792aded67c2f20d4da89c191f1fa8da24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `684944d4859096722974692aa1a81647dc3a4fd73834158e0e3c722213a694ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da25353bdeb04e16b4ac8d4eed6e77fffcfbfe85bccf7c31505a6c46d72806a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97022b9818bf2011cf60a2eb0bf88666b78c2fbf98490d5ffdd1b8c3cf00047b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a1ebb455dcdc9583731874350abe6b6a1c222799e59663c7d98af2e1f3a921a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f483945f110a312581980802bca1faf4d3dad3d9a6e4036cf217a4fb63b008c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `477286f85b7684a26569b4b5677a343cb6d5d4795168b9d096693df70f7a4405`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e74cbfbe9f3742170871e8ce27d81bf6ecd218523c98e96356889f9ff743bf5d`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The registered ordinary layout branches default to UTC when a zone is absent and use Local for matching explicit offsets or names. A temporary wrapper defaulting to Local failed two fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,164 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8a1631e58901e0c70c65d7355dcd0683340740a14a0500cc3e5ab41b759b9445`.
