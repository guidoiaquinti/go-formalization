# Independent review of `net/url.URL.setPath`

**Verdict: FAITHFUL**

Evidence SHA-256: `553910172923c3ede419a99e7f1fd4119e617859cb6ae2daf478d0fcd58e99c1`

A decoded slash with a noncanonical percent spelling updates both Path and RawPath. The fixed encoded-slash fixture rejects dropping RawPath.

The Go 1.27.0 darwin/arm64 and Lean comparison passed 126,336 cases, including 20,000 samples at each of seeds 17, 2718 and 65537. The family control passed 8 fixed Go and Lean fixtures and rejected 5 mutations.

Previous fingerprint `a11db32f3be29fb99be451a525de11c2d423af95e406bcc9664206d81167fab4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f453e4f512058d0eb72d3983ca36c9cd8827bd3fb28e039534b029976932e45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77ff1f0845867a5857255d2a962b58c08a70607de657593936e47ee047125fd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dab8a914e3642a949f5ae06d81544048ebd356bfbc98dec0774dac345066e3eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d18b686247a0ffd6d387e631ae9b1635016e57e20a982f8b7352c80b541108d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `819f44c259c765fe315c10650cde37b0623a39b0f12034b9815b77d737959295`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `659f92395828c8324d2df6893f1ccf9da9311ded1e46ef8378f01021e040f5b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37d893b79e377961d34b11e96d5cdd8f1d1d98639c2890ca3737b1d4a776aa11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b2f0623a2f08daeb33104a12b135b1747db95ba95b8b94dfff34c219d071647`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c520b8d13863f9a39e31a0d8f855462afe0f9a63414d7548ddb5186dee6dbeb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96f80e0e9df98aac3b6a1a26a4fe7564ac939cd5d8471887df9b354ab994f1d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98e77341c03830300e18897e542fe5ba7da3d4c2c24ca0a3fe4661e4a8e97f5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26be1a1a5b8a4724f6cd65a33a97b565ff927a717aa10c9152c012469ef4a66a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e68f93d12527019616a0b676ffb846fbc7088fccf5489e0929f1aa78e0da315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e70c01feb0bc89530d07909aa1b1fa783e3a0297b08aaede102f179cc98e3100`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5474ec8b964e858e8b6852ac69372003dd11d3ee03e2bc0aabf0bf44d36b714`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa27f2fc8be5393ab159908234f90eaed77b4a61d8615f6c46c5be7272b1f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d55f2539307caf3106376602937eea6a69ad04a981323441a0712630b7199f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f07c22c7755a05000294d80a087d45c57d036e8e684a11630963a5363cfda04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `568c9923bcfa7146017df16df7ca348f3403f4be9a76e14180e82e83888b0e10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4791eb74b45b1666d4ee504a41f9789d24c092987d0863890aa49c51ad879f87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5e573b78c41099f6661133f49c214f39f78d8479b0b11e2d96bef69f1a4fed9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c7153d386929776167011d59ae42828119c8b6fe264df2413df0f6d9e8c8027`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22e339acb86e9fdaf79323acdae809a613f13bf9551a42f70b2857f8e363ee4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `452f4f8717ead7ed4fda52b5c9073d5576872c41db2d774a8d548c971c7a7106`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `379969d63941462e8adf1802df1e2019ebc0b5a1a9fc1580162d1eb5cbd0e83c`.

Reviewed author commit `3f4c447` against pinned Go 1.27.0 `src/net/url/url.go:660–672`. Decodes before touching the receiver, updates only the path fields, and retains a noncanonical or differently cased spelling. Invalid input preserves the prior state and returns an exact typed escape payload.

Eight literal fixtures passed against the pinned native entries and compiled Lean. They include arbitrary raw octets, canonical and alternative spellings, malformed escapes and nil receivers. Always retaining the raw hint changed three fixtures across both setters. Checking nil before decoding changed one. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/url/path-fragment/review` from the repository root.

The author replay passed 66,336 boundaries and 60,000 sampled cases at seeds 17, 2718, and 65537. Concurrency, string storage layout, and allocation failure remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
