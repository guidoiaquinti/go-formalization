# Independent review of `net/url.URL.RequestURI`

**Verdict: FAITHFUL**

Reviewed author commit `e3f3dbc` against Go 1.27.0 `src/net/url/url.go`. Returns only the path or opaque target and raw query. Opaque values starting with two slashes carry their scheme, and an empty path defaults to slash. The control rejects adding a fragment in two rows.

Pinned Go and Lean matched 603 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal cases passed in both implementations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/serialize/review` after building `godiff-net-url-serialize`.

Scope covers direct URL values and valid slice geometry. Lean abstracts allocator-selected capacity and zero-capacity backing identity. Native checks nil receiver outcomes.

Evidence SHA-256: `5989bfb69314f1399ebc8a5ad0fa3076ab1ed49c3435c6c3cdd6357696aaca56`

Go selects opaque or escaped path, prefixes the scheme for a double-slash opaque path, and appends only the raw query suffix. Lean reproduces those branches and the slash fallback.

The current replay passed 603 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Including the fragment changed two controls.

Previous fingerprint `007153be695ac9c2fe235c486a9dc6c5f4e9f9da1fc0eeacb1b05999c5670909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecfb0ff779d1617286fbe423848bc1fadc6086542a59a71121f32517719bf4f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65fbe96a5c9b79789d1c8afc8b9826e101657fa8be78f208adfecc47d61e403c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68cb70c4ccfa58057a3c5580d6ef287131b6e3bbed13a9319cb327083905f9ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d5b193f85d60d1bb290a78dba00d4a81447fc44be5877ef3879eb16812e284`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `209188fe36e8ce70734502cb485ee425ad8dbbacce45d667e67b6315449ed80a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb60cd83ab37fad48df378fb1e808cd47b6c28d9e6756fa5c7ea0d704bb9e29a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961175d6675c8f1564824ac7fb007c34278ff9c664e658e6b87b532eb69d432d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f28f50a982e3fdd5bcc5f44ec066fbc977e074c3d9e699979bc028038066d750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cabfbd6729899bc120710c2daa9433ea8d16c31d95a8147cecd349f45c8258d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a50f8902e6d21fdb58b6a06858e3ddf6cd575f96dc215cd18d707e24c524cf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7416570ac753227a06f6d1337b16c6e47ee32e67d71c26202e12b09da7a3ce7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba28a866e94d8a6eb6aeca53f2c5d045815aedd08fe50bccb387392239a1ab08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df9ef831795f3fb3eb56d2f75f41ef4caac578c6cba559886dd1003f464713e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9827488d870ab3e352c649414278ef2f627f70c3dccc53208eba47f49013868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76b1ac0f66006cce16ce22e9b9870598a869302dc7da6f99af6ba1cc6e4a01ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `658238ebeb0f0b7a93cca89392e999d50546f8dc568dbd719e290e9040a6a9e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ea488a4d65626f1d9c306f49b3d83bcf6e51644053bc9b1b7cf0ebf2277e768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b849282a55ef874f7d9a4c19f6ef85dd14814bc24e3a86bed696311ff573d787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c657e3f2f3b67eea7a37e8dc8dc2b244fc74263a0a05f75e3cbe40991491c27a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a8679dbe5a703d3e3aa18712bad655c6d1272d809da8dcab7e42d90418e433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29da7b6a991c8f1d9f2bf09a5b796b6945104e40eaa9910259f971d053cf9902`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `611df4f7f37a3053a540f9c126e3cd21bc35c36de4f1e27ab56d1d8f0e5637b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abef907274b766bce1f3ac008f8e79414e9d8d3a8d54f69d83f4d2944e3a69fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c45d3e85693d0ba7bf8c67522038e253858aeb9bbefee672b848498b3ba351a4`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
