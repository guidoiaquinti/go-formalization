# Independent review of `go/types.Tuple.Variables`

**Verdict: FAITHFUL**

The source yields variables in slice order and stops with the first false callback. A nil tuple yields nothing. The native trace checks backing mutation before invocation, the rejecting call, and a later full replay.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `1bfc7c8e6db36faafb3822b009331d0672c6a72748bdcd9adc54d3de3ba42137`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `4ef900d1bc9ed10dd51e06b7085309fe40b3414b43d1ffedc60346a749b4b5df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70b15dc08fa11518e8085339db72f8579cf3904d33ce31eb824f2528b9f41f65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d8440ce43366559086cb3ca355ce91181acf2fae1d0ee2d4ca7e9c901b3a8c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e1dbbb69b9c5ab94373beb9071e1fb4bbc2c3243f39db44f47d49bdd0ab2d58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `727e91c35292aadb1a156bcdf2f8ce100f85516cf29d48591dd2cbc7cb6316ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21609f8c8a042bc32ef5f1e70f73ba66fd0596739602029fc4540cad298f460f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11752e9f618c6dd64cd3975cccbda157fd8dfcc3a1b013c4a8d08c0ab8ba54e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f4f243645c58ea30363c15a45f6d0bf884b800d9a1b50807f0bdb1240ca0561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9ec02d935d4695f12c377e73fcc2753e8e0c420982fd66bfa5edb81fe5b2b42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a831528fa0da03d2710447ff1b64a9f274c2a5c3f056e70388f85f4ff5101df6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c23ab2521c6567ba1f56900b92f63bdca5eca11958ca447471fcee2444b9bfd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bed8174e192979507da29c7a8f8a81f560912c6276a52ffd0bd30b80861ae609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79a01371d68e4483d8d6caa03d25b959c2a6f1a010b031474d27787613c459a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eae4af5aa860332003e524e52a8d88edbfa989e4791e7fb3e01425f10c6d0598`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f837ba2becb6318edbc91cf55f9671be2df63caa1117263ff569b6692b4aa844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d1b70c24b576a5e5e441febfb2c2c53155ef43a29a5b80b7247685b0d58d686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d54b9ed6ea803681fdf807a3266f744663e43131ead77e5ce6b30312ac1fad0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc2a984949634cf27c642b27ac97396bc885c332f7ec671b2082931d2cd432b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a0a728774343f2296f20d8d778f6a001e4f5b7b2e859e68fdd29419f44c2697`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe8702b990bf342b83cfa25c524238ae6d685edc9b40a4de8e25ae3cb5767992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e584d47de15f20c195dbb323045c4d63e3c4af43e55f6e1aec15267470d6d614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18fa8ff66361d9fe436ddc61518a7a4c514fb80922f71909837381f79d4c3262`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ebdab4971e1498ae286cd52195cb6666f1d2fbdbc84a5886120423e9eed2590`.
