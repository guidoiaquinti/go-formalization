# Independent review of `time.startsWithLowerCase`

**Verdict: FAITHFUL**

The source checks only the first byte and accepts a through z. Empty input is false. Controls distinguish lowercase ASCII from uppercase and non-ASCII leading bytes.

The author scope covers raw byte strings and native signed calendar-name values. Lookup table sizes zero through three are tested. Bounds panic and failure identity are observed where applicable. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 65,536 ordered byte pairs, 1,287 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal controls passed. Longest-prefix selection, folding non-ASCII bytes and treating tabs as spaces each disagree with a corresponding control.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/format-text/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FormatText.lean) · [Comparison](../../../difftest/time/format-text/check.go)

Evidence SHA-256: `2a63a27a2c3e5500e079d56c3d088183fcdd984138c03102da6c91ad7ff5a254`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65cd55b6a44a4d786ebbf56ef12d47e1ec856edc0f7ecb578d1de01ea0407e03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25efa69bc6131f95d1678f24bf827b0131628393c614409eab15a135e4e5395e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `907a0a571a79eb6a130a7d46b73bb58571fcf92bb54348658e60b1163ca4bfd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60a6f007419dd936eeb1c9f524dbed97ba65aecf443caf8e79ef36b40c66bb20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `635e7ed9c015d530bc7312f70222aaac5240b2a94aa067b6e8742bfb144fbacb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2b652b624369cada4a6830472679d0a4a0da01fd68b6abb9431b0fa7a970ceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26f27fc65295759cc39b08f5f88584bc6e0bb98c6e78c96d02e16a93d353a0ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2578b44a9d9820c02cf09903cd8d8504edf90aea5ea7d7d4dd97e4a6a1046b9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8f7cb8cdf87cda4b31df264cb55617fbde8a968e24cfaf6b404382839e918d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1000494888d56dc931b8f8377a51d1e6a13824d2fdd55f9c35bd45dd8ef928d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d33b50ba6b983a86285ecd010eb7544803d764c927000a191b864ad64fdb4191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f75e457450c7054fe3b4b0ba21f79737e62717bcf6e5a168bd92fe411cf27bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd4075c422ef0b8d9da0f689e1d6dc019300319adda7bf227353c0b38903e273`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c17257033c290d30a8e405e023b7378a5903776bd3841182ef0bf208b642c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83bbc1ac1f53d0968b081a77304674b2fdb0937d55b2cbbc4ab5358e14d460f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14f63170d46d9cfcbcb127d6a6d9393370883b7fca344e1630f9e1beca67f959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b8576e965c764d4969cfb9c52a3862998b8708eeb135d3f2f46d8f34ab7a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88c8751e8fb37ddf174da9c3d0e3af160789d738271803e48cadfab8321cd3b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d09deee5cabf9f6fe4a394a0424880e9bd080610572bc87fc99af2e12c8ab69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57c53711ef5c3c72bbd21f3ae3285741ca923662b4ea345fb4df3fbe1567cd01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d48760a1602c2789e954686e463f3dbb913dde9de7e6480ef320e4ea69a173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d01bb6ed96726e082a3ce444c1485d69736981d3f66cd3dfcc32af761291164a`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The first raw byte must be ASCII lowercase. A temporary wrapper also accepting uppercase failed the first of nine literal controls. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 66,823 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `a3122c9899329860015c3be8ca5e5021b5e45ff4a1356ba59a854a53ef45aa93`.
