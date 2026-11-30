# Independent review of `net/url.Values.Clone`

**Verdict: FAITHFUL**

Evidence SHA-256: `8fd604b59429920bc4ad17fe3aa0b1f633ba830964f886a3d97a8695d2cced4f`

The Go fixture mutates a returned list slot, deletes an entry, and later mutates the source. It checks map and list isolation and distinguishes nil from nonnil empty lists. Substituting a shallow maps.Clone fails.

The Go 1.27.0 darwin/arm64 and Lean comparison passed 61,350 cases, including 20,000 samples at each of seeds 17, 2718 and 65537. The family control passed 6 fixed Go and Lean fixtures and rejected 7 mutations.

Previous fingerprint `c8d76328bb3f4be15bfe95dbe2f5da68003a78278fd5a1eb27ffc4238e83dc4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4459f8f1cb15e27e2793051a8682602bac70964e6fe4404029de0314e713c6b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76aaca01447e29294445a2c6e93837676ef5d955de60f8e6498579d5a3428b56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `445b8d55ab43a336e7c0b7f5ffffad648b039f157223bd13aa5435692c045642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96e253878b5d083eae06b7a600f4f6b38ed0f53cbecede3c0fd3b95a034ded06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0855583bba902a47f2c774ba9fdb6b7dcfa13be6c0f8492ed8ac19aa9144fef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adbdcffebe6b21031f8477a152f573c774aaf3109e79e2e93463033cbcf244ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0441d88ba60751d8406b2c82f763b7611815006d877e3d5fbebf142a739b577`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53b178a3faf354d778452835d1fa3be0a18bf8341be01746dbb1a501e7682bbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `088c8c127f6bcbef9ddd49ce2e39b032de700a0cdac508cef5b8474732e246b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caf9b57da250fe65a75ef427912d68ef4bdcec58a7aa5147673c46bcc22c1c16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4ab2656b6070854d21c9262f09de4a1917aed945420ca561fd676d2fb4841b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d0834f28ee3a79a7360fddc77aa023f044a9182421c4fc62c3f881cf7b11404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab2e866e813788df403b1e45f5219d23933005dfb4cb01028965a717c8d033b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67d09b1c74868e58a6f5aca9854d63d034c447008aa46fb57bebd306845e9814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb6a39f330eedb41c4bca995f4d2843ba03abf3f06a33cf7f106d3c015744378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b64de567eb22d9ffab1d3c5726617a7bf7d7ed7408d0cb63d2c6c0f0d517f63a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbee961f628a0ce7e814820f2c363da004b918cce26d6228639a0823d38dfa95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95076c80cdb4f7ebaf2f0d37ade7f535850d0e13b2a96806e3ca2f4b9aa139f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4243834d9296f8ac4d13b434b6027ceb785b6796b2fb7f4cfa84949ec1d04dc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed9f4282f06ca1351f930a63885a1fced45259970261ac87abe03fca6a48884a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c58540dab250aa29c5eabe198e2bc007f72992060056bb64a1ec344eaf92167c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35cecd7663879b7567c20402c5a9e72d955de9a4b3fb9bf2ed7d0771353655d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bad0d2b1d36546f46a75db72ac8ecae76a614af4e97d52d14b582c5e8b92f18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c88dbebe392efdf3aa94e50d074cd2a8a0f21f976bad51840a0b46c9af308431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dde97d98869af40dfaa3f93ea92a1a1f589110abbb45635e792510df46245df0`.

Reviewed author commit `91920d8` against pinned Go 1.27.0 `src/net/url/url.go:930–939`. Preserves map and value-list nilness. A separate native test starts two keys on one backing slice, then verifies clone mutation affects neither the original nor the other cloned value list. It also checks two-way map and backing isolation.

Six independent literal fixtures passed against native Go and compiled Lean. Changing nil lists to empty lists changed three fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/url/values/review` from the repository root.

The author replay passed 1,350 boundaries and 60,000 sampled cases at seeds 17, 2718, and 65537. Scope is sequential finite maps with unique raw keys and feasible allocations. Capacity, concurrent access, and arbitrary external alias-state modeling remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
