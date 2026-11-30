# Independent review of `go/types.Struct.Fields`

**Verdict: FAITHFUL**

The callback iteration is delayed until invocation. It yields field pointers in order through the first false callback. The native control also verifies that invocation sees the current aliased backing and that a second run starts again at the first field.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `b8fb2b4dbfcd46253e42530b45a7f522988868b94ec3b08cc292d59622a43cbb`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `185ee5987945500c120d704868b0c317aa37aa138c72e35f8a88b7d1b7ab3a2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89094780fcf0b6736af364b715ea934d0c1810ae4a81304e064eec08585aef2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a944129be2328069f931a82560796bbaad97bdc10bdc39ea84375b8670b579db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37b9afa5331f8cf4982b8f0267d7cb5ce0c91755f1ba7cda4d831109cfc24298`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0f6e7a2090e3ef3f47867c4a7bde285465f244cfde479c55a1b15dea30884a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `985574ee897e4ddf81cac60b73dc66b766d104b6f93b2ff99140f081aa0542d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71e3bf3e58da0e152f249277ca71fb40b2e8692ff0fa600ff5a5947704bc68b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57bbfe4b4372557397226b27a79dc0cd8f0dbc5ec8f47719de9fe732630d010f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b98a607a28baa7ad8c55717f6255d7469edd793dc2a6990b4115ccd199b34286`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b4bea6f2b0579ffd00718772d60b3750920a03d5c963477dc239278a801e916`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c57c340fc4204ae70e26f6615c358aae3c753e2a35979dc13be78aaee2f2a00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d677fcb2c7f362a3329b4395829e71c7f5e4f2bcc2e01679e81ed321594c03b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30849150533186cf9f2d76dc3efd0afdd8ad14b33b430b65c45f1fc53916050d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f03c161ca70c30cba00105ea9bf3e89ca4c869c1ca4337e1b61011c24fcd5a90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05eb967b2599c7b09ef5259648b7673808ca22d194c540773d5ae8f15fb80868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d694b788b8e66e8d749684bffefb819f0fe808e2bd995aa0a20670fb6134f0b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `647bad569d7e085a1ea608f21203b12050a6b5691c83398158e6db324a681961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f13a4a6487dc8edb6601254580a00db8a14c456f378a22b1a19a761745d7cf23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84d4c4953fedd60ac1dad3fdd13b79b721b632d13d11307003b706ac9a076184`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acc8269e49bc8badd7838c61a43878f9502a16f0ae32e59fa7e04a4b54fcd533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e697b56b3a4db9e2f0dfc3553facec4781639acf4674168be2aa2124fd7400a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3ccc35c69e7faf6bf65e35635834d59f5adc43e6f400ceb40cb2e84d7662603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66dbcf3d88aff3f0ecde787d17fe7bbc164fe96bcb088403af4e9b11984e5b7d`.
