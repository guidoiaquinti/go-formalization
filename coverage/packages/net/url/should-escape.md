# Independent review of `net/url.shouldEscape`

**Verdict: FAITHFUL**

Evidence SHA-256: `8655002149bf445ad9edf2bbcc1d3da058ffa4f0da3221667f7591bb9f44a545`

Go checks whether the generated table byte intersects the supplied mode. Lean reconstructs those flags and uses the same bit test, including the zero mode and combined masks.

The current replay passed 65,636 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Changing the classification of a path-segment plus failed a fixed observation.

Previous fingerprint `a9af65b00a5a3100a7554b90aff9e714eea28f385516d67cf4f6b5762d2adc81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45a3d865ee170ef95c8f30b8379cb57ec1c8b1d5bbcae2189f57e33c388ec6db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fca2414128288f6aa2da91a572544c9ca7c879e3a0d455f4c555fed8689673e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a21d26f0c60ee23acce5f0b76e976a5cf09ce29d358e91271538f613348ebaf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8413c97d3ea8542249ec086e7ad2908e4a27b2313ba947c4a0fe50bc8c5bb528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e5c9bb328b2213784b568684413d7cb58a7328cef5d38598a548b177e2ec1f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a5013b705b1b3d0366d77381dd30dce1ebd306baf5189a32ab150b7a6ecf8b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1766f108b605185a507ed26768b8cc1ac5f9e5ff82a5914c9e29f9a03a1171bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af607a10159653fd58ad7115a22c17c0c871f1ffd43aadd5951973efc3245c31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84449b457da9807eba765ee5b2c017b3e0e4de095d84842f693e4bdb4940fc75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad6ae296e2007144d09764c3f45b5237f27d4986dca0a61c452810981ed32031`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0421c3487a520ed2d496c7a38c06fc9b3a8f7627243bac235b8fdf5609a012be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3f3fbae5dc0078b461e0acbc2d1d7ac585bf8b3365a4cb0a29069763ad179a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b622cb06826c3356ad8da0c09229ac7c777d319fc42be8e7d3663dc4dcb8ff9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8708b13d49a9a26dc2ed40f539fc275a429aa020e5920ad8c1ed8eb6270c361`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8708bfcecee6eec5f2b68e2643360e311a791bbfd77078ded854995fe0937be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7dd83e6565545228002866b04ce17c1b91a5da4e57989f46813aac91abcb096`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bdf74f5b445e3a3632509c78045d2a8a74e09e57e24c0f4ef22a043c0c617ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8a39361fc2147a35e6cfc9c49eaff7e43bc7a55c428684577920f9a72859479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdae55fe0b2f01317c65c9b6569fab2223ef4e6f35c486ef817f237bf173a2b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `287e184ab4c857ed48a0ba7c7a521fc75d856fdae90f4ae7f5443a8c7dd98be9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9a8df621879d1b5619fd109e614b3290be71f9ebe4c9dc4d73e264a516df146`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2598324080ea6f1b69e479bf862a9e53398d3738d615f2c1b4fdcbeec6b9d8fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbe157b924f506d7a039d72105e300d758a6770f1fd4cb352c7c4fd24644ff2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36b3eca594e848a19daf4b4219fc72589631abd95c2573b5eac48ed55668626d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a216a4b8142833fcd50d63fa2788a6f06c7c4899c6db3ff7f9cedb0394db62d1`.

I checked the pinned Go 1.27.0 declaration and lookup table against the Lean model and exact native comparison. The byte table permits a byte when any bit in its class intersects the supplied mode. The zero mode permits no bytes. A mask containing only the hex bit permits F and f but not g.

I ran `go run ./difftest/net/url/escape/review` on darwin/arm64. Nine independent literal rows matched all six native declarations and compiled Lean. Four mutation witnesses distinguish overly broad hex classification, plus conversion for a combined mask, escaping the path-segment plus and lowercase hex output. The author comparison passed all 65,536 byte and mode combinations, 100 additional boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/url/escape/review/main.go)

The claim concerns bytes and observable output. Allocation failure and output storage identity are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
