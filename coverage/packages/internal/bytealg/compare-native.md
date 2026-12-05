# Independent review of `internal/bytealg.Compare`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/Compare.lean) · [Comparison](../../../../difftest/internal/bytealg/compare/check.go)

Evidence SHA-256: `e4ef2889d75a2c5a67af14425c7fe8afb012292fb22045b9006a48e231fa4f2d`

## Independent review, 2026-11-28

The Go arm64 slice entry reduces both windows to the shared comparator, which compares byte contents before length on equal prefixes. Lean proves exact negative, zero and positive order by the first unequal unsigned byte or the prefix-length rule. The overlay checks 67,940 boundaries and 60,000 samples. Using signed bytes reverses two of ten control results.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `0b03199615bcca3fc015518c39ffb085b6f79ad8f34435260c0f4ed22c507cff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e4eba4cd69c4ea2ac03609606bcf38f74916241b45ad9cb8a025230fff9f1d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a7f1fd6ccd9b53d1ac40b5bee7be1439df1e0c5013a04a37c29f4d7eef24f49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8526c63ead9e49484017a9c7c836baac1416a3cbec8694594049d78798e3307c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ff8ba177c1a2159b52ca0d2ef25e875e131da9693f9b92dff022cd66639f82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `309bbf4975133d676a1d85d1fb71e836a70f6da12be7c089849456ce1bfd1b32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c376a5c088b89ca9a3c4d764f9a16d82ea1a950a331cb408f987aa80167abf79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cb0704fb77d2cbe7523456dc9b9e8b27d79eaa95d4331ae462075d0ebe94ee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f243f019ea0b6dad664115c68d5d1c770a7d74c7073148e32c6e579ebea3095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dab1867ba399d4b3a15fb7dc6fddb14ef48f51f53ba1a1a25f92996bee414d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3f7c5e6eaf69da64c22c76af93b8d0cf054948823687cf84b1a17c2945ac6ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e9c232914103f72bf5800296b1b00d949c53c3489740b189c83184d8a353473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90bc3dbdb4b0d9710c1742c6506360bb70bbd922ab3a0380cd51f662d9fe5602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb451b1bf3c2964989164c138a2efdff52720fd3acdb732cd6cacfb9cbce8ef5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeddce427044ac6e2a1108f29061733086fca96d815d9e7048101a4d45cc89dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e1c99717ac3e83cfa1f2b09b0d75f8a7417bf7c67e9cd4cf44ac7d9d1873e5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6482717c83c32c9ed79713f589bf85959bc9ca4803e32bd62171f3a2a0ceb9be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4601f78add6f74c32fb90c6f29d99e8c2644f74f18c3f4b0920e03808f4bbab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50635ac3883533f8fa60e5c37bf89cfc6b12b0a6365bfa1d78fa9f14dc5ed316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84bec6c30e7f00b84abbf1cb1fb0f6d23f745705782c25ff5e1baf3c7fa01013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b2c7df352f72bf3b2cda912de692cf0a0acd7b3d6efca7e4c0683e1dd178a8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36d6a81636702d35f116fa990bf24ccfee16d6a3a11f2b9ff1bfc3664a70fdc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e941095c55cf176c334204e8e3d2fe64e39611e7174b4d5b1dc711c6f2a1fde3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c13804f8e91f3a217b5360b74fb9e7d8e4259052ca4326d243624732fb210698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `127f5252c3d90809a34b75734ca2d68933cfb25687978a88feb001ff187c393e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eb36912ee812419ebfce4bfa2cf7fd571e69f3f92ddf03a8a79913bd6cdff9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f56948e51b5af44c2c4ed91dcc63628ee9c2bd24c5ff43fca53afc7c91fdb8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dfdf6281a981654593deb3a65fb31cb3fa2a94fa42896fce95f25472fa47dd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `405ebb1f0f8a98403a2432d47190f50d15e8c31341fcbcb85ebc109ffc0db6fc`.

Reviewed 85d325f against Go 1.27.0. The Darwin arm64 slice entry extracts data pointers and slice lengths before entering the shared comparison body. The model returns the sign of unsigned byte lexicographic ordering.

The reviewer control checks ten fixed inputs through all four native entry points and Lean. It covers nil versus nonnil empty, high-byte ordering, embedded NUL, partial UTF-8, strict prefixes, first mismatch before a differing length, alias fast paths, and offsets around multiword boundaries. Signed-byte ordering reverses the 7F/80 witness. Checking length first reverses the first-mismatch witness. Comparing beyond the supplied view would distinguish equal inputs with differently poisoned backing.

The full independent replay passed 67,940 boundaries and 60,000 seeded samples using 17, 2718 and 65537. The verdict covers exact scalar results on the exercised Darwin arm64 profile. Native memory access order, timing, and unexecuted architectures remain outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/compare/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
