# Independent review of `archive/zip.FileHeader.Mode`

**Verdict: FAITHFUL**

Reviewed author commit `1578735` against Go 1.27.0 `src/archive/zip/struct.go:317`. Unix and macOS creators decode the upper attribute word. NTFS, VFAT and FAT apply the DOS rules. Unknown creators start at zero. A trailing raw slash sets Dir even on a different Unix type.

The pinned native and Lean replay matched 139,264 fixed rows and 60,000 seeded rows at seeds 17, 2718 and 65537. Four independent literal rows also matched both implementations. The control rejected omitting the slash override in 2 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/file-mode/review` after building `godiff-zip-file-mode`.

Header methods cover nonnil receivers and the metadata fields described by the claim. The comparisons exercise metadata values without archive I/O.

Evidence SHA-256: `fc67332e26eec862d6c93d9ce162f21adbe3dfcabe67afaacc6ffe2ac6182b00`

The mode switch depends on the creator high byte. The trailing slash sets ModeDir independently of the creator and the converted attributes.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 199,264 rows using seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [2, 4, 2, 3, 1, 1].

Previous fingerprint `85625426385be73e350a78a3b4b474158d1ffe1f167dfb4850a02aff9159325d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eaa4e4e7c0ac5b8a6cfce60bf0663c4b0a1fd498fdecdfc2625445162af6858`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad6e1c6301869b70e1829e55af4f8f41817b2d93c9cdd3d5ad6ef5be13d7e11f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c20d3962045a57a0855f9e38b2754f30b0aa7f42ee79a2377e48e1e338abd0d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953092f66b8f00540d1588940a6fc707583b77d7ec3b06ce43b5e04bfa405728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8291a600910d2f1398243ccb75342d906b7376f84bc78cba7e101c89ded55045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2bddc9ffa39fc1c04909197ae3e62fab0ebcdcd10fee8ad557d38aa6890ef71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b857903adc18c3a94ffe0ab9337389b65ad8ae0b31c8bc626cd74f41881067d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b85a4044bedb304494e128783c6b001931942c3c36869221a4bdcb4375d44bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64647190d65e5466cd193cca8c72aa4ba749bf96f01c3c00fec75e6ee941825a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83f195aa7eadcbb2eb9ec938d7d0b26536fe6aa6d066004d5117f5e64f5e712b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcac84bb0a5b9d23d4fb6131cfb8da3fabc00b78aecddf052ccb8c3f60a0e608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a685c041c2e650b430690933c29e7a49a0488d206dded050df64bcc3d47b35ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb690f8097281b2de8336f0ea854dc56b0a93f8c8ce51459e2cf196202ebc8cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e831118379e48a517dcdf6dc539f85b2e46118dbec4017f2934ba46d2129614a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a69c32816020cde35815bd1db720a705e39344d5dba9a5fd4cb009d1eaa36f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6417b49b7430aec9e4d19f80a94af0ec11583638cc9e7f679f1b49615d47d9c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f670b629b98ccd2233ced4e94cc266cf22912788d49fcf319deebeeb473ab140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001812bb3f1a2060eaf4546a88d687201c562bcbbc8aef7643e4e732499310d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9339af2e7d58033b56b7db899611a4fdd8314c56d087cd6548f6838ddb431b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e10983849d049645920b14bfe8b137e115e1c3fff1f232aabca427697a8c4f14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22ae99e82bfb77cba985c963c9708c435a9e69abcc69f3b1c08e739b324c7c7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d183df4b87af7f512584e4f02265ea99a9901444b8489607c2150b7c2df49f18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a23792a7b34c4aad403d68b51887492a52c6f90c43409b25dd6ee1822cc41b60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab727862890cf9d3a3d85ae130a7aaab3185b3a1c66cea2d462ce8845fe89f02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b7a43e73204bd2ab1c4c6752f412590c7e5081ef83a2581bf66c3af2fe71607`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
