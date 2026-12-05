# Independent review of `internal/bytealg.CountString`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/Count.lean) · [Comparison](../../../../difftest/internal/bytealg/count/check.go)

Evidence SHA-256: `5d0dfbe8f19c21f884818997fa01a92dfb22ae91fe2bd5cf2bc523d0403ebafd`

## Independent review, 2026-11-28

The arm64 assembly counts matching byte lanes and covers each byte in the supplied length. Lean's scalar fold proves matching-byte cardinality, including malformed string bytes. The overlay directly exercises the string entry on 3,587 boundaries and 60,000 samples. First-only and rune-counting mutants fail five and six controls.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `1bda5723cc1c92aa3c2238ad08bb7ce70dc5a20733154a239c0036afc3c2d8c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696524955f72f22588431e9a58634615784750ed4a2272b11456b74b516dbf95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd06b802adaa81481ed00c5e08faec5e0b1b2973653648c90e731092e1a5e297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cfc76156f73b06127466b4935b6b3b87f8fb4f5ab86f6818c1f8cdc31982f56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1de2a7bb854748573faa53123e28ada7bbe07fedf9c922f9275d7ec9c26ac24f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a3a04ad40528f419cd4ecf9dea23fc9605ef80858c697b296933495e3fddf6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40e6fd5c46819f09ba96ce6bb8357e95b583ea338721b2f93cfbd182e9782ffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b74361e56ffd314a6b1e668e790e601019d9b4606828f6163c4c172c76171d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e336270bacfff4dd5e151defcf54e3f9a9435b4c4d7367055ff308a64f0ca5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07ec5720d370205ba560eef1a21819a8a4cbeb4a45d9a303b5e122a89e046c4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b40cb726d13e14c4728b4d50f913d7876bebc2ba4c865637d43f620d4d8dfc33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7b91ccfc81be2883b8c737cc5352e0f329a2fa981d27b5b60bf552763217d42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cad33e49bd1e8b319846b76519d1e43f4aff9cd13d07426f087b8c5cc3883571`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b5ee29f00651482f9e518910199b39ac8756379a46fc438fd568a1330088462`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4c6c60aee5446e3784f9971b2e1905e3b908bf335bca4f0f9bc3fea1f5188a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07e310fd974e6579e825cf02238fe34b9763a083a3f56adb577d0ad54cf6097c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9e20e084c8d38adf3eafbed4210db4dc2c9202cbb5e79998a2b4cf68160d389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06d1f00c7cbac8fd07392e52dc3d22e35a54d264c4a0cd3b3f91c195b403910b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d5a64dc31b6030b1d52d4c7b7a83abb723c01a2550a9b01af75ae1c22901ad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93df0e9a8206dd068547b8164be0778309fbee36a2d00a2d050ffc1fe467b186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b6568a79072687f8660aa7728b4151778ab8fe339e7a4cb94513be828e437c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e4b5cb8ee000b30e0078c67462760ccc35ea53291931ce82d4a7e25464f8b3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d5fb60ca2dd20f62f1333843c70b633a19f3b7441a7abe37eee3a59e5653c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `165a5543ff9a34c4352779b2e655b61f632ab55f173728fe70894aa4f5866b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccf6bf4d9eabc894514700aa8002932a956d47446ab82576d73712f108f7c785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80541a517f11c6aa5a26fdaac8195bc4da9cbcde19005182bc03c89098f106e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `660bc334fa1deb480a962e34290f1bf8ee073bdd063229a1971eac949fdcc02b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e0642a4fd5dd3e81de0aa11b8c4f82fa8d59ca2a7aaf39003781c5398d933b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b8d9318126471a11ce796a0df111c0b4affa5fbc2abc3d7073da1eb9e20a873`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6aa9283b120e78e1eae4c90832d574a26553cc7ae54579226d45b5a22b4d747`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b1d12be7b434b3521f331b6dfd822c911648327afc840df93b3183da588a6a7`.

Reviewed 1abf5ea against Go 1.27.0. The arm64 string entry loads the byte length and shares the counting body with the slice entry. The Lean fold counts the same raw bytes, and its proof identifies the result with the length of the matching-byte filter.

The independent control checks ten fixed inputs through the four actual pinned entry points and the Lean models. It covers nil and allocated empty slices, byte offsets crossing the scalar and vector thresholds, a malformed byte adjacent to valid UTF-8, and target-filled backing outside each view. A rune scan fails the C3 witness. Counting capacity rather than length fails the empty offset view and the vector-tail cases.

The full independent replay passed 3,587 boundary cases and 60,000 samples from seeds 17, 2718 and 65537. The verdict concerns exact count on the directly exercised Darwin arm64 profile. Assembly layout, memory access traces, timing, and unexecuted architectures remain outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/count/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
