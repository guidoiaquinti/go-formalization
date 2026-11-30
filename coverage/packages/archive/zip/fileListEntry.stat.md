# Independent review of `archive/zip.fileListEntry.stat`

**Verdict: FAITHFUL**

Reviewed author commit `669f20f` against Go 1.27.0 `src/archive/zip/reader.go`. A duplicate precedes file and directory selection. Its fresh error includes the raw name, including malformed bytes and NUL. A directory returns the original entry. A regular file returns a live pointer view, and a missing file faults. The control rejects directory-first selection and dropping the raw duplicate name on one row each.

Pinned Go and Lean matched 256 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Five independent literal rows matched both. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/entry-stat/review` after building `godiff-zip-entry-stat`.

The scope is metadata on nonnil outer receivers, including absent nested entry or file pointers. Lean abstracts pointer identities and the nil-dereference panic class. Native checks exact pointer identity and live views.

Evidence SHA-256: `0c4c1b27490062761c4d6cd0fdc19b611c1f3207c696aa9f66184dcc7a85d96a`

The duplicate branch wins over directory and file branches and returns a fresh error carrying the raw name. The controls reject directory-first selection and omitting the raw name. The direct overlay checks the live header and directory identities.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 60,256 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `bc76b4ad329b34181c03db085eab7fbf45abe56f60798f77396eeb6b01c73e44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `747fa47d4e0c96b54483b533fbe52fb7d612c2b663d099090afb85879d69c00b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a552b8f8ede9883c6aebfa60943d4471b7a152389b0835a145556101ef33bf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a0dba2e01fcf02b1624292ce2e0057142b707f7f66bf0b1ab47696db4d1d899`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10fa509046dffc1e4432d08d6185348e83bdcdf71effdecbf31d6e99dbf8d4ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97fb74df0096b8c7c496e84805ea7320ad74dda657112eea1f00235f9ea441ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a0cbee3f762f959fcf64e95cf8b3fa53ac38725bf586410d7704e570e7ebe94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af44de536d6b8f69181d391e7c5fbfe1cef7f7addfb6911bef60295a032708d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e5f38efe9afde6a96b645d83a70867390e32fe4a21ac1397645841bd684853e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0575e68ab515982cde746308fc143d3e90e2f7f9cb9d79daaee5d471c5586c67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddb7828213d717f968eec9a64ff6812e7882a5ce60b500febedb6c49fbe38af9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06860b0bf474bcc4f0fe1a9a6dedca365b164e6a5f41cb6e2701ecacab637a5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774ed8d8faa482013830d4a407002fd3b41f9ac857312bcd0b7c2fa31592c3b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b85a17d6665e3c64ccc6b285e2df03818f4f8d27b075d42e6398d2497c49a297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06f2e3717b4744a3d929e46d03ce0eeea2cab191a2758f6b257f0e8ae7b57ab5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `187bd625c623a63c682fdaeecfaa34350f183d61c28fb42617b64347b7ecf48c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `277cafbd732b6bafa3ebba451c3a2854d45e3647f25ee154591ec5d2a03635c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53cede5a606591cd39550c21609c157189eca0f98320aa6111645d5f72a76e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `419b0dfe82cad4318ec08c49728c944a9ffd6e1397b6168b51aa8dac2c259e66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6667ef50dd2f25e75624845828a40a7d7004e99babca4aaf8b16642eabb3ff5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1f9c92dc8bd7390c300d8343803aa38013def9ef835fc251cafa4e1da9b99e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `128c66d6b8ffdf3ef1ca39fa83fbe6d0f847933cb423e82786038d4241c90d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c80a8c4f9fb6ba56f8ff26eb5a861e84606c6973418f03ecac515d128e7d571a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca6bb39d3da73eaffa346f98616065f67d80e2fa0254ebd0b0644676afdee70e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32d09221b5aeb681de49dff996a254d8dec1e0773cf3081f2e68e16e0c3d5acd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f976aa141b326a528456c49fc2cc6ce98c95a43ed6a69320816db84c774e6319`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
