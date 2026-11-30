# Independent review of `archive/zip.FileHeader.SetModTime`

**Verdict: FAITHFUL**

The source converts the input instant to UTC, preserves seconds and nanoseconds in Modified, and packs UTC civil fields into the legacy words. The model accepts the projected UTC civil fields and its theorem preserves the stored instant. Native controls also check UTC location and unchanged populated header fields.

The author scope covers nonnil header receivers, Gregorian UTC decoding, and packing from projected civil fields. Location object internals and monotonic clock implementation details are outside the Lean model. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,150 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls passed. Packing the local fields in SetModTime disagrees on all 6, and rounding odd seconds upward disagrees on 4.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/dos-time/review
```

Evidence SHA-256: `f0023d92d5906db336c488a76a70eeb98e4f93807273a8a610adfc8603fa423a`

The setter saves the input instant in UTC and packs those UTC civil fields. Native controls reject local civil packing and rounding odd seconds upward.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 63,150 rows using seeds 17, 2718 and 65537. Six fixed controls passed with mutation disagreement counts [6, 4].

Previous fingerprint `ad4b4b52fef933e4d3c61b099787d44f66417f0d194594907aca71c1d994d7fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efd403e8c0d51fe6ddfd782cbcd7a2aa373a078f16f9e10611be66e6f6149dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6578b5c9d4ba788cc50910dc163e69c6818bd0069a3149a12431ad880dda8ebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24cc49d8eeb1413e800604c2b5df813fd5860e4c9f067cd0d71967324735742e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c10db855cd0cc6b34bec90e695c10564b382d2fe0ada03ecbb7beb86c1f6bf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b0cab351f33b58d835a4811b7f1af35e9393441af082718fd4bc7b0a383838b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e047d7e244604e721c929970408fa07419d5a2527a6af411b36a7f0282d1c78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0433500d6694cc37d40a7acf2e445aa72c43f96eb991933ba7c4d760897fdbbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36083cde229b9181d32a0ebcc9ffb0d1a8c5604132a77545bbf605664532d1dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `361df3992d5c70abd40c3468a3e4c3618e7db7f13d8cf37b342cc137d43a4433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e5d3017bb8e40b2a7c0fe768b4d21a33ad2cb051d3962ef964e97c7b04edd8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06e6537cf575e7faa730618e4af19eccb85ecd79407740e1c6adaa7e8faa3d77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0979a04378914cc75a817a570b585e177ec19c8a5f53bed8570beff91270ec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0f1c5bfb40988d6d5dc1a04aaede532805a23ac95db2543aaf5258dd08966b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7d986dbde1e7e098ba3432324e62acd75cc931efdd49fb1ac732d9f94986b8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c45d0f8fa6bd20beb376598d1a8f0876de52a89602d07a1c64d917017229be6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e183e3c5a109b9cb5de3d592b1d04ff99e43ef41f0c06a4eca0b6784ea9e9b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b15f6445db7f5d310f03baea321a75c4b6bfda9fd72b88436221612a0dfabf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a54f1134346f041cad6a1f07629673ad2b9ba9da0a6104c0188de9d67cc543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a59d31ffdf5178df7ccdddac067dd73ed1d4ca9bbdc9a6d661249237a5ae2db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6b69094cb18d8ea660a215b27b85303a0c5dcc105866af5d8d043aee41944ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a335df920476155d962cf5e692cfca8200b7797975981441e141e184d967f341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3f83a426a062abffc03e50ca433158b4c7f343cd1e2b3405f0d202b0523ec9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17bd62f6a37824e8805f8e9d906d614bab6887f97dd295618dc5ee2aeea131b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc854539af0ce9771ed37cdd9747ec26baa1868dc65f71d6b328b3c16b6bbc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7c7fe2ee697841140df4bfbac978e0a8f371e3d00d9fa020f82131dc6b38d54`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
