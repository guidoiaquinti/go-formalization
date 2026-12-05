# Independent review of `internal/bytealg.abigen_runtime_cmpstring`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/Compare.lean) · [Comparison](../../../../difftest/internal/bytealg/compare/check.go)

Evidence SHA-256: `261907796c445d69354ca9b6cd273c28e27e82eb3a66a8655b76f1ead1bc9049`

## Independent review, 2026-11-28

The ABI wrapper links to the same arm64 string comparator that shares the native comparison body. The overlay exercises the linked entry directly. Lean proves the output order from raw unsigned bytes with the proper-prefix rule. The comparison covers 67,940 boundaries and 60,000 samples. The signed-order mutant fails two controls.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `4693fb70ca109c94af4ec1660aa19bb2e31deb52c63d338adb2e700cc1a63fa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5300919a2aeddf09c1c2b80420c6912b72fc5debb3a5df8667f4965ecb8d9e14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b448d5d985baa871325e2b9bf9c58d34a58bdce880be3f8fe627ef811cc2d6bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24e2a34d405e817e7f63ed7fc244494a8cf6341e48c1a0a443d91dc81a1ca044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f9e0eb26df842bb6bd9e06b91877cfa5a50d83bac4a595d79f90719ba73b7f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ce55becfa455d4bbf1f3d6a555020cf578cf72bb7f3ec6444e1aaf4479ce58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85304347c63750f43277be6bb00a2034c212c2c43407be0d60585374b03d1b59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d9f01386649f573878d47f739fb3c5244af7453dbe73765787618ba61c24419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55259814dd295639c6d43944cd3490af35263b18dfdf2c4e69517a8d410641af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `965ef2267bc1abc02642da2b7923c81093d06629f9006fe60608d037f95c4cbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2daf5825ef1968fc9ced28b6bf7d94426a79f3a8a9b6bddf5ce2c37a597dd50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d4e03b4b5506ae63726149be38fca3588e6ca96a96b7a41c5b4899777b9d4ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c996c6105e37ea3abcde4ebfaef44de18b5dcc4975968d2e06f6b25acbe4c2a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e5fe6e6e5c0a581afa0b3976440a40f0f20e4a2471737b7938b2a3ce07aab4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d861cd950ec76bf4ed9e4cc99d29a2b52499df7a8df25b759b8cb34c7081e0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d051030979186f94f9504e570b6c90a321b530fa0ec06b843a229c5ed285411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `998d547d42204c503c94be014a8a60fe0a4a94bd9ac1ae2830645b1741f23141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04885852b72efb40c640513e750b1643b1e80ad4ca9e13732ba9758c6abe3429`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `992e927d32ad24b7563136e8a85a617a738b3d25aa281292ae72a1701364b34c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07813cc275b1c8b6961d064c1d006b5756924d37f112093b644158b85ad87e94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0f2930d1a8a3feb52f64c0ff76b6eb1bd18c17cbec0532fc25b890e5e23908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e74818d91afdbb3a390f052e68ba6c984d2a3827bf3ece3e5ef920a98324be73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6a9facda7b1d5179bef6ca42bd0b4f1efd0135243fbbbe9cbe6ebfe65293e93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8fd756bffe45d1da3f22fe573033758d686aefd7afbf29bb6426721067eae31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0433a363f4a001e52e768af007327e1fe3a5651d836a7045aacd289529bfe70a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e22f3aa0787e2f24a96ecceaabfab0d670c4ee95cf51e022c050d42db0428b47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef7a4c6d11fc3a793140d51f1dd7f4cfe5cf7ed8bf1ed40fbabc3a678727f2c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a74e530f3b57a2bec6b7f04ea95639e51bd314d4b4e92043c46f35e5e4e4a4a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd3a618f53bc5f9c8c04e3fce0b854f6f66ee3779cbbdb71a79986a420383e9d`.

Reviewed 85d325f against Go 1.27.0. The linkname entry targets runtime.cmpstring directly. The Darwin arm64 string entry supplies raw string data and byte lengths to the common comparison body.

The reviewer control checks ten fixed inputs through all four native entry points and Lean. It covers nil versus nonnil empty, high-byte ordering, embedded NUL, partial UTF-8, strict prefixes, first mismatch before a differing length, alias fast paths, and offsets around multiword boundaries. Signed-byte ordering reverses the 7F/80 witness. Checking length first reverses the first-mismatch witness. Comparing beyond the supplied view would distinguish equal inputs with differently poisoned backing.

The full independent replay passed 67,940 boundaries and 60,000 seeded samples using 17, 2718 and 65537. The verdict covers exact scalar results on the exercised Darwin arm64 profile. Native memory access order, timing, and unexecuted architectures remain outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/compare/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
